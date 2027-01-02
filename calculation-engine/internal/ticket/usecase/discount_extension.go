package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/split"
	"calculation-engine/internal/ticket/graph"
	"errors"
	"math"
	"slices"
)

var errPricingExtensionLimit = errors.New("延長経路の探索量が上限を超えました。通常モードで計算するか経路を指定し直してください")

// 分割位置や利用区間に依存しない情報だけを同じリクエスト内で共有する。
type pricingSearchCache struct {
	adult         map[string]int
	floors        map[int]int
	limitExceeded bool
	*extensionIndex
	eastFloor      int
	eastDifference []int
	toBoundary     []domain.DeciKilo
	shortening     map[[2]int]domain.DeciKilo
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

type discountExtensionSearch struct {
	*RouteTicketCalculator
	physical  graph.Graph
	input     []int
	options   TicketPricingOptions
	single    SingleStationOptions
	discount  *TicketDiscount
	best      PricedRouteTicketFare
	bestPath  []int
	bestSide  extensionSide
	bestAdded domain.DeciKilo
	states    int
	jrOnly    bool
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
	if s.validateInputPath(p) != nil {
		return
	}
	corrected, suburban, err := correctPathForModeWithPreShinkansenPath(p, s.graph, s.corrector, "normal")
	if err != nil || !s.splitCoverage.coversSelection(corrected) || s.validateInputPath(corrected) != nil {
		return
	}
	base, transformed, err := s.evaluator.ExecuteWithOptions(corrected, "normal", s.single)
	if err != nil || base == nil || len(base.FinalPath) < 2 {
		return
	}
	if s.options.DiscountID == "disability" && base.Distances[domain.Other].EigyoKilo > 0 {
		return
	}
	if !special && (base.JREigyoKilo <= s.discount.MinEigyoKilo || !s.discount.allows(base.JRCompanies)) {
		return
	}
	priced := s.options.price(base)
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
	c.corrector = extensionCorrector(c.corrector, input)
	s := discountExtensionSearch{
		RouteTicketCalculator: c,
		physical:              physicalGraphForExtensions(c.graph),
		input:                 input, options: options, single: single, discount: options.discount(), best: base,
	}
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
	s.prepareBounds()
	cache := c.pricingSearch
	s.jrOnly = !summary.statsByCompany[domain.Other].used && !cache.privateEdges
	for _, p := range cache.registered[input[0]] {
		s.existing(p, summary.totalEigyo, false)
	}
	if s.best.Fare <= s.floor(0) && s.bestSide == noExtension {
		return s.best, nil
	}
	if summary.statsByCompany[domain.JREast].used {
		s.prepareEastDifference()
	}
	var distance extensionDistance
	distance.onlyEast = true
	for _, e := range summary.edges {
		distance = s.addEdge(distance, *e)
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
	}
	// 両側延長は発側を先に延ばした場合だけ生成し、同じ駅列を二度たどらない。
	s.walk(input, destinationOnly, 0, distance)
	s.walk(input, originOnly, 0, distance)
	if c.pricingSearch.limitExceeded {
		return PricedRouteTicketFare{}, errPricingExtensionLimit
	}
	if s.splitFareLimit > 0 && s.best.Fare > s.splitFareLimit {
		return PricedRouteTicketFare{}, split.ErrDominatedSegment
	}
	return s.best, nil
}

// 延長候補だけに乗車区間の検査を追加する。共有の補正器は変更しない。
type coveredSuburbanPath struct {
	suburban *SuburbanAreaCorrector
	input    []int
}

func (c coveredSuburbanPath) Correct(path []int, g graph.Graph) ([]int, error) {
	chosen, err := c.suburban.Correct(path, g)
	if err != nil {
		return nil, err
	}
	if !containsPricingInput(chosen, c.input) {
		return nil, domain.ErrRequestedSection
	}
	return chosen, nil
}

func extensionCorrector(c PathCorrector, input []int) PathCorrector {
	switch v := c.(type) {
	case *PipelineCorrector:
		children := make([]PathCorrector, len(v.correctors))
		for i, child := range v.correctors {
			children[i] = extensionCorrector(child, input)
		}
		return NewPipelineCorrector(children...)
	case *SuburbanAreaCorrector:
		return coveredSuburbanPath{v, input}
	default:
		return c
	}
}

func (s *discountExtensionSearch) walk(p []int, side extensionSide, added domain.DeciKilo, distance extensionDistance) {
	origin := side == originOnly
	if origin && s.splitCoverage.prefix != nil || !origin && s.splitCoverage.suffix != nil {
		return
	}
	end, prev := p[len(p)-1], p[len(p)-2]
	if origin {
		end, prev = p[0], p[1]
	}
	edges := s.physical.GetEdges(end)
	for i, e := range edges {
		if s.pricingSearch.limitExceeded {
			return
		}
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
		d := added + e.EigyoKilo
		dist := s.addEdge(distance, e)
		floor := s.extensionFloor(dist)
		if s.splitFareLimit > 0 && floor > s.splitFareLimit || floor > s.best.Fare || floor == s.best.Fare && (side > s.bestSide || side == s.bestSide && d > s.bestAdded) {
			continue
		}
		var next []int
		if origin {
			next = append([]int{e.ToID}, p...)
		} else {
			next = append(p[:len(p):len(p)], e.ToID)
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
		if s.states > maxPricingExtensionStates {
			s.pricingSearch.limitExceeded = true
			return
		}

		if evaluate {
			s.consider(next, side, d, false)
		}
		s.walk(next, side, d, dist)
		if origin {
			s.walk(next, bothEnds, d, dist)
		}
	}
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
