package fare

import (
	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	"fmt"
)

// JointFareComponent は各社ごとの乗車統計を保持します
type JointFareComponent struct {
	CompanyID domain.CompanyID
	LineType  domain.LineType
	EigyoKilo domain.DeciKilo
	GiseiKilo domain.DeciKilo
}

// CalculateJointFare は会社跨ぎの運賃計算ルール（差額加算方式）を適用します。
// 1. 全区間を通算キロで Standard 運賃計算
// 2. 各社ごとに (自社運賃 - Standard運賃) を加算
func CalculateJointFare(r *Registry, totalEigyo, totalGisei domain.DeciKilo, totalLineType domain.LineType, components []JointFareComponent, months int) (int, error) {
	standardCalc, err := r.Get(domain.JRCentral)
	if err != nil {
		return 0, fmt.Errorf("joint_fare: standardの運賃計算機が見つかりません: %w", err)
	}

	// 1. 基準運賃（全区間 Standard）
	baseParams := passdomain.PassFareParams{
		LineType:  totalLineType,
		EigyoKilo: totalEigyo,
		GiseiKilo: totalGisei,
		Months:    months,
	}
	totalFare, err := standardCalc.Calculate(baseParams)
	if err != nil {
		return 0, fmt.Errorf("joint_fare: 基準運賃の計算に失敗しました: %w", err)
	}

	// 2. 他社差額の加算
	for _, comp := range components {
		// JR東海は基準運賃と同じため加算しない。JR西日本は現行運賃のときだけ同じ扱いとする。
		if comp.CompanyID == domain.JRCentral || (comp.CompanyID == domain.JRWest && r.westUsesStandardFare()) {
			continue
		}

		otherCalc, err := r.Get(comp.CompanyID)
		if err != nil {
			return 0, err
		}

		compParams := passdomain.PassFareParams{
			LineType:  comp.LineType,
			EigyoKilo: comp.EigyoKilo,
			GiseiKilo: comp.GiseiKilo,
			Months:    months,
		}

		otherFare, err := otherCalc.Calculate(compParams)
		if err != nil {
			return 0, err
		}

		stdFareForComp, err := standardCalc.Calculate(compParams)
		if err != nil {
			return 0, err
		}

		diff := otherFare - stdFareForComp
		if diff < 0 {
			return 0, fmt.Errorf("joint_fare: 会社 %d の差額計算が不正です: 他社運賃(%d) < 基準運賃(%d)", comp.CompanyID, otherFare, stdFareForComp)
		}

		totalFare += diff
	}

	return totalFare, nil
}
