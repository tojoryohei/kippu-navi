package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"container/heap"
	"math"
	"slices"
	"strconv"
)

// from は未評価辺の親状態。実額が判明した状態では -1。
type splitQueueItem struct{ state, cost, from int }

const splitItemBytes = 3 * (strconv.IntSize / 8)

type splitQueue []splitQueueItem

func (q splitQueue) Len() int { return len(q) }
func (q splitQueue) Less(i, j int) bool {
	if q[i].cost == q[j].cost && q[i].state == q[j].state {
		return q[i].from > q[j].from
	}
	if q[i].cost == q[j].cost {
		return q[i].state < q[j].state
	}
	return q[i].cost < q[j].cost
}
func (q splitQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *splitQueue) Push(v any)   { *q = append(*q, v.(splitQueueItem)) }
func (q *splitQueue) Pop() any {
	last := len(*q) - 1
	v := (*q)[last]
	*q = (*q)[:last]
	return v
}

// ExecuteWithProgress は着駅に届いた暫定案を progress に、確定した全案を visitor に渡す。
// より安い金額に切り替わる先頭の案だけ replace が true になる。
func (u *SearchOptimalSplit) ExecuteWithProgress(start, end, maxSections int, locked []int, progress func(path []int, replace bool), visitor func([]int)) ([][]int, error) {
	n := u.graph.NumStations()
	if start < 0 || start >= n || end < 0 || end >= n {
		return nil, domain.ErrStationNotFound
	}
	if start == end {
		return nil, domain.ErrInvalidPath
	}
	if maxSections >= n-1 || maxSections < 0 {
		maxSections = 0
	}
	edges, err := u.splitEdges(end, maxSections > 0)
	if err != nil {
		return nil, err
	}
	return u.runSplit(start, end, maxSections, locked, edges, progress, visitor)
}

func (u *SearchOptimalSplit) runSplit(start, end, maxSections int, locked []int, edges *splitEdges, progress func([]int, bool), visitor func([]int)) ([][]int, error) {
	n := edges.n
	// 正の運賃なので、同じ分割駅に戻る閉路を含む解は最安にならない。
	// 別の乗車券で同じ駅を通過することには制限をかけない。
	// 着駅は直前の状態だけを記録するため、最終枚数の層は不要。
	size := n * max(1, maxSections)
	dist := make([]int, size)
	prev := make([][]int, size)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[start] = 0
	blocked := u.blockedSplitStations(start, end, locked)
	q := splitQueue{{start, 0, -1}}
	best := math.MaxInt
	var goals []int
	var emit func(int, []int, func([]int))
	emit = func(state int, rev []int, visit func([]int)) {
		rev = append(rev, state%n)
		if state == start {
			p := slices.Clone(rev)
			slices.Reverse(p)
			visit(p)
			return
		}
		for _, parent := range prev[state] {
			emit(parent, rev, visit)
		}
	}

	// 保留辺は実額の状態と別のヒープに入れ、上限を超えた分は即時に評価する。
	var pending splitQueue
	maxPending := edges.pendingBytes / splitItemBytes
	record := func(parent, next, total int) {
		if total < dist[next] {
			dist[next] = total
			prev[next] = prev[next][:0]
			heap.Push(&q, splitQueueItem{next, total, -1})
		}
		prev[next] = append(prev[next], parent)
	}
	relax := func(parent, next, tail int) {
		fare, ok := edges.fare(parent%n, next%n)
		if !ok || fare > best-dist[parent] {
			return
		}
		total := dist[parent] + fare
		if total > dist[next] || tail > best-total {
			return
		}
		record(parent, next, total)
	}
	for len(q) > 0 || len(pending) > 0 {
		// 同額なら保留辺を先に実額評価する。子を展開する前に全ての親を揃える。
		if len(pending) > 0 && (len(q) == 0 || pending[0].cost <= q[0].cost) {
			edge := heap.Pop(&pending).(splitQueueItem)
			if edge.cost > best {
				break
			}
			last := maxSections > 0 && edge.state/n+1 == maxSections
			tail := edges.tail(edge.state%n, last)
			if dist[edge.state] < edge.cost || tail > best-edge.cost {
				continue
			}
			relax(edge.from, edge.state, tail)
			continue
		}
		item := heap.Pop(&q).(splitQueueItem)
		id, paid := item.state, item.cost
		if paid > best {
			break
		}
		if dist[id] != paid || paid == best {
			continue
		}
		a, used := id%n, id/n
		last := maxSections > 0 && used+1 >= maxSections
		if edges.tail(a, last) > best-paid {
			continue
		}
		if edges.bounds != nil && len(prev[id]) > 1 {
			// 実額の判明順に依存せず、表参照と同じ順序で列挙する。
			slices.SortFunc(prev[id], func(i, j int) int {
				if dist[i] == dist[j] {
					return i - j
				}
				return dist[i] - dist[j]
			})
		}
		// 直行が高くても、複数枚で改善する候補は残す。
		if edges.bounds == nil || id == start || edges.bounds.direct[a] <= best-paid {
			if fare, ok := edges.fare(a, end); ok && fare <= best-paid {
				replace := paid+fare < best
				if replace {
					best = paid + fare
					goals = goals[:0]
				}
				goals = append(goals, id)
				if progress != nil {
					emit(id, []int{end}, func(p []int) {
						progress(p, replace)
						replace = false
					})
				}
			}
		}
		if last {
			continue
		}
		if id == start && edges.bounds != nil {
			b := edges.bounds
			if b.lower == nil {
				if f, err := u.splitFloor(); err == nil {
					b.lower = f.lower
				} else {
					b.lower = func(_, _, d int) int { return singleFareFloor(d) }
				}
			}
			b.prepare(start, best, maxSections, blocked)
		}
		offset := 0
		if maxSections > 0 {
			offset = (used + 1) * n
		}
		budget := best - paid
		// 表があれば下限の準備も遅延評価も不要。1行を直接走査し、
		// 改善または同額のときだけ、端末と同じ親の記録処理に渡す。
		if edges.table != nil {
			first := a * n
			if first < len(edges.table) {
				for b, v := range edges.table[first:min(first+n, len(edges.table))] {
					if v <= 0 || v == math.MaxInt32 || int(v) > budget || blocked[b] || a == b {
						continue
					}
					if total := paid + int(v); total <= dist[offset+b] {
						record(id, offset+b, total)
					}
				}
			}
			continue
		}
		if edges.bounds != nil {
			edges.bounds.begin(a, budget)
		}
		for b := range n {
			next := offset + b
			if blocked[b] || a == b || dist[next] <= paid {
				continue
			}
			if edges.bounds == nil {
				relax(id, next, 0)
				continue
			}
			tail := edges.tail(b, maxSections > 0 && used+2 == maxSections)
			if tail >= budget {
				continue
			}
			low := edges.bounds.edge(a, b)
			if low > budget-tail || low > dist[next]-paid {
				continue
			}
			if !pending.deferEdge(splitQueueItem{next, paid + low, id}, maxPending) {
				relax(id, next, tail)
			}
		}
	}
	if len(goals) == 0 {
		return nil, domain.ErrNoPathExists
	}
	var results [][]int
	if visitor == nil {
		visitor = func(p []int) { results = append(results, p) }
	}
	for _, id := range goals {
		emit(id, []int{end}, visitor)
	}
	return results, nil
}

func (u *SearchOptimalSplit) blockedSplitStations(start, end int, locked []int) []bool {
	n := u.graph.NumStations()
	blocked := make([]bool, n)
	// 運賃計算用のゾーンや仮想辺しか持たない駅は分割駅にできない。
	if g, ok := u.graph.(*graph.RailwayGraph); ok && g.PhysicalEdgeCounts != nil {
		for id := range n {
			blocked[id] = id >= len(g.PhysicalEdgeCounts) || g.PhysicalEdgeCounts[id] == 0
		}
	}
	for _, id := range locked {
		if id >= 0 && id < n {
			blocked[id] = true
		}
	}
	blocked[start], blocked[end] = true, true
	return blocked
}

// deferEdge は確保容量も含めて保留辺の予算内に収める。
func (q *splitQueue) deferEdge(edge splitQueueItem, limit int) bool {
	if len(*q) >= limit {
		return false
	}
	if len(*q) == cap(*q) {
		buf := make(splitQueue, len(*q), min(limit, max(64, len(*q)*2)))
		copy(buf, *q)
		*q = buf
	}
	heap.Push(q, edge)
	return true
}
