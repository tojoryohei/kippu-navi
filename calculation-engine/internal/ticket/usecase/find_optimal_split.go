package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"fmt"
)

// EvaluationResult は、運賃計算結果を抽象化するインターフェースです。
type EvaluationResult interface {
	TotalAmount() int
}

// RouteEvaluator は、指定された経路に対する運賃計算を行うインターフェースです。
type RouteEvaluator[T EvaluationResult] interface {
	Execute(path []int, months int) (T, error)
}

// TicketCalculationUseCase はResolverが選んだ候補を運賃計算器で評価します。
// 特例の判定や補正の順番はSpecialFareRuleResolverに委譲します。
type TicketCalculationUseCase struct {
	calc     *CalculateAmount
	resolver *SpecialFareRuleResolver
}

func NewTicketCalculationUseCase(calc *CalculateAmount, resolver *SpecialFareRuleResolver) *TicketCalculationUseCase {
	return &TicketCalculationUseCase{calc: calc, resolver: resolver}
}

func (u *TicketCalculationUseCase) Execute(path []int, months int) (*CalculationResult, []int, error) {
	return u.ExecuteWithMode(path, months, "normal")
}

func (u *TicketCalculationUseCase) ExecuteWithMode(path []int, months int, mode string, options ...SingleStationOptions) (*CalculationResult, []int, error) {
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
		if candidate.CheckThreshold && res.TotalEigyoKilo <= candidate.ThresholdKilo {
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
// ※ months は定期券とのインターフェース互換用であり、乗車券では無視されます。
func (e *TicketSegmentEvaluator) Execute(path []int, months int) (*CalculationResult, []int, error) {
	return e.calculation.Execute(path, months)
}

// SetSplitCorrector は自動検索の各券に使う最安モードの補正器を設定する。
func (e *TicketSegmentEvaluator) SetSplitCorrector(corrector PathCorrector, extensions *RouteExtensionMatcher) {
	e.splitCorrector = cheapestPathCorrector(corrector)
	e.splitExtensions = extensions
}

// ExecuteForSplit は分割なしを含む各区間で、実乗経路を保持したまま最安の券面を選ぶ。
// 延長候補そのものは通常モードで評価し、延長探索の再帰を防ぐ。
func (e *TicketSegmentEvaluator) ExecuteForSplit(path []int, months int) (*CalculationResult, []int, error) {
	if e.splitCorrector == nil {
		return e.ExecuteWithMode(path, months, "normal")
	}
	var best *CalculationResult
	selected, err := SelectCheapestPathWithRouteExtensions(append([]int(nil), path...), e.graph, e.splitCorrector, e.splitExtensions, e.zones, func(candidate []int) (int, error) {
		if err := validateTicketOverlapForEdition(candidate, e.graph, e.edition2028); err != nil {
			return 0, err
		}
		res, _, err := e.ExecuteWithMode(candidate, months, "normal")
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
	return e.ExecuteWithMode(selected, months, "normal")
}

// ExecuteWithMode は通常または補正禁止の運賃評価モードで経路を評価します。
// 経路補正用のcheapestはNormalizeFareEvaluationModeでnormalへ変換されます。
func (e *TicketSegmentEvaluator) ExecuteWithMode(path []int, months int, mode string) (*CalculationResult, []int, error) {
	return e.ExecuteWithOptions(path, months, mode, SingleStationOptions{})
}

func (e *TicketSegmentEvaluator) ExecuteWithOptions(path []int, months int, mode string, options SingleStationOptions) (*CalculationResult, []int, error) {
	return e.calculation.ExecuteWithMode(path, months, mode, options)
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

// EvaluatedSegment は、評価済みの区間の経路と結果を保持します。
type EvaluatedSegment[T EvaluationResult] struct {
	StationIDs []int
	Result     T
}

// OptimizedPath は、オプティマイザが算出した1つの経路分割パターンを保持します。
type OptimizedPath[T EvaluationResult] struct {
	TotalAmount int
	Segments    []EvaluatedSegment[T]
}

// SplitOptimizer は経路の最適分割を行うアルゴリズムのインターフェースです。
type SplitOptimizer[T EvaluationResult] interface {
	Optimize(path []int, months int, locked []bool, maxSections int) ([]OptimizedPath[T], error)
}

// SplitSegment は分割された個々の区間とその運賃計算結果を保持します。
type SplitSegment struct {
	Path           []int
	Result         *CalculationResult
	StartStationID int // 本来の利用区間の発駅ID
	EndStationID   int // 本来の利用区間の着駅ID
}

// SplitResult は最適な分割結果とその内訳を保持します。
type SplitResult struct {
	TotalAmount int
	Segments    []SplitSegment
}

// FindOptimalSplit は経路から分割乗車券の最安パターンを見つけるユースケースです。
type FindOptimalSplit struct {
	optimizer SplitOptimizer[*CalculationResult]
}

// NewFindOptimalSplit は新しい FindOptimalSplit を作成します。
func NewFindOptimalSplit(opt SplitOptimizer[*CalculationResult]) *FindOptimalSplit {
	return &FindOptimalSplit{
		optimizer: opt,
	}
}

// Execute は指定された経路の全分割パターンを評価し、最安となる分割結果をすべて返します。
func (u *FindOptimalSplit) Execute(path []int, locked []bool, maxSections int) ([]SplitResult, error) {
	if len(path) < 2 {
		return nil, fmt.Errorf("findOptimalSplit: 経路には少なくとも2つの駅が必要です")
	}
	if len(locked) != len(path) {
		return nil, fmt.Errorf("findOptimalSplit: locked の長さが経路の長さと一致しません")
	}

	// months は乗車券では不要なため0を渡す
	optPaths, err := u.optimizer.Optimize(path, 0, locked, maxSections)
	if err != nil {
		return nil, err
	}

	var results []SplitResult
	for _, optPath := range optPaths {
		segs := make([]SplitSegment, len(optPath.Segments))
		for i, evalSeg := range optPath.Segments {
			segs[i] = SplitSegment{
				Path:           evalSeg.StationIDs,
				Result:         evalSeg.Result,
				StartStationID: evalSeg.StationIDs[0],
				EndStationID:   evalSeg.StationIDs[len(evalSeg.StationIDs)-1],
			}
		}
		results = append(results, SplitResult{
			TotalAmount: optPath.TotalAmount,
			Segments:    segs,
		})
	}

	return results, nil
}
