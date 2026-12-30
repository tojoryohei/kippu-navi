package ticket_test

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/graphdata"
	"calculation-engine/internal/split"
	"calculation-engine/internal/ticket/infra/graphio"
	"calculation-engine/internal/ticket/usecase"
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestRouteTicketRejectsOverlap(t *testing.T) {
	c, g := setupPricedRoute(t)
	for _, names := range [][]string{
		{"鶯谷", "上野", "大宮"},
		{"仙台", "古川", "くりこま高原", "一ノ関", "有壁", "清水原", "花泉", "油島", "石越", "（北）新田", "梅ケ沢", "瀬峰", "田尻", "小牛田", "松山町", "鹿島台", "品井沼", "愛宕", "松島", "塩釜", "国府多賀城", "陸前山王", "岩切", "東仙台", "仙台"},
		{"北上", "水沢江刺", "一ノ関", "山ノ目", "平泉", "前沢", "陸中折居", "水沢", "金ケ崎", "六原", "北上"},
		{"三島", "（東）新富士", "静岡", "東静岡", "草薙", "清水", "興津", "由比", "蒲原", "新蒲原", "富士川", "富士", "吉原", "東田子の浦", "原", "片浜", "沼津", "三島"},
		{"新大阪", "京都", "米原", "彦根"},
		{"天童", "山形", "北山形"},
		{"（北）福島", "米沢", "関根"},
		{"大石田", "新庄", "舟形"},
		{"三河安城", "名古屋", "尾頭橋", "（中）金山"},
		{"御茶ノ水", "神田", "東京", "神田"},
		{"新下関", "小倉", "門司"},
		{"幡生", "新下関", "小倉", "西小倉"},
		{"南小倉", "西小倉", "小倉", "博多", "吉塚"},
		{"西小倉", "小倉", "博多"},
		{"小倉", "博多", "吉塚"},
		{"黒崎", "八幡", "スペースワールド", "枝光", "戸畑", "九州工大前", "西小倉", "小倉", "博多"},
		{"小倉", "博多", "吉塚", "箱崎", "千早", "香椎"},
	} {
		for _, reverse := range []bool{false, true} {
			stations := slices.Clone(names)
			if reverse {
				slices.Reverse(stations)
			}
			path := make([]int, len(stations))
			steps := make([]usecase.ViaStep, len(stations))
			for i, name := range stations {
				id, ok := g.GetID(name)
				if !ok {
					t.Fatal(name)
				}
				path[i], steps[i].StationName = id, name
			}
			_, resolveErr := c.ResolvePath(steps)
			if resolveErr != nil {
				t.Fatal(resolveErr)
			}
			for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
				t.Run(stations[0]+"/"+mode, func(t *testing.T) {
					assertDuplicate := func(err error) {
						t.Helper()
						if !errors.Is(err, domain.ErrDuplicateRoute) {
							t.Fatalf("経路重複エラーを期待しましたが、実際は%vでした", err)
						}
					}
					_, _, err := c.Calculate(path, steps, mode)
					assertDuplicate(err)
					_, err = c.Split(steps, mode)
					assertDuplicate(err)
				})
			}
		}
	}
}

func TestArticle16_2SeparateLines(t *testing.T) {
	c, _ := setupPricedRoute(t)
	for _, route := range []string{
		"古川 くりこま高原 一ノ関 有壁 清水原 花泉 油島 石越 （北）新田 梅ケ沢 瀬峰 田尻 小牛田 松山町 鹿島台 品井沼 愛宕 松島 塩釜 国府多賀城 陸前山王 岩切 東仙台 仙台",
		"仙台 古川 くりこま高原 一ノ関 有壁",
		"仙台 古川 くりこま高原 一ノ関 有壁 清水原 花泉 油島 石越 （北）新田 梅ケ沢 瀬峰 田尻 小牛田 上涌谷",
		"仙台 古川 くりこま高原 一ノ関 山ノ目 平泉",
	} {
		var steps []usecase.ViaStep
		for _, name := range strings.Fields(route) {
			steps = append(steps, usecase.ViaStep{StationName: name})
		}
		path, err := c.ResolvePath(steps)
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
			if _, _, err := c.Calculate(path, steps, mode); err != nil {
				t.Errorf("%s (%s): %v", route, mode, err)
			}
			if _, err := c.Split(steps, mode); err != nil {
				t.Errorf("分割 %s (%s): %v", route, mode, err)
			}
		}
	}
}

func TestRouteTicketAllowsNagoyaLoopBeforeShinkansen(t *testing.T) {
	calculator, _ := setupPricedRoute(t)
	stations := strings.Fields("名古屋 枇杷島 勝川 新守山 大曽根 千種 鶴舞 （中）金山 尾頭橋 名古屋 三河安城 豊橋 浜松 掛川 静岡 （東）新富士 三島 熱海 小田原 新横浜 品川 東京")
	steps := make([]usecase.ViaStep, len(stations))
	for i, name := range stations {
		steps[i].StationName = name
	}
	path, err := calculator.ResolvePath(steps)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := calculator.CalculateWithPricing(path, steps, "normal", usecase.TicketPricingOptions{}); err != nil {
		t.Fatalf("城北線を回ってから新幹線に乗り継ぐ経路が計算できません: %v", err)
	}
}

func Test2028MaibaraAioiDoesNotTreatShinkansenAndConventionalAsSameLine(t *testing.T) {
	calc, g := setupTicketAmount(t)
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	evaluator := usecase.NewTicketSegmentEvaluator(calc, usecase.NewSpecialZoneApplier(g, zones), usecase.NewPostZoneCleanupCorrector(), zones, g)
	current := usecase.NewRouteTicketCalculator(g, usecase.NewPipelineCorrector(usecase.NewSuburbanAreaCorrector(nil), usecase.NewShinkansenOverlapCorrector()), evaluator, nil, zones)
	_, g2028, err := (&graphio.JSONLoader{}).LoadSeparatedGraphs(
		[]io.Reader{graphdata.GetEdges2028Reader()},
		graphdata.GetFareGraphEdgeReaders2028(),
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, z := range zones.Zones {
		g2028.GetOrAddID(z.Name)
	}
	revisedEval := usecase.New2028TicketSegmentEvaluator(calc, usecase.NewSpecialZoneApplier(g2028, zones), usecase.NewPostZoneCleanupCorrector(), zones, g2028)
	revised := usecase.NewRouteTicketCalculator(g2028, usecase.NewPipelineCorrector(usecase.New2028SuburbanAreaCorrector(nil), usecase.New2028ShinkansenOverlapCorrector()), revisedEval, nil, zones)
	revised.SetEdition2028(true)

	for _, names := range [][]string{
		{"新大阪", "京都", "米原", "彦根"},
		{"姫路", "相生", "竜野"},
		{"西明石", "姫路", "東姫路"},
	} {
		path := make([]int, len(names))
		steps := make([]usecase.ViaStep, len(names))
		for i, name := range names {
			id, ok := g.GetID(name)
			if !ok {
				t.Fatal(name)
			}
			path[i], steps[i].StationName = id, name
		}
		if _, err := current.ResolvePath(steps); err != nil {
			t.Fatal(err)
		}
		revisedPath, err := revised.ResolvePath(steps)
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
			if _, _, err := current.Calculate(path, steps, mode); !errors.Is(err, domain.ErrDuplicateRoute) {
				t.Fatalf("%v (%s): 現行版は経路重複を期待しましたが、実際は%vでした", names, mode, err)
			}
			if _, _, err := revised.Calculate(revisedPath, steps, mode); err != nil {
				t.Fatalf("%v (%s): 2028年版は米原・相生間の新幹線と在来線を別線として扱う必要があります: %v", names, mode, err)
			}
		}
	}
}

func TestRouteTicketKyushuValidationKeepsFareAndSplitRoutes(t *testing.T) {
	calc, g := setupTicketAmount(t)
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	corrector := usecase.NewPipelineCorrector(usecase.NewShinkansenOverlapCorrector(), usecase.NewRule43_2Corrector())
	evaluator := usecase.NewTicketSegmentEvaluator(calc, usecase.NewSpecialZoneApplier(g, zones), nil, zones, g)
	c := usecase.NewRouteTicketCalculator(g, corrector, evaluator, nil, zones)
	// 南小倉から小倉で折り返し、博多で地下鉄に乗り継ぐ経路。逆方向も同じ。
	subwayFares := map[string]struct{ fare, deciKilo int }{
		"姪浜":  {1520, 789},
		"下山門": {1690, 805},
		"今宿":  {1710, 841},
	}
	for _, names := range [][]string{
		{"新下関", "小倉"},
		{"小倉", "博多"},
		{"新下関", "小倉", "博多"},
		{"南小倉", "西小倉", "小倉", "博多", "竹下"},
		{"南小倉", "西小倉", "小倉", "博多", "姪浜"},
		{"南小倉", "西小倉", "小倉", "博多", "姪浜", "下山門"},
		{"南小倉", "西小倉", "小倉", "博多", "姪浜", "下山門", "今宿"},
		{"小倉", "博多", "吉塚", "柚須"},
		{"南小倉", "西小倉", "小倉", "博多", "吉塚", "柚須"},
		{"新下関", "小倉", "博多", "吉塚", "柚須"},
	} {
		for _, reverse := range []bool{false, true} {
			stations := slices.Clone(names)
			if reverse {
				slices.Reverse(stations)
			}
			path := make([]int, len(stations))
			steps := make([]usecase.ViaStep, len(stations))
			for i, name := range stations {
				id, ok := g.GetID(name)
				if !ok {
					t.Fatal(name)
				}
				path[i], steps[i].StationName = id, name
			}
			for i := 0; i+1 < len(path); i++ {
				for _, edge := range g.GetEdges(path[i]) {
					if edge.ToID == path[i+1] {
						steps[i].LineName = edge.Line
						break
					}
				}
				if steps[i].LineName == "" {
					t.Fatalf("接続なし: %s→%s", stations[i], stations[i+1])
				}
			}
			for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
				t.Run(stations[0]+"/"+stations[len(stations)-1]+"/"+mode, func(t *testing.T) {
					resolved, err := c.ResolvePath(steps)
					if err != nil || !slices.Equal(resolved, path) {
						t.Fatalf("入力経路が変化: %v, %v", resolved, err)
					}
					fare, _, err := c.Calculate(path, steps, mode)
					if err != nil {
						t.Fatal(err)
					}
					got, err := c.Split(steps, mode, split.RouteSplitOptions{MaxSplits: 1})
					if err != nil || !reflect.DeepEqual(got.Normal, fare) {
						t.Fatalf("比較運賃が不一致: %v", err)
					}
					candidates, err := c.SplitCandidates(steps, mode)
					if err != nil {
						t.Fatal(err)
					}
					for _, station := range []string{"幡生", "下関", "門司", "黒崎", "折尾", "香椎"} {
						if slices.Contains(candidates, station) {
							t.Fatalf("検証用の駅が分割候補に混入: %s", station)
						}
					}
					if slices.Contains(names, "姪浜") {
						want := subwayFares[names[len(names)-1]]
						if fare.Fare != want.fare || fare.TotalEigyoKilo != want.deciKilo {
							t.Fatalf("運賃と営業キロ（0.1km単位）=%d, %d、期待値=%d, %d", fare.Fare, fare.TotalEigyoKilo, want.fare, want.deciKilo)
						}
					}
					if len(path) == 2 && (stations[0] == "新下関" || stations[1] == "新下関") {
						if fare.TotalEigyoKilo != 190 || !slices.Contains(fare.PrintedViaLines, "新幹線") {
							t.Fatalf("新幹線の運賃・印字経路が変化: %+v", fare)
						}
					}
					for _, plan := range got.Results {
						for _, segment := range plan.Segments {
							if segment.DepartureStation == "西小倉" && segment.ArrivalStation == "博多" || segment.DepartureStation == "博多" && segment.ArrivalStation == "西小倉" {
								t.Fatal("分割で特例条件を失った区間が採用された")
							}
						}
					}
				})
			}
		}
	}
}

func TestRouteTicketRejectsReturnToOrioAfterRule43_2(t *testing.T) {
	c, g := setupPricedRoute(t)
	names := []string{
		"折尾", "東水巻", "中間", "筑前垣生", "鞍手", "筑前植木", "新入", "直方", "勝野", "小竹", "鯰田", "浦田", "新飯塚",
		"上三緒", "下鴨生", "筑前庄内", "船尾", "田川後藤寺", "田川伊田", "一本松", "香春", "採銅所", "呼野",
		"石原町", "志井", "志井公園", "石田", "城野", "南小倉", "西小倉", "小倉", "博多",
	}
	path := make([]int, len(names))
	steps := make([]usecase.ViaStep, len(names))
	for i, name := range names {
		id, ok := g.GetID(name)
		if !ok {
			t.Fatal(name)
		}
		path[i], steps[i].StationName = id, name
	}
	// 小倉での折り返しは特例で控除されても、展開後には折尾の再通過が残ります。
	for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
		t.Run(mode, func(t *testing.T) {
			_, _, fareErr := c.Calculate(path, steps, mode)
			_, splitErr := c.Split(steps, mode)
			for _, err := range []error{fareErr, splitErr} {
				if !errors.Is(err, domain.ErrDuplicateRoute) {
					t.Fatalf("折尾の再通過を検出できていない: %v", err)
				}
			}
		})
	}
}
