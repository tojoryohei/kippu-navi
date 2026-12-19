package ticket_test

import (
	"calculation-engine/internal/ticket/usecase"
	"slices"
	"strings"
	"testing"
)

func TestCheapestRule69(t *testing.T) {
	c, g := setupPricedRoute(t)
	kure := strings.Fields("三原 須波 安芸幸崎 忠海 安芸長浜 大乗 竹原 吉名 安芸津 風早 安浦 安登 安芸川尻 仁方 広 新広 安芸阿賀 呉 川原石 吉浦 かるが浜 天応 呉ポートピア 小屋浦 水尻 坂 矢野 海田市")
	rev := slices.Clone(kure[1:])
	slices.Reverse(rev)
	for _, tc := range []struct {
		names                    []string
		mode, discount, from, to string
		km10, amount             int
	}{
		{kure[1:], "normal", "none", "須波", "海田市", 819, 1520},
		{kure[1:], "cheapest", "none", "三原", "海田市", 650, 1170},
		{rev, "cheapest", "student", "海田市", "三原", 650, 1170},
		{kure[1 : len(kure)-1], "cheapest", "none", "三原", "海田市", 650, 1170},
		{kure[3:], "cheapest", "none", "忠海", "海田市", 698, 1170},
	} {
		t.Run(tc.names[0]+"→"+tc.names[len(tc.names)-1]+"/"+tc.mode, func(t *testing.T) {
			var path []int
			var steps []usecase.ViaStep
			for _, name := range tc.names {
				id, ok := g.GetID(name)
				if !ok {
					t.Fatal(name)
				}
				path = append(path, id)
				steps = append(steps, usecase.ViaStep{StationName: name, LineName: "クレ"})
			}
			got, err := c.CalculateWithPricing(path, steps, tc.mode, usecase.TicketPricingOptions{PassengerType: "adult", DiscountID: tc.discount})
			if err != nil {
				t.Fatal(err)
			}
			if got.DepartureStation != tc.from || got.ArrivalStation != tc.to || got.TotalEigyoKilo != tc.km10 || got.Fare != tc.amount {
				t.Fatalf("結果: %s→%s %d %d円", got.DepartureStation, got.ArrivalStation, got.TotalEigyoKilo, got.Fare)
			}
		})
	}
}
