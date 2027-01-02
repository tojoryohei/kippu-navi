package usecase

import (
	"bytes"
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"slices"
	"testing"
)

func TestSuburbanTableRoundTrip(t *testing.T) {
	g := graph.NewGraph(3)
	addFareExtensionEdge(g, "A", "B", 10, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 20, domain.JREast)
	for _, edges := range g.Edges {
		for i := range edges {
			edges[i].SuburbanArea = domain.SuburbanAreaTokyo
		}
	}
	base := newSuburbanTable(g)
	base.values = []suburbanFare{{65535, 30, 31}, {100, 29, 30}, {0, 0, 0}}
	// 年版で距離が変わっても、駅の並びが同じなら年版間の差分を使える。
	nextGraph := g.Clone()
	nextGraph.Edges[0][0].EigyoKilo++
	next := newSuburbanTable(nextGraph)
	next.values = []suburbanFare{{100, 29, 30}, {200, 31, 32}, {0, 0, 0}}
	var buf bytes.Buffer
	if err := base.Write(&buf, 2026); err != nil {
		t.Fatal(err)
	}
	if err := base.WriteDelta(&buf, 2026, nil); err != nil {
		t.Fatal(err)
	}
	offset := buf.Len()
	if err := next.WriteDelta(&buf, 2028, base); err != nil {
		t.Fatal(err)
	}
	if string(buf.Bytes()[offset:offset+4]) != "SUY3" {
		t.Fatal("年版間の差分が使われていません")
	}
	// 各形式ともヘッダー10バイト、駅対ごとのuint16が3列、末尾のCRC32だけ。
	if want := 3 * (10 + len(base.values)*6 + 4); buf.Len() != want {
		t.Fatalf("表のサイズ=%d, 期待値=%d", buf.Len(), want)
	}
	for _, tc := range []struct {
		year       uint16
		graph      *graph.RailwayGraph
		prev, want *SuburbanTable
	}{{2026, g, nil, base}, {2026, g, nil, base}, {2028, nextGraph, base, next}} {
		got, err := ReadSuburbanTable(&buf, tc.graph, tc.year, tc.prev)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got.values, tc.want.values) {
			t.Fatalf("%d年版の復元結果が一致しません", tc.year)
		}
	}
	if err := base.WriteDelta(&buf, 2026, nil); err != nil {
		t.Fatal(err)
	}
	buf.Bytes()[buf.Len()-1] ^= 1
	if _, err := ReadSuburbanTable(&buf, g, 2026, nil); err == nil {
		t.Fatal("破損した表を受理しました")
	}
}

func TestSuburbanTableBypassedForSingleStationAndUncorrect(t *testing.T) {
	g := graph.NewGraph(3)
	addFareExtensionEdge(g, "A", "B", 200, domain.JREast)
	addFareExtensionEdge(g, "A", "C", 50, domain.JREast)
	addFareExtensionEdge(g, "C", "B", 50, domain.JREast)
	for _, edges := range g.Edges {
		for i := range edges {
			edges[i].SuburbanArea = domain.SuburbanAreaTokyo
		}
	}
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 500, "A C B": 300})
	// 表を参照すると、実際には安いC経由を選べない値にする。
	table := newSuburbanTable(g)
	for i := range table.values {
		table.values[i] = suburbanFare{700, 100, 100}
	}
	calc.corrector = &SuburbanAreaCorrector{table: table}
	path := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	for _, tc := range []struct {
		mode   string
		single SingleStationOptions
		want   int
	}{
		{"normal", SingleStationOptions{}, 500},
		{"normal", SingleStationOptions{DepartureSingleStation: true}, 300},
		{"cheapest", SingleStationOptions{ArrivalSingleStation: true}, 300},
		{"uncorrect", SingleStationOptions{}, 500},
	} {
		got, err := calc.CalculateWithPricing(path, nil, tc.mode, TicketPricingOptions{}, tc.single)
		if err != nil || got.Fare != tc.want {
			t.Fatalf("%+v: 運賃=%d、エラー=%v", tc, got.Fare, err)
		}
	}
}

func TestSuburbanTableResolvesEqualDistanceRoutes(t *testing.T) {
	g := graph.NewGraph(4)
	for _, pair := range [][2]string{{"A", "B"}, {"B", "D"}, {"A", "C"}, {"C", "D"}} {
		addFareExtensionEdge(g, pair[0], pair[1], 100, domain.JREast)
	}
	for _, edges := range g.Edges {
		for i := range edges {
			e := &edges[i]
			e.SuburbanArea = domain.SuburbanAreaTokyo
			e.IsTrainSpecificSection = g.GetName(e.FromID) == "C" || g.GetName(e.ToID) == "C"
		}
	}
	a, b, c, d := g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("C"), g.GetOrAddID("D")
	// 同距離の2経路で電車特定区間経由の方が安い。
	price := func(p []int) (int, error) {
		if slices.Contains(p, c) {
			return 300, nil
		}
		return 400, nil
	}
	s := NewSuburbanAreaCorrector(price)
	table, err := s.BuildSuburbanTable(g)
	if err != nil {
		t.Fatal(err)
	}
	s.table = table
	for _, ends := range [][2]int{{a, d}, {d, a}} {
		from, to := ends[0], ends[1]
		value := table.lookup(domain.SuburbanAreaTokyo, from, to)
		if value != (suburbanFare{300, 200, 200}) {
			t.Fatalf("近郊区間表=%+v", value)
		}
		input := []int{from, b, to}
		without, err := NewSuburbanAreaCorrector(price).Correct(input, g)
		if err != nil {
			t.Fatal(err)
		}
		path, err := s.Correct(input, g)
		if !slices.Equal(path, without) {
			t.Fatalf("表あり=%v 表なし=%v", path, without)
		}
		if err != nil || !slices.Equal(path, []int{from, c, to}) {
			t.Fatalf("補正経路=%v %v", path, err)
		}
	}
	// 事前計算した経路と同額・同距離なら入力を残す。
	s.fareEval = func([]int) (int, error) { return 300, nil }
	input := []int{a, b, d}
	if got, err := s.Correct(input, g); err != nil || !slices.Equal(got, input) {
		t.Fatalf("同額の補正経路=%v %v", got, err)
	}
}

func TestSuburbanExtensionDoesNotUseLongerCheapestPathAsLowerBound(t *testing.T) {
	g := graph.NewGraph(5)
	addFareExtensionEdge(g, "A", "B", 80, domain.JREast)
	addFareExtensionEdge(g, "A", "X", 50, domain.JREast)
	addFareExtensionEdge(g, "X", "B", 50, domain.JREast)
	addFareExtensionEdge(g, "B", "D", 200, domain.JREast)
	addFareExtensionEdge(g, "D", "Y", 50, domain.JREast)
	y := g.GetOrAddID("Y")
	a, b, x, d := g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("X"), g.GetOrAddID("D")
	for _, edges := range g.Edges {
		for i := range edges {
			e := &edges[i]
			e.SuburbanArea = domain.SuburbanAreaTokyo
			e.IsLocal = e.FromID == x || e.ToID == x || e.FromID == y || e.ToID == y
		}
	}
	s := NewSuburbanAreaCorrector(func(p []int) (int, error) {
		if slices.Contains(p, x) {
			return 300, nil
		}
		return 400, nil
	})
	table, err := s.BuildSuburbanTable(g)
	if err != nil {
		t.Fatal(err)
	}
	// A〜B単独では地方交通線経由の10kmが安い。A〜Dの採用経路は幹線経由の28km。
	if v := table.lookup(domain.SuburbanAreaTokyo, a, b); v.gisei != 100 {
		t.Fatalf("A〜Bの擬制キロ=%d", v.gisei)
	}
	// 2候補のうち、表の距離に一致するのはX経由だけ。入力との比較だけで確定する。
	calls := 0
	corrector := NewSuburbanAreaCorrector(func(path []int) (int, error) { calls++; return s.fareEval(path) })
	corrector.table = table
	input := []int{a, b}
	want, err := s.Correct(input, g)
	if err != nil {
		t.Fatal(err)
	}
	got, err := corrector.Correct(input, g)
	if err != nil || !slices.Equal(got, want) || !slices.Equal(got, []int{a, x, b}) || calls != 1 {
		t.Fatalf("表あり=%v 表なし=%v 評価回数=%d エラー=%v", got, want, calls, err)
	}
	// B・Dとも地方交通線に接するが、地方交通線だけでは接続しない。
	if !table.onlyGiseiCandidate(b, d) {
		t.Fatal("B〜Dの最短擬制キロを下限として利用できません")
	}
	for _, ends := range [][4]int{{a, b, d, d}, {d, d, b, a}} {
		from, to := ends[0], ends[3]
		bounds := suburbanExtensionBounds{table: table, input: ends[1:3], inputGisei: 200}
		chosen := table.lookup(domain.SuburbanAreaTokyo, from, to)
		if chosen.gisei != 280 || bounds.cannotContain(from, to, domain.DeciKilo(chosen.gisei)) {
			t.Fatalf("B〜Dを含む経路を誤って除外: %v, %+v", ends, chosen)
		}
	}
}

func TestSuburbanTableRejectsDifferentGraph(t *testing.T) {
	g := graph.NewGraph(3)
	for _, pair := range [][2]string{{"A", "B"}, {"A", "C"}, {"B", "C"}} {
		addFareExtensionEdge(g, pair[0], pair[1], 100, domain.JREast)
	}
	for _, edges := range g.Edges {
		for i := range edges {
			edges[i].SuburbanArea = domain.SuburbanAreaTokyo
		}
	}
	table := newSuburbanTable(g)
	var buf bytes.Buffer
	if err := table.Write(&buf, 2026); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		change func(*domain.Edge)
	}{
		{"営業キロ", func(e *domain.Edge) { e.EigyoKilo++ }},
		{"擬制キロ", func(e *domain.Edge) { e.GiseiKilo++ }},
		{"地方交通線", func(e *domain.Edge) { e.IsLocal = !e.IsLocal }},
		{"電車特定区間", func(e *domain.Edge) { e.IsTrainSpecificSection = !e.IsTrainSpecificSection }},
		{"近郊区間", func(e *domain.Edge) { e.SuburbanArea = domain.SuburbanAreaNone }},
		{"会社", func(e *domain.Edge) { e.Company = domain.JRCentral }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			other := g.Clone()
			tc.change(&other.Edges[0][0].Edge)
			if newSuburbanTable(other).stationCRC != table.stationCRC {
				t.Fatal("テスト用の駅の並びが変わっています")
			}
			if _, err := ReadSuburbanTable(bytes.NewReader(buf.Bytes()), other, 2026, nil); err == nil {
				t.Fatal("同じ駅の並びで辺が異なる表を受理しました")
			}
		})
	}
}
