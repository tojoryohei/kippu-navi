package usecase_test

import (
	"testing"

	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	"calculation-engine/internal/pass/fare"
	"calculation-engine/internal/pass/graph"
	"calculation-engine/internal/pass/usecase"
)

func TestRoutePassSplit(t *testing.T) {
	g := graph.NewGraph(20)
	id := func(name string) int { return g.GetOrAddID(name) }

	// A - B - C のグラフを作成
	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{
		FromID: id("A"), ToID: id("B"),
		EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JREast,
	}})
	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{
		FromID: id("B"), ToID: id("C"),
		EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JREast,
	}})
	// C - D
	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{
		FromID: id("C"), ToID: id("D"),
		EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JREast,
	}})
	// X - Y - Z (各4km、計8km)
	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{
		FromID: id("X"), ToID: id("Y"),
		EigyoKilo: 40, GiseiKilo: 40, IsLocal: false, Company: domain.JREast,
	}})
	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{
		FromID: id("Y"), ToID: id("Z"),
		EigyoKilo: 40, GiseiKilo: 40, IsLocal: false, Company: domain.JREast,
	}})

	reg := fare.NewRegistry()

	// ダミーの運賃テーブル
	// 4km: 1000円
	// 8km: 1500円 (1500 < 1000 + 1000 なので X-Z は分割しない方が安い)
	// 10km: 1000円 (A-B, B-C用)
	// 20km: 2500円 (2500 > 1000 + 1000 なので A-C は分割した方が安い)
	// ...
	var dummyTable [101]passdomain.PassPrice
	for i := range dummyTable {
		if i <= 4 {
			dummyTable[i] = passdomain.PassPrice{OneMonth: 1000}
		} else if i <= 8 {
			dummyTable[i] = passdomain.PassPrice{OneMonth: 1500}
		} else if i <= 10 {
			dummyTable[i] = passdomain.PassPrice{OneMonth: 1000}
		} else if i <= 20 {
			dummyTable[i] = passdomain.PassPrice{OneMonth: 2500}
		} else {
			dummyTable[i] = passdomain.PassPrice{OneMonth: 4000}
		}
	}

	eastCalc := fare.NewEastCalculator(dummyTable, dummyTable)
	stdCalc := fare.NewStandardCalculator(dummyTable, dummyTable)
	reg.Register(domain.JREast, eastCalc)
	reg.Register(domain.JRCentral, stdCalc)

	addonFareReg := fare.NewAddonRegistry()
	addonChargeReg := fare.NewAddonRegistry()

	calc := usecase.NewCalculateAmount(
		g,
		reg,
		addonFareReg,
		addonChargeReg,
		fare.NewTrainSpecificSectionCalculator(dummyTable),
		fare.NewPathMatcher(),
		fare.NewPathMatcher(),
		nil,
	)

	calculator := usecase.NewRoutePassCalculator(g, calc, nil, nil)
	for _, tt := range []struct {
		names      []string
		total      int
		boundaries []string
	}{
		{[]string{"A", "B", "C"}, 2000, []string{"A", "B", "C"}},
		{[]string{"A", "B", "C", "D"}, 3000, []string{"A", "B", "C", "D"}},
		{[]string{"X", "Y", "Z"}, 1500, []string{"X", "Z"}},
	} {
		got, err := calculator.Split(tt.names, 1, "normal")
		if err != nil {
			t.Fatal(err)
		}
		if len(got.Results) != 1 || got.Results[0].TotalFare != tt.total {
			t.Fatalf("%v: %+v", tt.names, got.Results)
		}
		segments := got.Results[0].Segments
		if len(segments) != len(tt.boundaries)-1 {
			t.Fatalf("区間数: %v", segments)
		}
		for i, seg := range segments {
			if seg.DepartureStation != tt.boundaries[i] || seg.ArrivalStation != tt.boundaries[i+1] || seg.Fare.Fare != tt.total/len(segments) {
				t.Fatalf("区間: %+v", seg)
			}
		}
	}
	for _, names := range [][]string{{"A"}, {"A", "D"}} {
		if _, err := calculator.Split(names, 1, "normal"); err == nil {
			t.Errorf("不正な経路 %v", names)
		}
	}
}

// 複数パターンの最安値が返ることを確認するテスト
func TestRoutePassSplit_MultipleOptimalPaths(t *testing.T) {
	g := graph.NewGraph(20)
	id := func(name string) int { return g.GetOrAddID(name) }

	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{
		FromID: id("A"), ToID: id("B"), EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JREast,
	}})
	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{
		FromID: id("B"), ToID: id("C"), EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JREast,
	}})
	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{
		FromID: id("C"), ToID: id("D"), EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JREast,
	}})

	reg := fare.NewRegistry()

	// ダミー運賃:
	// 10km (1区間) = 1000円
	// 20km (2区間) = 2000円
	// 30km (3区間) = 3000円
	// -> この設定だと、「A-B-C-D」は
	// 1. 全通し: A-D (3000円)
	// 2. 1分割: A-B(1000), B-D(2000) -> 3000円
	// 3. 1分割: A-C(2000), C-D(1000) -> 3000円
	// 4. 2分割: A-B(1000), B-C(1000), C-D(1000) -> 3000円
	// すべてのパターンが3000円になり、4つの結果が返るはず
	var dummyTable [101]passdomain.PassPrice
	for i := range dummyTable {
		if i <= 10 {
			dummyTable[i] = passdomain.PassPrice{OneMonth: 1000}
		} else if i <= 20 {
			dummyTable[i] = passdomain.PassPrice{OneMonth: 2000}
		} else {
			dummyTable[i] = passdomain.PassPrice{OneMonth: 3000}
		}
	}

	eastCalc := fare.NewEastCalculator(dummyTable, dummyTable)
	stdCalc := fare.NewStandardCalculator(dummyTable, dummyTable)
	reg.Register(domain.JREast, eastCalc)
	reg.Register(domain.JRCentral, stdCalc)

	addonFareReg := fare.NewAddonRegistry()
	addonChargeReg := fare.NewAddonRegistry()

	calc := usecase.NewCalculateAmount(
		g, reg, addonFareReg, addonChargeReg,
		fare.NewTrainSpecificSectionCalculator(dummyTable),
		fare.NewPathMatcher(), fare.NewPathMatcher(), nil,
	)

	calculator := usecase.NewRoutePassCalculator(g, calc, nil, nil)
	result, err := calculator.Split([]string{"A", "B", "C", "D"}, 1, "normal")
	if err != nil {
		t.Fatalf("Split()で予期しないエラーが発生しました: %v", err)
	}

	got := result.Results
	if len(got) != 4 {
		t.Errorf("最適経路の期待件数は4件ですが、実際は%d件でした", len(got))
	}
	for i, res := range got {
		if res.TotalFare != 3000 {
			t.Errorf("Result %d 合計額 = %d, 期待値 3000", i, res.TotalFare)
		}
	}
}
