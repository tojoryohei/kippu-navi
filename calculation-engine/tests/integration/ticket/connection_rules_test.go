package ticket_test

import (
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
