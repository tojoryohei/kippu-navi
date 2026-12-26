package usecase

import (
	"calculation-engine/internal/ticket/graph"
	"math"
	"slices"
)

const splitMatrixBytes = 16 << 20

// splitBounds は1回の検索内だけで共有する。直行1枚の下限と分割後の下限は別物。
type splitBounds struct {
	routes            *graph.TicketRoutes
	lower             func(a, b, d int) int
	scratch           graph.DistanceScratch
	end               int
	direct, remaining []int
	matrixBytes       int
	matrix            []uint16
	index             []int
	width             int
	from              []int
}

func newSplitBounds(routes *graph.TicketRoutes, end int, lower func(a, b, d int) int) *splitBounds {
	return &splitBounds{routes: routes, end: end, lower: lower, matrixBytes: splitMatrixBytes}
}

// prepare は通し券を通知した後に一度実行する。D(d) >= d（0.1km単位）なので
// 暫定最安額を超える距離を含む案は、分割の仕方によらず最安にならない。
func (s *splitBounds) prepare(start, best, maxSections int, blocked []bool) {
	n := len(blocked)
	s.direct = make([]int, n)
	s.remaining = make([]int, n)
	for i, d := range s.routes.GiseiDistances(s.end, best, true, &s.scratch) {
		s.direct[i] = s.lower(i, s.end, d)
		s.remaining[i] = fareFloor(d)
	}
	if maxSections == 2 || best == math.MaxInt {
		return
	}
	// 中間の分割駅だけを絞る。物理グラフからは禁止駅を除かない。
	ids := []int{s.end}
	for i, d := range s.routes.GiseiDistances(start, best, false, &s.scratch) {
		if !blocked[i] && d >= 0 && s.remaining[i] <= best-fareFloor(d) {
			ids = append(ids, i)
		}
	}
	s.reverse(ids, start, best)
}

// 着駅側から1駅ずつ確定し、必ず乗車方向の L(a,b) で a を緩和する。
// 枚数制限を外した下限なので、残りが複数枚でも安全に使える。
func (s *splitBounds) reverse(ids []int, start, best int) {
	n := len(s.direct)
	for i := range s.remaining {
		s.remaining[i] = math.MaxInt
	}
	s.remaining[s.end] = 0
	// 行が乗車駅（発駅を含む）、列が降車駅（発駅を除く）。
	k := len(ids)
	if k <= s.matrixBytes/2/(k+1) {
		s.width = k
		s.matrix = make([]uint16, (k+1)*k)
		s.index = make([]int, n)
		for i, id := range ids {
			s.index[id] = i
		}
		s.index[start] = k
	}
	pending := slices.Clone(ids)
	for len(pending) > 0 {
		idx := -1
		for i, id := range pending {
			if s.remaining[id] <= best && (idx < 0 || s.remaining[id] < s.remaining[pending[idx]]) {
				idx = i
			}
		}
		if idx < 0 {
			break
		}
		b := pending[idx]
		pending[idx] = pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		// 行列を持てないときはこの列だけで緩和し、前向き探索時に距離を再計算する。
		var ds []int
		if b != s.end {
			ds = s.routes.GiseiDistances(b, best, true, &s.scratch)
			if s.matrix != nil {
				for _, a := range ids {
					s.store(a, b, s.lower(a, b, ds[a]))
				}
				s.store(start, b, s.lower(start, b, ds[start]))
			}
		}
		for _, a := range pending {
			var cost int
			switch {
			case b == s.end:
				cost = s.direct[a]
			case s.matrix != nil:
				cost = s.matrixCost(a, b)
			default:
				cost = s.lower(a, b, ds[a])
			}
			if cost <= best-s.remaining[b] {
				s.remaining[a] = min(s.remaining[a], cost+s.remaining[b])
			}
		}
	}
}

func (s *splitBounds) store(a, b, cost int) {
	// 桁あふれ時も下限を過大評価しない。
	s.matrix[s.index[a]*s.width+s.index[b]] = uint16(min(cost, math.MaxUint16))
}

func (s *splitBounds) matrixCost(a, b int) int {
	return int(s.matrix[s.index[a]*s.width+s.index[b]])
}

func (s *splitBounds) begin(a, budget int) {
	if s.matrix == nil {
		s.from = s.routes.GiseiDistances(a, budget, false, &s.scratch)
	}
}

func (s *splitBounds) edge(a, b int) int {
	if s.matrix != nil {
		return s.matrixCost(a, b)
	}
	return s.lower(a, b, s.from[b])
}
