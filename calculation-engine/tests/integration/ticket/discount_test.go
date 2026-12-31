package ticket_test

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"calculation-engine/internal/ticket/usecase"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func setupPricedRoute(t testing.TB) (*usecase.RouteTicketCalculator, graph.Graph) {
	calc, g := setupTicketAmount(t)
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	evaluator := usecase.NewTicketSegmentEvaluator(calc, usecase.NewSpecialZoneApplier(g, zones), usecase.NewPostZoneCleanupCorrector(), zones, g)
	corrector := usecase.NewPipelineCorrector(usecase.NewSuburbanAreaCorrector(nil), usecase.NewShinkansenOverlapCorrector(), usecase.NewRule43_2Corrector(), usecase.NewRule69Corrector(), usecase.NewRule157Corrector())
	return usecase.NewRouteTicketCalculator(g, corrector, evaluator, nil, zones), g
}

func TestPricedRealRoutes(t *testing.T) {
	calculator, g := setupPricedRoute(t)
	for _, tc := range []struct {
		name                string
		stations            []string
		passenger, discount string
		want                int
		applied             bool
	}{
		{"逆方向の小児連絡券", []string{"中津幡", "津幡", "金沢"}, "child", "none", 190, false},
		{"常磐線で北千住から亀有はJR線内", []string{"北千住", "綾瀬", "亀有"}, "adult", "disability", 200, false},
		{"青い森の100km以内は学割対象外", []string{"青森", "野辺地", "八戸"}, "adult", "student", 2700, false},
		{"近鉄の学割は10円単位に切上げ", []string{"鶴橋", "伊勢中川", "松阪"}, "adult", "student", 1510, true},
		{"愛知環状線の小児切上げ", []string{"岡崎", "高蔵寺"}, "child", "none", 500, false},
		{"連絡特定運賃の小児", []string{"津幡", "倶利伽羅", "高岡"}, "child", "none", 320, false},
		{"通常連絡運賃の小児", []string{"金沢", "津幡", "倶利伽羅", "高岡"}, "child", "none", 430, false},
		{"私鉄に割引しない", []string{"津幡", "倶利伽羅", "高岡"}, "adult", "west50", 640, false},
		{"実際の在来線を含む他社判定", []string{"名古屋", "岐阜羽島", "米原", "京都", "山科", "大津京"}, "adult", "central20", -1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps := make([]usecase.ViaStep, len(tc.stations))
			path := make([]int, len(tc.stations))
			for i, name := range tc.stations {
				steps[i].StationName = name
				path[i], _ = g.GetID(name)
			}
			got, err := calculator.CalculateWithPricing(path, steps, "normal", usecase.TicketPricingOptions{PassengerType: tc.passenger, DiscountID: tc.discount})
			if err != nil {
				t.Fatal(err)
			}
			if got.DiscountApplied != tc.applied || tc.want >= 0 && got.Fare != tc.want {
				t.Fatalf("%+v want=%d", got, tc.want)
			}
			if tc.want < 0 {
				base, _, err := calculator.Calculate(path, steps, "normal")
				if err != nil || base.Fare != got.Fare {
					t.Fatalf("基準=%+v、結果=%+v、エラー=%v", base, got, err)
				}
			}
		})
	}
}

func TestDisabilityDiscountPrivateLines(t *testing.T) {
	calculator, _ := setupPricedRoute(t)
	for _, stations := range [][]string{
		{"野辺地", "青森", "新青森"},
		{"目時", "八戸", "野辺地", "青森", "新青森"},
		{"岡崎", "高蔵寺"},
		{"田端", "西日暮里", "北千住", "綾瀬", "亀有"},
	} {
		t.Run(strings.Join(stations, "〜"), func(t *testing.T) {
			steps := make([]usecase.ViaStep, len(stations))
			for i, name := range stations {
				steps[i].StationName = name
			}
			path, err := calculator.ResolvePath(steps)
			if err != nil {
				t.Fatal(err)
			}
			for _, mode := range []string{"normal", "uncorrect", "cheapest"} {
				options := usecase.TicketPricingOptions{DiscountID: "disability"}
				if _, err := calculator.CalculateWithPricing(path, steps, mode, options); err != domain.ErrDisabilityDiscountPrivateLine {
					t.Fatalf("運賃計算 %s: %v", mode, err)
				}
				if _, err := calculator.SplitWithPricing(steps, mode, options); err != domain.ErrDisabilityDiscountPrivateLine {
					t.Fatalf("分割検索 %s: %v", mode, err)
				}
			}
		})
	}
}

func TestShinkansenDiscountWithSingleStationOptions(t *testing.T) {
	calculator, g := setupPricedRoute(t)
	stations := []string{"東京", "品川", "新横浜", "小田原", "熱海", "三島", "（東）新富士", "静岡", "掛川", "浜松", "豊橋", "三河安城", "名古屋", "岐阜羽島", "米原", "京都", "新大阪"}
	path := make([]int, len(stations))
	steps := make([]usecase.ViaStep, len(stations))
	for i, name := range stations {
		id, ok := g.GetID(name)
		if !ok {
			t.Fatalf("駅が見つかりません: %s", name)
		}
		path[i] = id
		steps[i] = usecase.ViaStep{StationName: name, LineName: "シンカ"}
	}
	for _, tc := range []struct {
		name               string
		options            usecase.SingleStationOptions
		departure, arrival string
		applied            bool
	}{
		{"通常指定", usecase.SingleStationOptions{}, "東京都区内", "大阪市内", false},
		{"出発のみ単駅指定", usecase.SingleStationOptions{DepartureSingleStation: true}, "東京", "大阪市内", false},
		{"到着のみ単駅指定", usecase.SingleStationOptions{ArrivalSingleStation: true}, "東京都区内", "新大阪", false},
		{"両端を単駅指定", usecase.SingleStationOptions{DepartureSingleStation: true, ArrivalSingleStation: true}, "東京", "新大阪", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, err := calculator.CalculateWithPricing(path, steps, "normal", usecase.TicketPricingOptions{}, tc.options)
			if err != nil {
				t.Fatal(err)
			}
			got, err := calculator.CalculateWithPricing(path, steps, "normal", usecase.TicketPricingOptions{DiscountID: "central20"}, tc.options)
			if err != nil {
				t.Fatal(err)
			}
			wantFare := base.Fare
			if tc.applied {
				wantFare = base.Fare * 80 / 1000 * 10
			}
			if got.DepartureStation != tc.departure || got.ArrivalStation != tc.arrival || got.DiscountApplied != tc.applied || got.Fare != wantFare {
				t.Fatalf("結果=%+v、期待する運賃=%d", got, wantFare)
			}
		})
	}
}

// 折り返しのない通常券は新幹線エッジを保持し、その会社で割引を判定する。
func TestShinkansenDiscountCompanies(t *testing.T) {
	calculator, g := setupPricedRoute(t)
	for _, reverse := range []bool{false, true} {
		stations := []string{"名古屋", "岐阜羽島", "米原", "京都", "新大阪"}
		if reverse {
			slices.Reverse(stations)
		}
		path := make([]int, len(stations))
		steps := make([]usecase.ViaStep, len(stations))
		for i, name := range stations {
			path[i], _ = g.GetID(name)
			steps[i] = usecase.ViaStep{StationName: name, LineName: "シンカ"}
		}
		for _, mode := range []string{"normal", "uncorrect", "cheapest"} {
			base, result, err := calculator.Calculate(path, steps, mode)
			if err != nil {
				t.Fatal(err)
			}
			if mode != "cheapest" && !slices.Equal(result.FinalPath, path) {
				t.Fatalf("新幹線が不要に展開された: %v", result.FinalPath)
			}
			for _, discount := range []struct {
				id      string
				percent int
			}{{"central10", 90}, {"central20", 80}} {
				got, err := calculator.CalculateWithPricing(path, steps, mode, usecase.TicketPricingOptions{PassengerType: "adult", DiscountID: discount.id})
				if err != nil {
					t.Fatal(err)
				}
				want := base.Fare
				applied := mode != "cheapest"
				if applied {
					want = base.Fare * discount.percent / 1000 * 10
				}
				if got.DiscountApplied != applied || got.Fare != want {
					t.Fatalf("逆方向=%v、モード=%s、割引=%s: 結果=%+v、基準=%+v、会社=%v", reverse, mode, discount.id, got, base, result.JRCompanies)
				}
				unchanged := got.RouteTicketFare
				unchanged.Fare = base.Fare
				unchanged.DiscountApplied = base.DiscountApplied
				unchanged.AppliedDiscount = base.AppliedDiscount
				if !reflect.DeepEqual(unchanged, base) {
					t.Fatalf("券面が変化: %+v / %+v", unchanged, base)
				}
			}
		}
	}
}

func TestPricedSameZoneDoesNotCountFareOnlyOverlap(t *testing.T) {
	calculator, _ := setupPricedRoute(t)
	var steps []usecase.ViaStep
	for _, leg := range []struct{ line, stations string }{
		{"シヨハ", "綾瀬 亀有 金町 松戸 北松戸 馬橋 新松戸 北小金 南柏 柏 北柏 我孫子 天王台 取手 藤代 龍ケ崎市 牛久 ひたち野うしく 荒川沖 土浦 神立 高浜 石岡 羽鳥 岩間 友部 内原 赤塚 偕楽園 水戸 勝田 佐和 東海 大甕 常陸多賀 日立 小木津 十王 高萩 南中郷 磯原 大津港 勿来 植田 泉 湯本 内郷 いわき （常）草野 四ツ倉 久ノ浜 末続 （常）広野 Ｊヴィレッジ 木戸 竜田 富岡 夜ノ森 大野 双葉 浪江 桃内 小高 磐城太田 原ノ町 鹿島 日立木 相馬 駒ケ嶺 新地 坂元 山下 浜吉田 亘理 逢隈"},
		{"トウホ", "岩沼 館腰 名取 南仙台 太子堂 長町"},
		{"トホシ", "仙台 白石蔵王 （北）福島 （北）郡山 新白河 那須塩原 宇都宮 小山"},
		{"トウホ", "大宮 さいたま新都心 与野 北浦和 浦和 南浦和 蕨 西川口 川口"},
		{"", "赤羽"},
	} {
		for _, name := range strings.Fields(leg.stations) {
			steps = append(steps, usecase.ViaStep{StationName: name, LineName: leg.line})
		}
	}
	path, err := calculator.ResolvePath(steps)
	if err != nil {
		t.Fatal(err)
	}
	fare, err := calculator.CalculateWithPricing(path, steps, "cheapest", usecase.TicketPricingOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if fare.DepartureStation != "東京都区内" || fare.ArrivalStation != "東京都区内" || fare.Fare <= 0 {
		t.Fatalf("東京都区内相互発着の運賃を期待しました: %+v", fare)
	}
}
