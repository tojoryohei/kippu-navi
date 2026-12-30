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

// RoutePassFareWithDistances は定期券の運賃ページに補正前後の距離を返します。
type RoutePassFareWithDistances struct {
	RoutePassFare
	InputDistances     RouteDistances `json:"inputDistances"`
	CorrectedDistances RouteDistances `json:"correctedDistances"`
}

func (c *RoutePassCalculator) CalculateWithDistances(path []int, months int, mode string) (RoutePassFareWithDistances, error) {
	finalPath, result, err := c.CalculatePath(path, months, mode)
	if err != nil {
		return RoutePassFareWithDistances{}, err
	}
	input, err := analyzePath(c.graph, path)
	if err != nil {
		return RoutePassFareWithDistances{}, err
	}
	return RoutePassFareWithDistances{c.present(finalPath, result), input.distances(), result.Distances}, nil
}
