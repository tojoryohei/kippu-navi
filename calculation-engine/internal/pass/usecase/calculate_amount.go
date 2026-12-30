package usecase

import (
	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	"calculation-engine/internal/pass/fare"
	"calculation-engine/internal/pass/graph"
	"calculation-engine/internal/pass/infra/fareio"
	"fmt"
	"sync"
)

// CalculateAmount は経路から定期運賃を計算するユースケースです。
// グラフ、運賃レジストリ、特定区間加算運賃レジストリを協調させます。
type CalculateAmount struct {
	graph                   graph.Graph
	reg                     *fare.Registry
	addonFareReg            *fare.AddonRegistry
	addonChargeReg          *fare.AddonRegistry
	trainSpecificCalc       *fare.TrainSpecificSectionCalculator
	specificFarePathMatcher *fare.PathMatcher
	adjustedFarePathMatcher *fare.PathMatcher
	privateFareReg          *fareio.PrivateFareRegistry
	minimumRates            func() ([3]FareRate, error)
	edition2028             bool
}

// NewCalculateAmount は新しい CalculateAmount を作成します。
func NewCalculateAmount(
	g graph.Graph,
	reg *fare.Registry,
	addonFareReg *fare.AddonRegistry,
	addonChargeReg *fare.AddonRegistry,
	trainSpecificCalc *fare.TrainSpecificSectionCalculator,
	specificFarePathMatcher *fare.PathMatcher,
	adjustedFarePathMatcher *fare.PathMatcher,
	privateFareReg *fareio.PrivateFareRegistry,
) *CalculateAmount {
	calc := &CalculateAmount{
		graph:                   g,
		reg:                     reg,
		addonFareReg:            addonFareReg,
		addonChargeReg:          addonChargeReg,
		trainSpecificCalc:       trainSpecificCalc,
		specificFarePathMatcher: specificFarePathMatcher,
		adjustedFarePathMatcher: adjustedFarePathMatcher,
		privateFareReg:          privateFareReg,
	}
	calc.minimumRates = sync.OnceValues(calc.computeMinimumRates)
	return calc
}

// Enable2028 は2028年版向けに、バリアフリー料金を電車特定区間の加算運賃へ切り替えます。
func (u *CalculateAmount) Enable2028() {
	u.edition2028 = true
}

type companyStats struct {
	used     bool
	eigyo    domain.DeciKilo
	gisei    domain.DeciKilo
	hasTrunk bool
	hasLocal bool
}

type routeSummary struct {
	edges          []*domain.Edge
	statsByCompany [int(domain.CompanyCount)]companyStats
	totalEigyo     domain.DeciKilo
	totalGisei     domain.DeciKilo
	hasTrunk       bool
	hasLocal       bool
}

// CalculationResult は、運賃と料金の計算結果の内訳を保持します。
type CalculationResult struct {
	JREigyoKilo    domain.DeciKilo `json:"-"`
	JRGiseiKilo    domain.DeciKilo `json:"-"`
	TotalGiseiKilo domain.DeciKilo `json:"-"`
	Distances      RouteDistances  `json:"-"`
	Fare           int             // 運賃（基本運賃＋加算運賃）
	BarrierFreeFee int             // 鉄道バリアフリー料金
	Charge         int             // 料金（博多南線などの特急料金等）
	TotalEigyoKilo domain.DeciKilo // 総営業キロ
}

// TotalAmount は発売額（運賃と料金の総計）を動的に算出して返します。
func (r *CalculationResult) TotalAmount() int {
	return r.Fare + r.BarrierFreeFee + r.Charge
}

func analyzePath(g graph.Graph, path []int) (*routeSummary, error) {
	if len(path) < 2 {
		return nil, domain.ErrInvalidPath
	}
	summary := &routeSummary{
		edges: make([]*domain.Edge, 0, len(path)-1),
	}

	for i := 0; i < len(path)-1; i++ {
		fromID := path[i]
		toID := path[i+1]

		// エッジを検索
		var edge *domain.Edge
		edges := g.GetEdges(fromID)
		for j := range edges {
			if edges[j].ToID == toID {
				edge = &edges[j].Edge
				break
			}
		}
		if edge == nil {
			return nil, fmt.Errorf("analyzePath: %w: %s(%d) -> %s(%d)", domain.ErrEdgeNotFound, g.GetName(fromID), fromID, g.GetName(toID), toID)
		}
		summary.edges = append(summary.edges, edge)

		// 全体集計
		summary.totalEigyo += edge.EigyoKilo
		summary.totalGisei += edge.GiseiKilo
		if edge.IsLocal {
			summary.hasLocal = true
		} else {
			summary.hasTrunk = true
		}

		// 会社別集計
		cID := edge.Company
		if int(cID) < 0 || int(cID) >= len(summary.statsByCompany) {
			return nil, fmt.Errorf("analyzePath: %w: %d", domain.ErrUnknownCompany, cID)
		}
		summary.statsByCompany[cID].used = true
		summary.statsByCompany[cID].eigyo += edge.EigyoKilo
		summary.statsByCompany[cID].gisei += edge.GiseiKilo
		if edge.IsLocal {
			summary.statsByCompany[cID].hasLocal = true
		} else {
			summary.statsByCompany[cID].hasTrunk = true
		}
	}

	return summary, nil
}

// Execute は経路（駅IDの配列）を入力として受け取り、正しい定期運賃を返します。
func (u *CalculateAmount) Execute(path []int, months int) (*CalculationResult, error) {
	if len(path) < 2 {
		return nil, fmt.Errorf("CalculateAmount.Execute: %w", domain.ErrInvalidPath)
	}
	if domain.IsKitaSenjuAyasePath(path, u.graph.GetName) {
		return nil, domain.ErrRequestedSection
	}

	// 経路情報の集計
	summary, err := analyzePath(u.graph, path)
	if err != nil {
		return nil, err
	}

	result, err := u.calculateFare(path, summary, months)
	if err != nil {
		return nil, err
	}
	result.Distances = summary.distances()
	result.TotalEigyoKilo = summary.totalEigyo
	result.TotalGiseiKilo = summary.totalGisei
	result.JREigyoKilo = summary.totalEigyo - result.Distances[domain.Other].EigyoKilo
	result.JRGiseiKilo = summary.totalGisei - result.Distances[domain.Other].GiseiKilo
	return result, nil
}

func (u *CalculateAmount) calculateFare(path []int, summary *routeSummary, months int) (*CalculationResult, error) {
	var totalFare int
	var barrierFreeFee int
	var limitedExpressCharge int

	// 鉄道バリアフリー料金
	barrierFreeFee, err := fare.CalculateBarrierFreeFee(months)
	if err != nil {
		return nil, fmt.Errorf("鉄道バリアフリー料金の計算に失敗しました: %w", err)
	}

	// JRの区間のみを抽出 (他会社線と連絡する場合はJRのみで判定)
	var jrEdges []*domain.Edge
	for _, edge := range summary.edges {
		if edge.Company != domain.Other {
			jrEdges = append(jrEdges, edge)
		}
	}

	addon2028 := 0
	if u.edition2028 {
		barrierFreeFee = 0
		if fare.UsesTrainSpecificSection(jrEdges) {
			addon2028, err = fare.CalculateTrainSpecificSectionAddon2028(months)
			if err != nil {
				return nil, fmt.Errorf("電車特定区間の加算運賃の計算に失敗しました: %w", err)
			}
		}
	}

	// 調整運賃のチェック
	if f, ok := u.adjustedFarePathMatcher.Search(path); ok {
		adjustedFare, err := f.GetByMonths(months)
		// 調整運賃が設定されていない月は、0が返る。
		if err != nil {
			return nil, fmt.Errorf("調整運賃の取得に失敗しました: %w", err)
		}
		if adjustedFare > 0 {
			adjustedBarrierFree := barrierFreeFee
			if !u.edition2028 {
				// ドメインルール: 調整運賃適用時は、バリアフリー料金が必ずかかり特急料金は発生しない
				adjustedBarrierFree, err = fare.CalculateBarrierFreeFee(months)
				if err != nil {
					return nil, fmt.Errorf("鉄道バリアフリー料金の計算に失敗しました: %w", err)
				}
			}
			return &CalculationResult{
				Fare:           adjustedFare + addon2028,
				BarrierFreeFee: adjustedBarrierFree,
				Charge:         0,
			}, nil
		}
	}

	// 鉄道バリアフリー料金の適用判定
	isBarrierFree := len(jrEdges) > 0 && fare.IsAllBarrierFreeFeeApplicable(jrEdges)
	if !u.edition2028 && !isBarrierFree {
		barrierFreeFee = 0
	}

	// 特例運賃チェック
	if f, ok := u.specificFarePathMatcher.Search(path); ok {
		val, err := f.GetByMonths(months)
		if err != nil {
			return nil, fmt.Errorf("特例運賃の取得に失敗しました: %w", err)
		}
		// 特定運賃が設定されていない月は、0が返る。
		if val > 0 {
			// ドメインルール: 特例運賃適用時は、特急料金は発生しない
			return &CalculationResult{
				Fare:           val + addon2028,
				BarrierFreeFee: barrierFreeFee,
				Charge:         0,
			}, nil
		}
	}

	// 加算運賃の集計 (重複排除ロジックを使用)
	addonFares := u.addonFareReg.GetApplicableAddons(path)
	for _, addon := range addonFares {
		fareVal, err := addon.GetByMonths(months)
		if err != nil {
			return nil, fmt.Errorf("加算運賃の取得に失敗しました: %w", err)
		}
		totalFare += fareVal
	}

	// 電車特定区間の判定と計算
	if len(jrEdges) > 0 && fare.IsAllTrainSpecificApplicable(jrEdges) {
		params := passdomain.PassFareParams{
			LineType:  domain.LineTypeTrunkOnly, // ドメインルール: 電車特定区間は幹線のみ
			EigyoKilo: summary.totalEigyo,
			GiseiKilo: summary.totalGisei,
			Months:    months,
		}
		fareVal, err := u.trainSpecificCalc.Calculate(params)
		if err != nil {
			return nil, fmt.Errorf("電車特定区間の運賃計算に失敗しました: %w", err)
		}
		// ドメインルール: 電車特定区間内は、JR西日本完結であり特急料金は発生しない
		totalFare += fareVal + addon2028
		return &CalculationResult{
			Fare:           totalFare,
			BarrierFreeFee: barrierFreeFee,
			Charge:         0,
		}, nil
	}

	// 基本運賃の計算
	// 運賃計算パッケージ用のデータに変換
	totalLineType, err := domain.DetermineLineType(summary.hasTrunk, summary.hasLocal)
	if err != nil {
		return nil, fmt.Errorf("CalculateAmount: 全区間のルート種別判定に失敗しました: %w", err)
	}

	components := make([]fare.JointFareComponent, 0, domain.CompanyCount)
	for i := 0; i < int(domain.CompanyCount); i++ {
		if !summary.statsByCompany[i].used {
			continue
		}
		compLineType, err := domain.DetermineLineType(summary.statsByCompany[i].hasTrunk, summary.statsByCompany[i].hasLocal)
		if err != nil {
			return nil, fmt.Errorf("CalculateAmount: 会社 %d のルート種別判定に失敗しました: %w", i, err)
		}
		components = append(components, fare.JointFareComponent{
			CompanyID: domain.CompanyID(i),
			LineType:  compLineType,
			EigyoKilo: summary.statsByCompany[i].eigyo,
			GiseiKilo: summary.statsByCompany[i].gisei,
		})
	}
	fareVal, err := fare.CalculateJointFare(u.reg, summary.totalEigyo, summary.totalGisei, totalLineType, components, months)
	if err != nil {
		return nil, fmt.Errorf("会社跨ぎの加算額の計算に失敗しました: %w", err)
	}
	totalFare += fareVal + addon2028

	// 特急料金の集計
	addonCharges := u.addonChargeReg.GetApplicableAddons(path)
	for _, addon := range addonCharges {
		fareVal, err := addon.GetByMonths(months)
		if err != nil {
			return nil, fmt.Errorf("特急料金の取得に失敗しました: %w", err)
		}
		limitedExpressCharge += fareVal
	}

	// 私鉄運賃の計算 (Company == 0 の区間)
	if u.privateFareReg != nil {
		var privateStartIdx = -1
		for i, edge := range summary.edges {
			if edge.Company == domain.Other {
				if privateStartIdx == -1 {
					privateStartIdx = i
				}
			} else {
				if privateStartIdx != -1 {
					startName := u.graph.GetName(path[privateStartIdx])
					endName := u.graph.GetName(path[i])
					if passPrice, ok := u.privateFareReg.GetFare(startName, endName); ok {
						val, err := passPrice.GetByMonths(months)
						if err != nil {
							return nil, fmt.Errorf("私鉄定期運賃の取得に失敗しました: %w", err)
						}
						totalFare += val
					} else {
						return nil, fmt.Errorf("私鉄定期運賃が見つかりません: %s - %s", startName, endName)
					}
					privateStartIdx = -1
				}
			}
		}
		// 末尾が私鉄の場合
		if privateStartIdx != -1 {
			startName := u.graph.GetName(path[privateStartIdx])
			endName := u.graph.GetName(path[len(summary.edges)])
			if passPrice, ok := u.privateFareReg.GetFare(startName, endName); ok {
				val, err := passPrice.GetByMonths(months)
				if err != nil {
					return nil, fmt.Errorf("私鉄定期運賃の取得に失敗しました: %w", err)
				}
				totalFare += val
			} else {
				return nil, fmt.Errorf("私鉄定期運賃が見つかりません: %s - %s", startName, endName)
			}
		}
	}

	return &CalculationResult{
		Fare:           totalFare,
		BarrierFreeFee: barrierFreeFee,
		Charge:         limitedExpressCharge,
	}, nil
}
