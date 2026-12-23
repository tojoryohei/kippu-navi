package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/graphdata"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/graph"
	ticketgraphio "calculation-engine/internal/ticket/infra/graphio"
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestRouteExtensionMatcherMatchesOnlyTheCompleteInputPath(t *testing.T) {
	g := graph.NewGraph(4)
	addExtensionTestEdge(g, "A", "B")
	addExtensionTestEdge(g, "B", "C")

	matcher, err := NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{
		InputPath:  []string{"A", "B"},
		OutputPath: []string{"A", "B", "C"},
	}}, g)
	if err != nil {
		t.Fatalf("対応表の初期化に失敗しました: %v", err)
	}

	got, ok := matcher.Match([]int{g.GetOrAddID("A"), g.GetOrAddID("B")})
	if !ok || !reflect.DeepEqual(got, []int{g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("C")}) {
		t.Fatalf("延長経路が一致しません: 実際=%v ok=%v", got, ok)
	}
	if _, ok := matcher.Match([]int{g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("C")}); ok {
		t.Fatal("入力経路の接頭辞を延長経路として一致扱いしました")
	}
}

func TestRouteExtensionMatcherMatchesReverseDirection(t *testing.T) {
	g := graph.NewGraph(4)
	addExtensionTestEdge(g, "A", "B")
	addExtensionTestEdge(g, "B", "C")

	matcher, err := NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{
		InputPath:  []string{"A", "B"},
		OutputPath: []string{"A", "B", "C"},
	}}, g)
	if err != nil {
		t.Fatalf("対応表の初期化に失敗しました: %v", err)
	}

	got, ok := matcher.MatchEither([]int{g.GetOrAddID("B"), g.GetOrAddID("A")})
	want := []int{g.GetOrAddID("C"), g.GetOrAddID("B"), g.GetOrAddID("A")}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("逆方向の延長経路が一致しません: 実際=%v 期待値=%v ok=%v", got, want, ok)
	}
}

func TestRouteExtensionMatcherRejectsDuplicateInputPaths(t *testing.T) {
	g := graph.NewGraph(4)
	addExtensionTestEdge(g, "A", "B")
	addExtensionTestEdge(g, "B", "C")
	addExtensionTestEdge(g, "B", "D")
	_, err := NewRouteExtensionMatcher([]ticketdomain.RouteExtension{
		{InputPath: []string{"A", "B"}, OutputPath: []string{"A", "B", "C"}},
		{InputPath: []string{"A", "B"}, OutputPath: []string{"A", "B", "D"}},
	}, g)
	if err == nil {
		t.Fatal("重複した入力経路を受け入れました")
	}
}

func TestCorrectPathForModeWithRouteExtensions(t *testing.T) {
	g := graph.NewGraph(4)
	addExtensionTestEdge(g, "A", "B")
	addExtensionTestEdge(g, "B", "C")
	matcher, err := NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{
		InputPath:  []string{"A", "B"},
		OutputPath: []string{"A", "B", "C"},
	}}, g)
	if err != nil {
		t.Fatalf("対応表の初期化に失敗しました: %v", err)
	}
	corrector := extensionTestCorrector{}
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}

	got, evalMode, err := CorrectPathForModeWithRouteExtensions(input, g, corrector, matcher, "cheapest")
	if err != nil {
		t.Fatalf("最安モードの補正に失敗しました: %v", err)
	}
	if !reflect.DeepEqual(got, []int{99}) || evalMode != "normal" {
		t.Fatalf("対応表経路または評価モードが不正です: 経路=%v モード=%s", got, evalMode)
	}
	got, evalMode, before, err := CorrectPathForModeWithRouteExtensionsAndPreShinkansenPath(input, g, corrector, matcher, "cheapest")
	if err != nil || evalMode != "normal" || !reflect.DeepEqual(before, input) {
		t.Fatalf("対応表経路が有効日数判定経路として返されませんでした: 経路=%v 補正前=%v モード=%s エラー=%v", got, before, evalMode, err)
	}

	got, evalMode, err = CorrectPathForModeWithRouteExtensions(input, g, corrector, matcher, "normal")
	if err != nil || !reflect.DeepEqual(got, []int{99}) || evalMode != "normal" {
		t.Fatalf("通常モードの既存補正が変わりました: 経路=%v モード=%s エラー=%v", got, evalMode, err)
	}

	got, evalMode, err = CorrectPathForModeWithRouteExtensions(input, g, corrector, matcher, "uncorrect")
	if err != nil || !reflect.DeepEqual(got, input) || evalMode != "uncorrect" {
		t.Fatalf("補正禁止モードが変わりました: 経路=%v モード=%s エラー=%v", got, evalMode, err)
	}
}

func TestSelectCheapestPathWithRouteExtensionsSequentiallyExtendsUntilThreshold(t *testing.T) {
	g := graph.NewGraph(16)
	addFareExtensionEdge(g, "東京", "A", 1000, domain.JREast)
	addFareExtensionEdge(g, "A", "B", 600, domain.JREast)
	for i, station := range []string{"C", "D", "E", "F", "G"} {
		from := "B"
		if i > 0 {
			from = string(rune('C' + i - 1))
		}
		addFareExtensionEdge(g, from, station, 100, domain.JREast)
	}
	zones := extensionTestZones("A", 2000)
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	matcher, err := NewRouteExtensionMatcher(nil, g)
	if err != nil {
		t.Fatalf("空の対応表初期化に失敗しました: %v", err)
	}
	corrected, err := SelectCheapestPathWithRouteExtensions(input, g, nil, matcher, zones, func(path []int) (int, error) {
		if len(path) == 7 {
			return 900, nil
		}
		return 1000, nil
	})
	if err != nil {
		t.Fatalf("逐次延長の選択に失敗しました: %v", err)
	}
	want := []int{g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("C"), g.GetOrAddID("D"), g.GetOrAddID("E"), g.GetOrAddID("F"), g.GetOrAddID("G")}
	if !reflect.DeepEqual(corrected, want) {
		t.Fatalf("5駅延長の候補が選択されませんでした: 実際=%v 期待値=%v", corrected, want)
	}
}

func TestSelectCheapestPathWithRouteExtensionsAllowsSixShapeOnlyForward(t *testing.T) {
	g := graph.NewGraph(16)
	names := []string{"奥新川", "仙台", "石巻", "小牛田", "北上", "新花巻", "花巻", "村崎野"}
	for i := 0; i+1 < len(names); i++ {
		addFareExtensionEdge(g, names[i], names[i+1], 100, domain.JREast)
	}
	// 既存の北上を終端にもう一度通過する6の字経路です。
	addFareExtensionEdge(g, "村崎野", "北上", 400, domain.JREast)
	zone := ticketdomain.SpecialZone{
		Name:                "仙台市内",
		MinDistanceDeciKilo: 700,
		MaxDistanceDeciKilo: 1 << 30,
		Stations:            []string{"奥新川"},
	}
	zones := &ticketgraphio.SpecialZoneRegistry{
		Zones:          []ticketdomain.SpecialZone{zone},
		StationToZones: map[string][]ticketdomain.SpecialZone{"奥新川": {zone}},
	}
	input := make([]int, len(names))
	for i, name := range names {
		input[i] = g.GetOrAddID(name)
	}
	wantExtended := append(append([]int(nil), input...), g.GetOrAddID("北上"))

	selected, err := SelectCheapestPathWithRouteExtensions(input, g, nil, nil, zones, func(candidate []int) (int, error) {
		if reflect.DeepEqual(candidate, wantExtended) {
			return 3850, nil
		}
		return 4180, nil
	})
	if err != nil {
		t.Fatalf("順方向の6の字経路選択に失敗しました: %v", err)
	}
	if !reflect.DeepEqual(selected, wantExtended) {
		t.Fatalf("北上まで延長した6の字経路が選択されませんでした: 実際=%v 期待値=%v", selected, wantExtended)
	}
}

func TestSelectCheapestPathWithRouteExtensionsRejectsNineShapeReverse(t *testing.T) {
	g := graph.NewGraph(16)
	names := []string{"奥新川", "仙台", "石巻", "小牛田", "北上", "新花巻", "花巻", "村崎野"}
	for i := 0; i+1 < len(names); i++ {
		addFareExtensionEdge(g, names[i], names[i+1], 100, domain.JREast)
	}
	addFareExtensionEdge(g, "村崎野", "北上", 400, domain.JREast)
	zone := ticketdomain.SpecialZone{
		Name:                "仙台市内",
		MinDistanceDeciKilo: 700,
		MaxDistanceDeciKilo: 1 << 30,
		Stations:            []string{"奥新川"},
	}
	zones := &ticketgraphio.SpecialZoneRegistry{
		Zones:          []ticketdomain.SpecialZone{zone},
		StationToZones: map[string][]ticketdomain.SpecialZone{"奥新川": {zone}},
	}
	input := make([]int, len(names))
	for i, name := range names {
		input[len(names)-1-i] = g.GetOrAddID(name)
	}
	var evaluated [][]int
	selected, err := SelectCheapestPathWithRouteExtensions(input, g, nil, nil, zones, func(candidate []int) (int, error) {
		evaluated = append(evaluated, append([]int(nil), candidate...))
		return 4180, nil
	})
	if err != nil {
		t.Fatalf("逆方向の経路選択に失敗しました: %v", err)
	}
	if !reflect.DeepEqual(selected, input) {
		t.Fatalf("9の字経路を除外して元の経路を選択しませんでした: 実際=%v 期待値=%v", selected, input)
	}
	if len(evaluated) != 1 || !reflect.DeepEqual(evaluated[0], input) {
		t.Fatalf("9の字経路が運賃評価されました: 評価済み=%v", evaluated)
	}
}

func TestSelectCheapestPathWithRouteExtensionsSkipsSequentialExtensionsOnMatch(t *testing.T) {
	g := graph.NewGraph(8)
	addFareExtensionEdge(g, "東京", "A", 100, domain.JREast)
	addFareExtensionEdge(g, "A", "B", 100, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 200, domain.JREast)
	addFareExtensionEdge(g, "B", "X", 200, domain.JREast)
	addFareExtensionEdge(g, "X", "Y", 200, domain.JREast)
	zone := extensionTestZones("A", 400)
	matcher, err := NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{
		InputPath:  []string{"A", "B"},
		OutputPath: []string{"A", "B", "X"},
	}}, g)
	if err != nil {
		t.Fatalf("対応表の初期化に失敗しました: %v", err)
	}
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	output := []int{g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("X")}
	var evaluated [][]int
	selected, err := SelectCheapestPathWithRouteExtensions(input, g, nil, matcher, zone, func(candidate []int) (int, error) {
		evaluated = append(evaluated, append([]int(nil), candidate...))
		if reflect.DeepEqual(candidate, output) {
			return 900, nil
		}
		return 1000, nil
	})
	if err != nil {
		t.Fatalf("対応表一致時の経路選択に失敗しました: %v", err)
	}
	if !reflect.DeepEqual(selected, output) {
		t.Fatalf("対応表の出力経路が選択されませんでした: 実際=%v 期待値=%v", selected, output)
	}
	if !reflect.DeepEqual(evaluated, [][]int{input, output}) {
		t.Fatalf("補正後経路と対応表候補の比較が不正です: 評価済み=%v", evaluated)
	}
}

func TestSelectCheapestPathWithRouteExtensionsSkipsSequentialExtensionsOnReverseMatch(t *testing.T) {
	g := graph.NewGraph(8)
	addFareExtensionEdge(g, "東京", "A", 100, domain.JREast)
	addFareExtensionEdge(g, "A", "B", 100, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 200, domain.JREast)
	addFareExtensionEdge(g, "B", "X", 200, domain.JREast)
	addFareExtensionEdge(g, "X", "Y", 200, domain.JREast)
	zone := extensionTestZones("A", 400)
	matcher, err := NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{
		InputPath:  []string{"A", "B"},
		OutputPath: []string{"A", "B", "X"},
	}}, g)
	if err != nil {
		t.Fatalf("対応表の初期化に失敗しました: %v", err)
	}
	input := []int{g.GetOrAddID("B"), g.GetOrAddID("A")}
	output := []int{g.GetOrAddID("X"), g.GetOrAddID("B"), g.GetOrAddID("A")}
	var evaluated [][]int
	selected, err := SelectCheapestPathWithRouteExtensions(input, g, nil, matcher, zone, func(candidate []int) (int, error) {
		evaluated = append(evaluated, append([]int(nil), candidate...))
		if reflect.DeepEqual(candidate, output) {
			return 900, nil
		}
		return 1000, nil
	})
	if err != nil {
		t.Fatalf("逆方向の対応表一致時の経路選択に失敗しました: %v", err)
	}
	if !reflect.DeepEqual(selected, output) {
		t.Fatalf("逆方向の対応表出力経路が選択されませんでした: 実際=%v 期待値=%v", selected, output)
	}
	if !reflect.DeepEqual(evaluated, [][]int{input, output}) {
		t.Fatalf("逆方向の補正後経路と対応表候補の比較が不正です: 評価済み=%v", evaluated)
	}
}

func TestSequentialRouteExtensionsCountsOnlyJREigyoKilo(t *testing.T) {
	g := graph.NewGraph(8)
	addFareExtensionEdge(g, "東京", "A", 1000, domain.JREast)
	addFareExtensionEdge(g, "A", "B", 900, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 200, domain.Other)
	addFareExtensionEdge(g, "C", "D", 100, domain.JREast)
	addFareExtensionEdge(g, "D", "E", 100, domain.JREast)
	zones := extensionTestZones("A", 2000)
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	candidates := sequentialRouteExtensions(input, g, zones)
	want := []int{g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("C"), g.GetOrAddID("D"), g.GetOrAddID("E")}
	if len(candidates) != 1 || !reflect.DeepEqual(candidates[0], want) {
		t.Fatalf("JR営業キロが閾値を超えるまで延長されませんでした: 実際=%v 期待値=%v", candidates, want)
	}
}

func TestSequentialRouteExtensionsMeasuresVirtualInputEdges(t *testing.T) {
	g := graph.NewGraph(16)
	addFareExtensionEdge(g, "A", "東京", 1000, domain.JREast)
	addFareExtensionEdge(g, "東京", "B", 900, domain.JREast)
	addFareExtensionEdge(g, "B", "X", 100, domain.JREast)
	addFareExtensionEdge(g, "X", "Y", 600, domain.JREast)
	// L is a virtual temporary station. B→X remains the physical edge used for
	// measuring the input route, while B→L→X is present only in the full graph.
	virtualFrom := g.GetOrAddID("B")
	virtualStation := g.GetOrAddID("L")
	virtualTo := g.GetOrAddID("X")
	for _, edge := range []domain.Edge{
		{FromID: virtualFrom, ToID: virtualStation, EigyoKilo: 50, GiseiKilo: 50, Company: domain.JREast},
		{FromID: virtualStation, ToID: virtualFrom, EigyoKilo: 50, GiseiKilo: 50, Company: domain.JREast},
		{FromID: virtualStation, ToID: virtualTo, EigyoKilo: 50, GiseiKilo: 50, Company: domain.JREast},
		{FromID: virtualTo, ToID: virtualStation, EigyoKilo: 50, GiseiKilo: 50, Company: domain.JREast},
	} {
		g.AddEdge(ticketdomain.TicketEdge{Edge: edge})
	}
	// Mark the physical edge prefix after all physical edges have been added.
	g.PhysicalEdgeCounts = make([]int, len(g.Edges))
	for i, edges := range g.Edges {
		g.PhysicalEdgeCounts[i] = len(edges)
	}
	// The four virtual edges were appended last for their respective stations.
	g.PhysicalEdgeCounts[virtualFrom]--
	g.PhysicalEdgeCounts[virtualStation] -= 2
	g.PhysicalEdgeCounts[virtualTo]--

	zones := extensionTestZones("A", 1500)
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("東京"), g.GetOrAddID("B"), virtualStation, virtualTo}
	candidates := sequentialRouteExtensions(input, g, zones)
	want := []int{g.GetOrAddID("A"), g.GetOrAddID("東京"), g.GetOrAddID("B"), virtualStation, virtualTo, g.GetOrAddID("Y")}
	if len(candidates) != 1 || !reflect.DeepEqual(candidates[0], want) {
		t.Fatalf("仮想入力エッジを含む逐次延長が生成されませんでした: 実際=%v 期待値=%v", candidates, want)
	}
}

func TestSequentialRouteExtensionsNeverUsesVirtualEdges(t *testing.T) {
	g := graph.NewGraph(8)
	addFareExtensionEdge(g, "東京", "A", 100, domain.JREast)
	addFareExtensionEdge(g, "A", "B", 100, domain.JREast)
	virtualFrom := g.GetOrAddID("B")
	virtualTo := g.GetOrAddID("仮想駅")
	for _, edge := range []domain.Edge{
		{FromID: virtualFrom, ToID: virtualTo, EigyoKilo: 200, GiseiKilo: 200, Company: domain.JREast},
		{FromID: virtualTo, ToID: virtualFrom, EigyoKilo: 200, GiseiKilo: 200, Company: domain.JREast},
	} {
		g.AddEdge(ticketdomain.TicketEdge{Edge: edge})
	}
	g.PhysicalEdgeCounts = make([]int, len(g.Edges))
	for i, edges := range g.Edges {
		g.PhysicalEdgeCounts[i] = len(edges)
	}
	g.PhysicalEdgeCounts[virtualFrom]--
	g.PhysicalEdgeCounts[virtualTo]--

	zones := extensionTestZones("A", 200)
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	if candidates := sequentialRouteExtensions(input, g, zones); len(candidates) != 0 {
		t.Fatalf("仮想エッジを延長候補に含めました: %v", candidates)
	}
}

func TestSequentialRouteExtensionsTriesBothSidesWhenBothEndpointsAreInZones(t *testing.T) {
	g := graph.NewGraph(8)
	addFareExtensionEdge(g, "東京", "A", 1900, domain.JREast)
	addFareExtensionEdge(g, "A", "B", 10, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 10, domain.JREast)
	addFareExtensionEdge(g, "A", "X", 200, domain.JREast)
	addFareExtensionEdge(g, "B", "Y", 200, domain.JREast)
	zone := ticketdomain.SpecialZone{Name: "東京都区内", MinDistanceDeciKilo: 2000, MaxDistanceDeciKilo: 1 << 30, Stations: []string{"A", "B"}}
	zones := &ticketgraphio.SpecialZoneRegistry{
		Zones:          []ticketdomain.SpecialZone{zone},
		StationToZones: map[string][]ticketdomain.SpecialZone{"A": {zone}, "B": {zone}},
	}
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	candidates := sequentialRouteExtensions(input, g, zones)
	if len(candidates) != 2 {
		t.Fatalf("両端ゾーンの片側延長候補数が不正です: 実際=%v", candidates)
	}
}

func TestRouteExtensionPhysicalDistanceBound(t *testing.T) {
	g, err := (&ticketgraphio.JSONLoader{}).Load(graphdata.GetEdgesReader())
	if err != nil {
		t.Fatal(err)
	}
	for from := 0; from < g.NumStations(); from++ {
		for _, edge := range g.GetEdges(from) {
			if edge.GiseiKilo < edge.EigyoKilo || edge.GiseiKilo*5 > edge.EigyoKilo*6 {
				t.Fatalf("%s〜%s が延長探索の枝刈りの前提を満たしません: 営業キロ=%d、擬制キロ=%d", g.GetName(from), g.GetName(edge.ToID), edge.EigyoKilo, edge.GiseiKilo)
			}
		}
	}
}

type extensionProbeGraph struct {
	*graph.RailwayGraph
	endpoint int
	expanded bool
}

func (g *extensionProbeGraph) GetEdges(id int) []ticketdomain.TicketEdge {
	if id == g.endpoint {
		g.expanded = true
	}
	return g.RailwayGraph.GetEdges(id)
}

func TestRouteExtensionPrunesUnreachableThreshold(t *testing.T) {
	g := graph.NewGraph(4)
	addFareExtensionEdge(g, "東京", "A", 1000, domain.JREast)
	addFareExtensionEdge(g, "A", "B", 280, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 600, domain.JREast)
	b, c := g.GetOrAddID("B"), g.GetOrAddID("C")
	// Bまでは東京→A→Bが最短。Cまで延ばすと東京→Cが最短になり、営業キロが60kmを超えて増える。
	for _, id := range []int{b, c} {
		for i, edge := range g.Edges[id] {
			if edge.ToID == b || edge.ToID == c {
				g.Edges[id][i].GiseiKilo = 720
			}
		}
	}
	addFareExtensionEdge(g, "東京", "C", 1999, domain.JREast)
	input := []int{g.GetOrAddID("A"), b}
	probe := &extensionProbeGraph{RailwayGraph: g, endpoint: b}
	// 128km + 60km × 1.2 = 200km ちょうどなら、Bから先を探索しない。
	if got := sequentialRouteExtensions(input, probe, extensionTestZones("A", 2000)); probe.expanded || len(got) != 0 {
		t.Fatalf("上限が閾値と同じでも探索しました: %v", got)
	}
	if got := sequentialRouteExtensions(input, probe, extensionTestZones("A", 1998)); !reflect.DeepEqual(got, [][]int{{input[0], b, c}}) {
		t.Fatalf("最短経路が変わる候補を除外しました: %v", got)
	}
}

func TestSequentialRouteExtensionsLimitsAddedEigyoKilo(t *testing.T) {
	for _, added := range []domain.DeciKilo{600, 601} {
		for _, reverse := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d/reverse=%t", added, reverse), func(t *testing.T) {
				g := graph.NewGraph(16)
				addFareExtensionEdge(g, "東京", "A", 1000, domain.JREast)
				addFareExtensionEdge(g, "A", "B", 500, domain.JREast)
				want := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
				previous := "B"
				// 11駅間の延長で、従来の駅数制限が残っていないことも確認する。
				for i := 0; i < 11; i++ {
					next := fmt.Sprintf("E%d", i)
					distance := domain.DeciKilo(50)
					if i == 10 {
						distance = added - 500
					}
					addFareExtensionEdge(g, previous, next, distance, domain.JREast)
					want = append(want, g.GetOrAddID(next))
					previous = next
				}
				input := append([]int(nil), want[:2]...)
				if reverse {
					for i, j := 0, len(want)-1; i < j; i, j = i+1, j-1 {
						want[i], want[j] = want[j], want[i]
					}
					input[0], input[1] = input[1], input[0]
				}
				candidates := sequentialRouteExtensions(input, g, extensionTestZones("A", 2000))
				if added > 600 {
					if len(candidates) != 0 {
						t.Fatalf("60kmを超える延長候補: %v", candidates)
					}
				} else if len(candidates) != 1 || !reflect.DeepEqual(candidates[0], want) {
					t.Fatalf("60km以下の延長候補: 実際=%v 期待値=%v", candidates, want)
				}
			})
		}
	}
}

func extensionTestZones(station string, threshold domain.DeciKilo) *ticketgraphio.SpecialZoneRegistry {
	return extensionTestZonesNamed("東京都区内", station, threshold)
}

func extensionTestZonesNamed(name, station string, threshold domain.DeciKilo) *ticketgraphio.SpecialZoneRegistry {
	zone := ticketdomain.SpecialZone{Name: name, MinDistanceDeciKilo: threshold, MaxDistanceDeciKilo: 1 << 30, Stations: []string{station}}
	return &ticketgraphio.SpecialZoneRegistry{
		Zones:          []ticketdomain.SpecialZone{zone},
		StationToZones: map[string][]ticketdomain.SpecialZone{station: {zone}},
	}
}

func addFareExtensionEdge(g *graph.RailwayGraph, from, to string, eigyo domain.DeciKilo, company domain.CompanyID) {
	a := g.GetOrAddID(from)
	b := g.GetOrAddID(to)
	for _, edge := range []domain.Edge{
		{FromID: a, ToID: b, EigyoKilo: eigyo, GiseiKilo: eigyo, Company: company},
		{FromID: b, ToID: a, EigyoKilo: eigyo, GiseiKilo: eigyo, Company: company},
	} {
		g.AddEdge(ticketdomain.TicketEdge{Edge: edge})
	}
}

type extensionTestCorrector struct{}

func (extensionTestCorrector) Correct([]int, graph.Graph) ([]int, error) {
	return []int{99}, nil
}

func addExtensionTestEdge(g *graph.RailwayGraph, from, to string) {
	a := g.GetOrAddID(from)
	b := g.GetOrAddID(to)
	for _, edge := range []domain.Edge{
		{FromID: a, ToID: b, Company: domain.JREast},
		{FromID: b, ToID: a, Company: domain.JREast},
	} {
		g.AddEdge(ticketdomain.TicketEdge{Edge: edge})
	}
}

func TestSuburbanCheapestSkipsRouteExtensions(t *testing.T) {
	g := graph.NewGraph(3)
	addExtensionTestEdge(g, "A", "B")
	addExtensionTestEdge(g, "B", "C")
	for id := range g.Edges {
		for i := range g.Edges[id] {
			g.Edges[id][i].SuburbanArea = domain.SuburbanAreaTokyo
		}
	}
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	matcher, err := NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{InputPath: []string{"A", "B"}, OutputPath: []string{"A", "B", "C"}}}, g)
	if err != nil {
		t.Fatal(err)
	}
	for _, extensions := range []*RouteExtensionMatcher{matcher, nil} {
		got, _, err := SelectCheapestPathWithRouteExtensionsAndPreShinkansenPath(input, g, extensionTestCorrector{}, extensions, extensionTestZones("A", 2000), func([]int) (int, error) {
			t.Fatal("近郊区間内で延長候補を評価しました")
			return 0, nil
		})
		if err != nil || !reflect.DeepEqual(got, []int{99}) {
			t.Fatalf("通常補正が採用されません: %v %v", got, err)
		}
	}
	got, mode, err := CorrectPathForModeWithRouteExtensions(input, g, extensionTestCorrector{}, matcher, "cheapest")
	if err != nil || mode != "normal" || !reflect.DeepEqual(got, []int{99}) {
		t.Fatalf("経路=%v モード=%s エラー=%v", got, mode, err)
	}
}

type extensionCorrectorFunc func([]int, graph.Graph) ([]int, error)

func (f extensionCorrectorFunc) Correct(p []int, g graph.Graph) ([]int, error) { return f(p, g) }

func TestCheapestCorrectsBeforeExtendingAndKeepsCorrectedBase(t *testing.T) {
	g := graph.NewGraph(4)
	addExtensionTestEdge(g, "A", "B")
	addExtensionTestEdge(g, "B", "C")
	addExtensionTestEdge(g, "C", "D")
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	base := []int{g.GetOrAddID("B"), g.GetOrAddID("C")}
	extended := append(append([]int(nil), base...), g.GetOrAddID("D"))
	matcher, err := NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{InputPath: []string{"B", "C"}, OutputPath: []string{"B", "C", "D"}}}, g)
	if err != nil {
		t.Fatal(err)
	}
	for _, extensionFare := range []int{90, 100, 110} {
		calls := 0
		corrector := extensionCorrectorFunc(func(p []int, _ graph.Graph) ([]int, error) {
			calls++
			if !reflect.DeepEqual(p, input) {
				t.Fatal("補正入力が異なります")
			}
			return base, nil
		})
		var evaluated [][]int
		got, before, err := SelectCheapestPathWithRouteExtensionsAndPreShinkansenPath(input, g, corrector, matcher, nil, func(p []int) (int, error) {
			evaluated = append(evaluated, p)
			if reflect.DeepEqual(p, base) {
				return 100, nil
			}
			return extensionFare, nil
		})
		want := base
		if extensionFare < 100 {
			want = extended
		}
		if err != nil || calls != 1 || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(evaluated, [][]int{base, extended}) {
			t.Fatalf("運賃=%d 実際=%v 評価済み=%v 呼び出し回数=%d エラー=%v", extensionFare, got, evaluated, calls, err)
		}
		if extensionFare >= 100 && !reflect.DeepEqual(before, input) {
			t.Fatalf("展開前経路が失われました: %v", before)
		}
	}
}

func TestSpecificSectionExtensions(t *testing.T) {
	g, err := (&ticketgraphio.JSONLoader{}).Load(graphdata.GetEdgesReader())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path []string
		want string
	}{
		{[]string{"居能", "妻崎", "長門長沢", "雀田", "小野田港", "南小野田", "南中川"}, "小野田"},
		{[]string{"喜々津", "市布", "肥前古賀", "現川", "浦上", "西浦上", "道ノ尾", "（長）高田"}, "長与"},
		{[]string{"西大寺", "大多羅", "東岡山"}, ""},
		{[]string{"南中川", "南小野田", "小野田港", "雀田", "長門長沢", "妻崎", "居能"}, ""},
		{[]string{"日暮里", "尾久"}, ""},
		{[]string{"大沼", "鹿部"}, ""},
		{[]string{"鹿部", "渡島沼尻", "渡島砂原", "掛澗", "尾白内", "東森", "森", "駒ケ岳"}, ""},
		{[]string{"辰野", "川岸", "岡谷"}, ""},
		{[]string{"大阪", "新大阪"}, ""},
	} {
		p, err := resolveExtensionPath(tc.path, g)
		if err != nil {
			t.Fatal(err)
		}
		got := specificSectionExtensions(p, g, nil)
		if tc.want == "" {
			if len(got) != 0 {
				t.Errorf("%v を延長しました: %v", tc.path, got)
			}
			continue
		}
		if len(got) != 1 || g.GetName(got[0][len(got[0])-1]) != tc.want {
			t.Errorf("%v の延長先は %s のはずです: %v", tc.path, tc.want, got)
			continue
		}
		corrected, err := NewRule157Corrector().Correct(got[0], g)
		if err != nil || reflect.DeepEqual(corrected, got[0]) {
			t.Errorf("%v が選択経路に補正されません: %v", tc.path, err)
		}
	}
}

func TestNoExtensionWhenPartialRouteIsShorter(t *testing.T) {
	g, err := (&ticketgraphio.JSONLoader{}).Load(graphdata.GetEdgesReader())
	if err != nil {
		t.Fatal(err)
	}
	// 赤穂線は乗り通すと山陽本線より擬制キロが長いが、最後の途中駅までなら両方向とも短い。
	names := []string{"相生", "西相生", "坂越", "播州赤穂", "天和", "備前福河", "寒河", "日生", "伊里", "備前片上", "西片上", "伊部", "香登", "長船", "邑久", "大富", "西大寺", "大多羅", "東岡山"}
	p, err := resolveExtensionPath(names, g)
	if err != nil {
		t.Fatal(err)
	}
	reverse := slices.Clone(p[1:])
	slices.Reverse(reverse)
	for _, path := range [][]int{p[:len(p)-1], reverse} {
		if got := specificSectionExtensions(path, g, nil); len(got) != 0 {
			t.Errorf("赤穂線の途中駅までの経路に延長候補 %v", got)
		}
	}
	corrected, err := NewRule157Corrector().Correct(p, g)
	if err != nil || reflect.DeepEqual(corrected, p) {
		t.Errorf("赤穂線を乗り通す経路が補正されません: %v", err)
	}
}
