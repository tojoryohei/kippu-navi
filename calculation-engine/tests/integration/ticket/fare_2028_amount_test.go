package ticket_test

import (
	"calculation-engine/internal/graphdata"
	"calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/fare"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/fareio"
	"calculation-engine/internal/ticket/infra/graphio"
	"calculation-engine/internal/ticket/usecase"
	"io"
	"testing"
)

func setup2028Amount(t testing.TB) (*usecase.CalculateAmount, graph.Graph) {
	t.Helper()
	loader := &graphio.JSONLoader{}
	_, g, err := loader.LoadSeparatedGraphs(
		[]io.Reader{graphdata.GetEdges2028Reader()},
		graphdata.GetFareGraphEdgeReaders2028(),
	)
	if err != nil {
		t.Fatalf("グラフデータのロードに失敗しました: %v", err)
	}
	zoneReg, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	for _, z := range zoneReg.Zones {
		g.GetOrAddID(z.Name)
	}
	zoneRoutesBytes, err := io.ReadAll(graphdata.GetZoneRoutes2028Reader())
	if err != nil {
		t.Fatal(err)
	}
	zoneRoutes, err := domain.LoadZoneRoutesFromBytes(zoneRoutesBytes)
	if err != nil {
		t.Fatal(err)
	}
	for _, zoneName := range zoneRoutes.ZoneNames() {
		g.GetOrAddID(zoneName)
	}

	fareioReg, err := fareio.New2028Registry()
	if err != nil {
		t.Fatal(err)
	}
	specificMatcher := fare.NewPathMatcher()
	for _, f := range fareioReg.GetSpecificFares() {
		ids := make([]int, 0, len(f.Path))
		missing := false
		for _, name := range f.Path {
			id, ok := g.GetID(name)
			if !ok {
				missing = true
				break
			}
			ids = append(ids, id)
		}
		if missing {
			continue
		}
		_ = specificMatcher.Insert(ids, f.Fare)
	}
	adjustedMatcher := fare.NewPathMatcher()
	for _, f := range fareioReg.GetAdjustedFares() {
		ids := make([]int, len(f.Path))
		for i, name := range f.Path {
			id, ok := g.GetID(name)
			if !ok {
				continue
			}
			ids[i] = id
		}
		_ = adjustedMatcher.Insert(ids, f.Fare)
	}
	addonFareReg := fare.NewAddonRegistry()
	addonFareReg.Register("南千歳", "新千歳空港", 20)
	addonFareReg.Register("日根野", "りんくうタウン", 160)
	addonFareReg.Register("りんくうタウン", "関西空港", 170)
	addonFareReg.Register("日根野", "関西空港", 220)
	addonFareReg.Register("児島", "宇多津", 110)
	addonFareReg.Register("田吉", "宮崎空港", 130)
	_ = addonFareReg.ResolveIDs(func(name string) (int, bool) { return g.GetID(name) })
	privateReg, err := fareio.NewPrivateFareRegistry()
	if err != nil {
		t.Fatal(err)
	}
	calc := usecase.NewCalculateAmount(
		g,
		fare.New2028Registry(),
		addonFareReg,
		fare.New2028TrainSpecificSectionCalculator(),
		specificMatcher,
		adjustedMatcher,
		privateReg,
		zoneRoutes,
	)
	calc.Enable2028()
	return calc, g
}

func Test2028TicketAmount(t *testing.T) {
	calc, g := setup2028Amount(t)
	id := func(name string) int {
		v, ok := g.GetID(name)
		if !ok {
			t.Fatalf("駅がありません: %s", name)
		}
		return v
	}
	cases := []struct {
		name string
		path []int
		want int
	}{
		{"大阪〜新大阪", []int{id("大阪"), id("新大阪")}, 210},
		{"大阪〜京都", []int{id("大阪"), id("新大阪"), id("東淀川"), id("吹田"), id("岸辺"), id("千里丘"), id("茨木"), id("ＪＲ総持寺"), id("摂津富田"), id("高槻"), id("島本"), id("（東）山崎"), id("長岡京"), id("向日町"), id("（東）桂川"), id("西大路"), id("京都")}, 630},
		{"京都〜新大阪新幹線", []int{id("京都"), id("新大阪")}, 580},
		{"京都〜奈良", []int{id("京都"), id("東福寺"), id("稲荷"), id("ＪＲ藤森"), id("桃山"), id("六地蔵"), id("木幡"), id("黄檗"), id("宇治"), id("ＪＲ小倉"), id("（奈）新田"), id("城陽"), id("長池"), id("山城青谷"), id("山城多賀"), id("玉水"), id("棚倉"), id("上狛"), id("木津"), id("平城山"), id("奈良")}, 800},
		{"京都〜姫路新幹線", []int{id("京都"), id("新大阪"), id("新神戸"), id("西明石"), id("姫路")}, 2360},
		{"岸辺〜京都", []int{id("岸辺"), id("千里丘"), id("茨木"), id("ＪＲ総持寺"), id("摂津富田"), id("高槻"), id("島本"), id("（東）山崎"), id("長岡京"), id("向日町"), id("（東）桂川"), id("西大路"), id("京都")}, 630},
		{"茨木〜京都", []int{id("茨木"), id("ＪＲ総持寺"), id("摂津富田"), id("高槻"), id("島本"), id("（東）山崎"), id("長岡京"), id("向日町"), id("（東）桂川"), id("西大路"), id("京都")}, 540},
		{"京都〜新神戸新幹線", []int{id("京都"), id("新大阪"), id("新神戸")}, 1210},
		{"京都〜神戸新幹線新大阪", []int{id("京都"), id("新大阪"), id("大阪"), id("塚本"), id("尼崎"), id("立花"), id("甲子園口"), id("西宮"), id("さくら夙川"), id("芦屋"), id("甲南山手"), id("摂津本山"), id("（東）住吉"), id("六甲道"), id("摩耶"), id("灘"), id("三ノ宮"), id("元町"), id("神戸")}, 1220},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			res, err := calc.Execute(tt.path)
			if err != nil {
				t.Fatal(err)
			}
			if got := res.TotalAmount(); got != tt.want {
				t.Fatalf("運賃 %d, 期待値 %d (Fare=%d Barrier=%d Addon=%d)", got, tt.want, res.Fare, res.BarrierFreeFee, res.TrainSpecificAddon)
			}
			shinkansenOnly := tt.name == "京都〜新大阪新幹線" || tt.name == "京都〜姫路新幹線" || tt.name == "京都〜新神戸新幹線"
			if !shinkansenOnly && res.TrainSpecificAddon != 10 {
				t.Fatalf("加算運賃 %d, 期待値 10", res.TrainSpecificAddon)
			}
			if shinkansenOnly && res.TrainSpecificAddon != 0 {
				t.Fatalf("新幹線のみの加算運賃 %d, 期待値 0", res.TrainSpecificAddon)
			}
			if tt.name == "京都〜奈良" && res.Fare-res.TrainSpecificAddon != 790 {
				t.Fatalf("京都〜奈良の基本額 %d, 期待値 790", res.Fare-res.TrainSpecificAddon)
			}
		})
	}
}

func Test2028OsakaCityHiroshimaUsesShinOsakaDistance(t *testing.T) {
	calc, g := setup2028Amount(t)
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	applier := usecase.NewSpecialZoneApplier(g, zones)
	applier.UnifyOsakaCityRules()
	evaluator := usecase.New2028TicketSegmentEvaluator(calc, applier, usecase.NewPostZoneCleanupCorrector(), zones, g)

	pathNames := []string{"新大阪", "新神戸", "西明石", "姫路", "相生", "岡山", "新倉敷", "福山", "新尾道", "三原", "東広島", "広島"}
	path := make([]int, len(pathNames))
	for i, name := range pathNames {
		id, ok := g.GetID(name)
		if !ok {
			t.Fatalf("駅がありません: %s", name)
		}
		path[i] = id
	}

	result, final, err := evaluator.ExecuteWithMode(path, 0, "normal")
	if err != nil {
		t.Fatal(err)
	}
	if g.GetName(final[0]) != "大阪市内" || g.GetName(final[len(final)-1]) != "広島市内" {
		t.Fatalf("市内適用後の経路が不正です: %v", final)
	}
	if result.TotalEigyoKilo != 3416 {
		t.Fatalf("営業キロ %d, 期待値 3416", result.TotalEigyoKilo)
	}
	if result.TotalAmount() != 6710 {
		t.Fatalf("運賃 %d, 期待値 6710", result.TotalAmount())
	}
}

func Test2028ShinkansenLeavesOsakaSuburbanArea(t *testing.T) {
	loader := &graphio.JSONLoader{}
	_, current, err := loader.LoadSeparatedGraphs(
		[]io.Reader{graphdata.GetEdgesReader()},
		graphdata.GetFareGraphEdgeReaders(),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, revised, err := loader.LoadSeparatedGraphs(
		[]io.Reader{graphdata.GetEdges2028Reader()},
		graphdata.GetFareGraphEdgeReaders2028(),
	)
	if err != nil {
		t.Fatal(err)
	}

	pathOn := func(g graph.Graph, names ...string) []int {
		t.Helper()
		path := make([]int, len(names))
		for i, name := range names {
			id, ok := g.GetID(name)
			if !ok {
				t.Fatalf("駅がありません: %s", name)
			}
			path[i] = id
		}
		return path
	}

	if !usecase.IsSuburbanAreaComplete(pathOn(current, "京都", "新大阪"), current) {
		t.Fatal("現行版の京都〜新大阪新幹線は大阪近郊区間内である必要があります")
	}
	if usecase.IsSuburbanAreaComplete(pathOn(revised, "京都", "新大阪"), revised) {
		t.Fatal("2028年版の京都〜新大阪新幹線は大阪近郊区間から外す必要があります")
	}
	if !usecase.IsSuburbanAreaComplete(pathOn(revised, "大阪", "新大阪"), revised) {
		t.Fatal("2028年版でも大阪〜新大阪の在来線は大阪近郊区間内である必要があります")
	}

	currentOsaka, _ := current.GetID("大阪")
	currentHasBarrier := false
	for _, edge := range current.GetEdges(currentOsaka) {
		if edge.IsBarrierFreeSection {
			currentHasBarrier = true
			break
		}
	}
	if !currentHasBarrier {
		t.Fatal("現行版の大阪駅にはバリアフリー対象の辺が必要です")
	}
	for i := 0; i < revised.NumStations(); i++ {
		for _, edge := range revised.GetEdges(i) {
			if edge.IsBarrierFreeSection {
				t.Fatal("2028年版グラフにバリアフリー対象の辺が残っています")
			}
		}
	}
}
