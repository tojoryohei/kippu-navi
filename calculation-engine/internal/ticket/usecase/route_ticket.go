package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/split"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"fmt"
	"runtime"
	"slices"
)

// RouteTicketCalculator は、運賃計算ページと経路指定分割で乗車券の計算を共用します。
// 分割候補の準備時には、最安モードの経路延長を行いません。
type RouteTicketCalculator struct {
	graph             graph.Graph
	corrector         PathCorrector
	evaluator         *TicketSegmentEvaluator
	extensions        *RouteExtensionMatcher
	zones             *graphio.SpecialZoneRegistry
	edition2028       bool
	pricingSearch     *pricingSearchCache
	deferPresentation bool
	splitCoverage     splitCoverage
	splitFareLimit    int // 分割案に並べる区間運賃。通しでは0として制限しない。
}

func NewRouteTicketCalculator(g graph.Graph, c PathCorrector, e *TicketSegmentEvaluator, extensions *RouteExtensionMatcher, zones *graphio.SpecialZoneRegistry) *RouteTicketCalculator {
	return &RouteTicketCalculator{graph: g, corrector: c, evaluator: e, extensions: extensions, zones: zones}
}

func (c *RouteTicketCalculator) SetEdition2028(enabled bool) {
	c.edition2028 = enabled
}

// RouteCorrectionError は、経路補正のエラーを呼び出し元で識別できるよう保持します。
type RouteCorrectionError struct{ Err error }

func (e *RouteCorrectionError) Error() string { return e.Err.Error() }
func (e *RouteCorrectionError) Unwrap() error { return e.Err }

type RouteTicketFare = split.RouteFare

func (c *RouteTicketCalculator) ResolvePath(steps []ViaStep) ([]int, error) {
	if err := domain.ValidateRouteStationCount(len(steps)); err != nil {
		return nil, err
	}
	path := make([]int, len(steps))
	for i, step := range steps {
		id, ok := c.graph.GetID(step.StationName)
		if !ok {
			return nil, fmt.Errorf("%w: %s", domain.ErrStationNotFound, step.StationName)
		}
		path[i] = id
	}
	return path, nil
}

// Calculate は、運賃計算ページで使う乗車券情報と計算結果を返します。
func (c *RouteTicketCalculator) Calculate(path []int, steps []ViaStep, mode string) (RouteTicketFare, *CalculationResult, error) {
	return c.calculate(path, steps, mode, true)
}

func (c *RouteTicketCalculator) calculate(path []int, steps []ViaStep, mode string, logKanaCodes bool) (RouteTicketFare, *CalculationResult, error) {
	return c.calculatePresented(path, steps, mode, mode, logKanaCodes)
}

// 候補比較は通常の補正を使い、券面表示は最安モードの規則を保持する。
func (c *RouteTicketCalculator) calculatePresented(path []int, steps []ViaStep, mode, presentationMode string, logKanaCodes bool, options ...SingleStationOptions) (RouteTicketFare, *CalculationResult, error) {
	var fare RouteTicketFare
	if len(path) < 2 {
		return fare, nil, domain.ErrInvalidPath
	}
	if c.evaluator == nil {
		return fare, nil, fmt.Errorf("乗車券運賃評価器が未設定です")
	}
	var corrected, suburban []int
	// 入力経路は分割境界と経由印字に使い、補正は別の配列で行う。
	farePath := append([]int(nil), path...)
	evaluationMode := NormalizeFareEvaluationMode(mode)
	var err error
	if mode == "cheapest" {
		corrected, suburban, err = SelectCheapestPathWithRouteExtensionsAndPreShinkansenPath(farePath, c.graph, c.corrector, c.extensions, c.zones, func(candidate []int) (int, error) {
			if !c.splitCoverage.coversSelection(candidate) {
				return 0, domain.ErrRequestedSection
			}
			if err := c.validateInputPath(candidate); err != nil {
				return 0, err
			}
			res, _, err := c.evaluateSegment(candidate, "normal", singleStationOptions(options))
			if err != nil {
				return 0, err
			}
			if res == nil {
				return 0, fmt.Errorf("乗車券運賃計算結果が空です")
			}
			return res.TotalAmount(), nil
		})
	} else {
		corrected, evaluationMode, suburban, err = CorrectPathForModeWithRouteExtensionsAndPreShinkansenPath(farePath, c.graph, c.corrector, c.extensions, mode)
	}
	if err != nil {
		return fare, nil, &RouteCorrectionError{Err: err}
	}
	// 都区市内の中心駅への接続など、運賃計算上の経路を作る前に検証する。
	if !c.splitCoverage.coversSelection(corrected) {
		return fare, nil, domain.ErrRequestedSection
	}
	if err := c.validateInputPath(corrected); err != nil {
		return fare, nil, err
	}
	res, transformed, err := c.evaluateSegment(corrected, evaluationMode, singleStationOptions(options))
	if err != nil {
		return fare, nil, err
	}
	if res == nil || len(res.FinalPath) < 2 {
		return fare, nil, fmt.Errorf("乗車券運賃計算結果の経路が不正です")
	}
	// 延長を採用した場合は、延長した区間も経由欄に含める。
	if mode == "cheapest" && len(suburban) >= 2 && (suburban[0] != path[0] || suburban[len(suburban)-1] != path[len(path)-1]) {
		path, steps = suburban, nil
	}
	return c.presentRoute(path, steps, presentationMode, logKanaCodes, suburban, res, transformed)
}

// 券面が参照する項目を通常計算と分割の復元で共通にする。
// 運賃内訳などの追加情報を使う場合も、両方の経路で同じ値を渡す。
type ticketFaceData struct {
	FinalPath      []int
	TotalEigyoKilo domain.DeciKilo
	connection     *connectingTicket
	edition2028    bool
}

func (r *CalculationResult) faceData() ticketFaceData {
	return ticketFaceData{r.FinalPath, r.TotalEigyoKilo, r.connection, r.edition2028}
}

// 経路入力の最安では、運賃計算上の特例で新幹線区間が短縮されても乗車経路を印字する。
// 分割券・延長券などで入力の経由情報がないときは、採用した駅列から復元する。
func (c *RouteTicketCalculator) presentRoute(path []int, steps []ViaStep, mode string, logKanaCodes bool, suburban []int, res *CalculationResult, transformed []int) (RouteTicketFare, *CalculationResult, error) {
	// 近郊区間の補正後、新幹線展開や中心駅への置換前の駅列で判定する。
	if !c.splitCoverage.covers(suburban) {
		return RouteTicketFare{}, nil, domain.ErrRequestedSection
	}
	if c.deferPresentation {
		// 補正前後で変化しない駅列は入力と共有する。候補ごとの補正器・探索用領域は保持しない。
		if slices.Equal(suburban, path) {
			suburban = path
		}
		if slices.Equal(transformed, path) {
			transformed = path
		} else if slices.Equal(transformed, suburban) {
			transformed = suburban
		}
		printer := RouteTicketCalculator{graph: c.graph, zones: c.zones, edition2028: c.edition2028}
		view := res.faceData()
		if slices.Equal(view.FinalPath, transformed) {
			view.FinalPath = transformed
		}
		return split.PendingRouteFare(res.TotalAmount(), int(view.TotalEigyoKilo), func() RouteTicketFare {
			presentationMode, via := routeViaInput(mode, splitViaSteps(steps), path, printer.graph)
			return printer.ticketFace(path, via, presentationMode, false, suburban, view, transformed)
		}), res, nil
	}
	mode, steps = routeViaInput(mode, steps, path, c.graph)
	return c.present(path, steps, mode, logKanaCodes, suburban, res, transformed)
}

func (c *RouteTicketCalculator) present(path []int, steps []ViaStep, presentationMode string, logKanaCodes bool, suburban []int, res *CalculationResult, transformed []int) (RouteTicketFare, *CalculationResult, error) {
	fare := c.ticketFace(path, steps, presentationMode, logKanaCodes, suburban, res.faceData(), transformed)
	fare.Fare = res.TotalAmount()
	return fare, res, nil
}

func (c *RouteTicketCalculator) ticketFace(path []int, steps []ViaStep, presentationMode string, logKanaCodes bool, suburban []int, res ticketFaceData, transformed []int) RouteTicketFare {
	if i := ayaseMetroEdge(path, c.graph); i >= 0 && len(steps) == len(path) {
		steps = slices.Clone(steps)
		steps[i].LineName = chiyodaLine
	}
	via := res.printedVia(presentationMode, steps, path, transformed, c.graph, c.zones)
	if logKanaCodes {
		logCalculatedFareViaKanasForEdition(presentationMode, steps, path, transformed, c.graph, c.edition2028)
	}
	if via == nil {
		via = []string{}
	}
	departure, arrival := res.ticketEndpoints()
	fare := RouteTicketFare{
		TotalEigyoKilo:   int(res.TotalEigyoKilo),
		DepartureStation: c.graph.GetName(departure),
		ArrivalStation:   c.graph.GetName(arrival),
		PrintedViaLines:  via,
		ValidDays:        CalculateTicketValidDays(res.TotalEigyoKilo, suburban, c.graph),
	}
	fare.StopoverRestriction = CalculateStopoverRestriction(res.TotalEigyoKilo, suburban, c.graph, c.zones, fare.DepartureStation, fare.ArrivalStation)
	return fare
}

// 各区間は元の経由情報を共有し、券面や重複区間のキーを作るときだけ
// 終着駅から先の路線名を除く。利用者が入力した経路は書き換えない。
func splitViaSteps(steps []ViaStep) []ViaStep {
	if len(steps) == 0 || steps[len(steps)-1].LineName == "" {
		return steps
	}
	via := slices.Clone(steps)
	via[len(via)-1].LineName = ""
	return via
}

type RouteSplitSegment = split.RouteSplitSegment
type RouteSplitResult = split.RouteSplitResult

func (c *RouteTicketCalculator) Split(steps []ViaStep, mode string, options ...split.RouteSplitOptions) (*RouteSplitResult, error) {
	return c.SplitWithPricing(steps, mode, TicketPricingOptions{}, options...)
}

// SplitWithPricing は各券の年齢区分・割引適用後の運賃で分割位置を選ぶ。
func (c *RouteTicketCalculator) SplitWithPricing(steps []ViaStep, mode string, pricing TicketPricingOptions, options ...split.RouteSplitOptions) (*RouteSplitResult, error) {
	pricing, err := pricing.Normalize()
	if err != nil {
		return nil, err
	}
	local := *c
	c = &local
	c.pricingSearch = newPricingSearchCache()
	c.pricingSearch.evaluations = &extensionEvaluationCache{}
	var rules *SpecificSectionCorrector
	if discount := pricing.discount(); mode == "cheapest" && discount != nil && discount.MinEigyoKilo == 1000 {
		rules = rule157CorrectorFor(c.edition2028)
	}
	evaluate := func(path []int, via []ViaStep, coverage splitCoverage, maxFare int) (RouteTicketFare, error) {
		calc := *c
		coverage.rules = rules
		calc.splitCoverage = coverage
		calc.splitFareLimit = maxFare
		if pricing.PassengerType == "adult" && pricing.DiscountID == "none" {
			fare, _, err := calc.calculate(path, via, mode, false)
			return fare, err
		}
		fare, err := calc.CalculateWithPricing(path, via, mode, pricing)
		return fare.RouteTicketFare, err
	}
	path, err := c.ResolvePath(steps)
	if err != nil {
		return nil, err
	}
	normal, err := evaluate(path, steps, splitCoverage{}, 0)
	if err != nil {
		return nil, err
	}
	plan := splitPathPlan{original: path, target: path}
	var replacements []split.RouteReplacement
	if mode == "cheapest" {
		plan, replacements, err = c.cheapestSplitPlan(steps, path)
		if err != nil {
			return nil, err
		}
	}
	target := plan.candidates()
	opts := split.RouteSplitOptions{}
	if len(options) > 0 {
		opts = options[0]
	}
	if opts.MaxSplits < 0 || opts.MaxSplits > 10 {
		return nil, domain.ErrInvalidPath
	}
	forbidden := map[string]bool{}
	for _, name := range opts.NoSplitStations {
		forbidden[name] = true
	}
	// 分割器は同じ位置の区間を一度しか計算しない。異なる位置に同一の
	// 駅列が現れ得る場合に限り、位置をまたいで計算結果を保持する。
	c.deferPresentation = true
	occurrences := make(map[int]int, len(target))
	for _, id := range target {
		occurrences[id]++
	}
	cache := map[string]RouteTicketFare{}
	// 太線区間内では延長しても距離の下限が増えにくい。反対側から最安額を
	// 確定すれば、太線区間発の券にも他の分割案から求めた上限を使える。
	inBoldArea := func(id int) bool {
		for _, e := range c.graph.GetEdges(id) {
			if e.IsBoldLineArea {
				return true
			}
		}
		return false
	}
	fromEnd := rules != nil && opts.MaxSplits == 0 && inBoldArea(path[0]) && !inBoldArea(path[len(path)-1])
	plans, err := split.OptimizeFixedRouteWithFareLimit(len(target), func(i, j, maxFare int) (RouteSplitSegment, error) {
		// 延長探索の短い券が続く場合にも、WASMでGCが進む機会を作る。
		if runtime.GOARCH == "wasm" && rules != nil && (j-i)%64 == 1 {
			runtime.Gosched()
		}
		if (i > 0 && forbidden[c.graph.GetName(target[i])]) || (j < len(target)-1 && forbidden[c.graph.GetName(target[j])]) {
			return RouteSplitSegment{}, domain.ErrInvalidPath
		}
		// 通し券と分割後の各券に同じ規則を使う。両端が入力経路にあれば
		// 探索用の在来線経路を運賃比較に持ち込まない。
		section, via, coverage := plan.segment(i, j, steps)
		if len(section) < 2 {
			return RouteSplitSegment{}, domain.ErrInvalidPath
		}
		// 選択乗車時も利用区間には乗降する新幹線駅、券面には在来線駅を表示する。
		from, to := target[i], target[j]
		if i == 0 {
			from = path[0]
		}
		if j == len(target)-1 {
			to = path[len(path)-1]
		}
		segment := RouteSplitSegment{DepartureStation: c.graph.GetName(from), ArrivalStation: c.graph.GetName(to)}
		if i == 0 && j == len(target)-1 {
			segment.Fare = normal
			return segment, nil
		}
		key := ""
		if coverage.prefix == nil && coverage.suffix == nil && occurrences[target[i]] > 1 && occurrences[target[j]] > 1 {
			key = fmt.Sprint(section, splitViaSteps(via))
			if value, ok := cache[key]; ok {
				segment.Fare = value
				return segment, nil
			}
		}
		fare, err := evaluate(section, via, coverage, maxFare)
		if err == nil && key != "" {
			cache[key] = fare
		}
		segment.Fare = fare
		return segment, err
	}, opts.Progress, fromEnd, opts.MaxSplits)
	// 分割器は発売できない区間を読み飛ばすため、探索中断を別途伝える。
	if c.pricingSearch.limitExceeded {
		return nil, errPricingExtensionLimit
	}
	if err != nil {
		return nil, err
	}
	return &RouteSplitResult{Normal: normal, Results: plans, Replacements: replacements}, nil
}

// PrepareSplitPath は新幹線の置換後の連続した駅列を返す。分岐を含む候補一覧は SplitCandidates で取得する。
func (c *RouteTicketCalculator) PrepareSplitPath(steps []ViaStep, mode string) ([]int, error) {
	plan, _, err := c.prepareSplitPlan(steps, mode)
	return plan.target, err
}

func (c *RouteTicketCalculator) prepareSplitPlan(steps []ViaStep, mode string) (splitPathPlan, []split.RouteReplacement, error) {
	path, err := c.ResolvePath(steps)
	if err != nil {
		return splitPathPlan{}, nil, err
	}
	if mode == "cheapest" {
		return c.cheapestSplitPlan(steps, path)
	}
	return splitPathPlan{original: path, target: path}, nil, nil
}

func (c *RouteTicketCalculator) SplitCandidates(steps []ViaStep, mode string) ([]string, error) {
	result, err := c.SplitCandidateDetails(steps, mode)
	if err != nil {
		return nil, err
	}
	return result.Names, nil
}

func (c *RouteTicketCalculator) SplitCandidateDetails(steps []ViaStep, mode string) (*split.RouteSplitCandidates, error) {
	plan, replacements, err := c.prepareSplitPlan(steps, mode)
	if err != nil {
		return nil, err
	}
	path := plan.displayCandidates()
	if len(path) < 2 {
		return nil, domain.ErrInvalidPath
	}
	candidateNames := []string{}
	seen := map[string]bool{}
	for _, id := range path[1 : len(path)-1] {
		name := c.graph.GetName(id)
		if !seen[name] && id != path[0] && id != path[len(path)-1] {
			candidateNames = append(candidateNames, name)
			seen[name] = true
		}
	}
	return &split.RouteSplitCandidates{Names: candidateNames, Replacements: replacements}, nil
}
