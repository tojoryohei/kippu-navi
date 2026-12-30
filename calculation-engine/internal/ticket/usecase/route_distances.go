package usecase

import "calculation-engine/internal/domain"

type CompanyDistance struct {
	EigyoKilo domain.DeciKilo `json:"eigyoKilo"`
	GiseiKilo domain.DeciKilo `json:"giseiKilo"`
}

type RouteDistances [domain.CompanyCount]CompanyDistance

func (s *routeSummary) distances() (result RouteDistances) {
	for i, stats := range s.statsByCompany {
		result[i] = CompanyDistance{stats.eigyo, stats.gisei}
	}
	return
}

// RouteTicketFareWithDistances は運賃ページに入力経路と補正後の距離を返します。
type RouteTicketFareWithDistances struct {
	RouteTicketFare
	InputDistances     RouteDistances `json:"inputDistances"`
	CorrectedDistances RouteDistances `json:"correctedDistances"`
}

func (c *RouteTicketCalculator) CalculateWithDistances(path []int, steps []ViaStep, mode string) (RouteTicketFareWithDistances, error) {
	fare, result, err := c.Calculate(path, steps, mode)
	if err != nil {
		return RouteTicketFareWithDistances{}, err
	}
	input, err := analyzePath(c.graph, path)
	if err != nil {
		return RouteTicketFareWithDistances{}, err
	}
	return RouteTicketFareWithDistances{fare, input.distances(), result.Distances}, nil
}
