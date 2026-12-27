package usecase

import (
	"calculation-engine/internal/domain"
	"math"
	"slices"
	"strings"
	"sync"
)

// ExtraSearch は発着の向きごとに、基本候補より安くなった探索方法を表す。
type ExtraSearch string

const (
	NoExtra     ExtraSearch = ""
	LowerFare   ExtraSearch = "lower"
	LowerVia    ExtraSearch = "via"
	LowerManual ExtraSearch = "manual"
)

type ticketBest struct {
	source   string
	allTies  bool
	segments []TicketSplitSegment
	firstErr error
}

func (b ticketBest) amount() int {
	if len(b.segments) == 0 {
		return math.MaxInt
	}
	return b.segments[0].Result.TotalAmount()
}

func (b ticketBest) result() ([]TicketSplitSegment, error) {
	if len(b.segments) == 0 {
		if b.firstErr != nil {
			return nil, b.firstErr
		}
		return nil, domain.ErrNoPathExists
	}
	return b.segments, nil
}

func (b *ticketBest) consider(e *TicketSegmentEvaluator, path []int) {
	res, final, err := e.ExecuteForSplit(path, 0)
	if err != nil {
		if b.firstErr == nil {
			b.firstErr = err
		}
		return
	}
	cost := res.TotalAmount()
	if cost > b.amount() || (!b.allTies && cost == b.amount()) {
		return
	}
	if cost < b.amount() {
		b.segments = nil
	}
	for _, s := range b.segments {
		if slices.Equal(s.Path, final) {
			return
		}
	}
	b.segments = append(b.segments, TicketSplitSegment{Path: final, SourcePath: slices.Clone(path), Result: res, StartStationID: path[0], EndStationID: path[len(path)-1]})
}

// 分割位置の探索とは独立に、1枚の乗車券の経路を評価する。
func (c *ticketCandidates) base(a, b int, allTies bool) (ticketBest, [][]int) {
	return c.baseWithSources(a, b, allTies, nil)
}

// 調査時だけ、重複を除いた候補と同じ順に生成元を記録する。
type surveySources struct{ paths, legs []string }

func shortestSources(dst []string, paths [][]int) []string {
	dst = dst[:0]
	if len(paths) > 0 {
		dst = append(dst, "擬制キロ最短")
	}
	if len(paths) > 1 {
		dst = append(dst, "営業キロ最短")
	}
	return dst
}

func (c *ticketCandidates) baseWithSources(a, b int, allTies bool, trace *surveySources) (ticketBest, [][]int) {
	paths := c.shortest(a, b, domain.Other)
	if len(paths) == 0 {
		return ticketBest{}, nil
	}
	var sources, legSources *[]string
	if trace != nil {
		trace.paths = shortestSources(trace.paths, paths)
		sources, legSources = &trace.paths, &trace.legs
	}
	// 第69条の距離上限は固定区間をつなぐ前の接続区間に適用する。
	var legKind string
	c.detours.connections(a, b, func(x, y int, join func([]int)) {
		legs := c.shortest(x, y, domain.Other)
		if trace != nil {
			trace.legs = shortestSources(trace.legs, legs)
		}
		if x != y && len(legs) > 0 {
			legs = c.addAlternatives(legs, x, y, legSources, nil)
		}
		for i, p := range legs {
			if trace != nil {
				legKind = trace.legs[i]
			}
			join(p)
		}
	}, func(p []int) {
		if containsPath(paths, p) {
			return
		}
		paths = append(paths, p)
		if trace != nil {
			trace.paths = append(trace.paths, "第69条接続＋"+legKind)
		}
	})
	paths = c.addAlternatives(paths, a, b, sources, nil)
	c.sectionCandidates(a, b, func(path []int, kind string) {
		if containsPath(paths, path) || hasDuplicateTicketStation(path, c.graph) || validatePhysicalPath(c.graph, path) != nil {
			return
		}
		paths = append(paths, path)
		if trace != nil {
			trace.paths = append(trace.paths, kind)
		}
	})
	best := ticketBest{allTies: allTies}
	for i, p := range paths {
		before := best.amount()
		best.consider(c.evaluator, p)
		if trace != nil && best.amount() < before {
			best.source = trace.paths[i]
		}
	}
	return best, paths
}

// 乗車券1枚の距離上限内の単純路を、着駅までの最短距離で枝刈りしながら
// 1本ずつ評価する。経路数に上限を設けず、候補全体をメモリに展開しない。
func (c *ticketCandidates) extend(a, b int, best ticketBest, paths [][]int) ticketBest {
	if len(paths) == 0 {
		return best
	}
	kind := "DFS"
	emit := func(p []int) {
		if !containsPath(paths, p) {
			before := best.amount()
			best.consider(c.evaluator, p)
			if best.amount() < before {
				best.source = kind
			}
		}
	}
	c.bounded(a, b, emit)
	kind = "第69条接続＋DFS"
	c.detours.connections(a, b, c.bounded, emit)
	return best
}

func (c *ticketCandidates) evaluate(a, b int, allTies bool) ticketBest {
	best, paths := c.base(a, b, allTies)
	paths = c.compareRegistered(a, b, &best, paths, false)
	// 各券の復元時は、同額の別経路を列挙する。
	if allTies {
		best = c.extend(a, b, best, paths)
	}
	return best
}

// 通常検索は該当する全グループ、全国調査は単独経由の全探索に含まれない手動登録だけを試す。
func (c *ticketCandidates) compareRegistered(a, b int, best *ticketBest, paths [][]int, manualOnly bool) [][]int {
	if len(paths) == 0 {
		return paths
	}
	for _, w := range c.waypoints {
		if (manualOnly && !w.manual) || w.side[a] == 0 || w.side[a] != -w.side[b] {
			continue
		}
		via, reverse := w.via, w.reverse
		if w.side[a] < 0 {
			via, reverse = reverse, via
		}
		before := best.amount()
		paths = c.compareVia(a, b, via, reverse, best, paths)
		if manualOnly && best.amount() < before {
			names := make([]string, len(via))
			for i, id := range via {
				names[i] = c.graph.GetName(id)
			}
			best.source = "手動登録（" + strings.Join(names, "→") + "）"
		}
	}
	return paths
}

func (c *ticketCandidates) compareVia(a, b int, via, reverse []int, best *ticketBest, paths [][]int) [][]int {
	offer := func(p []int) {
		if containsPath(paths, p) || hasDuplicateTicketStation(p, c.graph) || validatePhysicalPath(c.graph, p) != nil {
			return
		}
		paths = append(paths, p)
		best.consider(c.evaluator, p)
	}
	// 荻窪〜御殿場など、最短経路木の向きで同距離の別経路が選ばれる。
	// 反転した経路も元の方向で接続を検証してから運賃を計算する。
	c.viaStations(a, b, via, offer)
	c.viaStations(b, a, reverse, func(p []int) {
		slices.Reverse(p)
		offer(p)
	})
	return paths
}

func (c *ticketCandidates) viaStations(a, b int, via []int, offer func([]int)) {
	if len(via) == 1 {
		// 会社境界に接続する片側で加算会社を避ける経路も試す。
		c.viaEdge(a, b, via[0], via[0], 0, math.MaxInt32, offer)
		return
	}
	c.joinShortest([]int{a}, append(slices.Clone(via), b), offer)
}

type FareBatch struct {
	search *SearchOptimalSplit
	trees  sync.Map
}

func (u *SearchOptimalSplit) NewFareBatch() *FareBatch { return &FareBatch{search: u} }

type FareWorker struct {
	c     *ticketCandidates
	trace surveySources
}

func (b *FareBatch) Worker() *FareWorker {
	c := b.search.candidates()
	c.shared = &b.trees
	return &FareWorker{c: c}
}

func (w *FareWorker) Fare(a, b int) (int, bool) {
	c := w.c
	amount := c.evaluate(a, b, false).amount()
	return amount, amount != math.MaxInt
}

// BaseFare は過去の調査結果との比較用。登録表とDFSを使わない。
func (w *FareWorker) BaseFare(a, b int) int {
	best, _ := w.c.base(a, b, false)
	return best.amount()
}

// 同額の別経路は各券を復元するときだけ列挙する。
func (w *FareWorker) Survey(a, b int) (ExtraSearch, int) {
	mode, amount, _ := w.SurveyWithSource(a, b)
	return mode, amount
}

// SurveyWithSource は同額なら先に最安額を出した候補を採用する。LowerVia の生成元は経由駅名。
func (w *FareWorker) SurveyWithSource(a, b int) (ExtraSearch, int, string) {
	c := w.c
	best, paths := c.baseWithSources(a, b, false, &w.trace)
	if len(paths) == 0 {
		return NoExtra, best.amount(), best.source
	}
	mode := NoExtra
	for _, id := range c.routes.Waypoints {
		via := []int{id}
		before := best.amount()
		paths = c.compareVia(a, b, via, via, &best, paths)
		if best.amount() < before {
			mode = LowerVia
			best.source = c.graph.GetName(id)
		}
	}
	full := c.extend(a, b, best, paths)
	if full.amount() < best.amount() {
		mode = LowerFare
	}
	// 同額なら従来の調査結果を優先し、手動経由を自動生成の対象に混ぜない。
	before := full.amount()
	c.compareRegistered(a, b, &full, paths, true)
	if full.amount() < before {
		mode = LowerManual
	}
	return mode, full.amount(), full.source
}

// DFSPaths は調査ワーカーが列挙した接続区間を含む経路数を返す。
// 進捗表示用に、調査中の別のgoroutineからも読み取れる。
func (w *FareWorker) DFSPaths() uint64 { return w.c.dfsPaths.Load() }
