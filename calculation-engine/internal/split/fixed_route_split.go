package split

import (
	"calculation-engine/internal/domain"
	"errors"
	"math"
	"slices"
	"sort"
	"time"
)

type Progress struct {
	Phase     string `json:"phase"`
	Completed int    `json:"completed"`
	Total     int    `json:"total"`
}

type ProgressCallback func(Progress)

type progressReporter struct {
	callback       ProgressCallback
	visited, total int
	last           time.Time
	now            func() time.Time
}

// 次の候補に入る直前に、それまでに完了した候補数を通知する。
// スキップ・キャッシュ利用も1候補として数え、運賃評価の順序は変えない。
func (p *progressReporter) beginCandidate() {
	if p.callback == nil {
		return
	}
	now := p.now()
	if now.Sub(p.last) >= 100*time.Millisecond {
		p.callback(Progress{"calculating", p.visited, p.total})
		p.last = p.now()
	}
	p.visited++
}

func (p *progressReporter) finish() {
	if p.callback == nil {
		return
	}
	p.callback(Progress{"calculating", p.visited, p.total})
	p.callback(Progress{"organizing", p.visited, p.total})
}

type RouteSplitOptions struct {
	Progress        ProgressCallback `json:"-"`
	MaxSplits       int              `json:"maxSplits"`
	NoSplitStations []string         `json:"noSplitStations"`
}

// OptimizeFixedRoute は、各区間を一度だけ評価し、最安となる分割位置への遷移をすべて保持します。
// 運賃評価と結果件数に依存する列挙処理を除いた計算量は O(n²) です。
func OptimizeFixedRoute(n int, evaluate func(int, int) (RouteSplitSegment, error), limits ...int) ([]RouteSplitPlan, error) {
	return OptimizeFixedRouteWithProgress(n, evaluate, nil, limits...)
}

func OptimizeFixedRouteWithProgress(n int, evaluate func(int, int) (RouteSplitSegment, error), callback ProgressCallback, limits ...int) ([]RouteSplitPlan, error) {
	return optimizeFixedRouteWithClock(n, evaluate, callback, time.Now, limits...)
}

// IsUnavailableSegment は特定の区間を候補から除外して計算を続けられるエラーを判定します。
func IsUnavailableSegment(err error) bool {
	return errors.Is(err, domain.ErrInvalidPath) ||
		errors.Is(err, domain.ErrNoPathExists) ||
		errors.Is(err, domain.ErrDuplicateRoute) ||
		errors.Is(err, domain.ErrRequestedSection)
}

// 同額案が同じ区間を含むときも券面は一度だけ作成する。
func restoreSegment(cache map[[2]int]RouteSplitSegment, from, to int) RouteSplitSegment {
	key := [2]int{from, to}
	segment := cache[key]
	if f := segment.Fare; f.present != nil {
		fare := f.present()
		fare.Fare, fare.DiscountApplied, fare.AppliedDiscount = f.Fare, f.DiscountApplied, f.AppliedDiscount
		segment.Fare = fare
		cache[key] = segment
	}
	return segment
}

func optimizeFixedRouteWithClock(n int, evaluate func(int, int) (RouteSplitSegment, error), callback ProgressCallback, now func() time.Time, limits ...int) ([]RouteSplitPlan, error) {
	return optimizeWithFareLimit(n, func(i, j, _ int) (RouteSplitSegment, error) {
		return evaluate(i, j)
	}, callback, now, false, limits...)
}

// ErrDominatedSegment は区間運賃の下限でも最安案に並べない場合に限り返せる。
var ErrDominatedSegment = errors.New("区間運賃の下限が最安案を超えています")

// OptimizeFixedRouteWithFareLimit は同額の案を残すため、最安案に並べる
// 区間運賃の上限を渡す。上限を決められないときは math.MaxInt を渡す。
// fromEnd が真なら着駅までの最安額を着駅側から確定する。各券の評価方向は変えない。
func OptimizeFixedRouteWithFareLimit(n int, evaluate func(i, j, maxFare int) (RouteSplitSegment, error), callback ProgressCallback, fromEnd bool, limits ...int) ([]RouteSplitPlan, error) {
	return optimizeWithFareLimit(n, evaluate, callback, time.Now, fromEnd, limits...)
}

func optimizeWithFareLimit(n int, evaluate func(i, j, maxFare int) (RouteSplitSegment, error), callback ProgressCallback, now func() time.Time, fromEnd bool, limits ...int) ([]RouteSplitPlan, error) {
	if n < 2 {
		return nil, domain.ErrInvalidPath
	}
	total := n * (n - 1) / 2
	if len(limits) > 0 && limits[0] > 0 {
		if limits[0] > 10 {
			return nil, domain.ErrInvalidPath
		}
		total *= min(limits[0]+1, n-1)
	}
	progress := &progressReporter{callback: callback, total: total, last: now(), now: now}
	if callback != nil {
		callback(Progress{"calculating", 0, total})
	}
	if len(limits) > 0 && limits[0] > 0 {
		// 枚数制限ありでは同じ区間を別の層でも再利用するため、特定の層の上限は使わない。
		return optimizeLimitedRoute(n, limits[0], func(i, j int) (RouteSplitSegment, error) {
			return evaluate(i, j, math.MaxInt)
		}, progress)
	}
	best := make([]int, n)
	previous := make([][]int, n)
	cache := make(map[[2]int]RouteSplitSegment)
	for j := 1; j < n; j++ {
		best[j] = math.MaxInt
		for i := 0; i < j; i++ {
			progress.beginCandidate()
			if best[i] == math.MaxInt {
				continue
			}
			maxFare := math.MaxInt
			if best[j] != math.MaxInt {
				maxFare = best[j] - best[i]
			}
			from, to := i, j
			if fromEnd {
				from, to = n-1-j, n-1-i
			}
			segment, err := evaluate(from, to, maxFare)
			if err != nil {
				if errors.Is(err, ErrDominatedSegment) || IsUnavailableSegment(err) {
					continue
				}
				return nil, err
			}
			cost := best[i] + segment.Fare.Fare
			if cost > best[j] {
				continue
			}
			// 枚数制限なしでは j の最安案から外れた区間は復元に使わない。
			if cost < best[j] {
				for _, prev := range previous[j] {
					delete(cache, [2]int{prev, j})
				}
				previous[j] = previous[j][:0]
				best[j] = cost
			}
			cache[[2]int{i, j}] = segment
			previous[j] = append(previous[j], i)
		}
	}
	if best[n-1] == math.MaxInt {
		return nil, domain.ErrNoValidPattern
	}
	progress.finish()
	type indexedPlan struct {
		plan RouteSplitPlan
		cuts []int
	}
	var found []indexedPlan
	var reversed []int
	var walk func(int)
	walk = func(j int) {
		if j == 0 {
			cuts := make([]int, len(reversed)+1)
			segments := make([]RouteSplitSegment, len(reversed))
			for k := range reversed {
				cuts[k+1] = reversed[len(reversed)-1-k]
				segments[k] = restoreSegment(cache, cuts[k], cuts[k+1])
			}
			if fromEnd {
				// 同額案の並び順も入力の発駅から数えた分割位置で決める。
				slices.Reverse(segments)
				slices.Reverse(cuts)
				for k := range cuts {
					cuts[k] = n - 1 - cuts[k]
				}
			}
			found = append(found, indexedPlan{RouteSplitPlan{segments, best[n-1]}, cuts})
			return
		}
		reversed = append(reversed, j)
		for _, i := range previous[j] {
			walk(i)
		}
		reversed = reversed[:len(reversed)-1]
	}
	walk(n - 1)
	sort.Slice(found, func(i, j int) bool {
		a, b := found[i].cuts, found[j].cuts
		if len(a) != len(b) {
			return len(a) < len(b)
		}
		for k := range a {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return false
	})
	plans := make([]RouteSplitPlan, len(found))
	for i := range found {
		plans[i] = found[i].plan
	}
	return plans, nil
}

// 券の枚数ごとに層を分け、枚数が異なる同額の最安パターンもすべて保持します。
func optimizeLimitedRoute(n, maxSplits int, evaluate func(int, int) (RouteSplitSegment, error), progress *progressReporter) ([]RouteSplitPlan, error) {
	if n < 2 || maxSplits > 10 {
		return nil, domain.ErrInvalidPath
	}
	layers := maxSplits + 1
	if layers > n-1 {
		layers = n - 1
	}
	costs := make([][]int, layers+1)
	previous := make([][][]int, layers+1)
	for k := range costs {
		costs[k] = make([]int, n)
		previous[k] = make([][]int, n)
		for j := range costs[k] {
			costs[k][j] = math.MaxInt
		}
	}
	costs[0][0] = 0
	cache := map[[2]int]RouteSplitSegment{}
	invalid := map[[2]int]bool{}
	for k := 1; k <= layers; k++ {
		for j := 1; j < n; j++ {
			for i := 0; i < j; i++ {
				progress.beginCandidate()
				if costs[k-1][i] == math.MaxInt {
					continue
				}
				key := [2]int{i, j}
				if invalid[key] {
					continue
				}
				segment, ok := cache[key]
				if !ok {
					var err error
					segment, err = evaluate(i, j)
					if err != nil {
						if IsUnavailableSegment(err) {
							invalid[key] = true
							continue
						}
						return nil, err
					}
					cache[key] = segment
				}
				cost := costs[k-1][i] + segment.Fare.Fare
				if cost < costs[k][j] {
					costs[k][j] = cost
					previous[k][j] = []int{i}
				} else if cost == costs[k][j] {
					previous[k][j] = append(previous[k][j], i)
				}
			}
		}
	}
	best := math.MaxInt
	for k := 1; k <= layers; k++ {
		if costs[k][n-1] < best {
			best = costs[k][n-1]
		}
	}
	if best == math.MaxInt {
		return nil, domain.ErrNoValidPattern
	}
	progress.finish()
	type foundPlan struct {
		plan RouteSplitPlan
		cuts []int
	}
	found := []foundPlan{}
	reversed := []int{}
	var walk func(int, int)
	walk = func(k, j int) {
		if k == 0 {
			cuts := make([]int, len(reversed)+1)
			segments := make([]RouteSplitSegment, len(reversed))
			for x := range reversed {
				cuts[x+1] = reversed[len(reversed)-1-x]
				segments[x] = restoreSegment(cache, cuts[x], cuts[x+1])
			}
			found = append(found, foundPlan{RouteSplitPlan{segments, best}, cuts})
			return
		}
		reversed = append(reversed, j)
		for _, i := range previous[k][j] {
			walk(k-1, i)
		}
		reversed = reversed[:len(reversed)-1]
	}
	for k := 1; k <= layers; k++ {
		if costs[k][n-1] == best {
			walk(k, n-1)
		}
	}
	sort.Slice(found, func(i, j int) bool {
		a, b := found[i].cuts, found[j].cuts
		if len(a) != len(b) {
			return len(a) < len(b)
		}
		for k := range a {
			if a[k] != b[k] {
				return a[k] < b[k]
			}
		}
		return false
	})
	plans := make([]RouteSplitPlan, len(found))
	for i := range found {
		plans[i] = found[i].plan
	}
	return plans, nil
}
