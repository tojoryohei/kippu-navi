package pass_test

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"testing"

	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	"calculation-engine/internal/pass/usecase"
)

func TestRoutePassSplitAgainstEnumeration(t *testing.T) {
	calc, g := setup(t)
	rules, err := passdomain.NewDefaultBypassRegistry().ResolveIDs(g.GetID)
	if err != nil {
		t.Fatal(err)
	}
	wholeSectionRules, err := passdomain.NewWholeSectionCandidateRegistry().ResolveIDs(g.GetID)
	if err != nil {
		t.Fatal(err)
	}
	calculator := usecase.NewRoutePassCalculator(g, calc, rules, wholeSectionRules)
	t.Run("北千住・綾瀬間の発売制限", func(t *testing.T) {
		if _, err := calculator.Split([]string{"綾瀬", "北千住"}, 1, "normal"); !errors.Is(err, domain.ErrRequestedSection) {
			t.Fatalf("綾瀬・北千住間の通し運賃のエラー = %v", err)
		}
	})
	for _, tc := range []struct {
		names  []string
		months int
		mode   string
	}{
		{[]string{"新茂原", "茂原"}, 1, "normal"},
		{[]string{"日暮里", "尾久", "赤羽"}, 1, "normal"},
		{[]string{"日暮里", "尾久", "赤羽"}, 3, "cheapest"},
		{[]string{"日暮里", "尾久", "赤羽"}, 6, "uncorrect"},
		{[]string{"博多", "博多南"}, 3, "normal"},
		{[]string{"南千歳", "新千歳空港"}, 6, "normal"},
	} {
		names, months, mode := tc.names, tc.months, tc.mode

		t.Run(fmt.Sprintf("%s/%d/%s", names[0], months, mode), func(t *testing.T) {
			path, err := calculator.ResolvePath(names)
			if err != nil {
				t.Fatal(err)
			}
			baseline, err := calculator.Calculate(path, months, mode)
			if err != nil {
				t.Fatal(err)
			}
			got, err := calculator.Split(names, months, mode)
			if err != nil {
				t.Fatal(err)
			}
			if got.Normal.Fare != baseline.Fare+baseline.BarrierFreeFee+baseline.Charge {
				t.Fatal("基準運賃にすべての料金が含まれていません")
			}
			if mode == "cheapest" {
				path = calculator.CorrectPath(path)
			}
			minimum := math.MaxInt
			var expected []string
			for mask := 0; mask < 1<<(len(path)-2); mask++ {
				sum, prev := 0, 0
				cuts := []int{0}
				valid := true
				for j := 1; j < len(path); j++ {
					if j == len(path)-1 || mask&(1<<(j-1)) != 0 {
						fare, err := calculator.Calculate(path[prev:j+1], months, mode)
						if err != nil {
							valid = false
							break
						}
						sum += fare.Fare + fare.BarrierFreeFee + fare.Charge
						cuts = append(cuts, j)
						prev = j
					}
				}
				if !valid {
					continue
				}
				if sum < minimum {
					minimum = sum
					expected = nil
				}
				if sum == minimum {
					expected = append(expected, fmt.Sprint(cuts))
				}
			}
			indexes := map[string]int{}
			for i, id := range path {
				indexes[g.GetName(id)] = i
			}
			var actual []string
			for _, plan := range got.Results {
				if plan.TotalFare != minimum {
					t.Fatalf("合計運賃%dが期待値%dと一致しません", plan.TotalFare, minimum)
				}
				cuts := []int{0}
				previous := 0
				for _, seg := range plan.Segments {
					start, ok1 := indexes[seg.DepartureStation]
					end, ok2 := indexes[seg.ArrivalStation]
					if !ok1 || !ok2 || start != previous || end <= start {
						t.Fatalf("分割区間の境界が不正です: %+v", seg)
					}
					fare, err := calculator.Calculate(path[start:end+1], months, mode)
					if err != nil {
						t.Fatal(err)
					}
					if seg.Fare.Fare != fare.Fare+fare.BarrierFreeFee+fare.Charge || !reflect.DeepEqual(seg.Fare.PrintedViaLines, fare.PrintedViaLines) {
						t.Fatal("乗車券の計算結果が一致しません")
					}
					cuts = append(cuts, end)
					previous = end
				}
				if previous != len(path)-1 {
					t.Fatal("経路の一部が欠落しています")
				}
				actual = append(actual, fmt.Sprint(cuts))
			}
			sort.Strings(expected)
			sort.Strings(actual)
			if !reflect.DeepEqual(expected, actual) {
				t.Fatalf("パターン=%v 期待値=%v", actual, expected)
			}
		})
	}
}
