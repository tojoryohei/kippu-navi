package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"

	"sync"
)

// ticketCandidateDetour は乗車券1枚の候補を求める際の最小迂回許容距離です。
// 穂積→高蔵寺では、美濃太田・多治見経由が最短の名古屋経由より擬制キロで7.5 km長く、通し運賃が安くなります。
const ticketCandidateDetour domain.DeciKilo = 75

// TicketSplitSegment は分割された個々の区間とその運賃計算結果を保持します。
type TicketSplitSegment struct {
	SourcePath     []int // 延長・補正前の乗車券経路（近郊区間判定用）
	Path           []int
	Result         *CalculationResult
	StartStationID int
	EndStationID   int
}

// SearchOptimalSplit は乗車券の最適分割を探索するユースケースです。
type SearchOptimalSplit struct {
	graph      graph.Graph
	evaluator  *TicketSegmentEvaluator
	zones      *graphio.SpecialZoneRegistry
	fares      []int32
	useBounds  bool
	detours    *Rule69Detours
	sections   map[int][]sectionStop
	initFloor  sync.Once
	floor      *ticketFloor
	floorErr   error
	initRoutes sync.Once
	routes     *graph.TicketRoutes
	waypoints  []waypointIndex
}

// NewSearchOptimalSplit は新しい SearchOptimalSplit を作成します。
func NewSearchOptimalSplit(
	g graph.Graph,
	evaluator *TicketSegmentEvaluator,
	zones *graphio.SpecialZoneRegistry,
) *SearchOptimalSplit {
	return &SearchOptimalSplit{
		graph:     g,
		detours:   NewRule69Detours(g),
		sections:  indexTicketSections(g),
		zones:     zones,
		evaluator: evaluator,
	}
}

// SetPrecomputedFares は事前計算された運賃データを設定します。
func (u *SearchOptimalSplit) SetPrecomputedFares(fares []int32) {
	u.fares = fares
}

// Execute は指定された区間における乗車券の最適な分割パターンを探索します。
func (u *SearchOptimalSplit) Execute(startID, endID, maxSections int) ([][]int, error) {
	return u.ExecuteWithOptions(startID, endID, maxSections, nil)
}

// ExecuteWithOptions は分割禁止駅を考慮して、指定された区間の最適分割を探索します。
// lockedStations に含まれる駅は、経路上に存在しても分割境界として使用しません。
// visitorsを指定すると最安金額の確定後に各駅列を通知し、返値には蓄積しません。
// コールバックへ渡す駅列は独立した配列です。省略時は全件を返します。
func (u *SearchOptimalSplit) ExecuteWithOptions(startID, endID, maxSections int, lockedStations []int, visitors ...func([]int)) ([][]int, error) {
	var visitor func([]int)
	if len(visitors) > 0 {
		visitor = visitors[0]
	}
	return u.ExecuteWithProgress(startID, endID, maxSections, lockedStations, nil, visitor)
}

// CalculateUnsplitTicket は分割前の候補経路を最安モードで評価し、最も安い券面と運賃を返します。
func (u *SearchOptimalSplit) CalculateUnsplitTicket(start, end int, calculator *RouteTicketCalculator) (RouteTicketFare, *CalculationResult, error) {
	segments, err := u.candidates().evaluate(start, end, false).result()
	if err != nil {
		return RouteTicketFare{}, nil, err
	}
	seg := segments[0]
	return calculator.present(seg.SourcePath, nil, "cheapest", false, cheapestSuburbanPath(seg.Path, calculator.graph), seg.Result, seg.Path)
}

func (u *SearchOptimalSplit) GetCheapestTicketSegments(start, end int) ([]TicketSplitSegment, error) {
	return u.candidates().evaluate(start, end, true).result()
}

func containsPath(paths [][]int, path []int) bool {
	for _, p := range paths {
		if len(p) != len(path) {
			continue
		}
		match := true
		for i := range p {
			if p[i] != path[i] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
