package usecase

import (
	"calculation-engine/internal/graphdata"
	"calculation-engine/internal/ticket/infra/graphio"
	"slices"
	"strings"
	"testing"
)

// 各年版の実データで、入力する側・進行方向を入れ替えても両方の経路で
// 分割でき、互いの途中駅を接続しないことを確認する。
func TestSplitSelectionBranches(t *testing.T) {
	for _, next := range []bool{false, true} {
		reader := graphdata.GetEdgesReader()
		if next {
			reader = graphdata.GetEdges2028Reader()
		}
		g, err := (&graphio.JSONLoader{}).Load(reader)
		if err != nil {
			t.Fatal(err)
		}
		c := NewRouteTicketCalculator(g, nil, nil, nil, nil)
		c.SetEdition2028(next)
		specific := NewRule69Corrector()
		if next {
			specific = New2028Rule69Corrector()
		}
		if len(specific.rules) != 9 {
			t.Fatalf("第69条第1項の対象は全9号、実際は%d件", len(specific.rules))
		}
		for _, r := range slices.Concat(specific.rules, rule157CorrectorFor(next).rules) {
			if len(r.splitLines) > 0 {
				continue
			}
			first, err := resolveExtensionPath(r.from, g)
			if err != nil {
				t.Fatal(err)
			}
			second, err := resolveExtensionPath(r.to, g)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				checkSplitSelection(t, c, first, second)
				checkSplitSelection(t, c, second, first)
				slices.Reverse(first)
				slices.Reverse(second)
			}
		}
	}
}

func TestSplitAdjacentSpecificSections(t *testing.T) {
	g, err := (&graphio.JSONLoader{}).Load(graphdata.GetEdgesReader())
	if err != nil {
		t.Fatal(err)
	}
	c := NewRouteTicketCalculator(g, nil, nil, nil, nil)
	// 赤羽を共有する第2号と第3号。両方の別経路で分けるときも赤羽は1回だけ通る。
	names := strings.Fields("日暮里 尾久 赤羽 北赤羽 浮間舟渡 戸田公園 （北）戸田 北戸田 武蔵浦和 中浦和 南与野 与野本町 北与野 大宮")
	want, err := resolveExtensionPath(strings.Fields("王子 東十条 赤羽 川口 西川口 蕨"), g)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		steps := make([]ViaStep, len(names))
		for i, name := range names {
			steps[i].StationName = name
		}
		plan, _, err := c.prepareSplitPlan(steps, "cheapest")
		if err != nil {
			t.Fatal(err)
		}
		ids := plan.candidates()
		i, j := slices.Index(ids, want[0]), slices.Index(ids, want[len(want)-1])
		if i < 0 || j <= i {
			t.Fatalf("王子・蕨が両方必要です: %v", ids)
		}
		got, _, check := plan.segment(i, j, steps)
		if !slices.Equal(got, want) || !check.covers(want) || check.covers(want[1:]) || check.covers(want[:len(want)-1]) {
			t.Fatalf("赤羽をまたぐ分割券: %v、期待値 %v", got, want)
		}
		slices.Reverse(names)
		slices.Reverse(want)
	}
}

func checkSplitSelection(t *testing.T, c *RouteTicketCalculator, input, other []int) {
	t.Helper()
	steps := make([]ViaStep, len(input))
	for i, id := range input {
		steps[i].StationName = c.graph.GetName(id)
	}
	p, _, err := c.cheapestSplitPlan(steps, input)
	if err != nil {
		t.Fatal(steps, err)
	}
	ids := p.candidates()
	a, b := slices.Index(ids, input[1]), slices.Index(ids, other[1])
	if a < 0 || b < 0 {
		t.Fatalf("%v: 両経路の途中駅が必要です %v", steps, ids)
	}
	if mixed, _, _ := p.segment(min(a, b), max(a, b), steps); mixed != nil {
		t.Fatalf("別経路間の移動 %v", mixed)
	}
	for i := 1; i < len(other)-1; i++ {
		j := slices.Index(ids, other[i])
		if j < 0 {
			t.Fatalf("%v: 分割候補 %s がありません", steps, c.graph.GetName(other[i]))
		}
		first, _, before := p.segment(0, j, steps)
		last, _, after := p.segment(j, len(ids)-1, steps)
		if !slices.Equal(first, other[:i+1]) || !slices.Equal(last, other[i:]) {
			t.Fatalf("%v: 分割駅 %s の前後が不連続", steps, c.graph.GetName(other[i]))
		}
		if before.covers(other) || after.covers(other) {
			t.Fatal("別経路の分割駅を越えて延長できました")
		}
		if i > 1 {
			middle, _, check := p.segment(b, j, steps)
			if !slices.Equal(middle, other[1:i+1]) || check.coversSelection(other) {
				t.Fatalf("別経路内の分割券 %v", middle)
			}
		}
	}
}

func TestSplitSelectionExtensionEndpoints(t *testing.T) {
	g, err := (&graphio.JSONLoader{}).Load(graphdata.GetEdgesReader(), graphdata.GetShinkansenEdgesReader())
	if err != nil {
		t.Fatal(err)
	}
	rules := NewRule157Corrector()
	c := NewRouteTicketCalculator(g, nil, nil, nil, nil)
	c.splitCoverage.rules = rules
	for _, tc := range []struct {
		path, stop string
		allowed    bool
	}{
		{"宮木 辰野 川岸 岡谷 みどり湖 塩尻 洗馬", "岡谷", false},
		{"宮木 辰野 川岸 岡谷 みどり湖 塩尻 洗馬", "塩尻", true},
		{"大阪 新大阪 新神戸 西明石", "新神戸", false},
		{"西諫早 喜々津 市布 肥前古賀 現川 浦上 西浦上 道ノ尾 （長）高田 長与", "道ノ尾", true},
	} {
		path, err := resolveExtensionPath(strings.Fields(tc.path), g)
		if err != nil {
			t.Fatal(err)
		}
		corrected, err := rules.Correct(path, g)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := g.GetID(tc.stop)
		i := slices.Index(path, id)
		s := discountExtensionSearch{RouteTicketCalculator: c, input: path[:i+1]}
		if s.canUseSelectionExtension(path, corrected) != tc.allowed {
			t.Errorf("%s で %s 下車", tc.path, tc.stop)
		}
		s.input = path[i:]
		if !slices.Contains(corrected, id) && s.canUseSelectionExtension(path, corrected) {
			t.Errorf("%s で券面外の %s から乗車", tc.path, tc.stop)
		}
	}
}
