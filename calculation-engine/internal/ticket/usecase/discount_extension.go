package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/split"
	"calculation-engine/internal/ticket/fare"
	"calculation-engine/internal/ticket/graph"
	"errors"
	"math"
	"runtime"
	"slices"
)

var errPricingExtensionLimit = errors.New("延長経路の探索量が上限を超えました。通常モードで計算するか経路を指定し直してください")

// 同じリクエスト内で不変の情報と、券ごとに初期化する探索用の作業領域。
type pricingSearchCache struct {
	adult         map[string]int
	floors        map[int]int
	limitExceeded bool
	*extensionIndex
	eastFloor       int
	reentryFloor    int
	eastDifference  []int
	westDifference  []int
	toBoundary      []domain.DeciKilo
	toTrain         []domain.DeciKilo
	turnback        map[[2]int]domain.DeciKilo
	tokyo           *tokyoExtensionGraph
	zoneBits        []uint64
	suburbanChoices suburbanChoiceCache
	suburbanLimits  suburbanLimits
	evaluations     *extensionEvaluationCache
	segments        []segmentCalculationSet
	shortening      map[[2]int]domain.DeciKilo
}

func newPricingSearchCache() *pricingSearchCache {
	return &pricingSearchCache{adult: make(map[string]int), floors: make(map[int]int)}
}

func containsPricingInput(path, input []int) bool {
	for i := 0; i+len(input) <= len(path); i++ {
		if slices.Equal(path[i:i+len(input)], input) {
			return true
		}
	}
	return false
}

type extensionSide uint8

const (
	noExtension extensionSide = iota
	destinationOnly
	originOnly
	bothEnds
)

// 両側延長の開始を遅らせて片側の最安額を先に求める。保持する駅列の数を
// 制限し、収まらない枝は従来どおり深さ優先で調べる。探索対象は減らさない。
const maxDeferredBothEnds = 256

type discountExtensionSearch struct {
	*RouteTicketCalculator
	physical     graph.Graph
	input        []int
	options      TicketPricingOptions
	single       SingleStationOptions
	discount     *TicketDiscount
	best         PricedRouteTicketFare
	bestPath     []int
	bestSide     extensionSide
	bestAdded    domain.DeciKilo
	states       int
	jrOnly       bool
	trainFloor   int
	suburban     *suburbanExtensionBounds
	deferredBoth []extensionBranch
	// 評価の共有に距離条件はない。10km以下でも枝刈りとは独立に使う。
	evaluations *extensionEvaluationCache
	current     *extensionEvaluation
	pending     extensionEvaluation
}

// 同額なら延長なし、着側、発側、両側の順。同じ側では延長距離、駅ID列を比較する。
func (s *discountExtensionSearch) better(amount int, side extensionSide, added domain.DeciKilo, path []int) bool {
	if amount != s.best.Fare {
		return amount < s.best.Fare
	}
	if side != s.bestSide {
		return side < s.bestSide
	}
	if added != s.bestAdded {
		return added < s.bestAdded
	}
	return slices.Compare(path, s.bestPath) < 0
}

func (s *discountExtensionSearch) consider(p []int, side extensionSide, added domain.DeciKilo, special bool) {
	var entry *extensionEvaluation
	var hit bool
	s.current = nil
	if s.evaluations != nil && !special && s.single == (SingleStationOptions{}) {
		entry, hit = s.evaluations.lookup(p)
		if hit {
			s.current = entry
		} else {
			s.pending.chosen = s.pending.chosen[:0]
			s.current = &s.pending
		}
	}
	if hit {
		// 利用区間が消える場合は今回の券の枝刈り条件を記録する。最安候補に
		// なり得る場合も通常どおり券面まで計算し、前の券の情報を流用しない。
		if !entry.chosen.contains(s.input) {
			if b := s.suburban; b != nil {
				b.record(p, entry.chosen.stations())
			}
			return
		}
		if entry.evaluated && (!entry.eligible || !s.better(entry.amount, side, added, p)) {
			return
		}
	} else if s.validateInputPath(p) != nil {
		return
	}
	corrected, suburban, err := correctPathForModeWithPreShinkansenPath(p, s.graph, s.corrector, "normal")
	// 補正後の駅列が変わった場合だけ、同じ年版の重複検証をやり直す。
	if err != nil || !s.splitCoverage.coversSelection(corrected) || (!slices.Equal(p, corrected) && s.validateInputPath(corrected) != nil) {
		return
	}
	base, transformed, err := s.evaluateSegment(corrected, "normal", s.single)
	if err != nil || base == nil || len(base.FinalPath) < 2 {
		return
	}
	if s.options.DiscountID == "disability" && base.Distances[domain.Other].EigyoKilo > 0 {
		return
	}
	eligible := special || (base.JREigyoKilo > s.discount.MinEigyoKilo && s.discount.allows(base.JRCompanies))
	if s.current != nil && len(s.current.chosen) > 0 {
		s.current.evaluated, s.current.eligible = true, eligible
		if !hit {
			entry = s.evaluations.store(p, &s.pending)
		}
	}
	if !eligible {
		return
	}
	priced := s.options.price(base)
	if entry != nil {
		entry.amount = priced.TotalAmount()
	}
	if !s.better(priced.TotalAmount(), side, added, p) {
		return
	}
	if !s.canUseSelectionExtension(suburban, corrected) {
		return
	}
	f, _, err := s.presentRoute(p, nil, "cheapest", false, suburban, priced, transformed)
	if err != nil {
		return
	}
	f.DiscountApplied = priced.DiscountApplied
	f.AppliedDiscount = priced.AppliedDiscount
	s.best.RouteTicketFare = f
	s.best.CorrectedDistances = base.Distances
	s.bestSide = side
	s.bestAdded = added
	s.bestPath = slices.Clone(p)
}

// 100km超を探す延長でも、券面外の途中駅から乗る案や、下車に区間変更を
// 要する案を採用しない。基準規程第148条により第19・26号と第53号を区別する。
func (s *discountExtensionSearch) canUseSelectionExtension(path, corrected []int) bool {
	rules := s.splitCoverage.rules
	if rules == nil || slices.Equal(path, corrected) {
		return true
	}
	origin, destination := s.input[0], s.input[len(s.input)-1]
	for _, m := range rules.matchStations(nil, path, s.graph) {
		inside := path[m.start+1 : m.end]
		if slices.Contains(inside, origin) || (!rules.rules[m.index].allowDestinationExtension && slices.Contains(inside, destination)) {
			return false
		}
	}
	return true
}

func (s *discountExtensionSearch) existing(p []int, original domain.DeciKilo, special bool) {
	if len(p) <= len(s.input) || !s.splitCoverage.covers(p) || !s.validExtension(p) {
		return
	}
	summary, err := analyzePath(s.graph, p)
	if err != nil || (s.options.DiscountID == "disability" && summary.statsByCompany[domain.Other].used) {
		return
	}
	side := bothEnds
	if slices.Equal(p[:len(s.input)], s.input) {
		side = destinationOnly
	} else if slices.Equal(p[len(p)-len(s.input):], s.input) {
		side = originOnly
	}
	s.consider(p, side, summary.totalEigyo-original, special)
}

func (c *RouteTicketCalculator) searchDiscountExtensions(input []int, options TicketPricingOptions, single SingleStationOptions, summary *routeSummary, base PricedRouteTicketFare) (PricedRouteTicketFare, error) {
	// 近郊区間の自動補正が乗車区間を置換した券は使わない。中心駅や第69条等の
	// 運賃計算用の置換とは別に、近郊区間の経路選択直後に照合する。
	s := discountExtensionSearch{
		RouteTicketCalculator: c,
		physical:              physicalGraphForExtensions(c.graph),
		input:                 input, options: options, single: single, discount: options.discount(), best: base,
	}
	s.prepareBounds()
	cache := c.pricingSearch
	s.suburban = s.newSuburbanExtensionBounds(summary)
	c.corrector = s.extensionCorrector(c.corrector, true)
	suburban := IsSuburbanAreaComplete(input, c.graph)
	if !suburban {
		addCity := func(p []int) {
			if v, ok := c.extensions.MatchEither(p); ok {
				s.existing(v, summary.totalEigyo, true)
				return
			}
			for _, v := range sequentialRouteExtensions(p, c.graph, c.zones) {
				s.existing(v, summary.totalEigyo, true)
			}
		}
		addCity(input)
		for _, v := range specificSectionExtensionsForEdition(input, c.graph, c.zones, c.edition2028) {
			s.existing(v, summary.totalEigyo, true)
			addCity(v)
		}
	}
	s.jrOnly = !summary.statsByCompany[domain.Other].used && !cache.privateEdges
	for _, p := range cache.registered[input[0]] {
		s.existing(p, summary.totalEigyo, false)
	}
	if s.best.Fare <= s.floor(0) && s.bestSide == noExtension {
		return s.best, nil
	}
	if summary.statsByCompany[domain.JREast].used {
		cache.eastDifference = s.prepareDifference(cache.eastDifference, fare.CalculateEastFare)
	}
	var distance extensionDistance
	distance.onlyEast = true
	for _, e := range summary.edges {
		before := distance.minJR
		distance = s.addEdge(distance, *e)
		// 2028年版は新幹線が残る限り電車特定区間運賃にならない。
		// 近郊区間の置換や市内発着で消え得る辺と、延長分は差額に含めない。
		if c.edition2028 && !suburban && e.Company == domain.JRWest && shinkansenLines[e.Line] && !s.sameZone(e.FromID, e.ToID) {
			distance.minWest += distance.minJR - before
		}
	}
	// 市内駅や折り返し控除などですでに短くなる区間を下限に含めない。
	if !suburban {
		var corrected domain.DeciKilo
		for id, stats := range base.CorrectedDistances {
			if domain.CompanyID(id) != domain.Other {
				corrected += stats.EigyoKilo
			}
		}
		distance.minJR = min(distance.minJR, corrected)
		distance.minEast = min(distance.minEast, base.CorrectedDistances[domain.JREast].EigyoKilo)
		// 延長して初めて成立する折り返し控除も見込む。近郊区間内では
		// 別経路への置換があるので、基準運賃には割引の最低距離だけを使う。
		allowance := s.turnbackAllowance()
		distance.minJR = max(0, distance.minJR-allowance)
		distance.minEast = max(0, distance.minEast-allowance)
		distance.minWest = max(0, min(distance.minWest, base.CorrectedDistances[domain.JRWest].EigyoKilo)-allowance)
		if distance.minWest > 0 {
			cache.westDifference = s.prepareDifference(cache.westDifference, fare.CalculateWest2028Fare)
		}
		distance.minStandard = distance.minJR
	}
	// 2028年版は100km超の電車特定区間運賃が幹線の基準運賃を下回らない。
	if !s.edition2028 {
		s.trainFloor = s.trainExtensionFloor(distance.minJR)
	}
	floor := s.extensionFloor(distance)
	// 登録済みの特例を含む最安額と、未探索の延長の下限がともに
	// 分割位置までの最安案を超えるときだけ省く。同額案は残す。
	if s.exceedsSplitLimit(min(s.best.Fare, floor)) {
		return PricedRouteTicketFare{}, split.ErrDominatedSegment
	}
	if s.bestSide == noExtension && s.best.Fare <= floor {
		return s.best, nil
	}
	// 片側の分岐で上限を使い切らないよう、発着側の深さ優先探索を交互に進める。
	// どちらで見つけた最安額も、次の枝から両方の枝刈りに使う。
	destinations := []extensionBranch{{path: input, side: destinationOnly, distance: distance}}
	origins := []extensionBranch{{path: input, side: originOnly, distance: distance}}
	if s.splitCoverage.prefix != nil {
		origins = nil
	}
	if s.splitCoverage.suffix != nil {
		destinations = nil
	}
	for len(destinations) > 0 || len(origins) > 0 {
		destinations = s.advance(destinations)
		origins = s.advance(origins)
	}
	for len(s.deferredBoth) > 0 {
		s.deferredBoth = s.advance(s.deferredBoth)
	}
	if c.pricingSearch.limitExceeded {
		return PricedRouteTicketFare{}, errPricingExtensionLimit
	}
	// 分割の最安案に並べない枝は途中で省いたため、この区間の運賃としては再利用しない。
	if s.exceedsSplitLimit(s.best.Fare) {
		return PricedRouteTicketFare{}, split.ErrDominatedSegment
	}
	return s.best, nil
}

// 延長候補だけに乗車区間の検査を追加する。共有の補正器は変更しない。
type coveredSuburbanPath struct {
	suburban       *SuburbanAreaCorrector
	input          []int
	search         *discountExtensionSearch
	overlapChecked bool
}

func (c coveredSuburbanPath) Correct(path []int, g graph.Graph) ([]int, error) {
	var entry *extensionEvaluation
	if c.search != nil {
		entry = c.search.current
	}
	if entry != nil && len(entry.chosen) > 0 {
		// キャッシュヒット時の利用区間の包含は consider が確認済み。
		return entry.chosen.stations(), nil
	}
	chosen, err := c.suburban.correct(path, g, c.overlapChecked)
	if err != nil {
		return nil, err
	}
	if entry != nil {
		entry.chosen = entry.chosen.store(chosen)
	}
	if !containsPricingInput(chosen, c.input) {
		if entry != nil && len(entry.chosen) > 0 {
			c.search.evaluations.store(path, entry)
		}
		if c.search != nil && c.search.suburban != nil {
			c.search.suburban.record(path, chosen)
		}
		return nil, domain.ErrRequestedSection
	}
	return chosen, nil
}

// consider が検証した入力を直接受け取る先頭の補正器だけが、その判定を再利用できる。
func (s *discountExtensionSearch) extensionCorrector(c PathCorrector, first bool) PathCorrector {
	switch v := c.(type) {
	case *PipelineCorrector:
		children := make([]PathCorrector, len(v.correctors))
		for i, child := range v.correctors {
			children[i] = s.extensionCorrector(child, first && i == 0)
		}
		return NewPipelineCorrector(children...)
	case *SuburbanAreaCorrector:
		wrapped := coveredSuburbanPath{suburban: v, input: s.input}
		if first {
			wrapped.search = s
			if s.pricingSearch != nil {
				s.evaluations = s.pricingSearch.evaluations
			}
			wrapped.overlapChecked = v.edition2028 == s.edition2028
		} else {
			// 二度以上近郊区間を補正する構成では、最初の駅列だけで包含を判定できない。
			s.evaluations = nil
		}
		return wrapped
	default:
		return c
	}
}

func (s *discountExtensionSearch) exceedsSplitLimit(fare int) bool {
	return s.splitFareLimit > 0 && fare > s.splitFareLimit
}

func (s *discountExtensionSearch) prune(floor int, side extensionSide, d domain.DeciKilo) bool {
	return s.exceedsSplitLimit(floor) || floor > s.best.Fare || floor == s.best.Fare && (side > s.bestSide || side == s.bestSide && d > s.bestAdded)
}

type extensionBranch struct {
	path     []int
	side     extensionSide
	added    domain.DeciKilo
	distance extensionDistance
}

// スタックから1経路を取り出し、隣接駅まで延ばした候補を評価する。
func (s *discountExtensionSearch) advance(stack []extensionBranch) []extensionBranch {
	if len(stack) == 0 || s.pricingSearch.limitExceeded {
		return nil
	}
	last := len(stack) - 1
	branch := stack[last]
	stack[last] = extensionBranch{}
	stack = stack[:last]
	p, side := branch.path, branch.side
	origin := side == originOnly
	end, prev := p[len(p)-1], p[len(p)-2]
	if origin {
		end, prev = p[0], p[1]
	}
	// 環状線などで終着駅の再訪は許されても、その先まで延ばすと途中駅が重複する。
	// 私鉄の途中駅は重複判定から外れる可能性があるため、接続を確認する。
	if !origin && repeatedTerminal(p, s.graph) {
		return stack
	}
	if s.suburban != nil && branch.distance.tokyoGisei > 0 && s.suburban.closed(s, branch) {
		return stack
	}
	edges := s.physical.GetEdges(end)
	for i, e := range edges {
		if e.ToID == prev || (e.Company == domain.Other && s.options.DiscountID == "disability") {
			continue
		}
		duplicate := false
		for _, other := range edges[:i] {
			if other.ToID == e.ToID {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		d := branch.added + e.EigyoKilo
		dist := s.addEdge(branch.distance, e)
		// 市内発着で消える可能性がある延長は基準運賃に加えない。
		if dist.minStandard > 0 && !s.sameZone(end, e.ToID) {
			dist.minStandard += dist.minJR - branch.distance.minJR
		}
		floor := s.extensionFloor(dist)
		if s.prune(floor, side, d) {
			continue
		}
		// 分岐ごとに独立した駅列を、追加する1駅分だけ長く確保する。
		next := make([]int, len(p)+1)
		if origin {
			next[0] = e.ToID
			copy(next[1:], p)
		} else {
			copy(next, p)
			next[len(p)] = e.ToID
		}
		if slices.Contains(p, e.ToID) && hasDuplicateTicketStation(next, s.graph) && (s.jrOnly || !s.canRepairExtensionDuplicate(next)) {
			continue
		}
		evaluate := !dist.onlyEast || s.better(s.pricingSearch.eastFloor, side, d, next)
		if !evaluate {
			boundary := s.boundaryDistances()
			remaining := boundary[e.ToID]
			if origin {
				// 発側の延長中だけは、次に着側から他社線へ出ることもできる。
				remaining = min(remaining, boundary[next[len(next)-1]])
			}
			if remaining == math.MaxInt {
				continue
			}
			crossing := dist
			crossing.minJR += remaining
			crossing.minEast += remaining
			if !s.better(s.extensionFloor(crossing), side, d, next) {
				continue
			}
		}
		s.states++
		// WASMでは長い同期探索の間にGCが進まず、一時的な駅列が大量に残る。
		// 定期的にGoのスケジューラへ制御を戻す。
		if runtime.GOARCH == "wasm" && s.states%256 == 0 {
			runtime.Gosched()
		}
		if s.states > maxPricingExtensionStates {
			s.pricingSearch.limitExceeded = true
			return nil
		}

		if evaluate && (s.suburban == nil || !s.suburban.reject(next[0], next[len(next)-1], dist.tokyoGisei)) {
			s.consider(next, side, d, false)
		}
		stack = append(stack, extensionBranch{next, side, d, dist})
		// 両側延長は発側を先に延ばした場合だけ生成し、同じ駅列を二度たどらない。
		if origin && s.splitCoverage.suffix == nil && !s.prune(floor, bothEnds, d) {
			both := extensionBranch{next, bothEnds, d, dist}
			if len(s.deferredBoth) < maxDeferredBothEnds {
				s.deferredBoth = append(s.deferredBoth, both)
			} else {
				stack = append(stack, both)
			}
		}
	}
	// 次に取り出すときも隣接駅の順で、発側の続きは両側延長より先にたどる。
	slices.Reverse(stack[last:])
	return stack
}

func repeatedTerminal(p []int, g graph.Graph) bool {
	last := len(p) - 1
	for i, id := range p[:last] {
		if id == p[last] && !isPrivateTicketInterior(p, i, g) && !isPrivateTicketEdge(p[last-1], p[last], g) {
			return true
		}
	}
	return false
}

// 入力には新幹線等も含まれる。新たに延ばす辺だけを物理グラフで確認する。
func (s *discountExtensionSearch) validExtension(p []int) bool {
	for i := 0; i+len(s.input) <= len(p); i++ {
		if slices.Equal(p[i:i+len(s.input)], s.input) &&
			validatePhysicalPath(s.physical, p[:i+1]) == nil &&
			validatePhysicalPath(s.physical, p[i+len(s.input)-1:]) == nil {
			return true
		}
	}
	return false
}
