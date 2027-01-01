package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
)

// TicketCalculationUseCase はResolverが選んだ候補を運賃計算器で評価します。
// 特例の判定や補正の順番はSpecialFareRuleResolverに委譲します。
type TicketCalculationUseCase struct {
	calc     *CalculateAmount
	resolver *SpecialFareRuleResolver
}

func NewTicketCalculationUseCase(calc *CalculateAmount, resolver *SpecialFareRuleResolver) *TicketCalculationUseCase {
	return &TicketCalculationUseCase{calc: calc, resolver: resolver}
}

func (u *TicketCalculationUseCase) Execute(path []int) (*CalculationResult, []int, error) {
	return u.ExecuteWithMode(path, "normal")
}

func (u *TicketCalculationUseCase) ExecuteWithMode(path []int, mode string, options ...SingleStationOptions) (*CalculationResult, []int, error) {
	result, err := u.calc.evaluateConnection(path, func(jr []int) (*CalculationResult, error) {
		return u.evaluateCandidates(jr, mode, options...)
	})
	if err != nil {
		return nil, nil, err
	}
	return result, result.FinalPath, nil
}

func (u *TicketCalculationUseCase) evaluateCandidates(path []int, mode string, options ...SingleStationOptions) (*CalculationResult, error) {
	// cheapest は物理経路補正側だけで使い、運賃評価は通常モードで行います。
	// 既存の呼び出し元との互換性のため、ここでも防御的に正規化します。
	mode = NormalizeFareEvaluationMode(mode)
	// 入力の物理経路と、特例を適用する運賃計算用経路を分離する。
	// 近郊区間の候補比較でも呼ばれるため、評価対象を書き換えない。
	farePath := append([]int(nil), path...)
	candidates, err := u.resolver.Resolve(farePath, mode, options...)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for _, candidate := range candidates {
		res, err := u.calc.execute(candidate.Path, candidate.AllowOsakaZoneDistanceAdjustment)
		if err != nil {
			lastErr = err
			continue
		}
		if candidate.CheckThreshold && res.JREigyoKilo <= candidate.ThresholdKilo {
			continue
		}
		return res, nil
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, domain.ErrInvalidPath
}

// TicketSegmentEvaluator は分割探索から利用される乗車券評価器です。
// 実際の特例解決と運賃計算はTicketCalculationUseCaseへ委譲します。
type TicketSegmentEvaluator struct {
	splitCorrector  PathCorrector
	splitExtensions *RouteExtensionMatcher
	zones           *graphio.SpecialZoneRegistry
	calculation     *TicketCalculationUseCase
	graph           graph.Graph
	edition2028     bool
}

// NewTicketSegmentEvaluator は新しい TicketSegmentEvaluator を作成します。
func NewTicketSegmentEvaluator(calc *CalculateAmount, applier *SpecialZoneApplier, postZoneCorrector PathCorrector, reg *graphio.SpecialZoneRegistry, g graph.Graph) *TicketSegmentEvaluator {
	resolver := NewSpecialFareRuleResolver(applier, postZoneCorrector, reg, g)
	return newTicketSegmentEvaluator(calc, resolver, reg, g)
}

func New2028TicketSegmentEvaluator(calc *CalculateAmount, applier *SpecialZoneApplier, postZoneCorrector PathCorrector, reg *graphio.SpecialZoneRegistry, g graph.Graph) *TicketSegmentEvaluator {
	resolver := NewSpecialFareRuleResolver(applier, postZoneCorrector, reg, g)
	resolver.disableArticle88 = true
	evaluator := newTicketSegmentEvaluator(calc, resolver, reg, g)
	evaluator.edition2028 = true
	return evaluator
}

func newTicketSegmentEvaluator(calc *CalculateAmount, resolver *SpecialFareRuleResolver, reg *graphio.SpecialZoneRegistry, g graph.Graph) *TicketSegmentEvaluator {
	return &TicketSegmentEvaluator{
		calculation: NewTicketCalculationUseCase(calc, resolver),
		zones:       reg,
		graph:       g,
	}
}

// Execute は通常モードとして与えられた物理経路を評価します。
func (e *TicketSegmentEvaluator) Execute(path []int) (*CalculationResult, []int, error) {
	return e.calculation.Execute(path)
}

// SetSplitCorrector は自動検索の各券に使う最安モードの補正器を設定する。
func (e *TicketSegmentEvaluator) SetSplitCorrector(corrector PathCorrector, extensions *RouteExtensionMatcher) {
	e.splitCorrector = automaticSplitCorrector(corrector)
	e.splitExtensions = extensions
}

// ExecuteForSplit は分割なしを含む各区間で、実乗経路を保持したまま最安の券面を選ぶ。
// 延長候補そのものは通常モードで評価し、延長探索の再帰を防ぐ。
func (e *TicketSegmentEvaluator) ExecuteForSplit(path []int) (*CalculationResult, []int, error) {
	if e.splitCorrector == nil {
		return e.ExecuteWithMode(path, "normal")
	}
	var best *CalculationResult
	selected, err := SelectCheapestPathWithRouteExtensions(append([]int(nil), path...), e.graph, e.splitCorrector, e.splitExtensions, e.zones, func(candidate []int) (int, error) {
		if err := validateTicketOverlapForEdition(candidate, e.graph, e.edition2028); err != nil {
			return 0, err
		}
		res, _, err := e.ExecuteWithMode(candidate, "normal")
		if err != nil {
			return 0, err
		}
		if best == nil || res.TotalAmount() < best.TotalAmount() {
			best = res
		}
		return res.TotalAmount(), nil
	})
	if err != nil {
		return nil, nil, err
	}
	if best != nil {
		return best, best.FinalPath, nil
	}
	// 近郊区間内など、延長候補の比較を経ずに補正経路が確定した場合。
	if err := validateTicketOverlapForEdition(selected, e.graph, e.edition2028); err != nil {
		return nil, nil, err
	}
	return e.ExecuteWithMode(selected, "normal")
}

// ExecuteWithMode は通常または補正禁止の運賃評価モードで経路を評価します。
// 経路補正用のcheapestはNormalizeFareEvaluationModeでnormalへ変換されます。
func (e *TicketSegmentEvaluator) ExecuteWithMode(path []int, mode string) (*CalculationResult, []int, error) {
	return e.ExecuteWithOptions(path, mode, SingleStationOptions{})
}

func (e *TicketSegmentEvaluator) ExecuteWithOptions(path []int, mode string, options SingleStationOptions) (*CalculationResult, []int, error) {
	return e.calculation.ExecuteWithMode(path, mode, options)
}

// NormalizeFareEvaluationMode は、経路補正モードを運賃評価モードへ変換します。
// cheapest は経路補正で最安候補を選ぶためのモードであり、運賃評価では
// normal と同じ特例適用を使います。
func NormalizeFareEvaluationMode(mode string) string {
	if mode == "uncorrect" {
		return "uncorrect"
	}
	return "normal"
}
