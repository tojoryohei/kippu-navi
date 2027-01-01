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
	local, _ := fare.CalculateStandardFare(p)
	return min(trunk, local)
}

// 第85条の会社差額は単調とは限らない。基準運賃だけで現在の最安額を超える
// 距離まで、各キロ以上で取り得る差額の最小値を求めておく。
func (s *discountExtensionSearch) prepareEastDifference() {
	cache := s.pricingSearch
	end := max(120, len(cache.eastDifference)-1)
	for s.discounted(standardExtensionFloor(domain.DeciKilo(end*10))) <= s.best.Fare {
		end += 40
	}
	if end < len(cache.eastDifference) {
		return
	}
	table := make([]int, end+1)
	extra := math.MaxInt
	for i := end; i > 0; i-- {
		k := domain.DeciKilo(i * 10)
		for _, line := range []domain.LineType{domain.LineTypeTrunkOnly, domain.LineTypeLocalOnly, domain.LineTypeMixed} {
			p := ticketdomain.TicketFareParams{LineType: line, EigyoKilo: k, GiseiKilo: k}
			a, e := fare.CalculateEastFare(p)
			b, r := fare.CalculateStandardFare(p)
			if e == nil && r == nil {
				extra = min(extra, a-b)
			}
		}
		table[i] = max(0, extra)
	}
	cache.eastDifference = table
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
	minJR, minEast domain.DeciKilo
	onlyEast       bool
}

func (s *discountExtensionSearch) addEdge(d extensionDistance, e ticketdomain.TicketEdge) extensionDistance {
	d.onlyEast = d.onlyEast && e.Company == domain.JREast && !e.IsTrainSpecificSection
	if e.Company == domain.Other {
		return d
	}

	// 太線区間・東京山手線内は発着の変更で再計算される。
	if e.IsBoldLineArea {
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
	registered       map[int][][]int
	trainBarrierFree bool
	privateEdges     bool
}

func buildExtensionIndex(g graph.Graph, matchers ...*fare.PathMatcher) *extensionIndex {
	index := &extensionIndex{registered: map[int][][]int{}, trainBarrierFree: true}
	for _, m := range matchers {
		m.Range(func(entry fare.PathEntry) {
			k, ok := pathJREigyoKiloStrict(g, entry.Path)
			if ok && k <= 1000 {
				return
			}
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
}

func (s *discountExtensionSearch) extensionFloor(dist extensionDistance) int {
	floor := s.floor(dist.minJR)
	if dist.minEast > 0 && len(s.pricingSearch.eastDifference) > 0 {
		// 東日本区間が残るため電車特定区間の運賃は適用されない。
		diff := s.pricingSearch.eastDifference
		extra := diff[min(len(diff)-1, int((dist.minEast+9)/10))]
		standard := standardExtensionFloor(max(dist.minJR, s.discount.MinEigyoKilo+1))
		floor = max(floor, s.discounted(standard+extra))
	}
	return floor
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
