package usecase

import (
	"calculation-engine/internal/domain"
	"slices"
)

// PricedRouteTicketFare は年齢・割引適用済みの運賃と距離情報。
type PricedRouteTicketFare struct {
	RouteTicketFare
	InputDistances     RouteDistances `json:"inputDistances"`
	CorrectedDistances RouteDistances `json:"correctedDistances"`
}

// 距離を延ばしても乗車区間のJR各社は変わらない。対象外の会社を含む券は
// 割引なしと同じ延長候補だけを比較する。会社線はJRの割引判定から除く。
func (d *TicketDiscount) allowsInput(input *routeSummary) bool {
	for id := domain.JRHokkaido; id < domain.CompanyCount; id++ {
		if input.statsByCompany[id].used && !d.allows([]domain.CompanyID{id}) {
			return false
		}
	}
	return true
}

// CalculateWithPricing は延長前の入力を保持し、延長した各候補全体に通常の
// 補正・特例を適用する。候補比較時の券面と金額をそのまま返す。
func (c *RouteTicketCalculator) CalculateWithPricing(path []int, steps []ViaStep, mode string, options TicketPricingOptions, singleStation ...SingleStationOptions) (PricedRouteTicketFare, error) {
	options, err := options.Normalize()
	if err != nil {
		return PricedRouteTicketFare{}, err
	}
	inputSummary, err := analyzePath(c.graph, path)
	if err != nil {
		return PricedRouteTicketFare{}, err
	}
	// 分割検索でも、補正・分割前の入力経路全体で判定する。
	requiresJR := options.DiscountID == "disability"
	if requiresJR && inputSummary.statsByCompany[domain.Other].used {
		return PricedRouteTicketFare{}, domain.ErrDisabilityDiscountPrivateLine
	}
	local := *c
	discount := options.discount()
	distanceSearch := mode == "cheapest" && discount != nil && discount.MinEigyoKilo == 1000 && discount.allowsInput(inputSummary)

	single := singleStationOptions(singleStation)
	useTable := mode != "uncorrect" && single == (SingleStationOptions{})
	if local.pricingSearch == nil {
		if distanceSearch {
			local.pricingSearch = newPricingSearchCache()
		} else if useTable {
			local.pricingSearch = &pricingSearchCache{}
		}
	}
	local.corrector = pricingCorrector(c.corrector, useTable, func(p []int) (int, error) {
		var key string
		if distanceSearch {
			key = extensionPathKey(p)
			if amount, ok := local.pricingSearch.adult[key]; ok {
				return amount, nil
			}
		}
		base, _, e := local.evaluateSegment(p, "normal", single)
		if e != nil {
			return 0, e
		}
		if distanceSearch && len(local.pricingSearch.adult) < 8192 {
			local.pricingSearch.adult[key] = base.TotalAmount()
		}
		return base.TotalAmount(), nil
	})
	evalMode := mode
	if mode == "cheapest" {
		evalMode = "normal"
	}
	cache := map[string]*PricedRouteTicketFare{}
	failures := map[string]error{}
	evaluate := func(p []int) (*PricedRouteTicketFare, error) {
		key := extensionPathKey(p)
		if failure, ok := failures[key]; ok {
			return nil, failure
		}
		if value, ok := cache[key]; ok {
			return value, nil
		}
		fare, base, err := local.calculatePresented(p, steps, evalMode, mode, false, singleStation...)
		// 最安検索で会社線が加わった候補は比較から除く。
		if err == nil && requiresJR && base.Distances[domain.Other].EigyoKilo > 0 {
			err = domain.ErrDisabilityDiscountPrivateLine
		}
		if err != nil {
			failures[key] = err
			return nil, err
		}
		priced := options.price(base)
		fare.Fare = priced.TotalAmount()
		fare.AppliedDiscount = priced.AppliedDiscount
		fare.DiscountApplied = priced.DiscountApplied
		value := &PricedRouteTicketFare{RouteTicketFare: fare, InputDistances: inputSummary.distances(), CorrectedDistances: base.Distances}
		cache[key] = value
		return value, nil
	}
	best, err := evaluate(path)
	if err != nil {
		return PricedRouteTicketFare{}, err
	}
	if mode != "cheapest" {
		return *best, nil
	}
	if distanceSearch {
		return local.searchDiscountExtensions(path, options, single, inputSummary, *best)
	}
	// 距離を延ばしても割引対象にならない券は、従来の延長条件を維持する。
	if IsSuburbanAreaComplete(path, c.graph) {
		return *best, nil
	}
	consider := func(candidate *PricedRouteTicketFare) {
		// 同額では先に評価した経路を維持する。
		if candidate != nil && candidate.Fare < best.Fare {
			best = candidate
		}
	}
	// その他は既存の114条候補生成を利用する。割引後の運賃で比較し、
	// 各候補はevaluateで全経路を再補正・検証する。
	selected, _, err := SelectCheapestPathWithRouteExtensionsAndPreShinkansenPath(path, c.graph, local.corrector, c.extensions, c.zones, func(p []int) (int, error) {
		candidate, err := evaluate(p)
		if err != nil {
			return 0, err
		}
		consider(candidate)
		return candidate.Fare, nil
	})
	if err != nil {
		return PricedRouteTicketFare{}, err
	}
	if candidate, err := evaluate(selected); err == nil {
		consider(candidate)
	}
	return *best, nil
}

// pricingCorrector は共有パイプラインを変更せず、近郊区間の候補を無割引の大人運賃で比較する。その他の補正器は読み取り専用で共有できる。
func pricingCorrector(corrector PathCorrector, useTable bool, evaluate func([]int) (int, error)) PathCorrector {
	switch value := corrector.(type) {
	case *PipelineCorrector:
		children := make([]PathCorrector, len(value.correctors))
		for i, child := range value.correctors {
			children[i] = pricingCorrector(child, useTable, evaluate)
		}
		return NewPipelineCorrector(children...)
	case *SuburbanAreaCorrector:
		next := NewSuburbanAreaCorrector(evaluate)
		next.edition2028 = value.edition2028
		// 単駅指定では特例適用後の候補運賃が異なる。
		if useTable {
			next.table = value.table
		}
		return next
	default:
		return corrector
	}
}

// 過大な探索を正常終了として返さない。
const maxPricingExtensionStates = 100000

// 重複控除は経路端では成立せず、その先の1駅で成立する場合がある。
// その中間状態だけは探索を継続する。重複判定対象の駅を3回通る延長は生成しない。
func (c *RouteTicketCalculator) canRepairExtensionDuplicate(path []int) bool {
	counts := map[int]int{}
	for i, station := range path {
		if isPrivateTicketInterior(path, i, c.graph) {
			continue
		}
		counts[station]++
		if counts[station] > 2 {
			return false
		}
	}
	if c.validateInputPath(path) == nil {
		return true
	}
	physical := physicalGraphForExtensions(c.graph)
	for _, direction := range []extensionDirection{extendOrigin, extendDestination} {
		endpoint := path[0]
		if direction == extendDestination {
			endpoint = path[len(path)-1]
		}
		for _, edge := range physical.GetEdges(endpoint) {
			if counts[edge.ToID] >= 2 {
				continue
			}
			var next []int
			if direction == extendOrigin {
				next = append([]int{edge.ToID}, path...)
			} else {
				next = append(slices.Clone(path), edge.ToID)
			}
			if c.validateInputPath(next) == nil {
				return true
			}
		}
	}
	return false
}
