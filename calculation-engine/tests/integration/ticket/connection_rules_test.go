package ticket_test

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/split"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/usecase"
	"slices"
	"strings"
	"testing"
)

func connectionSteps(t *testing.T, g graph.Graph, names []string) ([]int, []usecase.ViaStep) {
	t.Helper()
	path := make([]int, len(names))
	steps := make([]usecase.ViaStep, len(names))
	for i, name := range names {
		id, ok := g.GetID(name)
		if !ok {
			t.Fatal(name)
		}
		path[i], steps[i].StationName = id, name
		if i == 0 {
			continue
		}
		for _, e := range g.GetEdges(path[i-1]) {
			if e.ToID == id {
				steps[i-1].LineName = e.Line
				break
			}
		}
		if steps[i-1].LineName == "" {
			t.Fatalf("接続なし %s〜%s", names[i-1], name)
		}
	}
	return path, steps
}

func TestShinanoThroughFare(t *testing.T) {
	c, g := setupPricedRoute(t)
	for _, tc := range []struct {
		route              string
		kilo, adult, child int
	}{
		{"小諸 篠ノ井 今井 川中島 安茂里 長野 豊野", 632, 1410, 700},
		{"小諸 篠ノ井 今井 川中島 安茂里 長野 豊野 妙高高原", 897, 2010, 1000},
		{"小諸 篠ノ井 今井 川中島 安茂里 長野", 524, 1190, 590},
	} {
		names := strings.Fields(tc.route)
		for range 2 {
			path, steps := connectionSteps(t, g, names)
			for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
				f, err := c.CalculateWithPricing(path, steps, mode, usecase.TicketPricingOptions{})
				if err != nil || f.Fare != tc.adult || f.TotalEigyoKilo != tc.kilo {
					t.Errorf("%s %v: %+v %v", mode, names, f.RouteTicketFare, err)
				}
				child, err := c.CalculateWithPricing(path, steps, mode, usecase.TicketPricingOptions{PassengerType: "child"})
				if err != nil || child.Fare != tc.child {
					t.Errorf("%s %v 小児=%d %v", mode, names, child.Fare, err)
				}
			}
			slices.Reverse(names)
		}
	}
}

func TestConnectionFaresIgnoreSalesArea(t *testing.T) {
	c, g := setupPricedRoute(t)
	const himejiIse = "姫路 西明石 新神戸 新大阪 大阪 天満 桜ノ宮 京橋 大阪城公園 森ノ宮 玉造 鶴橋 伊勢中川 松阪 徳和 多気 外城田 田丸 宮川 山田上口 伊勢市"
	for _, tc := range []struct {
		route           string
		fare, uncorrect int
	}{
		{"倉敷 中庄 庭瀬 北長瀬 岡山 相生 " + himejiIse, 5950, 5950},
		// 補正禁止では新大阪まで新幹線に乗る経路をそのまま計算する。
		{himejiIse, 3860, 4190},
	} {
		stations := strings.Fields(tc.route)
		for range 2 {
			path, steps := connectionSteps(t, g, stations)
			for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
				f, err := c.CalculateWithPricing(path, steps, mode, usecase.TicketPricingOptions{})
				want := tc.fare
				if mode == "uncorrect" {
					want = tc.uncorrect
				}
				if err != nil || f.Fare != want {
					t.Errorf("%s %v: 通し運賃=%d, 期待値=%d, err=%v", mode, stations, f.Fare, want, err)
				}
			}
			result, err := c.Split(steps, "normal", split.RouteSplitOptions{MaxSplits: 1})
			if err != nil || result.Normal.Fare != tc.fare || len(result.Results) == 0 || result.Results[0].TotalFare > tc.fare {
				t.Fatalf("%v: %+v %v", stations, result, err)
			}
			slices.Reverse(stations)
		}
	}
}

func TestChiyodaTicketBoundary(t *testing.T) {
	c, g := setupPricedRoute(t)
	for _, tc := range []struct {
		route        string
		adult, child int
		jr, metro    domain.DeciKilo
	}{
		{"西日暮里 北千住 綾瀬", 210, 110, 0, 68},
		{"田端 西日暮里 北千住 綾瀬", 340, 170, 8, 68},
		{"駒込 田端 西日暮里 北千住 綾瀬", 340, 170, 24, 68},
		{"南千住 北千住 綾瀬", 200, 100, 43, 0},
		{"北千住 綾瀬 亀有", 200, 100, 47, 0},
		{"西日暮里 北千住 綾瀬 亀有", 360, 180, 47, 43},
		{"西日暮里 北千住 綾瀬 亀有 金町", 370, 180, 66, 43},
	} {
		names := strings.Fields(tc.route)
		for range 2 {
			path, steps := connectionSteps(t, g, names)
			original := slices.Clone(steps)
			for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
				for passenger, want := range map[string]int{"adult": tc.adult, "child": tc.child} {
					f, err := c.CalculateWithPricing(path, steps, mode, usecase.TicketPricingOptions{PassengerType: passenger})
					if err != nil || f.Fare != want {
						t.Fatalf("%v %s %s: 運賃=%d 期待値=%d err=%v", names, mode, passenger, f.Fare, want, err)
					}
					for _, d := range []usecase.RouteDistances{f.InputDistances, f.CorrectedDistances} {
						if d[domain.JREast].EigyoKilo != tc.jr || d[domain.Other].EigyoKilo != tc.metro {
							t.Errorf("%v %s: 距離=%v", names, mode, d)
						}
					}
					if slices.Contains(f.PrintedViaLines, "千代田線") != (tc.metro > 0) ||
						slices.Contains(f.PrintedViaLines, "常磐") != (tc.metro != 68) {
						t.Errorf("%v %s: 経由=%v", names, mode, f.PrintedViaLines)
					}
				}
			}
			if !slices.Equal(steps, original) {
				t.Fatalf("計算で入力の路線が変わった: %v", steps)
			}
			slices.Reverse(names)
		}
	}
}

func TestChiyodaSplitAtAyase(t *testing.T) {
	c, g := setupPricedRoute(t)
	names := strings.Fields("西日暮里 北千住 綾瀬 亀有 金町 松戸")
	for range 2 {
		_, steps := connectionSteps(t, g, names)
		for _, mode := range []string{"normal", "cheapest", "uncorrect"} {
			r, err := c.Split(steps, mode, split.RouteSplitOptions{MaxSplits: 1, NoSplitStations: []string{"北千住", "亀有", "金町"}})
			if err != nil || r.Normal.Fare != 440 || len(r.Results) == 0 || r.Results[0].TotalFare != 420 {
				t.Fatalf("%v %s: %+v %v", names, mode, r, err)
			}
			segments := r.Results[0].Segments
			if len(segments) != 2 || segments[0].ArrivalStation != "綾瀬" {
				t.Fatalf("綾瀬分割を期待: %+v", segments)
			}
			for _, segment := range segments {
				metro := segment.DepartureStation == "西日暮里" || segment.ArrivalStation == "西日暮里"
				if segment.Fare.Fare != 210 || slices.Contains(segment.Fare.PrintedViaLines, "千代田線") != metro ||
					slices.Contains(segment.Fare.PrintedViaLines, "常磐") == metro {
					t.Errorf("%s: %+v", mode, segment)
				}
			}
		}
		slices.Reverse(names)
	}
}
