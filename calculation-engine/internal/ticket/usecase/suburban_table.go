package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"fmt"
	"math"
)

// 入力経路を加える前の補正候補。距離は特例適用前の駅列に沿った0.1km単位、
// 運賃は特例適用後の大人無割引額。0円は都度計算する駅対。
type suburbanFare struct {
	fare, eigyo, gisei uint16
}

type suburbanAreaIndex struct {
	offset   int
	stations []int
	rank     []int // 駅IDから区域内の通番（1始まり）へ
}

// SuburbanTable は年版別・近郊区間別の三角行列。駅対ごとに往復共通の3項目だけを保存する。
type SuburbanTable struct {
	stationCRC, graphCRC uint32
	areas                [domain.SuburbanAreaSendai + 1]suburbanAreaIndex
	values               []suburbanFare
	// 以下はグラフから作る駅別の索引。表には書き出さない。
	local, trainSpecific []int
}

// 路線種別ごとに連結成分を求める。向きは無視し、接続しないことの判定にだけ使う。
func suburbanComponents(g graph.Graph, include func(*domain.Edge) bool) []int {
	group := make([]int, g.NumStations())
	for i := range group {
		group[i] = i
	}
	root := func(i int) int {
		for group[i] != i {
			group[i] = group[group[i]]
			i = group[i]
		}
		return i
	}
	for id := range group {
		edges := g.GetEdges(id)
		for i := range edges {
			if include(&edges[i].Edge) {
				group[root(id)] = root(edges[i].ToID)
			}
		}
	}
	for i := range group {
		group[i] = root(i)
	}
	return group
}

func newSuburbanTable(full graph.Graph) *SuburbanTable {
	g := physicalGraphForExtensions(full)
	t := &SuburbanTable{
		local: suburbanComponents(g, func(e *domain.Edge) bool {
			return e.SuburbanArea != domain.SuburbanAreaNone && e.IsLocal && e.Company != domain.Other
		}),
		trainSpecific: suburbanComponents(g, func(e *domain.Edge) bool { return e.IsTrainSpecificSection }),
	}
	for id := 0; id < g.NumStations(); id++ {
		for _, edge := range g.GetEdges(id) {
			if edge.SuburbanArea == domain.SuburbanAreaNone || int(edge.SuburbanArea) >= len(t.areas) {
				continue
			}
			a := &t.areas[edge.SuburbanArea]
			if a.rank == nil {
				a.rank = make([]int, g.NumStations())
			}
			if a.rank[id] == 0 {
				a.stations = append(a.stations, id)
				a.rank[id] = len(a.stations)
			}
		}
	}
	count := 0
	for i := range t.areas {
		a := &t.areas[i]
		a.offset = count
		n := len(a.stations)
		count += n * (n - 1) / 2
	}
	t.values = make([]suburbanFare, count)
	t.stationCRC = t.stationChecksum(g)
	t.graphCRC = suburbanGraphChecksum(full, g)
	return t
}

func (a *suburbanAreaIndex) index(i, j int) int {
	// 上三角を発駅ごとに詰める。i,j は0始まりで i < j。
	return a.offset + i*(2*len(a.stations)-i-1)/2 + j - i - 1
}

func (t *SuburbanTable) lookup(area domain.SuburbanAreaID, from, to int) suburbanFare {
	if t == nil || int(area) >= len(t.areas) || from == to {
		return suburbanFare{}
	}
	a := &t.areas[area]
	if uint(from) >= uint(len(a.rank)) || uint(to) >= uint(len(a.rank)) {
		return suburbanFare{}
	}
	i, j := a.rank[from]-1, a.rank[to]-1
	if i < 0 || j < 0 {
		return suburbanFare{}
	}
	return t.values[a.index(min(i, j), max(i, j))]
}

// 地方交通線だけの経路と電車特定区間だけの経路を、駅の連結成分から調べる。
// どちらも成立しなければ、表の距離は最短擬制キロ経路のものと確定する。
// 収録済みの駅対に対してのみ呼ぶ。
func (t *SuburbanTable) onlyGiseiCandidate(from, to int) bool {
	return t.local[from] != t.local[to] && t.trainSpecific[from] != t.trainSpecific[to]
}

// BuildSuburbanTable は両方向を独立に計算し、往復で一致した数値だけを共有する。
func (s *SuburbanAreaCorrector) BuildSuburbanTable(g *graph.RailwayGraph) (*SuburbanTable, error) {
	if s.fareEval == nil {
		return nil, fmt.Errorf("近郊区間の運賃評価器が未設定です")
	}
	t := newSuburbanTable(g)
	for area, a := range t.areas {
		for i, from := range a.stations {
			for j, to := range a.stations {
				if i == j {
					continue
				}
				value, err := s.fixedFare(g, domain.SuburbanAreaID(area), from, to)
				if err != nil {
					return nil, fmt.Errorf("%s→%s: %w", g.GetName(from), g.GetName(to), err)
				}
				idx := a.index(min(i, j), max(i, j))
				if i < j {
					t.values[idx] = value
				} else if t.values[idx] != value {
					return nil, fmt.Errorf("近郊区間の往復不一致 %s→%s: %v / %v", g.GetName(from), g.GetName(to), value, t.values[idx])
				}
			}
		}
	}
	return t, nil
}

func (s *SuburbanAreaCorrector) fixedFare(g *graph.RailwayGraph, area domain.SuburbanAreaID, from, to int) (suburbanFare, error) {
	if domain.IsKitaSenjuAyasePath([]int{from, to}, g.GetName) {
		return suburbanFare{}, nil
	}
	// 区域内で到達できない組は、電車特定区間を通る経路があっても都度計算する。
	if _, err := g.FindShortestPathGiseiSuburban(from, to, area); err != nil {
		return suburbanFare{}, nil
	}
	candidates := s.fixedSuburbanCandidates(g, area, from, to)
	if len(candidates) == 0 {
		return suburbanFare{}, nil
	}
	chosen := s.selectCheapestCandidate(candidates, g)
	amount, err := s.fareEval(chosen)
	if err != nil {
		return suburbanFare{}, err
	}
	k, e, ok := suburbanPathDistances(chosen, g)
	if !ok || amount <= 0 || amount > math.MaxUint16 || k <= 0 || k > math.MaxUint16 || e <= 0 || e > math.MaxUint16 {
		return suburbanFare{}, fmt.Errorf("近郊区間の運賃・距離が範囲外: %d %d %d", amount, k, e)
	}
	return suburbanFare{uint16(amount), uint16(e), uint16(k)}, nil
}

// SetSuburbanTable は検索開始前に補正器と中心駅の距離判定に同じ表を設定する。
func (e *TicketSegmentEvaluator) SetSuburbanTable(s *SuburbanAreaCorrector, t *SuburbanTable) {
	s.table = t
	e.calculation.resolver.applier.suburban = t
}
