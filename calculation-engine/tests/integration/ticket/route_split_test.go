package ticket_test

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/split"
	"calculation-engine/internal/ticket/infra/graphio"
	"calculation-engine/internal/ticket/usecase"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestRouteSplitRealRoutesAndModes(t *testing.T) {
	calc, g := setupTicketAmount(t)
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	evaluator := usecase.NewTicketSegmentEvaluator(calc, usecase.NewSpecialZoneApplier(g, zones), usecase.NewPostZoneCleanupCorrector(), zones, g)
	corrector := usecase.NewPipelineCorrector(
		usecase.NewSuburbanAreaCorrector(func(p []int) (int, error) {
			r, _, err := evaluator.ExecuteWithMode(p, "normal")
			if err != nil {
				return 0, err
			}
			return r.TotalAmount(), nil
		}),
		usecase.NewShinkansenOverlapCorrector(), usecase.NewRule43_2Corrector(), usecase.NewRule69Corrector(), usecase.NewRule157Corrector(),
	)
	calculator := usecase.NewRouteTicketCalculator(g, corrector, evaluator, nil, zones)
	t.Run("北千住・綾瀬間の発売制限", func(t *testing.T) {
		direct := []usecase.ViaStep{{StationName: "北千住", LineName: "シヨハ"}, {StationName: "綾瀬"}}
		if _, err := calculator.Split(direct, "uncorrect"); !errors.Is(err, domain.ErrRequestedSection) {
			t.Fatalf("補正なしの通し運賃のエラー = %v", err)
		}
		path, err := calculator.ResolvePath(direct)
		if err != nil {
			t.Fatal(err)
		}
		search := usecase.NewSearchOptimalSplit(g, evaluator, zones)
		if _, _, err := search.CalculateUnsplitFare(path[1], path[0], calculator); !errors.Is(err, domain.ErrRequestedSection) {
			t.Fatalf("自動分割の通し運賃のエラー = %v", err)
		}
		through := []usecase.ViaStep{
			direct[0],
			{StationName: "綾瀬", LineName: "シヨハ"},
			{StationName: "亀有"},
		}
		for _, maxSplits := range []int{0, 1} {
			got, err := calculator.Split(through, "normal", split.RouteSplitOptions{MaxSplits: maxSplits})
			if err != nil {
				t.Fatalf("分割回数上限 %d: %v", maxSplits, err)
			}
			if len(got.Results) != 1 || len(got.Results[0].Segments) != 1 {
				t.Fatalf("分割回数上限 %d: 通しの1枚が必要です: %+v", maxSplits, got)
			}
		}
	})
	t.Run("綾瀬・北千住間の迂回は補正後の経路で発売を判定", func(t *testing.T) {
		names := strings.Fields("綾瀬 亀有 金町 松戸 北松戸 馬橋 新松戸 新八柱 東松戸 市川大野 船橋法典 西船橋 下総中山 本八幡 市川 小岩 新小岩 平井 亀戸 錦糸町 馬喰町 新日本橋 東京 神田 秋葉原 御徒町 上野 鶯谷 日暮里 三河島 南千住 北千住")
		for range 2 {
			path, steps := connectionSteps(t, g, names)
			for _, mode := range []string{"normal", "cheapest"} {
				if got, err := calculator.CalculateWithPricing(path, steps, mode, usecase.TicketPricingOptions{}); !errors.Is(err, domain.ErrRequestedSection) {
					t.Errorf("%s発 %s: 運賃=%d, エラー=%v", names[0], mode, got.Fare, err)
				}
				if _, err := calculator.Split(steps, mode); !errors.Is(err, domain.ErrRequestedSection) {
					t.Errorf("%s発 %s: 分割前の運賃のエラー=%v", names[0], mode, err)
				}
			}
			got, err := calculator.CalculateWithPricing(path, steps, "uncorrect", usecase.TicketPricingOptions{})
			if err != nil || got.Fare != 1040 {
				t.Errorf("%s発 補正禁止: 運賃=%d, エラー=%v", names[0], got.Fare, err)
			}
			slices.Reverse(names)
		}
	})
	// 第88条の運賃比較が近郊区間の候補経路を上書きしていた区間。
	from, _ := g.GetID("相生")
	to, _ := g.GetID("新大阪")
	osakaPath, err := g.FindShortestPathGisei(from, to)
	if err != nil {
		t.Fatal(err)
	}
	osakaStations := make([]string, len(osakaPath.StationIDs))
	for i, id := range osakaPath.StationIDs {
		osakaStations[i] = g.GetName(id)
	}
	cases := []struct {
		name, line string
		stations   []string
	}{
		{"大阪特例の近郊補正", "", osakaStations},
		{"隣接", "ソトボ", []string{"新茂原", "茂原"}},
		{"近郊迂回", "ヤマテ", []string{"東京", "神田", "秋葉原", "御徒町", "上野", "鶯谷", "日暮里", "西日暮里", "田端", "駒込", "巣鴨", "大塚", "池袋", "目白", "高田馬場", "新大久保", "新宿"}},
		{"新幹線都市区内", "シンカ", []string{"東京", "品川", "新横浜", "小田原", "熱海", "三島", "（東）新富士", "静岡", "掛川", "浜松", "豊橋", "三河安城", "名古屋"}},
		{"他社線", "イセ", []string{"河原田", "津"}},
	}
	for _, tc := range cases {
		modes := []string{"normal", "cheapest", "uncorrect"}
		if tc.name == "隣接" {
			modes = append(modes, "unknown")
		}
		for _, mode := range modes {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				steps := make([]usecase.ViaStep, len(tc.stations))
				for i, name := range tc.stations {
					steps[i] = usecase.ViaStep{StationName: name}
					if i+1 < len(steps) {
						steps[i].LineName = tc.line
					}
				}
				path, err := calculator.ResolvePath(steps)
				if err != nil {
					t.Fatal(err)
				}
				baselineMode := mode
				if mode == "unknown" {
					baselineMode = "normal"
				}
				baseline, _, err := calculator.Calculate(path, steps, baselineMode)
				if err != nil {
					t.Fatal(err)
				}
				got, err := calculator.Split(steps, mode)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got.Normal, baseline) {
					t.Fatal("運賃ページの基準運賃と一致しません")
				}
				target := path
				if mode == "cheapest" {
					target, err = calculator.PrepareSplitPath(steps, mode)
					if err != nil {
						t.Fatal(err)
					}
				}
				t.Logf("最安パターン数: %d", len(got.Results))
				if len(got.Results) == 0 {
					t.Fatal("分割案がありません")
				}
				if tc.name == "隣接" && (len(got.Results) != 1 || len(got.Results[0].Segments) != 1 || got.Results[0].TotalFare != baseline.Fare) {
					t.Fatal("隣接区間の結果は基準運賃と同額の未分割案1件である必要があります")
				}
				positions := map[string]int{}
				for i, id := range target {
					positions[g.GetName(id)] = i
				}
				for _, plan := range got.Results {
					total := 0
					last := 0
					for _, segment := range plan.Segments {
						i, ok1 := positions[segment.DepartureStation]
						j, ok2 := positions[segment.ArrivalStation]
						if !ok1 || !ok2 || i != last || j <= i {
							t.Fatalf("分割区間の境界が不正です: %+v", segment)
						}
						var via []usecase.ViaStep
						if mode != "cheapest" {
							via = append([]usecase.ViaStep(nil), steps[i:j+1]...)
							via[len(via)-1].LineName = ""
						}
						section := target[i : j+1]
						if mode == "cheapest" && tc.name == "新幹線都市区内" {
							// 途中で分けなかった新幹線駅間は、入力した東海道新幹線で計算する。
							first, last := -1, -1
							for k, id := range section {
								if slices.Contains(path, id) {
									if first < 0 {
										first = k
									}
									last = k
								}
							}
							if first >= 0 && first < last {
								a, b := slices.Index(path, section[first]), slices.Index(path, section[last])
								section = slices.Concat(section[:first], path[a:b+1], section[last+1:])
							}
						}
						want, _, err := calculator.Calculate(section, via, mode)
						if err != nil || !reflect.DeepEqual(want, segment.Fare) {
							t.Fatalf("分割区間のモード別計算結果が一致しません: %+v %+v %v", want, segment.Fare, err)
						}
						total += segment.Fare.Fare
						last = j
					}
					if last != len(target)-1 || total != plan.TotalFare || total != got.Results[0].TotalFare {
						t.Fatal("合計運賃が不正、または経路の一部が欠落しています")
					}
				}
			})
		}
	}
}

func TestCheapestSplitKeepsOriginalThroughTicket(t *testing.T) {
	_, calculator, _ := setupAutomaticTicket(t)
	var steps []usecase.ViaStep
	for _, name := range strings.Fields("高崎 本庄早稲田 熊谷 大宮 上野") {
		steps = append(steps, usecase.ViaStep{StationName: name, LineName: "シヨシ"})
	}
	for _, name := range strings.Fields("東京 神田 御茶ノ水 水道橋 飯田橋 市ケ谷 四ツ谷 信濃町 千駄ケ谷 代々木 新宿 （中）大久保 東中野 中野 高円寺 阿佐ケ谷 荻窪 西荻窪 吉祥寺 三鷹 武蔵境 東小金井 武蔵小金井 国分寺 西国分寺 国立 立川 日野 豊田 八王子 西八王子 高尾 相模湖 藤野 上野原 四方津 梁川 鳥沢 猿橋") {
		steps = append(steps, usecase.ViaStep{StationName: name, LineName: "チユト"})
	}
	steps = append(steps, usecase.ViaStep{StationName: "大月"})
	// 上野〜東京を在来線にすると神田が重複する。中央線の途中駅は分割候補に残す。
	candidates, err := calculator.SplitCandidateDetails(steps, "cheapest")
	if err != nil {
		t.Fatal(err)
	}
	want := []split.RouteReplacement{{From: "高崎", To: "上野", Status: "replaced"}, {From: "上野", To: "東京", Status: "retained_duplicate"}}
	if !slices.Equal(candidates.Replacements, want) || !slices.Contains(candidates.Names, "御茶ノ水") {
		t.Fatalf("分割候補=%+v", candidates)
	}
	got, err := calculator.SplitWithPricing(steps, "cheapest", usecase.TicketPricingOptions{DiscountID: "disability"})
	if err != nil {
		t.Fatal(err)
	}
	plan := got.Results[0]
	if plan.TotalFare != 1590 || len(plan.Segments) != 1 || !slices.Equal(plan.Segments[0].Fare.PrintedViaLines, []string{"高崎", "新幹線", "東京", "中央東"}) {
		t.Fatalf("入力経路の通し券を期待しました: %+v", plan)
	}
}

func TestSplitShinkansenSelection(t *testing.T) {
	c, g := setupPricedRoute(t)
	for _, names := range [][]string{{"（東）新富士", "三島"}, {"三島", "（東）新富士"}} {
		_, steps := connectionSteps(t, g, names)
		got, err := c.Split(steps, "cheapest")
		if err != nil {
			t.Fatal(err)
		}
		best := got.Results[0]
		if got.Normal.Fare != 510 || best.TotalFare != 480 || len(best.Segments) != 2 || best.Segments[0].ArrivalStation != "原" {
			t.Fatalf("富士〜原〜三島の併用を期待: %+v", got)
		}
		first, last := best.Segments[0], best.Segments[1]
		if first.DepartureStation != names[0] || last.ArrivalStation != names[1] || (first.Fare.DepartureStation != "富士" && last.Fare.ArrivalStation != "富士") {
			t.Fatalf("利用駅と券面の対応が不正: %+v", best)
		}
		blocked, err := c.Split(steps, "cheapest", split.RouteSplitOptions{NoSplitStations: []string{"原"}})
		if err != nil || !reflect.DeepEqual(blocked.Results[0].Segments[0].Fare, got.Normal) {
			t.Fatalf("原を禁止した場合は新幹線の通し券: %+v %v", blocked, err)
		}
	}
	_, steps := connectionSteps(t, g, []string{"岐阜羽島", "名古屋"})
	candidates, err := c.SplitCandidates(steps, "cheapest")
	if err != nil || len(candidates) != 0 {
		t.Fatalf("第157条第1項第23号の除外区間: %v %v", candidates, err)
	}
}

func TestSplitShinkansenSuburbanCorrection(t *testing.T) {
	c, g := setupPricedRoute(t)
	names := strings.Fields("本庄早稲田 熊谷 大宮 （川）日進 西大宮 指扇 南古谷 川越 西川越 的場 笠幡 武蔵高萩 高麗川")
	_, steps := connectionSteps(t, g, names)
	got, err := c.SplitWithPricing(steps, "cheapest", usecase.TicketPricingOptions{DiscountID: "disability"})
	if err != nil {
		t.Fatal(err)
	}
	plan := got.Results[0]
	if plan.TotalFare != 1040 || len(plan.Segments) != 1 || !slices.Equal(plan.Segments[0].Fare.PrintedViaLines, []string{"本庄早稲田", "新幹線", "大宮", "川越線", "八高"}) {
		t.Fatalf("大宮まで新幹線で箱根ケ崎まで延長: %+v", plan)
	}
	// 行田〜寄居の券を倉賀野経由に補正すると大宮を通らず、併用しても新幹線に乗れない。
	names = append(names, strings.Fields("毛呂 越生 明覚 小川町 竹沢 折原 寄居")...)
	for range 2 {
		_, steps = connectionSteps(t, g, names)
		got, err = c.Split(steps, "cheapest")
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range got.Results {
			if p.TotalFare != 2170 {
				t.Fatalf("高崎線・川越線を通る分割を期待: %+v", p)
			}
			for _, s := range p.Segments {
				if slices.Contains(s.Fare.PrintedViaLines, "八高") && slices.Contains(s.Fare.PrintedViaLines, "高崎線") && !slices.Contains(s.Fare.PrintedViaLines, "川越線") {
					t.Fatalf("倉賀野経由に補正された区間: %+v", s)
				}
			}
		}
		slices.Reverse(names)
	}
}

func TestSplitOsakaNishiAkashiSelection(t *testing.T) {
	c, g := setupPricedRoute(t)
	for _, tc := range []struct {
		route    string
		eligible bool
	}{
		{"大阪 新大阪 新神戸 西明石 姫路", true},
		{"天満 大阪 新大阪 新神戸 西明石 （陽）大久保", true},
		{"（環）福島 大阪 新大阪 新神戸 西明石", true},
		{"塚本 大阪 新大阪 新神戸 西明石", false},
		{"大阪 新大阪 新神戸 西明石 明石", false},
	} {
		names := strings.Fields(tc.route)
		for range 2 {
			_, steps := connectionSteps(t, g, names)
			candidates, err := c.SplitCandidateDetails(steps, "cheapest")
			if err != nil {
				t.Fatal(names, err)
			}
			if slices.Contains(candidates.Names, "元町") != tc.eligible {
				t.Fatalf("%v: 第26号の適用条件と異なる分割候補 %+v", names, candidates)
			}
			slices.Reverse(names)
		}
	}
}
