package usecase

import (
	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	"calculation-engine/internal/pass/graph"
	"math"
)

// PassSegmentEvaluator は自動検索の券面を復元する。通しと分割後で延長条件が異なる。
type PassSegmentEvaluator struct {
	graph         *graph.RailwayGraph
	calc          *CalculateAmount
	rules         []passdomain.ResolvedBypassRule
	bidirectional bool
	route         *RoutePassCalculator
}

func NewPassSegmentEvaluator(g *graph.RailwayGraph, calc *CalculateAmount, rules, wholeSectionRules []passdomain.ResolvedBypassRule) *PassSegmentEvaluator {
	return &PassSegmentEvaluator{graph: g, calc: calc, rules: rules, route: NewRoutePassCalculator(g, calc, rules, wholeSectionRules)}
}

// CalculateUnsplitFare は分割前の基準額に使う最安の1枚を選ぶ。
func (u *PassSegmentEvaluator) CalculateUnsplitFare(start, end, months int) (SplitSegment, error) {
	segs, err := u.evaluate(start, end, months, false)
	if err != nil {
		return SplitSegment{}, err
	}
	return segs[0], nil
}

func (u *PassSegmentEvaluator) GetCheapestUnsplitSegments(start, end, months int) ([]SplitSegment, error) {
	return u.evaluate(start, end, months, true)
}

func (u *PassSegmentEvaluator) evaluate(start, end, months int, allowOvershoot bool) ([]SplitSegment, error) {
	shortest, err := u.graph.FindShortestPathGisei(start, end)
	if err != nil {
		return nil, err
	}
	maxGisei := shortest.GiseiKilo + 50

	pathsResult, err := u.graph.FindKShortestPathsGisei(start, end, 10, maxGisei)
	if err != nil {
		return nil, err
	}

	dfsPaths := make([][]int, len(pathsResult))
	for i, pr := range pathsResult {
		dfsPaths[i] = pr.StationIDs
	}

	bypassPaths := u.getBypassCandidates(start, end, allowOvershoot)

	allPaths := append(dfsPaths, bypassPaths...)

	var validPaths [][]int
	for _, path := range allPaths {
		if !u.checkMixedRouteConflict(path) {
			continue
		}
		if u.isPureDetourPath(path) {
			continue
		}
		if !containsPath(validPaths, path) {
			validPaths = append(validPaths, path)
		}
	}

	if len(validPaths) == 0 {
		return nil, domain.ErrNoValidPattern
	}

	minFare := math.MaxInt
	var bestPaths [][]int
	var bestResults []*CalculationResult

	for _, path := range validPaths {
		var res *CalculationResult
		if allowOvershoot {
			res, err = u.calc.Execute(path, months)
		} else {
			path, res, err = u.route.CalculatePath(path, months, "cheapest")
		}
		if err != nil {
			continue
		}
		fare := res.TotalAmount()
		if fare < minFare {
			minFare = fare
			bestPaths = [][]int{path}
			bestResults = []*CalculationResult{res}
		} else if fare == minFare {
			if !containsPath(bestPaths, path) {
				bestPaths = append(bestPaths, path)
				bestResults = append(bestResults, res)
			}
		}
	}

	if minFare == math.MaxInt {
		return nil, domain.ErrNoValidPattern
	}

	var segs []SplitSegment
	for i, path := range bestPaths {
		segs = append(segs, SplitSegment{
			Path:           path,
			Result:         bestResults[i],
			StartStationID: start,
			EndStationID:   end,
		})
	}

	return segs, nil
}

func (u *PassSegmentEvaluator) checkMixedRouteConflict(path []int) bool {
	pathSet := make(map[int]bool, len(path))
	for _, sid := range path {
		pathSet[sid] = true
	}

	for _, rule := range u.rules {
		hasShortcutInner := false
		if len(rule.ShortcutPath) > 2 {
			for i := 1; i < len(rule.ShortcutPath)-1; i++ {
				if pathSet[rule.ShortcutPath[i]] {
					hasShortcutInner = true
					break
				}
			}
		}

		if !hasShortcutInner {
			continue
		}

		hasAllDetour := true
		for _, detID := range rule.DetourPath {
			if !pathSet[detID] {
				hasAllDetour = false
				break
			}
		}

		if hasShortcutInner && hasAllDetour {
			return false
		}
	}
	return true
}

func containsSubslice(slice []int, target []int) bool {
	n := len(slice)
	m := len(target)
	if m == 0 || n < m {
		return false
	}
	for i := 0; i <= n-m; i++ {
		match := true
		for j := 0; j < m; j++ {
			if slice[i+j] != target[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func (u *PassSegmentEvaluator) isPureDetourPath(path []int) bool {
	for _, rule := range u.rules {
		hasInnerShortcut := false
		if len(rule.ShortcutPath) > 2 {
			inner := rule.ShortcutPath[1 : len(rule.ShortcutPath)-1]
			for _, sID := range inner {
				for _, pID := range path {
					if sID == pID {
						hasInnerShortcut = true
						break
					}
				}
				if hasInnerShortcut {
					break
				}
			}
		}

		if hasInnerShortcut {
			continue
		}

		if containsSubslice(path, rule.DetourPath) || containsSubslice(path, reverseSlice(rule.DetourPath)) {
			return true
		}
	}
	return false
}

func (u *PassSegmentEvaluator) getBypassCandidates(start, end int, allowOvershoot bool) [][]int {
	rg := u.graph
	var cands [][]int

	for _, rule := range u.rules {
		aOnRule := containsStation(rule.ShortcutPath, start) || containsStation(rule.DetourPath, start)
		bOnRule := containsStation(rule.ShortcutPath, end) || containsStation(rule.DetourPath, end)
		if aOnRule && bOnRule {
			aOnDetourMiddle := isOnDetourMiddle(start, rule)
			bOnDetourMiddle := isOnDetourMiddle(end, rule)
			if aOnDetourMiddle || bOnDetourMiddle {
				shortcutPath := make([]int, len(rule.ShortcutPath))
				copy(shortcutPath, rule.ShortcutPath)
				cands = append(cands, shortcutPath)
				if u.bidirectional {
					break
				} // 双方向展開済みの特例は先頭の向きだけを採用
			}
		}
	}

	if !allowOvershoot {
		return cands
	}
	for _, rule := range u.rules {
		startOnDetour := isOnDetourMiddle(start, rule)
		endOnDetour := isOnDetourMiddle(end, rule)

		if startOnDetour {
			pathJ2ToEnd, err := rg.FindShortestPathGisei(rule.ShortcutPath[len(rule.ShortcutPath)-1], end)
			if err == nil && len(pathJ2ToEnd.StationIDs) >= 2 {
				cand := append([]int(nil), rule.ShortcutPath...)
				cand = append(cand, pathJ2ToEnd.StationIDs[1:]...)
				cands = append(cands, cand)
			}

			pathJ1ToEnd, err := rg.FindShortestPathGisei(rule.ShortcutPath[0], end)
			if err == nil && len(pathJ1ToEnd.StationIDs) >= 2 {
				revShortcut := reverseSlice(rule.ShortcutPath)
				cand := append([]int(nil), revShortcut...)
				cand = append(cand, pathJ1ToEnd.StationIDs[1:]...)
				cands = append(cands, cand)
			}
		}

		if endOnDetour {
			pathStartToJ1, err := rg.FindShortestPathGisei(start, rule.ShortcutPath[0])
			if err == nil && len(pathStartToJ1.StationIDs) >= 2 {
				cand := append([]int(nil), pathStartToJ1.StationIDs...)
				cand = append(cand, rule.ShortcutPath[1:]...)
				cands = append(cands, cand)
			}

			pathStartToJ2, err := rg.FindShortestPathGisei(start, rule.ShortcutPath[len(rule.ShortcutPath)-1])
			if err == nil && len(pathStartToJ2.StationIDs) >= 2 {
				revShortcut := reverseSlice(rule.ShortcutPath)
				cand := append([]int(nil), pathStartToJ2.StationIDs...)
				cand = append(cand, revShortcut[1:]...)
				cands = append(cands, cand)
			}
		}
	}

	return cands
}
