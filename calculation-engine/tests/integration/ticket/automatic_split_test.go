package ticket_test

import (
	"calculation-engine/internal/ticket/data"
	"errors"
	"os"
	"reflect"
	"slices"
	"testing"
)

func TestAutomaticSplitWithAndWithoutTable(t *testing.T) {
	const file = "../../../data/precomputed/ticket.bin"
	search, _, g := setupAutomaticTicket(t)
	n := g.NumStations()
	// CIでは表を生成しない場合も、端末と同じ探索と券面の復元を検証する。
	var fares []int32
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		table, distances, size, err := data.LoadPrecomputedTicketFares(file)
		if err != nil {
			t.Fatal(err)
		}
		defer data.ClosePrecomputedTicketFares()
		if n != int(size) {
			t.Fatal("事前計算表の駅数が一致しません")
		}
		if err := search.ValidateSplitFareBounds(table, distances); err != nil {
			t.Fatal(err)
		}
		fares = table
	}
	search.EnableFareBounds()
	id := func(name string) int {
		v, ok := g.GetID(name)
		if !ok {
			t.Fatalf("駅がありません: %s", name)
		}
		return v
	}
	for _, tc := range []struct {
		from, to    string
		limit       int
		lock        string
		fare, count int
		via         string
		viaCount    int
	}{
		{"東京", "大宮", 0, "", 610, 9, "", 0},
		{"東京", "横浜", 0, "蒲田", 530, 1, "", 0},
		{"東京", "（北）郡山", 0, "", 3970, 1, "", 0},
		{"東京", "（北）郡山", 2, "", 3980, 2, "", 0},
		{"加古川", "園部", 0, "", 2250, 1, "", 0},
		{"粟生", "馬堀", 0, "", 2300, 3, "", 0},
		{"日吉", "新三田", 0, "", 1960, 1, "", 0},
		{"戸手", "城野", 0, "", 5570, 2, "中畑", 2},
		{"井原市", "土師", 0, "", 4250, 287, "津山口", 41},
	} {
		t.Run(tc.from+"→"+tc.to, func(t *testing.T) {
			a, b := id(tc.from), id(tc.to)
			var locked []int
			if tc.lock != "" {
				locked = []int{id(tc.lock)}
			}
			search.SetPrecomputedFares(nil)
			got, err := search.ExecuteWithOptions(a, b, tc.limit, locked)
			if err != nil || len(got) != tc.count {
				t.Fatalf("表なし %d件 err=%v", len(got), err)
			}
			if fares != nil {
				search.SetPrecomputedFares(fares)
				want, err := search.ExecuteWithOptions(a, b, tc.limit, locked)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("分割駅列が異なります: 表あり%d件 表なし%d件 err=%v", len(want), len(got), err)
				}
			}
			via := 0
			amounts := map[[2]int]int{}
			for _, path := range got {
				if tc.via != "" && slices.Contains(path, id(tc.via)) {
					via++
				}
				if len(locked) > 0 && slices.Contains(path, locked[0]) {
					t.Errorf("分割禁止駅が含まれています: %v", path)
				}
				cost := 0
				for i, b := range path[1:] {
					a := path[i]
					key := [2]int{a, b}
					if _, ok := amounts[key]; !ok {
						options, err := search.GetCheapestTicketSegments(a, b)
						if err != nil || len(options) == 0 {
							t.Fatalf("%v: %v", key, err)
						}
						amount := options[0].Result.TotalAmount()
						for _, seg := range options {
							if seg.Result.TotalAmount() != amount {
								t.Fatalf("%v: 異なる復元額が混在", key)
							}
						}
						if fares != nil && amount != int(fares[a*n+b]) {
							t.Errorf("%s→%s: 表%d円 復元%d円", g.GetName(a), g.GetName(b), fares[a*n+b], amount)
						}
						amounts[key] = amount
					}
					cost += amounts[key]
				}
				if cost != tc.fare {
					t.Errorf("%v: %d円", path, cost)
				}
			}
			if via != tc.viaCount {
				t.Errorf("%sで分割する案が%d件", tc.via, via)
			}
		})
	}
}
