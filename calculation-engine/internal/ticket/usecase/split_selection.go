package usecase

import (
	"calculation-engine/internal/ticket/graph"
	"slices"
)

// 第158条第2項（第69条第1項の特定区間）と第157条の選択乗車では、
// どちらの経路の途中駅でも分けられる。運賃補正と逆の置換も索引に加える。
// 第69条第3項の新岩国〜徳山や、新幹線展開後にだけ現れる区間は含めない。
func splitSelectionRules(rule69, rule157 *SpecificSectionCorrector) *SpecificSectionCorrector {
	var choices SpecificSectionCorrector
	for _, rule := range slices.Concat(rule69.rules, rule157.rules) {
		if len(rule.splitLines) != 0 {
			// 新幹線を含む第26号は conventionalSplitPlan で処理済み。
			continue
		}
		choices.rules = append(choices.rules, rule)
		rule.from, rule.to = rule.to, rule.from
		choices.rules = append(choices.rules, rule)
	}
	return &choices
}

var currentSplitSelections = splitSelectionRules(NewRule69Corrector(), NewRule157Corrector())
var splitSelections2028 = splitSelectionRules(New2028Rule69Corrector(), New2028Rule157Corrector())

// 途中駅を分割候補として並べる順と、実際に通れる駅順を区別する。
// 別経路上の位置には分岐駅・合流駅と、その経路内の位置を持たせる。
type splitPosition struct {
	index  int
	branch *splitReplacement
}

func (p *splitPathPlan) addSelections(g graph.Graph, edition2028 bool) error {
	rules := currentSplitSelections
	if edition2028 {
		rules = splitSelections2028
	}
	// 新幹線から置き換えた駅列に別の選択乗車を重ねない。
	matches := rules.findStationMatches(nil, p.original, g, true)
	if len(matches) == 0 {
		return nil
	}
	at := 0
	for _, m := range matches {
		start, end := m.start, m.end
		if p.source != nil {
			start = slices.Index(p.source, m.start)
			end = start + m.end - m.start
			if start < 0 || end >= len(p.target) || !slices.Equal(p.target[start:end+1], p.original[m.start:m.end+1]) {
				continue
			}
		}
		names := rules.rules[m.index].to
		path, err := resolveExtensionPath(names, g)
		if err != nil {
			return err
		}
		if m.reverse {
			slices.Reverse(path)
		}
		if err := validatePhysicalPath(physicalGraphForExtensions(g), path); err != nil {
			return err
		}
		if hasDuplicateTicketStation(slices.Concat(p.target[:start], path, p.target[end+1:]), g) {
			continue
		}
		for ; at <= start; at++ {
			p.positions = append(p.positions, splitPosition{index: at})
		}
		branch := &splitReplacement{start: start, end: end, path: path}
		for i := 1; i < len(path)-1; i++ {
			p.positions = append(p.positions, splitPosition{index: i, branch: branch})
		}
	}
	if p.positions != nil {
		for ; at < len(p.target); at++ {
			p.positions = append(p.positions, splitPosition{index: at})
		}
	}
	return nil
}

func (p splitPathPlan) candidates() []int {
	if p.positions == nil {
		return p.target
	}
	ids := make([]int, len(p.positions))
	for i, pos := range p.positions {
		path := p.target
		if pos.branch != nil {
			path = pos.branch.path
		}
		ids[i] = path[pos.index]
	}
	return ids
}

// 分割禁止駅の一覧では、検索用の位置を動かさず、合流駅の直前に
// 別経路の途中駅をまとめて挿入する。target は新幹線の置き換えを反映済み。
func (p splitPathPlan) displayCandidates() []int {
	if p.positions == nil {
		return p.target
	}
	ids := make([]int, 0, len(p.positions))
	start := 0
	for _, pos := range p.positions {
		b := pos.branch
		if b == nil || pos.index != 1 {
			continue
		}
		ids = append(ids, p.target[start:b.end]...)
		ids = append(ids, b.path[1:len(b.path)-1]...)
		start = b.end
	}
	return append(ids, p.target[start:]...)
}

// 基準規程第147条。併用する券が別経路を分岐駅から合流駅まで連続して
// 覆う場合に限る。別経路の途中から入力経路の途中へ移る遷移は作らない。
func (p splitPathPlan) segment(i, j int, steps []ViaStep) ([]int, []ViaStep, splitCoverage) {
	if p.positions == nil {
		return p.baseSegment(i, j, steps)
	}
	a, b := p.positions[i], p.positions[j]
	if a.branch == nil && b.branch == nil {
		return p.baseSegment(a.index, b.index, steps)
	}
	if a.branch != nil && a.branch == b.branch {
		path := a.branch.path[a.index : b.index+1]
		return path, nil, splitCoverage{prefix: path, suffix: path, selection: true}
	}
	left, right := a.index, b.index
	if a.branch != nil {
		left = a.branch.end
	}
	if b.branch != nil {
		right = b.branch.start
	}
	if left > right {
		return nil, nil, splitCoverage{}
	}
	middle, _, check := p.baseSegment(left, right, steps)
	var head, tail []int
	if a.branch != nil {
		check.prefix = a.branch.path[a.index:]
		head = check.prefix[:len(check.prefix)-1]
	}
	if b.branch != nil {
		check.suffix = b.branch.path[:b.index+1]
		tail = check.suffix[1:]
	}
	check.selection = true
	return slices.Concat(head, middle, tail), nil, check
}
