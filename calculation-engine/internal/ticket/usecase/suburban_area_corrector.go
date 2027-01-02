package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"fmt"
	"slices"
)

// SuburbanAreaCorrector は大都市近郊区間内完結の場合に、最安経路へ補正する機能を提供します。
// fareEval には、特例適用後の運賃を返す評価関数を指定します。
type SuburbanAreaCorrector struct {
	fareEval    func(path []int) (int, error)
	edition2028 bool
	table       *SuburbanTable
}

type suburbanJRSegment struct {
	startIndex int
	endIndex   int
}

func NewSuburbanAreaCorrector(fareEval func(path []int) (int, error)) *SuburbanAreaCorrector {
	return &SuburbanAreaCorrector{fareEval: fareEval}
}

func New2028SuburbanAreaCorrector(fareEval func(path []int) (int, error)) *SuburbanAreaCorrector {
	return &SuburbanAreaCorrector{fareEval: fareEval, edition2028: true}
}

func (s *SuburbanAreaCorrector) Correct(path []int, g graph.Graph) ([]int, error) {
	return s.correct(path, g, false)
}

func (s *SuburbanAreaCorrector) correct(path []int, g graph.Graph, overlapChecked bool) ([]int, error) {
	if len(path) < 2 {
		return path, nil
	}

	// 私鉄区間を境界としてJR区間を個別に候補化し、各区間で最安の候補を選んで結合する。
	jrArea, segments, ok := collectSuburbanJRSegments(path, g)
	if !ok || jrArea == domain.SuburbanAreaNone || len(segments) == 0 {
		return path, nil
	}
	// 最安経路への置換で、入力経路の折り返しが消える前に検査する。
	if !overlapChecked {
		if err := validateTicketOverlapForEdition(path, g, s.edition2028); err != nil {
			return nil, err
		}
	}
	if path[0] == path[len(path)-1] {
		return nil, domain.ErrRequestedSection
	}

	selectedCandidates := make([][]int, len(segments))
	for i, segment := range segments {
		original := path[segment.startIndex : segment.endIndex+1]
		if selected := s.selectFromTable(original, jrArea, g); selected != nil {
			selectedCandidates[i] = selected
			continue
		}
		candidates := s.segmentCandidates(path, segment, jrArea, g)
		selectedCandidates[i] = candidates[0]
		if s.fareEval != nil {
			selectedCandidates[i] = s.selectCheapestCandidate(candidates, g)
		}
	}
	// 全体が一つのJR区間なら、元経路との結合は不要。
	if len(segments) == 1 && segments[0].startIndex == 0 && segments[0].endIndex == len(path)-1 {
		return selectedCandidates[0], nil
	}
	return combineSuburbanCandidates(path, segments, selectedCandidates), nil
}

func (s *SuburbanAreaCorrector) selectCheapestCandidate(candidates [][]int, g graph.Graph) []int {
	bestCandidate := candidates[0]
	bestFare := 0
	foundFare := false
	for _, candidate := range candidates {
		fare, err := s.fareEval(candidate)
		if err != nil {
			continue
		}
		// 入力経路を先に評価し、運賃・擬制キロ・営業キロが同じなら維持する。
		if !foundFare || fare < bestFare || (fare == bestFare && shorterSuburbanPath(candidate, bestCandidate, g)) {
			bestCandidate = candidate
			bestFare = fare
			foundFare = true
		}
	}
	return bestCandidate
}

func suburbanPathDistances(path []int, g graph.Graph) (gisei, eigyo domain.DeciKilo, ok bool) {
	for i := 0; i+1 < len(path); i++ {
		edge := edgeForPathStep(path, i, g)
		if edge == nil {
			return 0, 0, false
		}
		gisei += edge.GiseiKilo
		eigyo += edge.EigyoKilo
	}
	return gisei, eigyo, true
}

func shorterSuburbanPath(candidate, best []int, g graph.Graph) bool {
	cg, ce, ok := suburbanPathDistances(candidate, g)
	if !ok {
		return false
	}
	bg, be, ok := suburbanPathDistances(best, g)
	return ok && (cg < bg || (cg == bg && ce < be))
}

func collectSuburbanJRSegments(path []int, g graph.Graph) (domain.SuburbanAreaID, []suburbanJRSegment, bool) {
	var jrArea domain.SuburbanAreaID
	segments := make([]suburbanJRSegment, 0)
	currentStart := -1

	for i := 0; i < len(path)-1; i++ {
		edge := edgeForPathStep(path, i, g)
		if edge == nil {
			return domain.SuburbanAreaNone, nil, false
		}

		if edge.Company == domain.Other {
			if currentStart >= 0 {
				segments = append(segments, suburbanJRSegment{startIndex: currentStart, endIndex: i})
				currentStart = -1
			}
			continue
		}

		if edge.SuburbanArea == domain.SuburbanAreaNone {
			return domain.SuburbanAreaNone, nil, false
		}
		if jrArea == domain.SuburbanAreaNone {
			jrArea = edge.SuburbanArea
		} else if jrArea != edge.SuburbanArea {
			return domain.SuburbanAreaNone, nil, false
		}
		if currentStart < 0 {
			currentStart = i
		}
	}

	if currentStart >= 0 {
		segments = append(segments, suburbanJRSegment{startIndex: currentStart, endIndex: len(path) - 1})
	}
	return jrArea, segments, true
}

// pureJRSuburbanArea は、経路全体が同一の近郊区間に属する連続したJR区間かを判定します。
// 私鉄を含む経路は、区間ごとの候補補正と最終的な運賃計算で扱いが異なるため、
// ここでは経路全体が一つのJR区間である場合だけ成功とします。
func pureJRSuburbanArea(path []int, g graph.Graph) (domain.SuburbanAreaID, bool) {
	if g == nil {
		return domain.SuburbanAreaNone, false
	}
	if _, supportsSuburban := g.(interface {
		FindShortestPathGiseiSuburban(int, int, domain.SuburbanAreaID) (*graph.PathResult, error)
	}); !supportsSuburban {
		return domain.SuburbanAreaNone, false
	}
	area, segments, ok := collectSuburbanJRSegments(path, g)
	if !ok || area == domain.SuburbanAreaNone || len(segments) != 1 {
		return domain.SuburbanAreaNone, false
	}
	segment := segments[0]
	if segment.startIndex != 0 || segment.endIndex != len(path)-1 {
		return domain.SuburbanAreaNone, false
	}
	return area, true
}

// 返す辺は読み取り専用。綾瀬発着で会社を読み替えるときだけ複製する。
func edgeForPathStep(path []int, index int, g graph.Graph) *domain.Edge {
	if index < 0 || index+1 >= len(path) {
		return nil
	}

	var edge *domain.Edge
	edges := g.GetEdges(path[index])
	for i := range edges {
		e := &edges[i]
		if e.ToID != path[index+1] {
			continue
		}
		if edge == nil || (edge.SuburbanArea == domain.SuburbanAreaNone && e.SuburbanArea != domain.SuburbanAreaNone) {
			// 近郊区間に属するエッジを優先して選択する（新幹線と在来線が並行している場合など）
			edge = &e.Edge
		}
	}
	if edge != nil && (index == 0 || index == len(path)-2) && index == ayaseMetroEdge(path, g) {
		metro := *edge
		metro.Company = domain.Other
		return &metro
	}
	return edge
}

func (s *SuburbanAreaCorrector) fixedSuburbanCandidates(g graph.Graph, area domain.SuburbanAreaID, from, to int) [][]int {
	candidates := make([][]int, 0, 3)
	appendCandidate := func(p []int) {
		for _, other := range candidates {
			if slices.Equal(other, p) {
				return
			}
		}
		if len(p) > 0 {
			candidates = append(candidates, p)
		}
	}
	if result, err := s.findShortestPathGisei(from, to, area, g); err == nil {
		appendCandidate(result.StationIDs)
	}
	if result, err := s.findShortestPathEigyoLocal(from, to, area, g); err == nil {
		appendCandidate(result.StationIDs)
	}
	if result, err := s.findShortestPathEigyoTrainSpecific(from, to, g); err == nil {
		appendCandidate(result.StationIDs)
	}
	return candidates
}

func (s *SuburbanAreaCorrector) segmentCandidates(path []int, segment suburbanJRSegment, jrArea domain.SuburbanAreaID, g graph.Graph) [][]int {
	original := path[segment.startIndex : segment.endIndex+1]
	fixed := s.fixedSuburbanCandidates(g, jrArea, original[0], original[len(original)-1])
	// 北千住〜綾瀬の単独区間は、迂回経路に戻さず補正後の発売判定に委ねる。
	if len(original) == len(path) && len(fixed) > 0 && domain.IsKitaSenjuAyasePath(fixed[0], g.GetName) {
		return fixed[:1]
	}
	candidates := make([][]int, 0, 4)
	if s.fareEval != nil || len(fixed) == 0 {
		candidates = append(candidates, slices.Clone(original))
	}
	for _, candidate := range fixed {
		if s.fareEval == nil || !slices.Equal(original, candidate) {
			candidates = append(candidates, slices.Clone(candidate))
		}
	}
	return candidates
}

// 入力経路は駅対ごとの表には含まれない。運賃・擬制キロ・営業キロが
// すべて同じ場合も、入力経路を優先する。
func (s *SuburbanAreaCorrector) selectFromTable(original []int, area domain.SuburbanAreaID, g graph.Graph) []int {
	if s.table == nil || s.fareEval == nil {
		return nil
	}
	from, to := original[0], original[len(original)-1]
	entry := s.table.lookup(area, from, to)
	if entry.fare == 0 {
		return nil
	}
	// 候補が最短擬制キロ経路だけなら、駅列が同じ入力の運賃を再計算しない。
	var shortest []int
	if s.table.onlyGiseiCandidate(from, to) {
		result, err := s.findShortestPathGisei(from, to, area, g)
		if err != nil {
			return nil
		}
		shortest = result.StationIDs
		if slices.Equal(original, shortest) {
			return shortest
		}
	}
	amount, err := s.fareEval(original)
	if err == nil {
		if amount < int(entry.fare) {
			return slices.Clone(original)
		}
		if amount == int(entry.fare) {
			k, e, ok := suburbanPathDistances(original, g)
			if !ok {
				return nil
			}
			if k < domain.DeciKilo(entry.gisei) || k == domain.DeciKilo(entry.gisei) && e <= domain.DeciKilo(entry.eigyo) {
				return slices.Clone(original)
			}
		}
	}
	if shortest != nil {
		return shortest
	}
	// 表の営業キロと擬制キロの両方に一致する候補が一つなら、再評価は不要。
	// 同距離の別経路があるときだけ、従来の順序で運賃を比較する。
	candidates := s.fixedSuburbanCandidates(g, area, from, to)
	if len(candidates) == 1 {
		return candidates[0]
	}
	var match []int
	for _, candidate := range candidates {
		k, e, ok := suburbanPathDistances(candidate, g)
		if !ok || k != domain.DeciKilo(entry.gisei) || e != domain.DeciKilo(entry.eigyo) {
			continue
		}
		if match != nil {
			return s.selectCheapestCandidate(candidates, g)
		}
		match = candidate
	}
	return match
}

func combineSuburbanCandidates(path []int, segments []suburbanJRSegment, selected [][]int) []int {
	combined := make([]int, 0, len(path))
	lastEnd := -1
	for i, segment := range segments {
		if lastEnd < 0 {
			combined = appendPathWithoutDuplicate(combined, path[:segment.startIndex])
		} else {
			combined = appendPathWithoutDuplicate(combined, path[lastEnd:segment.startIndex])
		}
		combined = appendPathWithoutDuplicate(combined, selected[i])
		lastEnd = segment.endIndex
	}
	if lastEnd >= 0 {
		combined = appendPathWithoutDuplicate(combined, path[lastEnd:])
	}
	return combined
}

func appendPathWithoutDuplicate(path, addition []int) []int {
	if len(addition) == 0 {
		return path
	}
	start := 0
	if len(path) > 0 && path[len(path)-1] == addition[0] {
		start = 1
	}
	return append(path, addition[start:]...)
}

func (s *SuburbanAreaCorrector) findShortestPathGisei(startID, endID int, jrArea domain.SuburbanAreaID, g graph.Graph) (*graph.PathResult, error) {
	if f, ok := g.(interface {
		FindShortestPathGiseiSuburban(int, int, domain.SuburbanAreaID) (*graph.PathResult, error)
	}); ok {
		return f.FindShortestPathGiseiSuburban(startID, endID, jrArea)
	}
	return nil, fmt.Errorf("グラフがFindShortestPathGiseiSuburbanに対応していません")
}

func (s *SuburbanAreaCorrector) findShortestPathEigyoLocal(startID, endID int, jrArea domain.SuburbanAreaID, g graph.Graph) (*graph.PathResult, error) {
	if f, ok := g.(interface {
		FindShortestPathEigyoLocalSuburban(int, int, domain.SuburbanAreaID) (*graph.PathResult, error)
	}); ok {
		return f.FindShortestPathEigyoLocalSuburban(startID, endID, jrArea)
	}
	return nil, fmt.Errorf("グラフがFindShortestPathEigyoLocalSuburbanに対応していません")
}

func (s *SuburbanAreaCorrector) findShortestPathEigyoTrainSpecific(startID, endID int, g graph.Graph) (*graph.PathResult, error) {
	if f, ok := g.(interface {
		FindShortestPathEigyoTrainSpecific(int, int) (*graph.PathResult, error)
	}); ok {
		return f.FindShortestPathEigyoTrainSpecific(startID, endID)
	}
	return nil, fmt.Errorf("グラフがFindShortestPathEigyoTrainSpecificに対応していません")
}

// IsSuburbanAreaComplete は与えられた経路が、JRの同一の近郊区間内で完結しているかを判定します。
// 私鉄（連絡会社線）が含まれていても、JR部分が全て同一の近郊区間内であればtrueを返します。
// 旅客営業規則第75条の判定（有効期間1日）に使用されます。
func IsSuburbanAreaComplete(path []int, g graph.Graph) bool {
	if len(path) < 2 {
		return false
	}

	var jrArea domain.SuburbanAreaID = 0
	isValidSuburban := true

	for i := 0; i < len(path)-1; i++ {
		edge := edgeForPathStep(path, i, g)

		if edge == nil {
			continue
		}

		if edge.Company != domain.Other {
			if edge.SuburbanArea == domain.SuburbanAreaNone {
				isValidSuburban = false
				break
			}
			if jrArea == 0 {
				jrArea = edge.SuburbanArea
			} else if jrArea != edge.SuburbanArea {
				isValidSuburban = false
				break
			}
		}
	}

	return isValidSuburban && jrArea != 0
}
