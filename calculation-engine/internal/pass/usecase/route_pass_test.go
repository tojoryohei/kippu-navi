package usecase

import (
	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	"calculation-engine/internal/pass/graph"
	"fmt"
	"reflect"
	"testing"
)

type routePassEvaluationFunc func([]int, int) (*CalculationResult, error)

func (f routePassEvaluationFunc) Execute(p []int, m int) (*CalculationResult, error) { return f(p, m) }

func TestRoutePassCorrectionAndExtensionBoundaries(t *testing.T) {
	g := graph.NewGraph(5)
	id := func(name string) int { return g.GetOrAddID(name) }
	a, b, c, d, x := id("A"), id("B"), id("C"), id("D"), id("X")
	for _, pair := range [][2]int{{a, b}, {b, c}, {c, d}, {a, x}, {x, d}} {
		for _, ends := range [][2]int{pair, {pair[1], pair[0]}} {
			g.AddEdge(passdomain.PassEdge{Line: "トウホ", Edge: domain.Edge{FromID: ends[0], ToID: ends[1], Company: domain.JREast, EigyoKilo: 10, GiseiKilo: 10}})
		}
	}
	rules := []passdomain.ResolvedBypassRule{{ShortcutPath: []int{a, b, c, d}, DetourPath: []int{a, x, d}}}
	evaluator := routePassEvaluationFunc(func(path []int, months int) (*CalculationResult, error) {
		amount := 800
		if reflect.DeepEqual(path, []int{a, b, c, d}) {
			amount = 600
		}
		distance := domain.DeciKilo((len(path) - 1) * 10)
		return &CalculationResult{Distances: RouteDistances{domain.JREast: {distance, distance}}, Fare: amount * months, BarrierFreeFee: 7 * months, Charge: 11 * months}, nil
	})
	calculator := NewRoutePassCalculator(g, evaluator, rules, rules)
	for _, months := range []int{1, 3, 6} {
		for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
			result, err := calculator.Split([]string{"B", "C"}, months, mode)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Results) != 1 || len(result.Results[0].Segments) != 1 {
				t.Fatalf("予期しない分割位置です: %+v", result)
			}
			segment := result.Results[0].Segments[0]
			if segment.DepartureStation != "B" || segment.ArrivalStation != "C" {
				t.Fatal("経路延長によって分割区間の境界が変化しました")
			}
			wantStart, wantEnd, amount := "B", "C", 818*months
			if mode == "cheapest" {
				wantStart, wantEnd, amount = "A", "D", 618*months
			}
			if segment.Fare.DepartureStation != wantStart || segment.Fare.ArrivalStation != wantEnd || segment.Fare.Fare != amount || result.Results[0].TotalFare != amount || result.Normal.Fare != amount {
				t.Fatalf("月数=%d モード=%s 結果=%+v 区間=%+v", months, mode, result, segment)
			}
		}
	}
	for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
		candidates, candidateErr := calculator.SplitCandidates([]string{"A", "X", "D"}, mode)
		wantCandidates := []string{"X"}
		if mode == "cheapest" {
			wantCandidates = []string{"B", "C"}
		}
		if candidateErr != nil || !reflect.DeepEqual(candidates, wantCandidates) {
			t.Fatalf("候補駅 %s: %v %v", mode, candidates, candidateErr)
		}
		extendedCandidates, candidateErr := calculator.SplitCandidates([]string{"B", "C"}, mode)
		if candidateErr != nil || len(extendedCandidates) != 0 {
			t.Fatalf("延長後の候補駅: %v %v", extendedCandidates, candidateErr)
		}
		result, err := calculator.CalculateWithDistances([]int{a, x, d}, 1, mode)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"A", "B", "C", "D"}
		if mode == "uncorrect" {
			want = []string{"A", "X", "D"}
		}
		wantDistance := domain.DeciKilo(30)
		if mode == "uncorrect" {
			wantDistance = 20
		}
		if result.InputDistances[domain.JREast] != (CompanyDistance{20, 20}) || result.CorrectedDistances[domain.JREast] != (CompanyDistance{wantDistance, wantDistance}) {
			t.Fatalf("モード=%s 補正前後の距離が不正です: %+v", mode, result)
		}
		if !reflect.DeepEqual(result.CorrectedPath, want) {
			t.Fatalf("モード=%s 経路=%v", mode, result.CorrectedPath)
		}
	}
	corrected := calculator.CorrectPath([]int{d, x, a})
	if !reflect.DeepEqual(corrected, []int{d, c, b, a}) {
		t.Fatalf("逆方向の補正=%v", corrected)
	}
}

func TestRoutePassResolvePathRejectsOversizedRoutes(t *testing.T) {
	g := graph.NewGraph(3000)
	names := make([]string, 3000)
	for i := range names {
		name := fmt.Sprintf("駅%d", i)
		names[i] = name
		g.GetOrAddID(name)
	}
	calculator := NewRoutePassCalculator(g, nil, nil, nil)
	if _, err := calculator.ResolvePath(names[:2999]); err != nil {
		t.Fatalf("上限の2999駅でエラーが発生しました: %v", err)
	}
	if _, err := calculator.ResolvePath(names); err != domain.ErrRouteTooLong {
		t.Fatalf("ResolvePath エラー = %v, 期待値 %v", err, domain.ErrRouteTooLong)
	}
}

func TestRoutePassCheapestRejectsLoopedExtensionCandidate(t *testing.T) {
	g := graph.NewGraph(4)
	a, b, c, x := g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("C"), g.GetOrAddID("X")
	rules := []passdomain.ResolvedBypassRule{{ShortcutPath: []int{a, b, c}, DetourPath: []int{a, x, c}}}
	evaluator := routePassEvaluationFunc(func(path []int, _ int) (*CalculationResult, error) {
		amount := 10
		if reflect.DeepEqual(path, []int{a, b, c}) {
			amount = 20
		}
		if domain.HasDuplicateStation(path) {
			amount = 1
		}
		distance := domain.DeciKilo((len(path) - 1) * 10)
		return &CalculationResult{Distances: RouteDistances{domain.JREast: {distance, distance}}, Fare: amount}, nil
	})
	calculator := NewRoutePassCalculator(g, evaluator, rules, rules)
	result, err := calculator.Calculate([]int{b, c}, 1, "cheapest")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(result.CorrectedPath, []string{"B", "C"}) || result.Fare != 10 {
		t.Fatalf("循環する候補経路が選択されています: %+v", result)
	}
}

func TestTokyoSogaWholeSectionCandidate(t *testing.T) {
	g := graph.NewGraph(0)
	resolve := func(name string) (int, bool) { return g.GetOrAddID(name), true }
	rules, err := passdomain.NewDefaultBypassRegistry().ResolveIDs(resolve)
	if err != nil {
		t.Fatal(err)
	}
	candidates, err := passdomain.NewWholeSectionCandidateRegistry().ResolveIDs(resolve)
	if err != nil {
		t.Fatal(err)
	}
	calculator := NewRoutePassCalculator(g, nil, rules, candidates)
	tokyoSoga := candidates[len(candidates)-1]
	if g.GetName(tokyoSoga.ShortcutPath[0]) != "東京" || g.GetName(tokyoSoga.ShortcutPath[len(tokyoSoga.ShortcutPath)-1]) != "蘇我" {
		t.Fatal("第5号の東京・蘇我間が未登録です")
	}
	if got := calculator.CorrectPath(tokyoSoga.DetourPath); !reflect.DeepEqual(got, tokyoSoga.DetourPath) {
		t.Fatal("通常の経路補正で京葉線経由が置換されました")
	}
	input := []int{g.GetOrAddID("八丁堀"), g.GetOrAddID("東京"), g.GetOrAddID("新日本橋")}
	if !containsPath(calculator.cheapestCandidates(input), tokyoSoga.ShortcutPath) {
		t.Fatal("東京・蘇我間の総武本線・外房線経由が最安候補にありません")
	}
	// 京葉線の支線で両経路を結ぶ乗り方は、第5号のどちらの経路にも収まらない。
	branch := []int{g.GetOrAddID("市川塩浜"), g.GetOrAddID("西船橋")}
	if containsPath(calculator.cheapestCandidates(branch), tokyoSoga.ShortcutPath) {
		t.Fatal("市川塩浜・西船橋間を通る入力に東京・蘇我間の定期券が加わりました")
	}
}
