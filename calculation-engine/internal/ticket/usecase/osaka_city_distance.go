package usecase

import (
	"calculation-engine/internal/domain"
	"fmt"
)

// osakaZoneDistanceDeduction は大阪市内・大阪・新大阪の境界から山陽新幹線へ進む場合だけ、
// 中心駅から新大阪までの折り返し距離を控除する。京都方面には適用しない。
// 2028年版は中心駅が新大阪のため、大阪〜新大阪間の控除は行わない。
func (u *CalculateAmount) osakaZoneDistanceDeduction(path []int) (domain.DeciKilo, domain.DeciKilo, error) {
	if u.edition2028 {
		return 0, 0, nil
	}
	if len(path) < 3 {
		return 0, 0, nil
	}
	matches := func(a, b, c int) bool {
		zone := u.graph.GetName(a)
		return (zone == "大阪市内" || zone == "大阪・新大阪") && u.graph.GetName(b) == "新大阪" && u.graph.GetName(c) == "新神戸"
	}
	count := domain.DeciKilo(0)
	if matches(path[0], path[1], path[2]) {
		count++
	}
	n := len(path)
	if matches(path[n-1], path[n-2], path[n-3]) {
		count++
	}
	if count == 0 {
		return 0, 0, nil
	}
	osaka, ok := u.graph.GetID("大阪")
	shinOsaka, shinOK := u.graph.GetID("新大阪")
	if ok && shinOK {
		for _, edge := range u.graph.GetEdges(osaka) {
			if edge.ToID == shinOsaka && edge.Company == domain.JRWest {
				return 2 * count * edge.EigyoKilo, 2 * count * edge.GiseiKilo, nil
			}
		}
	}
	return 0, 0, fmt.Errorf("大阪発着ゾーンの距離控除: 大阪・新大阪間の距離が見つかりません")
}

func (s *routeSummary) deductOsakaZoneDistance(eigyo, gisei domain.DeciKilo) error {
	if eigyo == 0 && gisei == 0 {
		return nil
	}
	if eigyo < 0 || gisei < 0 || len(s.statsByCompany) <= int(domain.JRWest) {
		return fmt.Errorf("大阪発着ゾーンの距離控除: 不正な集計")
	}
	west := &s.statsByCompany[domain.JRWest]
	if s.totalEigyo < eigyo || s.totalGisei < gisei || s.totalPathEigyo < eigyo || west.eigyo < eigyo || west.gisei < gisei {
		return fmt.Errorf("大阪発着ゾーンの距離控除: 控除距離が集計距離を超えています")
	}
	s.totalEigyo -= eigyo
	s.totalGisei -= gisei
	s.totalPathEigyo -= eigyo
	west.eigyo -= eigyo
	west.gisei -= gisei
	return nil
}
