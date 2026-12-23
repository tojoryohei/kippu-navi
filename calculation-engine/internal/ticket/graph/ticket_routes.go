package graph

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"container/heap"
)

// TicketRoutes は物理経路だけの逆向き隣接リストと、会社を除いたときの連結成分を持つ。
// 検索間で共有するのは読み取り専用のデータだけ。
type TicketRoutes struct {
	edges     func(int) []ticketdomain.TicketEdge
	incoming  [][]domain.Edge
	Waypoints []int
	FeeExits  []domain.Edge
	Groups    map[domain.CompanyID][]int
}

var SurchargeCompanies = [...]domain.CompanyID{domain.JRHokkaido, domain.JREast, domain.JRShikoku, domain.JRKyushu}

func NewTicketRoutes(g Graph) *TicketRoutes {
	edges := g.GetEdges
	if railway, ok := g.(*RailwayGraph); ok {
		edges = railway.getSearchEdges
	}
	n := g.NumStations()
	r := &TicketRoutes{edges: edges, incoming: make([][]domain.Edge, n), Groups: make(map[domain.CompanyID][]int)}
	for i := range n {
		for _, e := range edges(i) {
			r.incoming[e.ToID] = append(r.incoming[e.ToID], e.Edge)
		}
	}
	// 会社を完全には避けられない場合も、境界を変えると会社別のキロが変わる。
	for station, incoming := range r.incoming {
		var first domain.CompanyID
		border, fee := false, false
		for _, edge := range incoming {
			fee = fee || edge.IsBarrierFreeSection
			if edge.Company != domain.Other {
				if first != domain.Other && first != edge.Company {
					border = true
				}
				first = edge.Company
			}
		}
		if border {
			r.Waypoints = append(r.Waypoints, station)
		}
		if fee {
			for _, edge := range edges(station) {
				if !edge.IsBarrierFreeSection && edge.Company != domain.Other {
					r.FeeExits = append(r.FeeExits, edge.Edge)
				}
			}
		}
	}
	if id, ok := g.GetID("御殿場"); ok {
		r.Waypoints = append(r.Waypoints, id)
	}
	for _, company := range SurchargeCompanies {
		// 有向辺を含む場合も、非連結なら到達不能という判定に限って使用する。
		group := make([]int, n)
		var q []int
		for i := range n {
			if group[i] != 0 {
				continue
			}
			add := func(v int, c domain.CompanyID) {
				if c != company && group[v] == 0 {
					group[v] = i + 1
					q = append(q, v)
				}
			}
			add(i, domain.Other)
			for j := 0; j < len(q); j++ {
				for _, e := range r.incoming[q[j]] {
					add(e.FromID, e.Company)
				}
				for _, e := range edges(q[j]) {
					add(e.ToID, e.Company)
				}
			}
			q = q[:0]
		}
		r.Groups[company] = group
	}
	return r
}

// PhysicalEdges は逆向き探索と同じ範囲の辺を順方向に返す。
func (r *TicketRoutes) PhysicalEdges(id int) []ticketdomain.TicketEdge {
	return r.edges(id)
}

// DestinationTree は着駅に向かう最短経路木。Next は次駅ID+1（0は経路なし）。
type DestinationTree struct {
	Distance []domain.DeciKilo
	Next     []int32
}

type TreeScratch struct {
	queue    priorityQueue
	nodes    []node
	distance []domain.DeciKilo
}

// To は同じ着駅を持つ全区間で共有できる最短経路木を作る。Other は除外なし。
func (r *TicketRoutes) To(end int, exclude domain.CompanyID, eigyo bool, scratch *TreeScratch, inside func(int) bool) DestinationTree {
	n := len(r.incoming)
	// 上限判定に使うのは会社制限なしの擬制キロだけ。それ以外の距離配列は作業用。
	keepDistance := exclude == domain.Other && !eigyo
	if len(scratch.distance) < n {
		scratch.distance = make([]domain.DeciKilo, n)
	}
	tree := DestinationTree{Distance: scratch.distance[:n], Next: make([]int32, n)}
	if keepDistance {
		tree.Distance = make([]domain.DeciKilo, n)
	}
	for i := range tree.Distance {
		tree.Distance[i] = -1
	}
	if len(scratch.nodes) < n {
		scratch.nodes = make([]node, n)
	}
	q := &scratch.queue
	update := func(v int, d domain.DeciKilo) {
		tree.Distance[v] = d
		item := &scratch.nodes[v]
		item.stationID = v
		item.cost = d
		if item.index >= 0 && item.index < len(*q) && (*q)[item.index] == item {
			heap.Fix(q, item.index)
		} else {
			heap.Push(q, item)
		}
	}
	update(end, 0)
	for q.Len() > 0 {
		u := heap.Pop(q).(*node)
		for _, e := range r.incoming[u.stationID] {
			if (exclude != domain.Other && e.Company == exclude) || (inside != nil && !inside(e.FromID)) {
				continue
			}
			step := e.GiseiKilo
			if eigyo {
				step = e.EigyoKilo
			}
			d := u.cost + step
			v := e.FromID
			if tree.Distance[v] < 0 || d < tree.Distance[v] {
				tree.Next[v] = int32(u.stationID + 1)
				update(v, d)
			}
		}
	}
	if !keepDistance {
		tree.Distance = nil
	}
	return tree
}
