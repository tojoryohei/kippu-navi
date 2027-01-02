package usecase

import "slices"

// target は分割位置を列挙するための駅列。source は入力経路の位置で、
// 在来線への置換で増えた途中駅だけ -1。単独駅発着でも両端の対応は残す。
type splitPathPlan struct {
	original, target, source []int
	positions                []splitPosition
}

func newSplitPathPlan(original, target []int, blocks []*splitReplacement) splitPathPlan {
	plan := splitPathPlan{original: original, target: target}
	if len(blocks) == 0 {
		return plan
	}
	plan.source = make([]int, len(target))
	i, j := 0, 0
	for _, b := range blocks {
		if b.disabled {
			continue
		}
		for i <= b.start {
			plan.source[j] = i
			i++
			j++
		}
		for k := 1; k < len(b.path)-1; k++ {
			plan.source[j] = -1
			j++
		}
		i = b.end
	}
	for i < len(original) {
		plan.source[j] = i
		i++
		j++
	}
	return plan
}

// 入力経路にない駅で分けるとき、併用する各券が受け持つ区間。
// 片方の券だけでも近郊区間の補正で別線に移れば、併用しても元の区間を通れない。
// 分割駅側への延長で券が重なる場合も、選択乗車の根拠には使わない。
type splitCoverage struct {
	prefix, suffix []int
	selection      bool
	rules          *SpecificSectionCorrector
}

// 長崎本線では、分割後の片方の券に別の号が適用されると経由が変わる。
// 在来線同士の別経路では第69条・第157条の補正後も分割駅までの経路を照合する。
func (c splitCoverage) coversSelection(corrected []int) bool {
	return !c.selection || c.covers(corrected)
}

func (c splitCoverage) covers(chosen []int) bool {
	return len(chosen) >= len(c.prefix) && len(chosen) >= len(c.suffix) &&
		slices.Equal(chosen[:len(c.prefix)], c.prefix) && slices.Equal(chosen[len(chosen)-len(c.suffix):], c.suffix)
}

// 分割しない置換区間は、前後に在来線で分けた区間があっても新幹線に戻す。
func (p splitPathPlan) baseSegment(i, j int, steps []ViaStep) ([]int, []ViaStep, splitCoverage) {
	if p.source == nil {
		return p.original[i : j+1], steps[i : j+1], splitCoverage{}
	}
	left, right := i, j
	for left <= j && p.source[left] < 0 {
		left++
	}
	for right >= i && p.source[right] < 0 {
		right--
	}
	if left == i && right == j {
		a, b := p.source[i], p.source[j]
		return p.original[a : b+1], steps[a : b+1], splitCoverage{}
	}
	if left >= right {
		path := p.target[i : j+1]
		var check splitCoverage
		if left != i || p.target[i] != p.original[p.source[i]] {
			check.prefix = path
		}
		if right != j || p.target[j] != p.original[p.source[j]] {
			check.suffix = path
		}
		return path, nil, check
	}
	var check splitCoverage
	if left > i {
		check.prefix = p.target[i : left+1]
	}
	if right < j {
		check.suffix = p.target[right : j+1]
	}
	path := slices.Concat(p.target[i:left], p.original[p.source[left]:p.source[right]+1], p.target[right+1:j+1])
	return path, nil, check
}
