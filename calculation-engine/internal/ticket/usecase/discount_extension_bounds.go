package usecase

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/fare"
	"calculation-engine/internal/ticket/graph"
	"math"
)

// 幹線の基準運賃に各社の非負の差額を足す前の金額と、地方交通線・電車特定区間の
// 運賃の最小値を使う。特定・調整運賃は距離に比例しないため別途照合する。
func (s *discountExtensionSearch) floor(k domain.DeciKilo) int {
	km := (int(max(k, s.discount.MinEigyoKilo+1)) + 9) / 10
	key := km
	if !s.jrOnly {
		key = -km
	}
	if f, ok := s.pricingSearch.floors[key]; ok {
		return f
	}
	p := ticketdomain.TicketFareParams{LineType: domain.LineTypeTrunkOnly, EigyoKilo: domain.DeciKilo(km * 10), GiseiKilo: domain.DeciKilo(km * 10)}
	amount, err := fare.CalculateStandardFare(p)
	if err != nil {
		return 0
	}
	if f, e := s.evaluator.calculation.calc.trainSpecificCalc.Calculate(p); e == nil {
		if !s.edition2028 && s.pricingSearch.trainBarrierFree && s.jrOnly {
			f += fare.CalculateBarrierFreeFee()
		}
		amount = min(amount, f)
	}
	p.LineType = domain.LineTypeLocalOnly
	if f, e := fare.CalculateStandardFare(p); e == nil {
		amount = min(amount, f)
	}
	amount = s.discounted(amount)
	s.pricingSearch.floors[key] = amount
	return amount
}

func (s *discountExtensionSearch) discounted(amount int) int {
	if s.options.PassengerType == "child" {
		amount = amount / 20 * 10
	}
	return amount * (100 - s.discount.Percent) / 1000 * 10
}

func standardExtensionFloor(k domain.DeciKilo) int {
	p := ticketdomain.TicketFareParams{LineType: domain.LineTypeTrunkOnly, EigyoKilo: k, GiseiKilo: k}
	trunk, _ := fare.CalculateStandardFare(p)
	p.LineType = domain.LineTypeLocalOnly
	// 地方交通線の表は1200kmまで。範囲外の戻り値0を下限に使うと、
	// 会社差額の計算範囲を決めるループが終了しない。
	local, err := fare.CalculateStandardFare(p)
	if err != nil {
		return trunk
	}
	return min(trunk, local)
}

// 第85条の会社差額は単調とは限らない。基準運賃だけで現在の最安額を超える
// 距離まで、各キロ以上で取り得る差額の最小値を求めておく。
func (s *discountExtensionSearch) prepareDifference(previous []int, calculate func(ticketdomain.TicketFareParams) (int, error)) []int {
	end := max(120, len(previous)-1)
	for s.discounted(standardExtensionFloor(domain.DeciKilo(end*10))) <= s.best.Fare {
		end += 40
	}
	if end < len(previous) {
		return previous
	}
	table := make([]int, end+1)
	extra := math.MaxInt
	for i := end; i > 0; i-- {
		k := domain.DeciKilo(i * 10)
		for _, line := range []domain.LineType{domain.LineTypeTrunkOnly, domain.LineTypeLocalOnly, domain.LineTypeMixed} {
			p := ticketdomain.TicketFareParams{LineType: line, EigyoKilo: k, GiseiKilo: k}
			a, e := calculate(p)
			b, r := fare.CalculateStandardFare(p)
			if e == nil && r == nil {
				extra = min(extra, a-b)
			}
		}
		table[i] = max(0, extra)
	}
	return table
}

func (s *discountExtensionSearch) initShortening() {
	cache := s.pricingSearch
	cache.shortening = map[[2]int]domain.DeciKilo{}
	// 部分一致の段階で枝を捨てないように、規則が完成した時の短縮分を先に控除する。
	for _, sections := range extensionSectionsFor(s.edition2028) {
		for _, rule := range sections.rules.rules {
			from, err := resolveExtensionPath(rule.from, s.graph)
			to, err2 := resolveExtensionPath(rule.to, s.graph)
			if err != nil || err2 != nil {
				continue
			}
			a, ok := pathJREigyoKiloStrict(s.graph, from)
			b, valid := pathJREigyoKiloStrict(s.graph, to)
			if !ok || !valid || a <= b {
				continue
			}
			delta := a - b
			for i, v := range from[1:] {
				u := from[i]
				k, _ := pathJREigyoKiloStrict(s.graph, from[i:i+2])
				key := [2]int{min(u, v), max(u, v)}
				cache.shortening[key] = max(cache.shortening[key], min(delta, k))
				delta -= min(delta, k)
				if delta == 0 {
					break
				}
			}
		}
	}
}

// これから完成する特定区間で短縮され得る距離を除いた、運賃比較用の距離。
type extensionDistance struct {
	minJR, minEast, minWest domain.DeciKilo
	minStandard             domain.DeciKilo // 追加の控除を見込んだ基準運賃用。0なら割引の最低距離のみ。
	onlyEast                bool
	tokyoGisei              domain.DeciKilo
}

func (s *discountExtensionSearch) addEdge(d extensionDistance, e ticketdomain.TicketEdge) extensionDistance {
	d.onlyEast = d.onlyEast && e.Company == domain.JREast && !e.IsTrainSpecificSection
	// 近郊区間の候補比較は第70条補正より前。ここでは太線区間の擬制キロも残す。
	if s.suburban != nil && d.tokyoGisei >= 0 && d.onlyEast && s.tokyoEdge(e) {
		d.tokyoGisei += e.GiseiKilo
	} else {
		d.tokyoGisei = -1
	}
	if e.Company == domain.Other {
		return d
	}

	// 太線区間と、折り返し控除の対象になり得る辺は数えない。
	if e.IsBoldLineArea || s.pricingSearch.turnback[[2]int{e.FromID, e.ToID}] != 0 {
		return d
	}
	k := max(0, min(e.GiseiKilo, e.EigyoKilo)-s.pricingSearch.shortening[[2]int{min(e.FromID, e.ToID), max(e.FromID, e.ToID)}])
	d.minJR += k
	if e.Company == domain.JREast {
		d.minEast += k
	}
	return d
}

// 年版ごとの不変なグラフと運賃表から一度だけ構築する。
type extensionIndex struct {
	longSpecialFloor    int
	registered          map[int][][]int
	specialPairs        map[[2]int][][]int
	specialDestinations []uint64
	trainBarrierFree    bool
	privateEdges        bool
}

func buildExtensionIndex(g graph.Graph, matchers ...*fare.PathMatcher) *extensionIndex {
	index := &extensionIndex{
		longSpecialFloor:    math.MaxInt,
		registered:          map[int][][]int{},
		specialPairs:        map[[2]int][][]int{},
		specialDestinations: make([]uint64, g.NumStations()),
		trainBarrierFree:    true,
	}
	for _, m := range matchers {
		m.Range(func(entry fare.PathEntry) {
			if len(entry.Path) > 1 {
				key := [2]int{entry.Path[0], entry.Path[len(entry.Path)-1]}
				index.specialPairs[key] = append(index.specialPairs[key], entry.Path)
				if uint(key[0]) < uint(len(index.specialDestinations)) {
					index.specialDestinations[key[0]] |= 1 << (uint(key[1]) % 64)
				}
			}
			k, ok := pathJREigyoKiloStrict(g, entry.Path)
			if ok && k <= 1000 {
				return
			}
			index.longSpecialFloor = min(index.longSpecialFloor, entry.Fare)
			for _, id := range entry.Path[:len(entry.Path)-1] {
				index.registered[id] = append(index.registered[id], entry.Path)
			}
		})
	}
	g = physicalGraphForExtensions(g)
	for i := 0; i < g.NumStations(); i++ {
		for _, edge := range g.GetEdges(i) {
			if edge.Company == domain.Other {
				index.privateEdges = true
			}
			if edge.IsTrainSpecificSection && !edge.IsBarrierFreeSection {
				index.trainBarrierFree = false
			}
		}
	}
	return index
}

// 各発駅について着駅IDの下位6ビットを記録する。衝突した場合も
// 必ず正確な駅対で照合し、未登録と確定した場合だけマップを引かない。
func (index *extensionIndex) specialPaths(key [2]int) [][]int {
	if uint(key[0]) < uint(len(index.specialDestinations)) && index.specialDestinations[key[0]]&(1<<(uint(key[1])%64)) == 0 {
		return nil
	}
	return index.specialPairs[key]
}

// 近郊区間で同じ市内を出て戻る特例は、中心駅への置換後も距離条件を
// 満たす必要がある。山手線内には再入場の特例がない。
func (s *discountExtensionSearch) zoneReentryFloor() int {
	if s.evaluator.zones == nil {
		return 0
	}
	k := domain.DeciKilo(math.MaxInt)
	for _, zone := range s.evaluator.zones.Zones {
		if zone.Name != "東京山手線内" {
			k = min(k, zone.MinDistanceDeciKilo)
		}
	}
	if k < 1000 || k == math.MaxInt {
		return 0
	}
	k++
	p := ticketdomain.TicketFareParams{LineType: domain.LineTypeTrunkOnly, EigyoKilo: k, GiseiKilo: k}
	train, err := s.evaluator.calculation.calc.trainSpecificCalc.Calculate(p)
	if err != nil {
		return 0
	}
	return min(standardExtensionFloor(k), train, s.pricingSearch.longSpecialFloor)
}

func (s *discountExtensionSearch) prepareBounds() {
	cache := s.pricingSearch
	if cache.extensionIndex != nil {
		return
	}
	cache.extensionIndex = s.evaluator.calculation.calc.extensionIndex()
	k := s.discount.MinEigyoKilo + 1
	p := ticketdomain.TicketFareParams{LineType: domain.LineTypeTrunkOnly, EigyoKilo: k, GiseiKilo: k}
	f, _ := fare.CalculateEastFare(p)
	p.LineType = domain.LineTypeLocalOnly
	l, _ := fare.CalculateEastFare(p)
	cache.eastFloor = s.discounted(min(f, l))
	s.initShortening()
	cache.reentryFloor = s.zoneReentryFloor()
	applier := s.evaluator.calculation.resolver.applier
	if g, ok := s.graph.(*graph.RailwayGraph); ok && applier != nil && applier.graph == g && applier.zoneRegistry == s.evaluator.zones {
		cache.zoneBits = applier.zoneBits
	}
	if overlap := overlapFromCorrector(s.corrector); overlap != nil {
		cache.turnback = make(map[[2]int]domain.DeciKilo)
		for _, names := range overlap.overlapDeductions {
			path, err := resolveExtensionPath(names, s.graph)
			if err != nil {
				continue
			}
			for i, id := range path[1:] {
				if d, ok := pathJREigyoKiloStrict(s.graph, path[:i+2]); ok {
					key := [2]int{path[i], id}
					cache.turnback[key] = max(cache.turnback[key], d)
				}
			}
		}
	}
}

// 延長後に折り返し控除が成立すると、入力の末端まで控除対象になり得る。
// 新幹線を展開し、末端の辺と向きが一致する規則の最大控除距離を引く。
func (s *discountExtensionSearch) turnbackAllowance() domain.DeciKilo {
	turnback := s.pricingSearch.turnback
	if len(turnback) == 0 {
		return 0
	}
	p, _ := overlapFromCorrector(s.corrector).expand(s.input, s.graph)
	last := len(p) - 1
	return turnback[[2]int{p[1], p[0]}] + turnback[[2]int{p[last-1], p[last]}]
}

func (s *discountExtensionSearch) extensionFloor(dist extensionDistance) int {
	floor := s.floor(dist.minJR)
	// 電車特定区間まで延ばす場合と、幹線・地方交通線の基準運賃で
	// 計算する場合の安い方を取る。どちらも従来の下限を下回る必要はない。
	if floor < s.trainFloor {
		standard := standardExtensionFloor(max(dist.minStandard, s.discount.MinEigyoKilo+1))
		floor = max(floor, min(s.trainFloor, s.discounted(standard)))
	}
	// 東日本の区間または2028年版の西日本の新幹線が残る場合は、
	// 基準運賃に各社の差額を足してから割引・端数処理を行う。
	cache := s.pricingSearch
	if dist.minWest > 0 || dist.minEast > 0 && len(cache.eastDifference) > 0 {
		k := dist.minJR
		if dist.minWest > 0 {
			k = dist.minStandard
		}
		standard := standardExtensionFloor(max(k, s.discount.MinEigyoKilo+1))
		east := companyDifference(cache.eastDifference, dist.minEast)
		west := companyDifference(cache.westDifference, dist.minWest)
		floor = max(floor, s.discounted(standard+east+west))
	}
	return floor
}

func companyDifference(diff []int, k domain.DeciKilo) int {
	if len(diff) == 0 || k <= 0 {
		return 0
	}
	return diff[min(len(diff)-1, int((k+9)/10))]
}

// 東日本内の候補が同額でも負けるとき、他社線に届く余地があるか調べる。
// 会社境界を起点に各駅までの距離の下限を一度求め、分割する各券で共有する。
// 折り返しや駅重複はここでは許し、他社に入ってからの距離もゼロとする。
func (s *discountExtensionSearch) boundaryDistances() []domain.DeciKilo {
	if s.pricingSearch.toBoundary != nil {
		return s.pricingSearch.toBoundary
	}
	dist := make([]domain.DeciKilo, s.physical.NumStations())
	var queue []int
	for id := range dist {
		dist[id] = math.MaxInt
		for _, e := range s.physical.GetEdges(id) {
			if e.Company != domain.JREast || e.IsTrainSpecificSection {
				dist[id] = 0
				queue = append(queue, id)
				break
			}
		}
	}
	for i := 0; i < len(queue); i++ {
		from := queue[i]
		for _, e := range s.physical.GetEdges(from) {
			if e.Company != domain.JREast {
				continue
			}
			k := dist[from] + s.addEdge(extensionDistance{}, e).minEast
			if k < dist[e.ToID] {
				dist[e.ToID] = k
				queue = append(queue, e.ToID)
			}
		}
	}
	s.pricingSearch.toBoundary = dist
	return dist
}

func (s *discountExtensionSearch) sameZone(from, to int) bool {
	c := s.pricingSearch
	if uint(from) >= uint(len(c.zoneBits)) || uint(to) >= uint(len(c.zoneBits)) {
		return s.evaluator.zones != nil
	}
	return c.zoneBits[from]&c.zoneBits[to] != 0
}

// 電車特定区間運賃には補正後の両端とも区域内にあることが必要。
// 入力の辺だけでは補正後の適否が分からないので、両端から区域に届く
// 最短の延長を加えた時点で従来の枝刈りを通る候補はすべて残す。
func (s *discountExtensionSearch) trainExtensionFloor(k domain.DeciKilo) int {
	c := s.pricingSearch
	// 市内の索引を使えないグラフでは、発着駅の置換を除外できない。
	if s.evaluator.zones != nil && len(s.evaluator.zones.StationToZones) > 0 && c.zoneBits == nil {
		return 0
	}
	if c.toTrain == nil {
		c.toTrain = s.trainDistances()
	}
	for _, id := range []int{s.input[0], s.input[len(s.input)-1]} {
		if c.toTrain[id] == math.MaxInt {
			return math.MaxInt
		}
		k += c.toTrain[id]
	}
	return s.floor(k)
}

// 新幹線を含む運賃計算用の辺から発着可能な駅を拾い、延長できる物理辺を
// 逆向きにたどる。発着駅が中心駅に変わり得る市内では全駅を起点に含める。
func (s *discountExtensionSearch) trainDistances() []domain.DeciKilo {
	type incoming struct {
		from int
		k    domain.DeciKilo
	}
	dist := make([]domain.DeciKilo, s.physical.NumStations())
	reverse := make([][]incoming, len(dist))
	for id := range dist {
		dist[id] = math.MaxInt
	}
	for id := range dist {
		for _, e := range s.graph.GetEdges(id) {
			if e.IsTrainSpecificSection {
				dist[id], dist[e.ToID] = 0, 0
			}
			// 連絡券の会社線部分はJRの距離に含めない。入力にだけ現れる仮想辺も
			// 距離0でたどるが、区域に届かない接続駅は起点にしない。
			if e.Company == domain.Other && s.options.DiscountID != "disability" {
				reverse[e.ToID] = append(reverse[e.ToID], incoming{id, 0})
			}
		}
		for _, e := range s.physical.GetEdges(id) {
			if e.Company == domain.Other {
				continue
			}
			k := s.addEdge(extensionDistance{}, e).minJR
			reverse[e.ToID] = append(reverse[e.ToID], incoming{id, k})
		}
	}
	bits := s.pricingSearch.zoneBits
	var zones uint64
	for id, mask := range bits {
		if dist[id] == 0 {
			zones |= mask
		}
	}
	var queue []int
	for id, d := range dist {
		if d == 0 || id < len(bits) && bits[id]&zones != 0 {
			dist[id] = 0
			queue = append(queue, id)
		}
	}
	for i := 0; i < len(queue); i++ {
		v := queue[i]
		for _, e := range reverse[v] {
			if k := dist[v] + e.k; k < dist[e.from] {
				dist[e.from] = k
				queue = append(queue, e.from)
			}
		}
	}
	return dist
}
