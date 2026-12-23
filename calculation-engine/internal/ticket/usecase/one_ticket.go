package usecase

import (
	"calculation-engine/internal/domain"
	_ "embed"
	"encoding/json"
	"math"
	"slices"
	"strings"
	"sync"
)

// ExtraSearch は発着の向きごとに、距離上限内の追加探索が何を変えるかを表す。
type ExtraSearch string

const (
	NoExtra   ExtraSearch = ""
	LowerFare ExtraSearch = "lower"
)

type ExtraPair struct {
	From string `json:"from"`
	To   string `json:"to"`
}

//go:embed extra_pairs.json
var extraData []byte

var extraRegistry = sync.OnceValue(func() []ExtraPair {
	var r []ExtraPair
	if err := json.Unmarshal(extraData, &r); err != nil {
		panic(err)
	}
	return r
})

func registered(from, to string) bool {
	r := extraRegistry()
	// 未生成（nil）と調査済みで該当なし（空配列）を区別する。
	if r == nil {
		return true
	}
	_, ok := slices.BinarySearchFunc(r, ExtraPair{From: from, To: to}, CompareExtraPair)
	return ok
}

func CompareExtraPair(a, b ExtraPair) int {
	if d := strings.Compare(a.From, b.From); d != 0 {
		return d
	}
	return strings.Compare(a.To, b.To)
}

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

// 分割候補のYen法とは独立に、1枚で購入する経路だけを評価する。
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
			legs = c.addAlternatives(legs, x, y, legSources)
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
	paths = c.addAlternatives(paths, a, b, sources)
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

// Yen法と同じ距離上限内の単純路を、着駅までの最短距離で枝刈りしながら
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

func (c *ticketCandidates) evaluate(a, b int, extra bool) ticketBest {
	best, paths := c.base(a, b, false)
	if extra {
		return c.extend(a, b, best, paths)
	}
	return best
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
	amount := c.evaluate(a, b, registered(c.graph.GetName(a), c.graph.GetName(b))).amount()
	return amount, amount != math.MaxInt
}

// BaseFare は過去の調査結果との比較用。登録表とDFSを使わない。
func (w *FareWorker) BaseFare(a, b int) int { return w.c.evaluate(a, b, false).amount() }

// 同額の別経路は各券を復元するときだけ列挙する。
func (w *FareWorker) Survey(a, b int) (ExtraSearch, int) {
	mode, amount, _ := w.SurveyWithSource(a, b)
	return mode, amount
}

// SurveyWithSource は同額なら先に最安額を出した候補を採用する。
func (w *FareWorker) SurveyWithSource(a, b int) (ExtraSearch, int, string) {
	c := w.c
	base, paths := c.baseWithSources(a, b, false, &w.trace)
	full := c.extend(a, b, base, paths)
	mode := NoExtra
	if full.amount() < base.amount() {
		mode = LowerFare
	}
	return mode, full.amount(), full.source
}

// DFSPaths は調査ワーカーが列挙した接続区間を含む経路数を返す。
// 進捗表示用に、調査中の別のgoroutineからも読み取れる。
func (w *FareWorker) DFSPaths() uint64 { return w.c.dfsPaths.Load() }

func (u *SearchOptimalSplit) lazySegmentFare() func([]int) (int, bool) {
	c := u.candidates()
	fares := make(map[[2]int]int)
	return func(path []int) (int, bool) {
		a, b := path[0], path[len(path)-1]
		k := [2]int{a, b}
		amount, ok := fares[k]
		if !ok {
			amount = c.evaluate(a, b, registered(c.graph.GetName(a), c.graph.GetName(b))).amount()
			fares[k] = amount
		}
		return amount, amount != math.MaxInt
	}
}

func RegistryReady() bool { return extraRegistry() != nil }
