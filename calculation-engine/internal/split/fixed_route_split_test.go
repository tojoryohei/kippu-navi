package split

import (
	"calculation-engine/internal/domain"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

func TestFixedRouteSplitMatchesExhaustiveEnumeration(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 100; trial++ {
		n := 2 + rng.Intn(7)
		costs := make(map[[2]int]int)
		calls := make(map[[2]int]int)
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				costs[[2]int{i, j}] = 1 + rng.Intn(8)
			}
		}
		// 最初のケースでは、分割なしを含むすべての分割パターンが同額になります。
		if trial == 0 {
			for key := range costs {
				costs[key] = key[1] - key[0]
			}
		}
		got, err := OptimizeFixedRoute(n, func(i, j int) (RouteSplitSegment, error) {
			calls[[2]int{i, j}]++
			return RouteSplitSegment{DepartureStation: fmt.Sprint(i), ArrivalStation: fmt.Sprint(j), Fare: RouteFare{Fare: costs[[2]int{i, j}]}}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		// 着駅側から最安額を確定しても、非対称な各券の運賃と同額案の順序は変えない。
		backward, err := OptimizeFixedRouteWithFareLimit(n, func(i, j, maxFare int) (RouteSplitSegment, error) {
			cost := costs[[2]int{i, j}]
			if cost > maxFare {
				return RouteSplitSegment{}, ErrDominatedSegment
			}
			return RouteSplitSegment{DepartureStation: fmt.Sprint(i), ArrivalStation: fmt.Sprint(j), Fare: RouteFare{Fare: cost}}, nil
		}, nil, true)
		if err != nil || !reflect.DeepEqual(got, backward) {
			t.Fatalf("試行 %d: 発駅側=%v 着駅側=%v エラー=%v", trial, got, backward, err)
		}
		minimum := math.MaxInt
		var want []string
		for mask := 0; mask < 1<<(n-2); mask++ {
			cuts := []int{0}
			total := 0
			prev := 0
			for j := 1; j < n; j++ {
				if j == n-1 || mask&(1<<(j-1)) != 0 {
					total += costs[[2]int{prev, j}]
					prev = j
					cuts = append(cuts, j)
				}
			}
			if total < minimum {
				minimum = total
				want = nil
			}
			if total == minimum {
				want = append(want, fmt.Sprint(cuts))
			}
		}
		var actual []string
		for i, plan := range got {
			if plan.TotalFare != minimum {
				t.Fatalf("試行 %d: %d != %d", trial, plan.TotalFare, minimum)
			}
			if i > 0 && len(got[i-1].Segments) > len(plan.Segments) {
				t.Fatal("乗車券の枚数順に並んでいません")
			}
			cuts := []string{"0"}
			for _, seg := range plan.Segments {
				cuts = append(cuts, seg.ArrivalStation)
			}
			actual = append(actual, fmt.Sprint(cuts))
		}
		sort.Strings(want)
		sort.Strings(actual)
		if !reflect.DeepEqual(want, actual) {
			t.Fatalf("試行 %d: 実際 %v 期待値 %v", trial, actual, want)
		}
		for key, count := range calls {
			if count != 1 {
				t.Fatalf("区間%vが%d回評価されています", key, count)
			}
		}
	}
}

func TestFixedRouteSplitErrors(t *testing.T) {
	unexpected := errors.New("予期しない失敗")
	for _, problem := range []error{domain.ErrInvalidPath, unexpected} {
		got, err := OptimizeFixedRoute(3, func(i, j int) (RouteSplitSegment, error) {
			if i == 0 && j == 2 {
				return RouteSplitSegment{}, problem
			}
			return RouteSplitSegment{Fare: RouteFare{Fare: 100}}, nil
		})
		if problem == unexpected {
			if !errors.Is(err, unexpected) {
				t.Fatalf("予期しないエラーが呼び出し元に返されていません: %v", err)
			}
		} else if err != nil || len(got) != 1 || len(got[0].Segments) != 2 {
			t.Fatalf("有効な分割案が失われました: %v %v", got, err)
		}
	}
	_, err := OptimizeFixedRoute(2, func(i, j int) (RouteSplitSegment, error) { return RouteSplitSegment{}, domain.ErrInvalidPath })
	if !errors.Is(err, domain.ErrNoValidPattern) {
		t.Fatal(err)
	}
}

func TestLimitedFixedRouteSplitMatchesExhaustiveEnumeration(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for limit := 1; limit <= 4; limit++ {
		for trial := 0; trial < 100; trial++ {
			n := 2 + rng.Intn(7)
			forbidden := 1 + rng.Intn(n-1)
			costs := make(map[[2]int]int)
			calls := make(map[[2]int]int)
			for i := 0; i < n; i++ {
				for j := i + 1; j < n; j++ {
					costs[[2]int{i, j}] = 1 + rng.Intn(8)
				}
			}
			// 最初のケースでは、分割なしを含むすべての分割パターンが同額になります。
			if trial == 0 {
				for key := range costs {
					costs[key] = key[1] - key[0]
				}
			}
			evaluate := func(i, j, maxFare int) (RouteSplitSegment, error) {
				if limit == 1 && i != 0 && j != n-1 {
					t.Fatalf("最大1分割で途中駅同士の区間を評価: %d〜%d", i, j)
				}
				if (i > 0 && i == forbidden) || (j < n-1 && j == forbidden) {
					return RouteSplitSegment{}, domain.ErrInvalidPath
				}
				fare := costs[[2]int{i, j}]
				if fare > maxFare {
					return RouteSplitSegment{}, ErrDominatedSegment
				}
				return RouteSplitSegment{DepartureStation: fmt.Sprint(i), ArrivalStation: fmt.Sprint(j), Fare: RouteFare{Fare: fare}}, nil
			}
			got, err := OptimizeFixedRoute(n, func(i, j int) (RouteSplitSegment, error) {
				calls[[2]int{i, j}]++
				return evaluate(i, j, math.MaxInt)
			}, limit)
			if err != nil {
				t.Fatal(err)
			}
			for _, fromEnd := range []bool{false, true} {
				bounded, err := OptimizeFixedRouteWithFareLimit(n, evaluate, nil, fromEnd, limit)
				if err != nil || !reflect.DeepEqual(got, bounded) {
					t.Fatalf("試行%d、最大分割数%d、着駅から=%v、枝刈り前=%v、枝刈り後=%v、エラー=%v", trial, limit, fromEnd, got, bounded, err)
				}
			}
			minimum := math.MaxInt
			var want []string
			for mask := 0; mask < 1<<(n-2); mask++ {
				if forbidden < n-1 && mask&(1<<(forbidden-1)) != 0 {
					continue
				}
				cuts := []int{0}
				total := 0
				prev := 0
				for j := 1; j < n; j++ {
					if j == n-1 || mask&(1<<(j-1)) != 0 {
						total += costs[[2]int{prev, j}]
						prev = j
						cuts = append(cuts, j)
					}
				}
				if len(cuts)-2 > limit {
					continue
				}
				if total < minimum {
					minimum = total
					want = nil
				}
				if total == minimum {
					want = append(want, fmt.Sprint(cuts))
				}
			}
			var actual []string
			for i, plan := range got {
				if plan.TotalFare != minimum {
					t.Fatalf("試行 %d: %d != %d", trial, plan.TotalFare, minimum)
				}
				if i > 0 && len(got[i-1].Segments) > len(plan.Segments) {
					t.Fatal("乗車券の枚数順に並んでいません")
				}
				cuts := []string{"0"}
				for _, seg := range plan.Segments {
					cuts = append(cuts, seg.ArrivalStation)
				}
				actual = append(actual, fmt.Sprint(cuts))
			}
			sort.Strings(want)
			sort.Strings(actual)
			if !reflect.DeepEqual(want, actual) {
				t.Fatalf("試行 %d: 実際 %v 期待値 %v", trial, actual, want)
			}
			for key, count := range calls {
				if count != 1 {
					t.Fatalf("区間%vが%d回評価されています", key, count)
				}
			}

		}
	}

}

func TestFixedRouteSplitPresentsOnlySelectedSegments(t *testing.T) {
	// 0-1-3 と 0-1-2-3 が同額。共通の 0-1 は一度だけ復元する。
	for _, limit := range []int{0, 2} {
		calls := map[[2]int]int{}
		plans, err := OptimizeFixedRoute(4, func(i, j int) (RouteSplitSegment, error) {
			amount := 100 * (j - i)
			if i == 0 && j > 1 {
				amount += 50
			}
			fare := PendingRouteFare(amount, 10*(j-i), func() RouteFare {
				calls[[2]int{i, j}]++
				return RouteFare{Fare: amount * 2, DepartureStation: fmt.Sprint(i), ArrivalStation: fmt.Sprint(j), TotalEigyoKilo: 10 * (j - i)}
			})
			fare.DiscountApplied = true
			fare.AppliedDiscount = "disability"
			return RouteSplitSegment{Fare: fare}, nil
		}, limit)
		want := map[[2]int]int{{0, 1}: 1, {1, 2}: 1, {2, 3}: 1, {1, 3}: 1}
		if err != nil || len(plans) != 2 || !reflect.DeepEqual(calls, want) {
			t.Fatalf("分割数上限=%d: 復元回数=%v 案=%v エラー=%v", limit, calls, plans, err)
		}
		for _, plan := range plans {
			total := 0
			for _, s := range plan.Segments {
				f := s.Fare
				if f.present != nil || f.DepartureStation == "" || !f.DiscountApplied || f.AppliedDiscount != "disability" {
					t.Fatalf("券面=%+v", f)
				}
				total += f.Fare
			}
			if total != plan.TotalFare {
				t.Fatalf("券面合計=%d 計算額=%d", total, plan.TotalFare)
			}
		}
	}
}

func TestFixedRouteFareLimitPreservesTies(t *testing.T) {
	for _, maxSplits := range []int{0, 2} {
		skipped := 0
		plans, err := OptimizeFixedRouteWithFareLimit(4, func(i, j, maxFare int) (RouteSplitSegment, error) {
			fare := (j - i) * 100
			if i == 0 {
				if maxFare != math.MaxInt {
					t.Fatalf("初回の区間に上限あり: %d", maxFare)
				}
			} else if maxFare != fare {
				t.Fatalf("区間%d〜%dの上限=%d、期待値=%d", i, j, maxFare, fare)
			}
			if i == 1 && j == 3 {
				fare++
			}
			if fare > maxFare {
				skipped++
				return RouteSplitSegment{}, ErrDominatedSegment
			}
			return RouteSplitSegment{Fare: RouteFare{Fare: fare}}, nil
		}, nil, false, maxSplits)
		if err != nil || len(plans) != 3 || skipped != 1 {
			t.Fatalf("分割上限=%d、省略=%d、同額案=%v、エラー=%v", maxSplits, skipped, plans, err)
		}
	}
}
