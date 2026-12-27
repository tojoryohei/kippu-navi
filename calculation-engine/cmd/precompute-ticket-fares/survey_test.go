package main

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/usecase"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestResumeCompletedOrigin(t *testing.T) {
	g := graph.NewGraph(2)
	g.GetOrAddID("A")
	g.GetOrAddID("B")
	g.GetOrAddID("仮想駅")
	for i := range 2 {
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: i, ToID: 1 - i, GiseiKilo: 10, EigyoKilo: 10}})
	}
	progress := newProgress(g)
	dir := t.TempDir()
	row := surveyRow{Counts: map[string]int{"DFS": 1}, Origin: "A", Fares: []int32{0, 500, 0}, Pairs: []surveyPair{{From: "A", To: "B", Mode: usecase.LowerFare}}}
	if err := saveJSON(filepath.Join(dir, "0.json"), row); err != nil {
		t.Fatal(err)
	}
	got, err := surveyRowFor(g, nil, 0, dir, progress)
	if err != nil || len(got.Pairs) != 1 || got.Fares[1] != 500 {
		t.Fatalf("再開結果=%v err=%v", got, err)
	}
	worker := usecase.NewSearchOptimalSplit(g, nil, nil).NewFareBatch().Worker()
	progress.begin(worker, "B", "A")
	msg := progress.status()
	for _, want := range []string{"駅対 1/2", "再利用 1", "保存済み発駅 1/2", "B→A", "DFS 0経路"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("進捗に%sがありません: %s", want, msg)
		}
	}
	progress.finish(worker, "営業キロ最短")
	progress.saveOrigin(nil)
	if counts := progress.snapshot(); counts["DFS"] != 1 || counts["営業キロ最短"] != 1 {
		t.Fatal(counts)
	}
	if msg := progress.status(); !strings.Contains(msg, "駅対 2/2") || strings.Contains(msg, "B→A") {
		t.Fatal(msg)
	}
}

func TestSurveyInputs(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"cmd/precompute-ticket-fares", "internal/domain", "internal/graphdata", "internal/ticket/usecase"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod")
	var manual []usecase.WaypointGroup
	hash := func() string {
		t.Helper()
		v, err := inputHash(manual)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	initial := hash()
	write(waypointPath)
	write("internal/ticket/usecase/extra_test.go")
	write("article.md")
	if hash() != initial {
		t.Fatal("生成物やテストの更新で再調査が必要になりました")
	}
	manual = []usecase.WaypointGroup{{Via: []string{"X", "Y"}, A: []string{"A"}, B: []string{"B"}}}
	withManual := hash()
	manual[0].Via = []string{"Y", "X"}
	if withManual == initial || hash() == withManual {
		t.Fatal("手動登録の追加または経由順の変更が検出できません")
	}
	for _, path := range []string{"internal/graphdata/edges.json", "internal/ticket/usecase/correction.go"} {
		before := hash()
		write(path)
		if hash() == before {
			t.Fatalf("%s の変更が検出できません", path)
		}
	}
}

func TestCompareSavedFares(t *testing.T) {
	g := graph.NewGraph(5)
	for _, s := range []string{"A", "B", "C", "D", "E"} {
		g.GetOrAddID(s)
	}
	row := surveyRow{Origin: "A", Fares: []int32{0, 500, 400, 500, 2147483647}, Pairs: []surveyPair{
		{From: "A", To: "B", Mode: usecase.LowerManual},
		{From: "A", To: "C", Mode: usecase.LowerFare},
		{From: "A", To: "D", Mode: "tie"},
	}}
	got, err := compareRow(g, 0, row, func(a, b int) int { return []int{0, 500, 420, 480}[b] })
	if err != nil || got.checked != 3 || got.lower != 2 || got.missedLower != 1 || got.missed != 1 || got.cheaper != 1 || len(got.differences) != 2 {
		t.Fatalf("比較結果=%+v err=%v", got, err)
	}
	if _, err := compareRow(g, 1, row, nil); err == nil {
		t.Fatal("発駅番号が異なる行を受理しました")
	}
}

func TestWaypointGroups(t *testing.T) {
	pairs := []surveyPair{
		{From: "A", To: "B", Via: "X"},
		{From: "C", To: "B", Via: "X"},
		{From: "B", To: "A", Via: "X"},
		{From: "D", To: "E", Via: "X"},
		{From: "C", To: "A", Via: "Y"},
	}
	groups, err := buildWaypointGroups(pairs)
	if err != nil {
		t.Fatal(err)
	}
	want := []usecase.WaypointGroup{
		{Via: []string{"X"}, A: []string{"A", "C"}, B: []string{"B"}},
		{Via: []string{"X"}, A: []string{"D"}, B: []string{"E"}},
		{Via: []string{"Y"}, A: []string{"A"}, B: []string{"C"}},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("経由駅または連結成分の混同: %+v", groups)
	}
	if _, err := buildWaypointGroups(append(pairs, surveyPair{From: "C", To: "A", Via: "X"})); err == nil {
		t.Fatal("二分できない駅対を見逃しました")
	}
}
