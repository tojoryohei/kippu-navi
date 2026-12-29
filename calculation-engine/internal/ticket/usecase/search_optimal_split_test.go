package usecase

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/graph"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

func TestSearchUnlimitedSplit(t *testing.T) {
	g := graph.NewGraph(4)
	path := []int{
		g.GetOrAddID("A"),
		g.GetOrAddID("B"),
		g.GetOrAddID("C"),
		g.GetOrAddID("D"),
	}

	t.Run("区間数が異なる同額の解をすべて返す", func(t *testing.T) {
		fares := unavailableFares(4)
		fares[0*4+3] = 100
		fares[0*4+1] = 40
		fares[1*4+3] = 60

		search := NewSearchOptimalSplit(g, nil, nil)
		search.SetPrecomputedFares(fares)
		results, err := search.Execute(path[0], path[3], 0)

		if err != nil || len(results) == 0 {
			t.Fatalf("結果=%v err=%v", results, err)
		}
		want := [][]int{{0, 3}, {0, 1, 3}}
		if !reflect.DeepEqual(results, want) {
			t.Fatalf("結果 = %v, 期待値 %v", results, want)
		}
	})

	t.Run("同額かつ同じ区間数の解をすべて返す", func(t *testing.T) {
		fares := unavailableFares(4)
		fares[0*4+3] = 100
		fares[0*4+1] = 40
		fares[1*4+3] = 50
		fares[0*4+2] = 50
		fares[2*4+3] = 40

		search := NewSearchOptimalSplit(g, nil, nil)
		search.SetPrecomputedFares(fares)
		results, err := search.Execute(path[0], path[3], 0)

		if err != nil || len(results) == 0 {
			t.Fatalf("結果=%v err=%v", results, err)
		}
		want := [][]int{{0, 1, 3}, {0, 2, 3}}
		if !reflect.DeepEqual(results, want) {
			t.Fatalf("結果 = %v, 期待値 %v", results, want)
		}
	})
}

func TestSearchUnlimitedSplitLockedStation(t *testing.T) {
	g := graph.NewGraph(4)
	path := []int{
		g.GetOrAddID("A"),
		g.GetOrAddID("B"),
		g.GetOrAddID("C"),
		g.GetOrAddID("D"),
	}
	fares := unavailableFares(4)
	fares[0*4+3] = 100
	fares[0*4+1] = 40
	fares[1*4+3] = 50
	fares[0*4+2] = 60
	fares[2*4+3] = 40

	search := NewSearchOptimalSplit(g, nil, nil)
	search.SetPrecomputedFares(fares)
	results, err := search.ExecuteWithOptions(path[0], path[3], 0, []int{path[1]})
	if err != nil || len(results) == 0 {
		t.Fatalf("結果=%v err=%v", results, err)
	}
	for _, result := range results {
		for _, station := range result[1 : len(result)-1] {
			if station == path[1] {
				t.Fatalf("分割禁止駅が境界に含まれています: %v", result)
			}
		}
	}
}

func TestSearchOptimalSplit_ShibuyaMito_KairakuenLocked(t *testing.T) {
	g := graph.NewGraph(3)
	shibuya := g.GetOrAddID("渋谷")
	kairakuen := g.GetOrAddID("偕楽園")
	ryugasakishi := g.GetOrAddID("龍ケ崎市")
	mito := g.GetOrAddID("水戸")

	// 実際の経路と同じ駅名で、偕楽園経由と龍ケ崎市経由の候補を構成します。
	// 通し運賃より偕楽園での分割が安く、偕楽園を禁止すると龍ケ崎市での分割が安くなる設定です。
	add := func(from, to int) {
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: from, ToID: to, EigyoKilo: 100, GiseiKilo: 100, Company: domain.JREast,
		}})
	}
	add(shibuya, kairakuen)
	add(kairakuen, shibuya)
	add(kairakuen, mito)
	add(mito, kairakuen)
	add(shibuya, ryugasakishi)
	add(ryugasakishi, shibuya)
	add(ryugasakishi, mito)
	add(mito, ryugasakishi)

	fares := unavailableFares(4)
	fares[shibuya*4+mito] = 5000
	fares[shibuya*4+kairakuen] = 1500
	fares[kairakuen*4+mito] = 1000
	fares[shibuya*4+ryugasakishi] = 3000
	fares[ryugasakishi*4+mito] = 1000

	search := NewSearchOptimalSplit(g, nil, nil)
	search.SetPrecomputedFares(fares)

	got, err := search.ExecuteWithOptions(shibuya, mito, 0, nil)
	if err != nil {
		t.Fatalf("偕楽園を分割境界にした探索が失敗しました: %v", err)
	}
	if !containsPath(got, []int{shibuya, kairakuen, mito}) {
		t.Fatalf("偕楽園分割が最安候補に含まれていません: %v", got)
	}

	lockedGot, err := search.ExecuteWithOptions(shibuya, mito, 0, []int{kairakuen})
	if err != nil {
		t.Fatalf("偕楽園を分割禁止にした探索が失敗しました: %v", err)
	}
	want := [][]int{{shibuya, ryugasakishi, mito}}
	if !reflect.DeepEqual(lockedGot, want) {
		t.Fatalf("偕楽園を分割禁止にした結果 = %v, 期待値 %v", lockedGot, want)
	}
}

func unavailableFares(numStations int) []int32 {
	fares := make([]int32, numStations*numStations)
	for i := range fares {
		fares[i] = math.MaxInt32
	}
	return fares
}

func TestStreamingSearchWaitsForCheapestCandidate(t *testing.T) {
	g := graph.NewGraph(4)
	a, b, c, d := g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("C"), g.GetOrAddID("D")
	add := func(x, y, k int) {
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: x, ToID: y, EigyoKilo: domain.DeciKilo(k), GiseiKilo: domain.DeciKilo(k), Company: domain.JREast}})
	}
	add(a, b, 100)
	add(b, d, 100)
	add(a, c, 110)
	add(c, d, 110)
	fares := unavailableFares(4)
	fares[a*4+d] = 500
	fares[a*4+b] = 200
	fares[b*4+d] = 200
	fares[a*4+c] = 100
	fares[c*4+d] = 100
	search := NewSearchOptimalSplit(g, nil, nil)
	search.SetPrecomputedFares(fares)
	for _, equalFare := range []bool{false, true} {
		fares[a*4+b], fares[b*4+d] = 200, 200
		if equalFare {
			fares[a*4+b], fares[b*4+d] = 100, 100
		}
		for _, limit := range []int{0, 2} {
			for _, locked := range [][]int{nil, {c}} {
				expected := [][]int{{a, c, d}}
				if locked != nil {
					expected = [][]int{{a, b, d}}
				} else if equalFare {
					expected = [][]int{{a, b, d}, {a, c, d}}
				}
				want, err := search.ExecuteWithOptions(a, d, limit, locked)
				if err != nil || !reflect.DeepEqual(want, expected) {
					t.Fatalf("equalFare=%v limit=%d locked=%v: 結果=%v 期待値=%v (%v)", equalFare, limit, locked, want, expected, err)
				}
				var got [][]int
				remaining, err := search.ExecuteWithOptions(a, d, limit, locked, func(path []int) { got = append(got, path) })
				if err != nil || len(remaining) != 0 || !reflect.DeepEqual(got, want) {
					t.Fatalf("limit=%d locked=%v: %v != %v (%v)", limit, locked, got, want, err)
				}
				// 保持した結果の変更が、他の候補や次の探索に伝播しないことを確認する。
				got[0][0] = -1
				if len(got) > 1 && !reflect.DeepEqual(got[1:], expected[1:]) {
					t.Fatalf("他の候補が変更されました: %v", got)
				}
				got = nil
				_, err = search.ExecuteWithOptions(a, d, limit, locked, func(path []int) {
					got = append(got, append([]int(nil), path...))
					// 通知中の変更も、後続候補の生成に影響してはいけない。
					for i := range path {
						path[i] = -1
					}
				})
				if err != nil || !reflect.DeepEqual(got, expected) {
					t.Fatalf("visitorによる変更が探索に伝播しました: %v != %v (%v)", got, expected, err)
				}
			}
		}
	}
}

func TestDisconnectedSearchPreservesNoPathError(t *testing.T) {
	g := graph.NewGraph(4)
	a, b, c, d := g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("C"), g.GetOrAddID("D")
	for _, pair := range [][2]int{{a, b}, {b, a}, {c, d}, {d, c}} {
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: pair[0], ToID: pair[1], EigyoKilo: 10, GiseiKilo: 10}})
	}
	// WASMの探索用ビューと同じく、連結成分の事前計算なしでも原因を保持する。
	search := NewSearchOptimalSplit(g, nil, nil)
	notified := false
	_, err := search.ExecuteWithOptions(a, d, 0, nil, func([]int) { notified = true })
	if !errors.Is(err, domain.ErrNoPathExists) || notified {
		t.Fatalf("err=%v, notified=%v", err, notified)
	}
	_, err = search.GetCheapestTicketSegments(a, d)
	if !errors.Is(err, domain.ErrNoPathExists) {
		t.Fatalf("分割前のエラー=%v", err)
	}
}

func TestSplitUsesFareInTravelDirection(t *testing.T) {
	g := graph.NewGraph(3)
	for _, name := range []string{"A", "B", "C"} {
		g.GetOrAddID(name)
	}
	// A→C は B で分けると安く、C→A は通しが安い。
	search := NewSearchOptimalSplit(g, nil, nil)
	search.SetPrecomputedFares([]int32{
		0, 200, 500,
		200, 0, 200,
		300, 200, 0,
	})
	for _, want := range [][]int{{0, 1, 2}, {2, 0}} {
		got, err := search.Execute(want[0], want[len(want)-1], 0)
		if err != nil || len(got) != 1 || !slices.Equal(got[0], want) {
			t.Fatalf("結果=%v 期待=%v err=%v", got, want, err)
		}
	}
}

func TestCalculateUnsplitTicketComparesCandidatesInCheapestMode(t *testing.T) {
	old := waypointGroups
	waypointGroups = func() []WaypointGroup {
		return []WaypointGroup{{Via: []string{"X"}, A: []string{"A"}, B: []string{"新茂原"}}}
	}
	t.Cleanup(func() { waypointGroups = old })
	g := graph.NewGraph(5)
	addFareExtensionEdge(g, "A", "新茂原", 1000, domain.JREast)
	addFareExtensionEdge(g, "A", "X", 500, domain.JREast)
	addFareExtensionEdge(g, "X", "新茂原", 505, domain.JREast)
	b, _ := g.GetID("新茂原")
	c := g.GetOrAddID("茂原")
	g.AddEdge(ticketdomain.TicketEdge{
		Line: "ソトボ",
		Edge: domain.Edge{FromID: b, ToID: c, Company: domain.JREast, EigyoKilo: 100, GiseiKilo: 100},
	})
	calculator := pricingTestCalculator(t, g, map[string]int{"A 新茂原": 500, "A X 新茂原": 700, "A X 新茂原 茂原": 400})
	extensions, err := NewRouteExtensionMatcher([]ticketdomain.RouteExtension{
		{InputPath: []string{"A", "X", "新茂原"}, OutputPath: []string{"A", "X", "新茂原", "茂原"}},
	}, g)
	if err != nil {
		t.Fatal(err)
	}
	calculator.extensions = extensions
	calculator.evaluator.SetSplitCorrector(calculator.corrector, extensions)
	search := NewSearchOptimalSplit(g, calculator.evaluator, calculator.zones)
	a, _ := g.GetID("A")

	fare, result, err := search.CalculateUnsplitTicket(a, b, calculator)
	if err != nil {
		t.Fatal(err)
	}
	if fare.Fare != 400 || result.TotalAmount() != 400 || fare.ArrivalStation != "茂原" || !reflect.DeepEqual(fare.PrintedViaLines, []string{"外房"}) {
		t.Fatalf("分割前の券面 = %+v", fare)
	}

	segments, err := search.GetCheapestTicketSegments(a, b)
	if err != nil || len(segments) != 1 || segments[0].Result.TotalAmount() != 400 {
		t.Fatalf("分割区間の評価 = %+v, %v", segments, err)
	}
}

func TestBoundedTicketPaths(t *testing.T) {
	g := graph.NewGraph(4)
	for _, name := range []string{"A", "B", "C", "D"} {
		g.GetOrAddID(name)
	}
	add := func(from, to int, distance domain.DeciKilo) {
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: from, ToID: to, EigyoKilo: distance, GiseiKilo: distance,
		}})
	}
	// 最短は2km。B・Cの両方を通ると上限の9.5km、直通は0.1km超過する。
	add(0, 1, 10)
	add(0, 2, 10)
	add(0, 3, 96)
	add(1, 0, 10) // 距離に余裕があってもAには戻らない。
	add(1, 2, 75)
	add(1, 3, 10)
	add(2, 1, 75)
	add(2, 3, 10)

	c := NewSearchOptimalSplit(g, nil, nil).candidates()
	check := func(start, end int, want [][]int) {
		t.Helper()
		var got [][]int
		c.bounded(start, end, func(path []int) {
			got = append(got, slices.Clone(path))
		})
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%d→%d の候補順 = %v, 期待値 %v", start, end, got, want)
		}
	}
	want := [][]int{{0, 1, 2, 3}, {0, 1, 3}, {0, 2, 1, 3}, {0, 2, 3}}
	check(0, 3, want)
	check(3, 0, nil)
	check(1, 1, [][]int{{1}})
	check(0, 3, want)
}

func TestRule69CandidateConnections(t *testing.T) {
	g := graph.NewGraph(12)
	for _, name := range []string{"函館", "別経路", "上限", "範囲外", "大沼", "鹿部", "渡島沼尻", "渡島砂原", "掛澗", "尾白内", "東森", "森"} {
		g.GetOrAddID(name)
	}
	connect := func(a, b int, distance domain.DeciKilo) {
		for _, pair := range [][2]int{{a, b}, {b, a}} {
			g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: pair[0], ToID: pair[1], EigyoKilo: distance, GiseiKilo: distance}})
		}
	}
	// 森経由の短い経路と、大沼から鹿部を通る長い経路。
	connect(0, 11, 495)
	connect(11, 10, 18)
	for i := 4; i < 10; i++ {
		connect(i, i+1, 56)
	}
	connect(0, 4, 270)
	for i, distance := range []domain.DeciKilo{280, 345, 346} {
		connect(0, i+1, 100)
		connect(i+1, 4, distance-100)
	}
	search := NewSearchOptimalSplit(g, nil, nil)
	want := [][]int{
		{0, 11, 10},
		{0, 4, 5, 6, 7, 8, 9, 10},
		{0, 1, 4, 5, 6, 7, 8, 9, 10},
		{0, 2, 4, 5, 6, 7, 8, 9, 10},
	}
	for _, ends := range [][2]int{{0, 10}, {10, 0}} {
		c := search.candidates()
		var dfs [][]int
		collect := func(path []int) {
			if !containsPath(dfs, path) {
				dfs = append(dfs, slices.Clone(path))
			}
		}
		c.bounded(ends[0], ends[1], collect)
		c.detours.connections(ends[0], ends[1], c.bounded, collect)
		if len(dfs) != len(want) {
			t.Fatalf("DFS=%v 期待=%v", dfs, want)
		}
		for _, path := range want {
			if !containsPath(dfs, path) {
				t.Fatalf("DFS候補%vに%vがありません", dfs, path)
			}
			slices.Reverse(path)
		}
	}
	// 別経路と鹿部の両方で分けた場合のみ購入できる運賃表で、運賃表から得られる分割駅列を確認する。
	n := g.NumStations()
	fares := unavailableFares(n)
	fares[1], fares[n+5], fares[5*n+10] = 100, 100, 100
	search.SetPrecomputedFares(fares)
	for _, limit := range []int{0, 3} {
		got, err := search.Execute(0, 10, limit)
		if err != nil || !reflect.DeepEqual(got, [][]int{{0, 1, 5, 10}}) {
			t.Fatalf("分割結果=%v, err=%v", got, err)
		}
	}
}

func TestLazyFareFindsDetourFromMoriPath(t *testing.T) {
	g := graph.NewGraph(14)
	viaMori := []string{"函館", "新函館北斗", "大沼", "大沼公園", "赤井川", "駒ケ岳", "森", "東森"}
	viaShikabe := []string{"大沼", "鹿部", "渡島沼尻", "渡島砂原", "掛澗", "尾白内", "東森"}
	for _, names := range [][]string{viaMori, viaShikabe} {
		for i := 1; i < len(names); i++ {
			addFareExtensionEdge(g, names[i-1], names[i], 100, domain.JRHokkaido)
		}
	}
	calculator := pricingTestCalculator(t, g, map[string]int{
		"函館 新函館北斗 大沼 大沼公園 赤井川 駒ケ岳 森 東森":      1380,
		"函館 新函館北斗 大沼 鹿部 渡島沼尻 渡島砂原 掛澗 尾白内 東森": 1590,
		"函館 新函館北斗 大沼 大沼公園 赤井川 駒ケ岳 森":         1210,
	})
	calculator.evaluator.SetSplitCorrector(NewRule69Corrector(), nil)
	search := NewSearchOptimalSplit(g, calculator.evaluator, calculator.zones)
	// 発着駅だけを渡す遅延評価で鹿部経由の延長額を比較する。
	path, err := resolveExtensionPath(viaMori, g)
	if err != nil {
		t.Fatal(err)
	}
	if fare, ok := search.NewFareBatch().Worker().Fare(path[0], path[len(path)-1]); !ok || fare != 1210 {
		t.Fatalf("遅延評価 = %d, ok=%v", fare, ok)
	}
}

func TestUnregisteredEqualFareDetourRestoredOnlyForDisplay(t *testing.T) {
	g := graph.NewGraph(3)
	addFareExtensionEdge(g, "A", "B", 100, domain.JRCentral)
	addFareExtensionEdge(g, "A", "X", 70, domain.JRCentral)
	addFareExtensionEdge(g, "X", "B", 105, domain.JRCentral)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 500, "A X B": 500})
	search := NewSearchOptimalSplit(g, calc.evaluator, calc.zones)
	a, _ := g.GetID("A")
	b, _ := g.GetID("B")
	w := search.NewFareBatch().Worker()
	mode, amt := w.Survey(a, b)
	if mode != NoExtra || amt != 500 {
		t.Fatalf("区分=%q 金額=%d", mode, amt)
	}
	before := w.DFSPaths()
	if v, ok := w.Fare(a, b); !ok || v != 500 {
		t.Fatalf("事前計算=%d", v)
	}
	if w.DFSPaths() != before {
		t.Fatal("同額の別経路を事前計算で探索しました")
	}
	segments, err := search.GetCheapestTicketSegments(a, b)
	if err != nil || len(segments) != 2 {
		t.Fatalf("経路数=%d err=%v", len(segments), err)
	}
}

// 一枚の直接運賃は残りの下限にならない。最後の二枚で初めて安くなる。
func TestSplitProgress(t *testing.T) {
	g := graph.NewGraph(4)
	for _, s := range []string{"A", "B", "C", "D"} {
		g.GetOrAddID(s)
	}
	fares := unavailableFares(4)
	fares[3], fares[1], fares[7], fares[6], fares[11] = 1000, 400, 700, 250, 250
	search := NewSearchOptimalSplit(g, nil, nil)
	search.SetPrecomputedFares(fares)
	var got []string
	_, err := search.ExecuteWithProgress(0, 3, 0, nil, func(path []int, replace bool) {
		got = append(got, fmt.Sprint(replace, path))
		path[0] = -1
	}, func(p []int) { got = append(got, fmt.Sprint(p)) })
	if err != nil || !slices.Equal(got, []string{"true [0 3]", "true [0 1 2 3]", "[0 1 2 3]"}) {
		t.Fatalf("%v %v", got, err)
	}
	fares[11] = 350
	got = nil
	_, err = search.ExecuteWithProgress(0, 3, 0, nil, func(path []int, replace bool) { got = append(got, fmt.Sprint(replace, path)) }, nil)
	if err != nil || !slices.Equal(got, []string{"true [0 3]", "false [0 1 2 3]"}) {
		t.Fatalf("%v %v", got, err)
	}
}

// 距離と運賃の順序が一致しない有向グラフで、全単純路の列挙結果と集合を比較する。
func TestSplitAgainstEnumeration(t *testing.T) {
	const n = 6
	g := graph.NewGraph(n)
	for i := range n {
		g.GetOrAddID(fmt.Sprint(i))
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for range 30 {
		f := unavailableFares(n)
		for i := range f {
			if rng.IntN(4) > 0 {
				f[i] = int32(1 + rng.IntN(6))
			}
		}
		u := NewSearchOptimalSplit(g, nil, nil)
		u.SetPrecomputedFares(f)
		for _, limit := range []int{0, 1, 2, 3, 5} {
			for _, locked := range [][]int{nil, {0, 2, 5}} {
				minCost := math.MaxInt
				var want []string
				var walk func([]int, int)
				walk = func(path []int, cost int) {
					a := path[len(path)-1]
					if a == n-1 {
						if cost < minCost {
							minCost = cost
							want = nil
						}
						if cost == minCost {
							want = append(want, fmt.Sprint(path))
						}
						return
					}
					if limit > 0 && len(path) > limit {
						return
					}
					for b := range n {
						v := f[a*n+b]
						if v != math.MaxInt32 && !slices.Contains(path, b) && (b == n-1 || !slices.Contains(locked, b)) {
							walk(append(path, b), cost+int(v))
						}
					}
				}
				walk([]int{0}, 0)
				paths, err := u.ExecuteWithOptions(0, n-1, limit, locked)
				var got []string
				for _, p := range paths {
					got = append(got, fmt.Sprint(p))
				}
				slices.Sort(got)
				slices.Sort(want)
				if !slices.Equal(got, want) || len(want) == 0 && !errors.Is(err, domain.ErrNoPathExists) || len(want) > 0 && err != nil {
					t.Fatalf("上限=%d 禁止=%v 結果=%v 期待=%v err=%v", limit, locked, got, want, err)
				}
			}
		}
	}
}

func TestValidateSplitFareBounds(t *testing.T) {
	g := graph.NewGraph(2)
	g.GetOrAddID("A")
	g.GetOrAddID("B")
	u := NewSearchOptimalSplit(g, nil, nil)
	u.initFloor.Do(func() { u.floor = &ticketFloor{stations: make([]floorStation, 2)} })
	check := func(f int32, d uint16) error {
		return u.ValidateSplitFareBounds([]int32{math.MaxInt32, f, math.MaxInt32, math.MaxInt32}, []uint16{0, d, 0, 0})
	}
	if err := check(510, 267); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []struct {
		fare     int32
		distance uint16
	}{
		{0, 0}, {140, 30}, {330, 267}, {1300, 1000}, {200, math.MaxUint16},
		{150, 100}, // 従来の下限150円は満たすが強化後の下限に違反する。
	} {
		if err := check(bad.fare, bad.distance); err == nil {
			t.Errorf("下限違反を見逃しました: %v", bad)
		}
	}
}

func TestSplitSkipsVirtualStation(t *testing.T) {
	g := graph.NewGraph(3)
	for _, name := range []string{"A", "区域", "B"} {
		g.GetOrAddID(name)
	}
	g.PhysicalEdgeCounts = []int{1, 0, 1}
	f := unavailableFares(3)
	f[1], f[5], f[2] = 40, 40, 100
	u := NewSearchOptimalSplit(g, nil, nil)
	u.SetPrecomputedFares(f)
	got, err := u.Execute(0, 2, 0)
	if err != nil || !reflect.DeepEqual(got, [][]int{{0, 2}}) {
		t.Fatalf("仮想駅を除いた分割結果=%v err=%v", got, err)
	}
}
