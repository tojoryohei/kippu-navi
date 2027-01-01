package usecase

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/fare"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/fareio"
	"fmt"
	"sync"
)

var specialZoneCompanies = map[string]domain.CompanyID{
	"札幌市内":   domain.JRHokkaido,
	"仙台市内":   domain.JREast,
	"東京都区内":  domain.JREast,
	"東京山手線内": domain.JREast,
	"横浜市内":   domain.JREast,
	"名古屋市内":  domain.JRCentral,
	"京都市内":   domain.JRWest,
	"大阪市内":   domain.JRWest,
	"神戸市内":   domain.JRWest,
	"広島市内":   domain.JRWest,
	"北九州市内":  domain.JRKyushu,
	"福岡市内":   domain.JRKyushu,
}

type CalculationResult struct {
	connection         *connectingTicket
	Distances          RouteDistances      `json:"-"`
	JRFare             int                 `json:"-"`
	PrivateFareAmounts []PrivateFareAmount `json:"-"`
	JRCompanies        []domain.CompanyID  `json:"-"`
	AppliedDiscount    string              `json:"-"`
	DiscountApplied    bool                `json:"-"`
	Fare               int
	BarrierFreeFee     int
	TrainSpecificAddon int `json:"-"` // Fareに含まれる電車特定区間加算運賃
	edition2028        bool
	JRGiseiKilo        domain.DeciKilo `json:"-"`
	TotalGiseiKilo     domain.DeciKilo `json:"-"`
	JREigyoKilo        domain.DeciKilo `json:"-"` // 中心駅の距離控除を反映したJRの合計（閾値判定用）
	TotalEigyoKilo     domain.DeciKilo // 中心駅の距離控除を反映した全経路の合計（有効日数計算用）
	FinalPath          []int
}

func (c *CalculationResult) TotalAmount() int {
	return c.Fare + c.BarrierFreeFee
}

type CalculateAmount struct {
	extensionIndex          func() *extensionIndex
	graph                   graph.Graph
	reg                     *fare.Registry
	addonFareReg            *fare.AddonRegistry
	trainSpecificCalc       *fare.TrainSpecificSectionCalculator
	specificFarePathMatcher *fare.PathMatcher
	adjustedFarePathMatcher *fare.PathMatcher
	privateFareReg          *fareio.PrivateFareRegistry
	zoneRoutes              ticketdomain.ZoneRoutes
	edition2028             bool
}

func NewCalculateAmount(
	g graph.Graph,
	reg *fare.Registry,
	addonFareReg *fare.AddonRegistry,
	trainSpecificCalc *fare.TrainSpecificSectionCalculator,
	specificFarePathMatcher *fare.PathMatcher,
	adjustedFarePathMatcher *fare.PathMatcher,
	privateFareReg *fareio.PrivateFareRegistry,
	zoneRoutes ticketdomain.ZoneRoutes,
) *CalculateAmount {
	return &CalculateAmount{
		extensionIndex: sync.OnceValue(func() *extensionIndex {
			return buildExtensionIndex(g, specificFarePathMatcher, adjustedFarePathMatcher)
		}),
		graph:                   g,
		reg:                     reg,
		addonFareReg:            addonFareReg,
		trainSpecificCalc:       trainSpecificCalc,
		specificFarePathMatcher: specificFarePathMatcher,
		adjustedFarePathMatcher: adjustedFarePathMatcher,
		privateFareReg:          privateFareReg,
		zoneRoutes:              zoneRoutes,
	}
}

// Enable2028 は2028年版向けに、バリアフリー料金を加算運賃へ切り替えます。
func (u *CalculateAmount) Enable2028() {
	u.edition2028 = true
}

type routeSummary struct {
	edges          []*ticketdomain.TicketEdge
	jrEigyo        domain.DeciKilo // JRの合計
	jrGisei        domain.DeciKilo // JRの合計
	totalEigyo     domain.DeciKilo // JR・私鉄を含めた経路全体の営業キロ
	hasTrunk       bool
	hasLocal       bool
	statsByCompany []companyStats
}

type companyStats struct {
	used     bool
	hasTrunk bool
	hasLocal bool
	eigyo    domain.DeciKilo
	gisei    domain.DeciKilo
}

func analyzePath(g graph.Graph, path []int) (*routeSummary, error) {
	if len(path) < 2 {
		return nil, domain.ErrInvalidPath
	}

	summary := &routeSummary{
		edges:          make([]*ticketdomain.TicketEdge, 0, len(path)-1),
		statsByCompany: make([]companyStats, domain.CompanyCount),
	}

	metro := ayaseMetroEdge(path, g)
	for i := 0; i < len(path)-1; i++ {
		fromID := path[i]
		toID := path[i+1]

		var edge *ticketdomain.TicketEdge
		edges := g.GetEdges(fromID)
		for j := range edges {
			if edges[j].ToID == toID {
				edge = &edges[j]
				break
			}
		}
		if edge == nil {
			fromName := g.GetName(fromID)
			toName := g.GetName(toID)
			return nil, fmt.Errorf("analyzePath: %w: %s(%d) -> %s(%d)", domain.ErrEdgeNotFound, fromName, fromID, toName, toID)
		}

		if i == metro {
			// 分割位置により会社が変わるため、共有グラフの辺は変更しない。
			copyEdge := *edge
			copyEdge.Company = domain.Other
			copyEdge.Line = chiyodaLine
			edge = &copyEdge
		}
		summary.edges = append(summary.edges, edge)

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

		// JR・私鉄を問わず全経路の営業キロを合算
		summary.totalEigyo += edge.EigyoKilo

		// JRの距離のみを合計（CompanyID 0 は私鉄として除外）
		if cID != domain.Other {
			summary.jrEigyo += edge.EigyoKilo
			summary.jrGisei += edge.GiseiKilo

			if edge.IsLocal {
				summary.hasLocal = true
			} else {
				summary.hasTrunk = true
			}
		}
	}

	return summary, nil
}

// Execute は距離控除を許可しない従来の直接計算入口です。
func (u *CalculateAmount) Execute(path []int) (*CalculationResult, error) {
	return u.evaluateConnection(path, func(jr []int) (*CalculationResult, error) { return u.execute(jr, false) })
}

func (u *CalculateAmount) execute(path []int, allowOsakaZoneDistanceAdjustment bool) (*CalculationResult, error) {
	if len(path) < 2 {
		return nil, fmt.Errorf("CalculateAmount.Execute: %w", domain.ErrInvalidPath)
	}

	// 特例運賃計算用の仮想経路を構築する。
	// 北新地の置換は運賃計算だけに使い、営業キロは置換前の物理経路から求める。
	farePathBeforeKitashinchi, farePath := u.buildFarePaths(path)

	summary, err := analyzePath(u.graph, farePath)
	if err != nil {
		return nil, err
	}
	physicalSummary := summary
	if !sameIntPath(farePathBeforeKitashinchi, farePath) {
		physicalSummary, err = analyzePath(u.graph, farePathBeforeKitashinchi)
		if err != nil {
			return nil, err
		}
	}

	if allowOsakaZoneDistanceAdjustment {
		eigyo, gisei, err := u.osakaZoneDistanceDeduction(path)
		if err != nil {
			return nil, err
		}
		if err := summary.deductOsakaZoneDistance(eigyo, gisei); err != nil {
			return nil, err
		}
		// 北新地置換がなければ同一集計なので、二重に控除しない。
		if physicalSummary != summary {
			if err := physicalSummary.deductOsakaZoneDistance(eigyo, gisei); err != nil {
				return nil, err
			}
		}
	}

	var totalFare int
	var barrierFreeFee int
	var trainSpecificAddon int

	// JR運賃の計算に使う区間を抽出する。
	var jrEdges []*domain.Edge
	for _, edge := range summary.edges {
		if edge.Company != domain.Other {
			jrEdges = append(jrEdges, &edge.Edge)
		}
	}

	// 通過連絡で他社線を挟む場合は、JRの対象区間内で完結しない。
	// JR区間が片側だけの連絡券は evaluateConnection が切り出して計算する。
	if !u.edition2028 && len(jrEdges) == len(summary.edges) && fare.IsAllBarrierFreeFeeApplicable(jrEdges) {
		barrierFreeFee = fare.CalculateBarrierFreeFee()
	}

	// 調整運賃チェック
	if u.adjustedFarePathMatcher != nil {
		if f, ok := u.adjustedFarePathMatcher.Search(path); ok {
			totalFare = f
		}
	}

	// 特定運賃チェック
	if totalFare == 0 && u.specificFarePathMatcher != nil {
		if f, ok := u.specificFarePathMatcher.Search(path); ok {
			totalFare = f
		}
	}

	if totalFare == 0 {
		// 電車特定区間
		isTrainSpecific := len(jrEdges) > 0 && fare.IsAllTrainSpecificApplicable(jrEdges)
		if u.edition2028 {
			isTrainSpecific = allConventionalTrainSpecific(summary.edges)
		}
		if isTrainSpecific {
			params := ticketdomain.TicketFareParams{
				LineType:  domain.LineTypeTrunkOnly, // ドメインルール: 電車特定区間は幹線のみ
				EigyoKilo: summary.jrEigyo,
				GiseiKilo: summary.jrGisei,
			}
			f, err := u.trainSpecificCalc.Calculate(params)
			if err != nil {
				return nil, fmt.Errorf("電車特定区間の運賃計算に失敗しました: %w", err)
			}
			totalFare = f
		} else if len(jrEdges) > 0 {
			// 基本運賃 (複数会社を跨ぐ場合も含む)
			var totalLineType domain.LineType
			var err error
			var hasTrunk, hasLocal bool
			for _, e := range jrEdges {
				if e.IsLocal {
					hasLocal = true
				} else {
					hasTrunk = true
				}
			}
			totalLineType, err = domain.DetermineLineType(hasTrunk, hasLocal)
			if err != nil {
				return nil, fmt.Errorf("CalculateAmount: 全JR区間のルート種別判定に失敗しました: %w", err)
			}

			components := make([]fare.JointFareComponent, 0, domain.CompanyCount)
			// JR各社（1〜6）のみを対象とする
			for i := 1; i < int(domain.CompanyCount); i++ {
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

			fareVal, err := fare.CalculateJointFare(u.reg, summary.jrEigyo, summary.jrGisei, totalLineType, components)
			if err != nil {
				return nil, fmt.Errorf("運賃の計算に失敗しました: %w", err)
			}
			totalFare = fareVal
		}
	}

	// 加算運賃の適用
	if u.addonFareReg != nil {
		addons := u.addonFareReg.GetApplicableAddons(path)
		for _, a := range addons {
			totalFare += a
		}
	}
	if u.edition2028 && usesConventionalTrainSpecificSection(summary.edges) {
		trainSpecificAddon = 10
		totalFare += trainSpecificAddon
	}

	jrFare := totalFare
	var privateAmounts []PrivateFareAmount
	if u.privateFareReg != nil {
		var err error
		privateAmounts, err = u.calculatePrivateFareAmounts(summary.edges)
		if err != nil {
			return nil, err
		}
		for _, amount := range privateAmounts {
			totalFare += amount.Adult
		}
	}

	// 割引の会社条件には、物理経路に加えて券面の発着ゾーンの会社も含める。
	departureCompany := specialZoneCompanies[u.graph.GetName(path[0])]
	arrivalCompany := specialZoneCompanies[u.graph.GetName(path[len(path)-1])]
	var companies []domain.CompanyID
	for company := domain.JRHokkaido; company < domain.CompanyCount; company++ {
		if physicalSummary.statsByCompany[company].used || company == departureCompany || company == arrivalCompany {
			companies = append(companies, company)
		}
	}
	// 営業キロは物理経路、換算キロは北新地置換後の運賃計算経路を使う。
	distances := summary.distances()
	for i := range distances {
		distances[i].EigyoKilo = physicalSummary.statsByCompany[i].eigyo
	}
	return &CalculationResult{
		Distances: distances,
		JRFare:    jrFare, PrivateFareAmounts: privateAmounts, JRCompanies: companies,
		Fare:               totalFare,
		BarrierFreeFee:     barrierFreeFee,
		TrainSpecificAddon: trainSpecificAddon,
		edition2028:        u.edition2028,
		JRGiseiKilo:        summary.jrGisei,
		TotalGiseiKilo:     summary.jrGisei + distances[domain.Other].GiseiKilo,
		JREigyoKilo:        physicalSummary.jrEigyo,
		TotalEigyoKilo:     physicalSummary.totalEigyo,
		FinalPath:          path,
	}, nil
}

// buildFarePaths はゾーンの仮想駅を物理経路へ展開し、
// 北新地置換前の経路と運賃計算用の置換後経路を返します。
func (u *CalculateAmount) buildFarePaths(path []int) ([]int, []int) {
	if len(path) == 0 {
		return path, path
	}
	farePath := make([]int, 0, len(path)*2)

	for i := 0; i < len(path); i++ {
		id := path[i]
		name := u.graph.GetName(id)

		// ゾーン名（特定都区市内や大阪・新大阪など）であるかどうかの判定
		// zoneRoutesにキーとして登録されていればゾーンとして扱う
		_, isZone := u.zoneRoutes[name]
		if u.zoneRoutes != nil && isZone {
			if i+1 < len(path) {
				nextName := u.graph.GetName(path[i+1])
				if route := u.zoneRoutes.GetRoute(name, nextName); route != nil {
					// 旅客営業規則: 東京都区内・東京山手線内から品川経由で新横浜へ向かう場合
					// 東京・品川間は東海道本線（新幹線）として計算する。
					// 東京→品川の直接辺は新幹線のみ存在するため、["東京","品川"]と展開するだけで自動的に新幹線エッジが選ばれる。
					if (name == "東京都区内" || name == "東京山手線内") && nextName == "品川" && i+2 < len(path) {
						if u.graph.GetName(path[i+2]) == "新横浜" {
							if tokyoID, ok := u.graph.GetID("東京"); ok {
								farePath = append(farePath, tokyoID)
								continue
							}
						}
					}
					// 通常のゾーンルート展開
					for j, rName := range route {
						if j < len(route)-1 {
							if rID, ok := u.graph.GetID(rName); ok {
								farePath = append(farePath, rID)
							}
						}
					}
					continue
				}
			}
			if i > 0 {
				prevName := u.graph.GetName(path[i-1])
				if route := u.zoneRoutes.GetRoute(name, prevName); route != nil {
					// 旅客営業規則: 新横浜から品川経由で東京都区内・東京山手線内へ入る場合
					// 品川・東京間は東海道本線（新幹線）として計算する。
					// 品川→東京の直接辺は新幹線のみ存在するため、["品川","東京"]と展開するだけで自動的に新幹線エッジが選ばれる。
					if (name == "東京都区内" || name == "東京山手線内") && prevName == "品川" && i >= 2 {
						if u.graph.GetName(path[i-2]) == "新横浜" {
							if tokyoID, ok := u.graph.GetID("東京"); ok {
								farePath = append(farePath, tokyoID)
								continue
							}
						}
					}
					// 通常のゾーンルート展開
					for j := len(route) - 2; j >= 0; j-- {
						if rID, ok := u.graph.GetID(route[j]); ok {
							farePath = append(farePath, rID)
						}
					}
					continue
				}
			}
		}
		farePath = append(farePath, id)
	}

	return farePath, u.applyKitashinchiReplacement(farePath)
}

func sameIntPath(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func (u *CalculateAmount) applyKitashinchiReplacement(path []int) []int {
	if len(path) < 6 {
		return path
	}

	expectedPath := []string{"北新地", "新福島", "海老江", "御幣島", "加島", "尼崎"}
	osakaPath := []string{"大阪", "塚本", "尼崎"}

	// 順方向チェック (北新地発)
	matchFwd := true
	for i, name := range expectedPath {
		actualName := u.graph.GetName(path[i])
		if actualName != name {
			matchFwd = false
			break
		}
	}
	if matchFwd {
		validDirection := false
		if len(path) == 6 {
			validDirection = true
		} else {
			nextStation := u.graph.GetName(path[6])
			if nextStation == "立花" || nextStation == "塚口" {
				validDirection = true
			}
		}
		if validDirection {
			newPath := make([]int, 0, len(path)-3)
			for _, name := range osakaPath {
				id, _ := u.graph.GetID(name)
				newPath = append(newPath, id)
			}
			newPath = append(newPath, path[6:]...)
			return newPath
		}
	}

	// 逆方向チェック (北新地着)
	matchRev := true
	n := len(path)
	for i, name := range expectedPath {
		if u.graph.GetName(path[n-1-i]) != name {
			matchRev = false
			break
		}
	}
	if matchRev {
		validDirection := false
		if len(path) == 6 {
			validDirection = true
		} else {
			prevStation := u.graph.GetName(path[n-7])
			if prevStation == "立花" || prevStation == "塚口" {
				validDirection = true
			}
		}
		if validDirection {
			newPath := make([]int, 0, len(path)-3)
			newPath = append(newPath, path[:n-6]...)
			idAmagasaki, _ := u.graph.GetID("尼崎")
			idTsukamoto, _ := u.graph.GetID("塚本")
			idOsaka, _ := u.graph.GetID("大阪")
			newPath = append(newPath, idAmagasaki, idTsukamoto, idOsaka)
			return newPath
		}
	}

	return path
}

func usesConventionalTrainSpecificSection(edges []*ticketdomain.TicketEdge) bool {
	for _, edge := range edges {
		if edge != nil && edge.IsTrainSpecificSection && !shinkansenLines[edge.Line] {
			return true
		}
	}
	return false
}

func allConventionalTrainSpecific(edges []*ticketdomain.TicketEdge) bool {
	if len(edges) == 0 {
		return false
	}
	for _, edge := range edges {
		if edge == nil || edge.Company == domain.Other || !edge.IsTrainSpecificSection || shinkansenLines[edge.Line] {
			return false
		}
	}
	return true
}
