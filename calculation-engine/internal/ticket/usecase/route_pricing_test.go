package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/split"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/fare"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

func pricingTestCalculator(t testing.TB, g *graph.RailwayGraph, prices map[string]int) *RouteTicketCalculator {
	t.Helper()
	matcher := fare.NewPathMatcher()
	// 候補ごとの運賃を固定し、探索結果を実際の運賃表から独立させる。
	for key, amount := range prices {
		var ids []int
		for _, name := range strings.Fields(key) {
			ids = append(ids, g.GetOrAddID(name))
		}
		if err := matcher.Insert(ids, amount); err != nil {
			t.Fatal(err)
		}
	}
	zones := &graphio.SpecialZoneRegistry{StationToZones: map[string][]ticketdomain.SpecialZone{}}
	calc := NewCalculateAmount(g, fare.NewRegistry(), nil, fare.NewTrainSpecificSectionCalculator(), matcher, nil, nil, nil)
	evaluator := NewTicketSegmentEvaluator(calc, NewSpecialZoneApplier(g, zones), nil, zones, g)
	return NewRouteTicketCalculator(g, NewPipelineCorrector(), evaluator, nil, zones)
}

func TestPricingComparesExistingExtensionsAfterDiscount(t *testing.T) {
	g := graph.NewGraph(3)
	addFareExtensionEdge(g, "A", "B", 950, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 60, domain.JRCentral)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 1000, "A B C": 900})
	var err error
	calc.extensions, err = NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{InputPath: []string{"A", "B"}, OutputPath: []string{"A", "B", "C"}}}, g)
	if err != nil {
		t.Fatal(err)
	}
	path := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	steps := []ViaStep{{StationName: "A"}, {StationName: "B"}}
	for _, tc := range []struct {
		passenger, discount string
		wantEnd             string
		wantFare            int
		applied             bool
	}{
		{"adult", "none", "C", 900, false},
		{"child", "none", "C", 450, false},
		{"adult", "east40", "B", 600, true},
		{"adult", "student", "C", 720, true},
		{"adult", "disability", "C", 450, true},
	} {
		got, err := calc.CalculateWithPricing(path, steps, "cheapest", TicketPricingOptions{tc.passenger, tc.discount})
		if err != nil || got.ArrivalStation != tc.wantEnd || got.Fare != tc.wantFare || got.DiscountApplied != tc.applied {
			t.Fatalf("利用者=%s、割引=%s: 結果=%+v、エラー=%v", tc.passenger, tc.discount, got, err)
		}
		single, err := calc.CalculateWithPricing(path, steps, "cheapest", TicketPricingOptions{tc.passenger, tc.discount}, SingleStationOptions{DepartureSingleStation: true, ArrivalSingleStation: true})
		if err != nil || single.ArrivalStation != got.ArrivalStation || single.Fare != got.Fare {
			t.Fatalf("特例対象外では単駅指定でも延長・運賃を維持する: %+v、%v", single, err)
		}
		wantDistance := domain.DeciKilo(950)
		if tc.wantEnd == "C" {
			wantDistance += 60
		}
		if got.TotalEigyoKilo != int(wantDistance) || got.CorrectedDistances[domain.JREast].EigyoKilo+got.CorrectedDistances[domain.JRCentral].EigyoKilo != wantDistance {
			t.Fatalf("採用経路と距離表が不一致: %+v", got)
		}
	}
	baseline, _, err := calc.Calculate(path, steps, "cheapest")
	if err != nil || baseline.ArrivalStation != "C" || baseline.Fare != 900 {
		t.Fatalf("既存の大人運賃計算が変化: %+v、%v", baseline, err)
	}
}

func TestPricingSuburbanComparesUndiscountedAdultFares(t *testing.T) {
	g := graph.NewGraph(5)
	addFareExtensionEdge(g, "A", "B", 95, domain.JRCentral)
	addFareExtensionEdge(g, "A", "X", 50, domain.JREast)
	addFareExtensionEdge(g, "X", "B", 50, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 10, domain.Other)
	addFareExtensionEdge(g, "C", "D", 100, domain.JRCentral)
	for id := range g.Edges {
		for i := range g.Edges[id] {
			edge := &g.Edges[id][i]
			if edge.Company != domain.Other {
				edge.SuburbanArea = domain.SuburbanAreaTokyo
			}
			if (g.GetName(id) == "A" && g.GetName(edge.ToID) == "B") || (g.GetName(id) == "B" && g.GetName(edge.ToID) == "A") {
				edge.IsLocal = true
				edge.GiseiKilo = 105
			}
		}
	}
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 500, "A X B": 700, "C D": 200, "A B C D": 1000, "A X B C D": 1100})
	calc.corrector = NewSuburbanAreaCorrector(nil)
	for _, tc := range []struct {
		names    []string
		wantFare int
	}{
		{[]string{"A", "B"}, 500},
		{[]string{"A", "B", "C", "D"}, 1000},
	} {
		var path []int
		var steps []ViaStep
		for _, name := range tc.names {
			path = append(path, g.GetOrAddID(name))
			steps = append(steps, ViaStep{StationName: name})
		}
		got, err := calc.CalculateWithPricing(path, steps, "normal", TicketPricingOptions{DiscountID: "east40"})
		// 東日本経由は割引後なら安いが、無割引の大人運賃では東海経由を選ぶ。
		// 私鉄を挟む場合も同じ基準で選び、割引条件は採用した経路全体で判定する。
		if err != nil || got.Fare != tc.wantFare || got.DiscountApplied {
			t.Fatalf("経路=%v: 結果=%+v、エラー=%v", tc.names, got, err)
		}
	}
}

func TestPricingCombinesBothEnds(t *testing.T) {
	g := graph.NewGraph(4)
	addFareExtensionEdge(g, "X", "A", 60, domain.JREast)
	addFareExtensionEdge(g, "A", "B", 900, domain.JREast)
	addFareExtensionEdge(g, "B", "Y", 60, domain.JREast)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 1000, "X A B": 1000, "A B Y": 1000, "X A B Y": 1000})
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	steps := []ViaStep{{StationName: "A"}, {StationName: "B"}}
	got, err := calc.CalculateWithPricing(input, steps, "cheapest", TicketPricingOptions{DiscountID: "student"})
	// 両端を延ばせば割引対象になるが、片側だけでは閾値を超えない。
	if err != nil || got.DepartureStation != "X" || got.ArrivalStation != "Y" || got.Fare != 800 || !got.DiscountApplied {
		t.Fatalf("両端延長を期待: %+v、%v", got, err)
	}
}

func TestPricingExtensionBeyondTenStations(t *testing.T) {
	g := graph.NewGraph(20)
	for i := 0; i < 15; i++ {
		addFareExtensionEdge(g, fmt.Sprint(i), fmt.Sprint(i+1), 80, domain.JREast)
	}
	input := []int{g.GetOrAddID("0"), g.GetOrAddID("1")}
	calc := pricingTestCalculator(t, g, map[string]int{"0 1": 2600})
	got, err := calc.CalculateWithPricing(input, nil, "cheapest", TicketPricingOptions{DiscountID: "disability"})
	if err != nil || got.TotalEigyoKilo != 1040 {
		t.Fatalf("結果=%+v、エラー=%v", got, err)
	}
}

type thresholdTestCorrector struct{}

func (thresholdTestCorrector) Correct(path []int, _ graph.Graph) ([]int, error) {
	if len(path) == 3 {
		return slices.Clone(path[:2]), nil
	}
	return slices.Clone(path), nil
}

func TestDisabilityChecksInputBeforeCorrectionAndSplit(t *testing.T) {
	g := graph.NewGraph(3)
	addFareExtensionEdge(g, "A", "B", 950, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 60, domain.Other)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 1000})
	// 補正器が末尾の会社線を取り除く場合も、入力時点でエラーにする。
	calc.corrector = thresholdTestCorrector{}
	steps := []ViaStep{{StationName: "A"}, {StationName: "B"}, {StationName: "C"}}
	path, err := calc.ResolvePath(steps)
	if err != nil {
		t.Fatal(err)
	}
	options := TicketPricingOptions{DiscountID: "disability"}
	if _, err := calc.CalculateWithPricing(path, steps, "normal", options); err != domain.ErrDisabilityDiscountPrivateLine {
		t.Fatalf("運賃計算: %v", err)
	}
	if _, err := calc.SplitWithPricing(steps, "normal", options); err != domain.ErrDisabilityDiscountPrivateLine {
		t.Fatalf("分割検索: %v", err)
	}
}

func TestDisabilityExtensionSkipsPrivateLines(t *testing.T) {
	g := graph.NewGraph(4)
	addFareExtensionEdge(g, "A", "B", 950, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 60, domain.Other)
	addFareExtensionEdge(g, "C", "D", 60, domain.JRCentral)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 1000, "A B C D": 1100})
	path := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	got, err := calc.CalculateWithPricing(path, []ViaStep{{StationName: "A"}, {StationName: "B"}}, "cheapest", TicketPricingOptions{DiscountID: "disability"})
	if err != nil || got.ArrivalStation != "B" || got.Fare != 1000 || got.DiscountApplied {
		t.Fatalf("会社線を経由せず元のJR運賃を期待: %+v、%v", got, err)
	}
}

func TestPricingContinuesAfterCorrectedDistanceFallsBelowThreshold(t *testing.T) {
	g := graph.NewGraph(4)
	addFareExtensionEdge(g, "A", "B", 950, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 60, domain.JREast)
	addFareExtensionEdge(g, "C", "D", 20, domain.JREast)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 1000, "A B C D": 1000})
	calc.corrector = thresholdTestCorrector{}
	var err error
	calc.extensions, err = NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{InputPath: []string{"A", "B"}, OutputPath: []string{"A", "B", "C"}}}, g)
	if err != nil {
		t.Fatal(err)
	}
	p := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	got, err := calc.CalculateWithPricing(p, []ViaStep{{StationName: "A"}, {StationName: "B"}}, "cheapest", TicketPricingOptions{DiscountID: "student"})
	if err != nil || got.ArrivalStation != "D" || got.Fare != 800 || !got.DiscountApplied {
		t.Fatalf("%+v %v", got, err)
	}
	if got.InputDistances[domain.JREast] != (CompanyDistance{950, 950}) || got.CorrectedDistances[domain.JREast] != (CompanyDistance{1030, 1030}) {
		t.Fatalf("延長前後の距離が不正: 入力=%+v、補正後=%+v", got.InputDistances, got.CorrectedDistances)
	}
}

func TestPricingExtensionRejectsTurnaroundOverlap(t *testing.T) {
	g := graph.NewGraph(5)
	for _, edge := range [][2]string{{"御茶ノ水", "神田"}, {"神田", "東京"}, {"神田", "秋葉原"}, {"秋葉原", "御徒町"}} {
		addFareExtensionEdge(g, edge[0], edge[1], 450, domain.JREast)
	}
	calc := pricingTestCalculator(t, g, map[string]int{"御茶ノ水 神田 東京": 1000, "御茶ノ水 神田 秋葉原 御徒町": 1100})
	calc.corrector = NewPipelineCorrector(NewShinkansenOverlapCorrector())
	path := []int{g.GetOrAddID("御茶ノ水"), g.GetOrAddID("神田"), g.GetOrAddID("東京")}
	steps := []ViaStep{{StationName: "御茶ノ水"}, {StationName: "神田"}, {StationName: "東京"}}
	got, err := calc.CalculateWithPricing(path, steps, "cheapest", TicketPricingOptions{DiscountID: "student"})
	// 学割で安くなる場合でも、神田を再通過する延長は採用しない。
	if err != nil || got.ArrivalStation != "東京" || got.TotalEigyoKilo != 900 || got.Fare != 1000 || got.DiscountApplied {
		t.Fatalf("元の経路の運賃を期待しました: %+v、%v", got, err)
	}
}

func TestPricingKeepsCheaperBaselineAndCompanyConditions(t *testing.T) {
	for _, tc := range []struct {
		company                 domain.CompanyID
		extensionFare, wantFare int
		wantEnd                 string
		applied                 bool
	}{
		{domain.JREast, 1100, 770, "C", true},
		{domain.JRCentral, 1100, 1000, "B", false},
		{domain.JREast, 1800, 1000, "B", false},
	} {
		g := graph.NewGraph(3)
		addFareExtensionEdge(g, "A", "B", 950, domain.JREast)
		addFareExtensionEdge(g, "B", "C", 60, tc.company)
		calc := pricingTestCalculator(t, g, map[string]int{"A B": 1000, "A B C": tc.extensionFare})
		p := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
		got, err := calc.CalculateWithPricing(p, []ViaStep{{StationName: "A"}, {StationName: "B"}}, "cheapest", TicketPricingOptions{DiscountID: "otona30"})
		if err != nil || got.Fare != tc.wantFare || got.DiscountApplied != tc.applied || got.ArrivalStation != tc.wantEnd {
			t.Fatalf("延長後の会社=%v、運賃=%d: 結果=%+v、エラー=%v", tc.company, tc.extensionFare, got, err)
		}
	}
}

func TestPricingExtensionOrder(t *testing.T) {
	for _, tc := range []struct {
		name               string
		originFare         int
		wantStart, wantEnd string
		wantFare           int
	}{
		{"着側が安い", 1200, "A", "Y", 880},
		{"発側がさらに安い", 900, "X", "B", 720},
		{"同額は着側を維持", 1100, "A", "Y", 880},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := graph.NewGraph(5)
			addFareExtensionEdge(g, "A", "B", 950, domain.JREast)
			addFareExtensionEdge(g, "B", "Y", 60, domain.JREast)
			addFareExtensionEdge(g, "B", "Z", 60, domain.JREast)
			addFareExtensionEdge(g, "X", "A", 60, domain.JREast)
			calc := pricingTestCalculator(t, g, map[string]int{"A B": 1000, "A B Y": 1100, "A B Z": 1200, "X A B": tc.originFare, "X A B Y": 1200})
			got, err := calc.CalculateWithPricing([]int{g.GetOrAddID("A"), g.GetOrAddID("B")}, []ViaStep{{StationName: "A"}, {StationName: "B"}}, "cheapest", TicketPricingOptions{DiscountID: "student"})
			if err != nil || got.DepartureStation != tc.wantStart || got.ArrivalStation != tc.wantEnd || got.Fare != tc.wantFare {
				t.Fatalf("%+v %v", got, err)
			}
			for _, mode := range []string{"normal", "uncorrect"} {
				original, err := calc.CalculateWithPricing([]int{g.GetOrAddID("A"), g.GetOrAddID("B")}, []ViaStep{{StationName: "A"}, {StationName: "B"}}, mode, TicketPricingOptions{DiscountID: "student"})
				if err != nil || original.DepartureStation != "A" || original.ArrivalStation != "B" || original.Fare != 1000 || original.DiscountApplied {
					t.Fatalf("%sで延長した: %+v、%v", mode, original, err)
				}
			}
		})
	}
}

func TestPricingExtensionFromSuburbanArea(t *testing.T) {
	g := graph.NewGraph(3)
	addFareExtensionEdge(g, "A", "B", 950, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 60, domain.JREast)
	for _, name := range []string{"A", "B"} {
		id, _ := g.GetID(name)
		for i := range g.Edges[id] {
			if g.GetName(g.Edges[id][i].ToID) != "C" {
				g.Edges[id][i].SuburbanArea = domain.SuburbanAreaTokyo
			}
		}
	}
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 1000, "A B C": 500})
	var err error
	calc.extensions, err = NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{InputPath: []string{"A", "B"}, OutputPath: []string{"A", "B", "C"}}}, g)
	if err != nil {
		t.Fatal(err)
	}
	for _, discount := range []string{"none", "student"} {
		got, err := calc.CalculateWithPricing([]int{g.GetOrAddID("A"), g.GetOrAddID("B")}, []ViaStep{{StationName: "A"}, {StationName: "B"}}, "cheapest", TicketPricingOptions{DiscountID: discount})
		want, end := 1000, "B"
		if discount == "student" {
			want, end = 400, "C"
		}
		if err != nil || got.Fare != want || got.ArrivalStation != end {
			t.Fatalf("%s: %+v %v", discount, got, err)
		}
	}
}

func TestPricingExtendsEvenWhenAlreadyDiscounted(t *testing.T) {
	for _, distance := range []domain.DeciKilo{999, 1000, 1001} {
		g := graph.NewGraph(3)
		addFareExtensionEdge(g, "A", "B", distance, domain.JREast)
		addFareExtensionEdge(g, "B", "C", 60, domain.JREast)
		calc := pricingTestCalculator(t, g, map[string]int{"A B": 1000, "A B C": 500})
		input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
		steps := []ViaStep{{StationName: "A"}, {StationName: "B"}}
		got, err := calc.CalculateWithPricing(input, steps, "cheapest", TicketPricingOptions{DiscountID: "student"})
		if err != nil || got.ArrivalStation != "C" || got.Fare != 400 {
			t.Fatalf("distance=%d: %+v %v", distance, got, err)
		}
		calc.extensions, err = NewRouteExtensionMatcher([]ticketdomain.RouteExtension{{InputPath: []string{"A", "B"}, OutputPath: []string{"A", "B", "C"}}}, g)
		if err != nil {
			t.Fatal(err)
		}
		got, err = calc.CalculateWithPricing(input, steps, "cheapest", TicketPricingOptions{DiscountID: "student"})
		if err != nil || got.ArrivalStation != "C" || got.Fare != 400 {
			t.Fatalf("既存延長: %+v %v", got, err)
		}
	}
}

func TestSplitPricingChoosesDiscountedPartition(t *testing.T) {
	g := graph.NewGraph(3)
	addFareExtensionEdge(g, "A", "B", 600, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 600, domain.JREast)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 450, "B C": 450, "A B C": 1000})
	steps := []ViaStep{{StationName: "A"}, {StationName: "B"}, {StationName: "C"}}
	for _, tc := range []struct {
		pricing        TicketPricingOptions
		total, tickets int
		applied        bool
	}{
		{TicketPricingOptions{}, 900, 2, false},
		{TicketPricingOptions{DiscountID: "student"}, 800, 1, true},
		{TicketPricingOptions{DiscountID: "disability"}, 500, 1, true},
		{TicketPricingOptions{PassengerType: "child"}, 440, 2, false},
	} {
		got, err := calc.SplitWithPricing(steps, "normal", tc.pricing)
		if err != nil {
			t.Fatal(err)
		}
		plan := got.Results[0]
		if plan.TotalFare != tc.total || len(plan.Segments) != tc.tickets || plan.Segments[0].Fare.DiscountApplied != tc.applied {
			t.Fatalf("%+v: %+v", tc.pricing, got)
		}
	}
}

func TestPricingComparesBranchesAndStationsBeyondThreshold(t *testing.T) {
	g := graph.NewGraph(6)
	addFareExtensionEdge(g, "A", "B", 950, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 60, domain.JREast)
	addFareExtensionEdge(g, "B", "X", 60, domain.JREast)
	addFareExtensionEdge(g, "X", "Y", 70, domain.JREast)
	addFareExtensionEdge(g, "Y", "Z", 600, domain.JREast)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 1900, "A B C": 2200, "A B X": 2100, "A B X Y": 2000, "A B X Y Z": 1810})
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	got, err := calc.CalculateWithPricing(input, nil, "cheapest", TicketPricingOptions{DiscountID: "student"})
	if err != nil || got.ArrivalStation != "Z" || got.Fare != 1440 {
		t.Fatalf("結果=%+v、エラー=%v", got, err)
	}
}

func TestPricingRejectsInternalRewriteInRegisteredFares(t *testing.T) {
	g := graph.NewGraph(5)
	for _, pair := range [][2]string{{"A", "B"}, {"B", "C"}, {"A", "X"}, {"X", "C"}, {"C", "D"}} {
		addFareExtensionEdge(g, pair[0], pair[1], 450, domain.JREast)
	}
	calc := pricingTestCalculator(t, g, map[string]int{"A B C": 1000, "A X C D": 600})
	p := []int{g.GetOrAddID("A"), g.GetOrAddID("B"), g.GetOrAddID("C")}
	got, err := calc.CalculateWithPricing(p, nil, "cheapest", TicketPricingOptions{DiscountID: "disability"})
	if err != nil || got.Fare != 1000 || got.ArrivalStation != "C" {
		t.Fatalf("%+v %v", got, err)
	}
}

// 小さなグラフで延長可能な組を全列挙し、運賃による枝刈りで結果が変わらないことを確認する。
func TestPricingExtensionsAgainstAllEndpointPairs(t *testing.T) {
	g := graph.NewGraph(12)
	front := []string{"A", "P", "Q", "R"}
	back := []string{"B", "X", "Y", "Z"}
	for _, leg := range [][]string{front, back} {
		addFareExtensionEdge(g, leg[0], leg[1], 43, domain.JREast)
		addFareExtensionEdge(g, leg[1], leg[2], 102, domain.JRCentral)
		addFareExtensionEdge(g, leg[2], leg[3], 91, domain.JRCentral)
	}
	addFareExtensionEdge(g, "A", "B", 915, domain.JREast)
	calc := pricingTestCalculator(t, g, nil)
	var route []int
	for _, name := range strings.Fields("R Q P A B X Y Z") {
		route = append(route, g.GetOrAddID(name))
	}
	input := route[3:5] // A〜B
	for _, discount := range TicketDiscounts {
		if discount.MinEigyoKilo != 1000 {
			continue
		}
		o := TicketPricingOptions{DiscountID: discount.ID}
		want := math.MaxInt
		for i := range front {
			for j := range back {
				f, err := calc.CalculateWithPricing(route[3-i:5+j], nil, "normal", o)
				if err != nil {
					t.Fatal(err)
				}
				if i+j == 0 || f.DiscountApplied {
					want = min(want, f.Fare)
				}
			}
		}
		got, err := calc.CalculateWithPricing(input, nil, "cheapest", o)
		if err != nil || got.Fare != want {
			t.Errorf("%s: 最安=%+v、全列挙=%d、エラー=%v", discount.ID, got, want, err)
		}
	}
}

func TestSuburbanChoiceCacheReplacesOldestPair(t *testing.T) {
	var c suburbanChoiceCache
	for to := 1; to <= maxSuburbanChoices; to++ {
		c.store([2]int{0, to}, suburbanChoice{limit: 1001})
	}
	// 登録済みの駅対を更新しても、別の駅対を追い出さない。
	c.store([2]int{0, 2}, suburbanChoice{limit: 1011})
	newest := [2]int{0, maxSuburbanChoices + 1}
	c.store(newest, suburbanChoice{limit: 1021})
	_, oldest := c.lookup([2]int{0, 1})
	updated, _ := c.lookup([2]int{0, 2})
	added, _ := c.lookup(newest)
	if oldest || len(c.entries) != maxSuburbanChoices || updated.limit != 1011 || added.limit != 1021 {
		t.Fatal("上限を保ったまま最初に登録した駅対だけを入れ替える")
	}
}

func TestSuburbanChoiceRechecksInputAndSpecialFare(t *testing.T) {
	key := [2]int{0, 4}
	cache := newPricingSearchCache()
	g := graph.NewGraph(5)
	for i := range 5 {
		g.GetOrAddID(fmt.Sprint(i))
	}
	matcher := fare.NewPathMatcher()
	if err := matcher.Insert([]int{0, 2, 4}, 1000); err != nil {
		t.Fatal(err)
	}
	cache.extensionIndex = buildExtensionIndex(g, matcher)
	// 着駅IDの下位6ビットが同じでも、特定運賃をほかの駅対に適用しない。
	if len(cache.specialPaths([2]int{0, 68})) != 0 {
		t.Fatal("特定運賃の駅対が衝突した")
	}
	cache.suburbanChoices.store(key, suburbanChoice{path: []int{0, 1, 4}, limit: 1001})
	indexed := &SuburbanTable{values: make([]suburbanFare, 1)}
	indexed.areas[domain.SuburbanAreaTokyo] = suburbanAreaIndex{stations: []int{0, 4}, rank: []int{1, 0, 0, 0, 2}}
	for _, table := range []*SuburbanTable{indexed, nil} {
		// 除外不可と除外可能のどちらも、次の券には引き継がない。
		for _, via := range []int{1, 2, 3, 1} {
			cache.suburbanLimits.reset(table)
			b := suburbanExtensionBounds{table: table, cache: cache, input: []int{0, via}}
			// 補正経路に残る券と特定運賃がある券は、他の券の結果から除外できない。
			if b.reject(0, 4, 1000) || b.reject(0, 4, 1001) != (via == 3) || b.excluded(4, 0, 1001) {
				t.Errorf("表あり=%t 経由駅=%d の枝刈り判定が不正", table != nil, via)
			}
		}
	}
}

func TestExtensionRechecksOverlapAfterPriorCorrection(t *testing.T) {
	g := graph.NewGraph(4)
	addFareExtensionEdge(g, "A", "B", 400, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 400, domain.JREast)
	addFareExtensionEdge(g, "C", "D", 400, domain.JREast)
	for _, edges := range g.Edges {
		for i := range edges {
			edges[i].SuburbanArea = domain.SuburbanAreaTokyo
		}
	}
	s := discountExtensionSearch{RouteTicketCalculator: pricingTestCalculator(t, g, nil), input: []int{0, 1}}
	// 先行補正で生じた折り返しは、近郊区間の最安経路への置換前に検出する。
	pipeline := NewPipelineCorrector(fixedPathCorrector{path: []int{0, 1, 2, 1, 2, 3}}, NewSuburbanAreaCorrector(nil))
	if _, err := s.extensionCorrector(pipeline, true).Correct([]int{0, 1, 2, 3}, g); err != domain.ErrDuplicateRoute {
		t.Fatalf("先行補正後の重複判定: %v", err)
	}
}

func TestPricingSuburbanExtensionKeepsEqualDistanceAndExit(t *testing.T) {
	for _, exit := range []bool{false, true} {
		g := graph.NewGraph(6)
		addFareExtensionEdge(g, "A", "B", 900, domain.JREast)
		addFareExtensionEdge(g, "A", "X", 400, domain.JREast)
		addFareExtensionEdge(g, "X", "D", 610, domain.JREast)
		addFareExtensionEdge(g, "B", "C", 80, domain.JREast)
		addFareExtensionEdge(g, "C", "D", 80, domain.JREast)
		if !exit {
			addFareExtensionEdge(g, "B", "E", 50, domain.JREast)
			addFareExtensionEdge(g, "E", "D", 60, domain.JREast)
		}
		for _, edges := range g.Edges {
			for i := range edges {
				edges[i].SuburbanArea = domain.SuburbanAreaTokyo
			}
		}
		// A-B-C-D は A-X-D に補正される。A-B-E-D は同額・同距離なので
		// 入力が残る。域外へ出る場合は D で打ち切らず F まで進む。
		want, km := "D", 1010
		if exit {
			addFareExtensionEdge(g, "D", "F", 10, domain.JREast)
			want, km = "F", 1070
		}
		calc := pricingTestCalculator(t, g, nil)
		calc.corrector = NewSuburbanAreaCorrector(nil)
		input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
		got, err := calc.CalculateWithPricing(input, nil, "cheapest", TicketPricingOptions{DiscountID: "disability"})
		if err != nil || got.ArrivalStation != want || got.TotalEigyoKilo != km || !got.DiscountApplied {
			t.Fatalf("域外延長=%t: %+v %v", exit, got, err)
		}
	}
}

func TestPricingExtensionLimitIsNotAPartialResult(t *testing.T) {
	g := graph.NewGraph(12)
	addFareExtensionEdge(g, "A", "B", 600, domain.JREast)
	// 近距離の分岐を多数接続し、上限までに全候補を調べ切れないケースを作る。
	for i := 0; i < 10; i++ {
		n := fmt.Sprint(i)
		addFareExtensionEdge(g, "B", n, 1, domain.JREast)
		for j := 0; j < i; j++ {
			addFareExtensionEdge(g, fmt.Sprint(j), n, 1, domain.JREast)
		}
	}
	addFareExtensionEdge(g, "B", "境界", 10, domain.JRCentral)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 1030})
	o := TicketPricingOptions{DiscountID: "disability"}
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	result, err := calc.CalculateWithPricing(input, nil, "cheapest", o)
	if err != errPricingExtensionLimit || result.Fare != 0 {
		t.Fatalf("結果=%+v、エラー=%v", result, err)
	}
}

func TestExtensionEvaluationRechecksCoverageAndPriority(t *testing.T) {
	g := graph.NewGraph(5)
	addFareExtensionEdge(g, "A", "B", 900, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 80, domain.JREast)
	addFareExtensionEdge(g, "C", "D", 80, domain.JREast)
	addFareExtensionEdge(g, "B", "E", 50, domain.JREast)
	addFareExtensionEdge(g, "E", "D", 60, domain.JREast)
	for _, edges := range g.Edges {
		for i := range edges {
			edges[i].SuburbanArea = domain.SuburbanAreaTokyo
		}
	}
	calc := pricingTestCalculator(t, g, nil)
	opts := TicketPricingOptions{PassengerType: "adult", DiscountID: "disability"}
	path := []int{0, 1, 2, 3}
	evaluations := &extensionEvaluationCache{}
	// A-B-C-D の券は近郊区間の補正で A-B-E-D になる。利用区間 A-B は
	// 残るが、B-C を利用する券では同じ評価額を採用してはいけない。
	check := func(input []int, side extensionSide, best int) discountExtensionSearch {
		local := *calc
		s := discountExtensionSearch{RouteTicketCalculator: &local, options: opts, discount: opts.discount(), input: input}
		s.best.Fare = best
		s.bestSide = bothEnds
		local.pricingSearch = &pricingSearchCache{evaluations: evaluations}
		s.corrector = s.extensionCorrector(NewSuburbanAreaCorrector(nil), true)
		s.consider(path, side, 110, false)
		return s
	}
	first := check(path[:2], destinationOnly, math.MaxInt)
	if !first.best.DiscountApplied || first.best.TotalEigyoKilo != 1010 {
		t.Fatalf("初回の券面: %+v", first.best)
	}
	if _, ok := evaluations.lookup(path); !ok {
		t.Fatal("評価が保存されていない")
	}
	if got := check(path[1:3], bothEnds, math.MaxInt); got.bestPath != nil {
		t.Fatal("補正で利用区間が消えた券を採用した")
	}
	if got := check(path[:2], destinationOnly, first.best.Fare); got.bestSide != destinationOnly || !slices.Equal(got.bestPath, path) {
		t.Fatal("同額時の着側延長の優先を再判定しなかった")
	}
	// 格納先が衝突しても経由駅が異なる経路に評価を流用しない。
	if _, hit := evaluations.lookup([]int{0, 1, 2 + maxExtensionEvaluations, 3}); hit {
		t.Fatal("異なる駅列でキャッシュがヒットした")
	}
}

func TestSuburbanZoneBitsMatchStationLookup(t *testing.T) {
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	g := graph.NewGraph(6)
	for _, name := range []string{"東京", "新宿", "赤羽", "横浜", "桜木町", "高崎"} {
		g.GetOrAddID(name)
	}
	b := suburbanExtensionBounds{graph: g, zones: zones, cache: newPricingSearchCache()}
	bits := suburbanZoneBits(g, zones)
	for from := range g.NumStations() {
		for to := range g.NumStations() {
			key := [2]int{from, to}
			b.cache.zoneBits = nil
			want := b.sameZone(key)
			b.cache.zoneBits = bits
			if b.sameZone(key) != want {
				t.Errorf("区域の照合が不一致: %s→%s", g.GetName(from), g.GetName(to))
			}
		}
	}
}

func TestExtensionCacheRetainsRecentlyUsedPath(t *testing.T) {
	var cache extensionEvaluationCache
	// 同じ組に入る3経路で、直前に参照した経路が追い出されないことを確認する。
	a, b, c := []int{0, 1, 2}, []int{0, 1 + maxExtensionEvaluations, 2}, []int{0, 1 + 2*maxExtensionEvaluations, 2}
	store := func(p []int) {
		_, hit := cache.lookup(p)
		if hit {
			t.Fatalf("別経路を再利用: %v", p)
		}
		cache.store(p, &extensionEvaluation{evaluated: true, chosen: cachedStations(nil).store(p)})
	}
	store(a)
	store(b)
	if cache.store(c, &extensionEvaluation{chosen: cachedStations(nil).store(c)}) != nil {
		t.Fatal("駅列だけの候補が評価済みの経路を追い出しました")
	}
	if _, ok := cache.lookup(a); !ok {
		t.Fatal("1件目が失われた")
	}
	store(c)
	if _, ok := cache.lookup(a); !ok {
		t.Fatal("直前に参照した経路が失われた")
	}
	if _, ok := cache.lookup(b); ok {
		t.Fatal("置換対象が残っている")
	}
}

func TestSegmentCalculationRequiresSamePathAndOptions(t *testing.T) {
	g := graph.NewGraph(4)
	for _, via := range []string{"B", "C"} {
		addFareExtensionEdge(g, "A", via, 600, domain.JREast)
		addFareExtensionEdge(g, via, "D", 600, domain.JREast)
	}
	calc := pricingTestCalculator(t, g, map[string]int{"A B D": 1600, "A C D": 1800})
	calc.pricingSearch = newPricingSearchCache()
	// 単独計算は1組だけなので、異なる駅列が必ず衝突する。
	p := []int{0, 1, 2}
	first, _, err := calc.evaluateSegment(p, "normal", SingleStationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path   []int
		mode   string
		single SingleStationOptions
		reuse  bool
	}{
		{p, "normal", SingleStationOptions{}, true},
		{[]int{0, 3, 2}, "normal", SingleStationOptions{}, false},
		{p, "normal", SingleStationOptions{}, true},
		{p, "uncorrect", SingleStationOptions{}, false},
		{p, "normal", SingleStationOptions{ArrivalSingleStation: true}, false},
	} {
		got, via, err := calc.evaluateSegment(tc.path, tc.mode, tc.single)
		if err != nil || (got == first) != tc.reuse || !slices.Equal(via, tc.path) {
			t.Fatalf("条件=%+v 計算結果=%+v 経路=%v エラー=%v", tc, got, via, err)
		}
	}
}

func TestFailedExtensionDoesNotEvictEvaluation(t *testing.T) {
	g := graph.NewGraph(3)
	addFareExtensionEdge(g, "A", "B", 50, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 1000, domain.JREast)
	calc := pricingTestCalculator(t, g, nil)
	cache := &extensionEvaluationCache{}
	calc.pricingSearch = &pricingSearchCache{evaluations: cache}
	path := []int{0, 1, 2}
	// 同じ組の2件を埋めてから、10km以下の利用区間を延長して後段の補正で失敗させる。
	a, b := []int{0, 1 + maxExtensionEvaluations, 2}, []int{0, 1 + 2*maxExtensionEvaluations, 2}
	for _, p := range [][]int{a, b} {
		cache.store(p, &extensionEvaluation{evaluated: true, chosen: cachedStations(nil).store(p)})
	}
	s := discountExtensionSearch{RouteTicketCalculator: calc, input: path[:2]}
	called := false
	s.corrector = s.extensionCorrector(NewPipelineCorrector(NewSuburbanAreaCorrector(nil), extensionCorrectorFunc(func([]int, graph.Graph) ([]int, error) {
		called = true
		return nil, domain.ErrInvalidPath
	})), true)
	s.consider(path, destinationOnly, 1000, false)
	if !called || len(s.pending.chosen) == 0 {
		t.Fatal("補正途中の候補を検証できませんでした")
	}
	for _, p := range [][]int{a, b} {
		if _, ok := cache.lookup(p); !ok {
			t.Fatal("補正失敗で既存の評価が消えました")
		}
	}
	if _, ok := cache.lookup(path); ok {
		t.Fatal("補正失敗を保存しました")
	}
}

func TestTrainDistancesThroughConnectingLines(t *testing.T) {
	g := graph.NewGraph(6)
	addFareExtensionEdge(g, "A", "B", 100, domain.JRWest)
	for id := range g.Edges {
		for i := range g.Edges[id] {
			g.Edges[id][i].IsTrainSpecificSection = true
		}
	}
	addFareExtensionEdge(g, "C", "D", 500, domain.JRCentral)
	addFareExtensionEdge(g, "D", "A", 800, domain.JRCentral)
	g.GetOrAddID("X")
	g.GetOrAddID("Y")
	g.PhysicalEdgeCounts = make([]int, g.NumStations())
	for id, edges := range g.Edges {
		g.PhysicalEdgeCounts[id] = len(edges)
	}
	// Xは会社線だけで電車特定区間に届くが、YからはJRを130km通る必要がある。
	addFareExtensionEdge(g, "B", "X", 50, domain.Other)
	addFareExtensionEdge(g, "C", "Y", 50, domain.Other)
	s := discountExtensionSearch{
		RouteTicketCalculator: pricingTestCalculator(t, g, nil),
		physical:              physicalGraphForExtensions(g),
		options:               TicketPricingOptions{DiscountID: "student"},
	}
	s.pricingSearch = newPricingSearchCache()
	if got := s.trainDistances(); !slices.Equal(got, []domain.DeciKilo{0, 0, 1300, 800, 0, 1300}) {
		t.Fatalf("学割での電車特定区間までの距離=%v", got)
	}
	s.options.DiscountID = "disability"
	if got := s.trainDistances(); !slices.Equal(got, []domain.DeciKilo{0, 0, 1300, 800, math.MaxInt, math.MaxInt}) {
		t.Fatalf("身障割引での電車特定区間までの距離=%v", got)
	}
}

func TestDistanceDiscountChecksCompaniesPerTicket(t *testing.T) {
	g := graph.NewGraph(4)
	addFareExtensionEdge(g, "A", "B", 950, domain.JREast)
	addFareExtensionEdge(g, "B", "C", 100, domain.JRCentral)
	addFareExtensionEdge(g, "B", "X", 60, domain.JREast)
	calc := pricingTestCalculator(t, g, map[string]int{
		"A B C": 2300, "A B": 1800, "B C": 200, "A B X": 2000,
	})
	steps := []ViaStep{{StationName: "A"}, {StationName: "B"}, {StationName: "C"}}
	got, err := calc.SplitWithPricing(steps, "cheapest", TicketPricingOptions{DiscountID: "otona30"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Normal.DiscountApplied || got.Normal.Fare != 2300 || len(got.Results) == 0 || got.Results[0].TotalFare != 1600 {
		t.Fatalf("通しは対象外、分割で東日本の券だけを延長: %+v", got)
	}
	first := got.Results[0].Segments[0].Fare
	if !first.DiscountApplied || first.ArrivalStation != "X" || first.Fare != 1400 {
		t.Fatalf("Xまで延長した割引運賃を期待: %+v", first)
	}
}

func TestSplitFareLimitKeepsEqualExtension(t *testing.T) {
	g := graph.NewGraph(3)
	addFareExtensionEdge(g, "A", "B", 950, domain.JRCentral)
	addFareExtensionEdge(g, "B", "C", 60, domain.JRCentral)
	calc := pricingTestCalculator(t, g, map[string]int{"A B": 1800})
	options := TicketPricingOptions{DiscountID: "disability"}
	input := []int{g.GetOrAddID("A"), g.GetOrAddID("B")}
	calc.splitFareLimit = 980
	if got, err := calc.CalculateWithPricing(input, nil, "cheapest", options); err != split.ErrDominatedSegment || got.Fare != 0 {
		t.Fatalf("下限を超えた区間の運賃は返さない: %+v、%v", got, err)
	}
	calc.splitFareLimit = 990
	got, err := calc.CalculateWithPricing(input, nil, "cheapest", options)
	if err != nil || got.Fare != 990 || got.ArrivalStation != "C" {
		t.Fatalf("同額なら延長を残す: %+v、%v", got, err)
	}
}

func TestSuburbanReentryFareBound(t *testing.T) {
	b := suburbanExtensionBounds{cache: newPricingSearchCache()}
	b.cache.zoneBits = []uint64{1, 1, 2}
	b.cache.reentryFloor = 1000
	// 同じ市内に戻る経路が安くなる余地があれば、通常運賃では負けても残す。
	if b.limit([2]int{0, 1}, 600, 1200, 1010) != 0 {
		t.Fatal("再入場で安くなる可能性のある経路を除外した")
	}
	if b.limit([2]int{0, 1}, 600, 1200, 1000) == 0 || b.limit([2]int{0, 2}, 600, 1200, 1010) == 0 {
		t.Fatal("運賃と擬制キロの比較で負ける経路を除外できない")
	}
}
