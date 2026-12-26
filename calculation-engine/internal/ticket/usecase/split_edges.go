package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"math"
)

// EnableFareBounds は現行の在来線運賃で全駅対の検証を行った下限を使う。
// 独自の運賃体系やテスト用のグラフでは既定の下限0を使う。
func (u *SearchOptimalSplit) EnableFareBounds() { u.useBounds = true }

// 擬制キロ最短距離に対する運賃の保守的な下限。距離単位は0.1km。
// 1kmあたり12.5円、長距離は10円＋固定額500円の小さい方を採る。
// いずれも原点を通るか切片が非負なので、最小値は単調かつ劣加法的。
// 切り上げ・最低額150円の適用後も、分けた距離の下限の和は通しの下限以上。
// したがって各券で成立すれば、最短距離の三角不等式から分割後にも成立する。
func fareFloor(d int) int {
	if d < 0 {
		return math.MaxInt
	}
	if d == 0 {
		return 0
	}
	return max(150, min((5*d+3)/4, d+500))
}

// 1枚の運賃には、1kmあたり15円から80円を引き、3,600円で頭打ちにした
// 下限も併用する。係数は現行表の検証で選んだ探索用の値で、運賃規則ではない。
// 2枚に分けると80円が2回引かれるため、分割可能な残りの距離には使えない。
func singleFareFloor(d int) int {
	return max(fareFloor(d), min((3*d+1)/2-80, 3600))
}

const (
	splitPendingBytes    = 8 << 20
	maxSplitCacheEntries = 65536
)

type splitEdges struct {
	n            int
	table        []int32
	evaluate     func(int, int) (int, bool)
	cache        map[int]int
	bounds       *splitBounds
	pendingBytes int
}

func (u *SearchOptimalSplit) splitEdges(end int, limited bool) (*splitEdges, error) {
	e := &splitEdges{n: u.graph.NumStations(), table: u.fares}
	if e.table != nil {
		return e, nil
	}
	if u.evaluator == nil {
		return nil, domain.ErrNoPathExists
	}
	w := &FareWorker{c: u.candidates()}
	e.evaluate = w.Fare
	if limited {
		e.cache = make(map[int]int)
	}
	if _, ok := u.graph.(*graph.RailwayGraph); ok && u.useBounds {
		e.pendingBytes = splitPendingBytes
		e.bounds = newSplitBounds(w.c.routes, end, nil)
	}
	return e, nil
}

func (e *splitEdges) tail(id int, last bool) int {
	if e.bounds == nil || e.bounds.remaining == nil {
		return 0
	}
	if last {
		return max(e.bounds.remaining[id], e.bounds.direct[id])
	}
	return e.bounds.remaining[id]
}

func (e *splitEdges) fare(a, b int) (int, bool) {
	idx := a*e.n + b
	if e.table != nil {
		if idx < 0 || idx >= len(e.table) {
			return 0, false
		}
		v := e.table[idx]
		return int(v), v > 0 && v != math.MaxInt32
	}
	if v, ok := e.cache[idx]; ok {
		return v, v > 0
	}
	v, ok := e.evaluate(a, b)
	if !ok || v <= 0 {
		v = 0
	}
	if e.cache != nil && len(e.cache) < maxSplitCacheEntries {
		e.cache[idx] = v
	}
	return v, v > 0
}
