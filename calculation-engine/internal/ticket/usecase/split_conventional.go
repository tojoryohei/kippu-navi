package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/split"
	"calculation-engine/internal/ticket/graph"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
)

// 分割用の在来線置換区間は、運賃計算の新幹線展開用マッピングとは独立して定義します。
//
//go:embed split_conventional_routes.json
var splitConventionalData []byte

//go:embed split_conventional_routes-2028.json
var splitConventionalData2028 []byte

type splitConventionalRule struct {
	Name         string   `json:"name"`
	LineCodes    []string `json:"lineCodes"`
	Shinkansen   []string `json:"shinkansen"`
	Conventional []string `json:"conventional"`
	Source       string   `json:"source"`
	Eligibility  string   `json:"eligibility"`
}

var splitConventionalRules = loadSplitConventionalRules(splitConventionalData)
var splitConventionalRules2028 = loadSplitConventionalRules(splitConventionalData2028)

func loadSplitConventionalRules(data []byte) []splitConventionalRule {
	var rules []splitConventionalRule
	if err := json.Unmarshal(data, &rules); err != nil {
		panic(err)
	}
	return rules
}

func splitConventionalRulesFor(edition2028 bool) []splitConventionalRule {
	if edition2028 {
		return splitConventionalRules2028
	}
	return splitConventionalRules
}

type splitReplacement struct {
	start, end int
	path       []int
	sections   []splitReplacementSection
	disabled   bool
}

type splitReplacementSection struct {
	from, to string
	ruleName string
}

// 第157条第1項で端点から選択乗車できる区間。通過時だけの特例
// （古川・新花巻・燕三条など）を発着駅の読み替えには使わない。
// 年版別の置換対象区間を実際にたどれる場合に限って使用する。
var splitSelectionStations = map[string]string{
	"水沢江刺": "水沢", "くりこま高原": "（北）新田", "白石蔵王": "（北）白石",
	"上毛高原": "後閑", "本庄早稲田": "本庄", "（東）新富士": "富士",
	"岐阜羽島": "岐阜", "新神戸": "神戸", "新尾道": "尾道", "東広島": "（陽）西条",
	"新岩国": "岩国", "新鳥栖": "鳥栖", "新大牟田": "大牟田", "新玉名": "玉名",
}

func splitConventionalStation(steps []ViaStep, i int) string {
	name := steps[i].StationName
	if i != 0 && i != len(steps)-1 {
		return name
	}
	other := steps[len(steps)-1-i].StationName
	// 第23号ただし書。金山〜名古屋間の各駅と岐阜羽島との相互発着を除く。
	if name == "岐阜羽島" && (other == "名古屋" || other == "尾頭橋" || other == "（中）金山") {
		return name
	}
	if alt, ok := splitSelectionStations[name]; ok {
		return alt
	}
	return name
}

func replacementAt(steps []ViaStep, start int, g graph.Graph) (*splitReplacement, error) {
	return replacementAtForEdition(steps, start, g, false)
}

func replacementAtForEdition(steps []ViaStep, start int, g graph.Graph, edition2028 bool) (*splitReplacement, error) {
	for _, rule := range splitConventionalRulesFor(edition2028) {
		from := slices.Index(rule.Shinkansen, steps[start].StationName)
		conventionalStart := slices.Index(rule.Conventional, splitConventionalStation(steps, start))
		if from < 0 || conventionalStart < 0 || !slices.Contains(rule.LineCodes, steps[start].LineName) {
			continue
		}
		direction := 0
		for end := start + 1; end < len(steps); end++ {
			if !slices.Contains(rule.LineCodes, steps[end-1].LineName) {
				break
			}
			at := slices.Index(rule.Shinkansen, steps[end].StationName)
			if at < 0 {
				break
			}
			delta := at - from
			if direction == 0 {
				direction = delta
			}
			if (direction != 1 && direction != -1) || delta != direction {
				break
			}
			from = at
			to := slices.Index(rule.Conventional, splitConventionalStation(steps, end))
			if to < 0 {
				continue
			}
			names := []string{}
			if to > conventionalStart {
				names = append(names, rule.Conventional[conventionalStart:to+1]...)
			} else {
				names = append(names, rule.Conventional[to:conventionalStart+1]...)
				slices.Reverse(names)
			}
			return conventionalBlock(steps, start, end, names, rule.Name, g)
		}
	}
	return nil, nil
}

func conventionalBlock(steps []ViaStep, start, end int, names []string, ruleName string, g graph.Graph) (*splitReplacement, error) {
	ids := make([]int, len(names))
	for i, name := range names {
		id, ok := g.GetID(name)
		if !ok {
			return nil, fmt.Errorf("在来線置き換えの駅が見つかりません: %s", name)
		}
		ids[i] = id
	}
	for i := 0; i < len(ids)-1; i++ {
		connected := false
		for _, edge := range g.GetEdges(ids[i]) {
			if edge.ToID == ids[i+1] && !shinkansenLines[edge.Line] {
				connected = true
				break
			}
		}
		if !connected {
			return nil, fmt.Errorf("在来線置き換えの経路が接続していません: %s〜%s", names[i], names[i+1])
		}
	}
	return &splitReplacement{
		start: start,
		end:   end,
		path:  ids,
		sections: []splitReplacementSection{{
			from:     steps[start].StationName,
			to:       steps[end].StationName,
			ruleName: ruleName,
		}},
	}, nil
}

// 第157条第1項第26号では新大阪〜西明石だけを置換すると大阪が重複する。
// 前後の接続と方向は運賃計算と同じ年版の規則で照合し、大阪からまとめて置換する。
func (c *RouteTicketCalculator) selectionBlocks(steps []ViaStep, original []int) (map[int]*splitReplacement, error) {
	rules := rule157CorrectorFor(c.edition2028)
	var blocks map[int]*splitReplacement
	for _, m := range rules.matchStations(nil, original, c.graph) {
		rule := rules.rules[m.index]
		if len(rule.splitLines) == 0 {
			continue
		}
		names, lines := rule.to, rule.splitLines
		if m.reverse {
			names, lines = reverseStrings(names), reverseStrings(lines)
		}
		if !slices.EqualFunc(steps[m.start:m.end], lines, func(s ViaStep, line string) bool { return s.LineName == line }) {
			continue
		}
		block, err := conventionalBlock(steps, m.start, m.end, names, "第157条第1項第26号", c.graph)
		if err != nil {
			return nil, err
		}
		if blocks == nil {
			blocks = make(map[int]*splitReplacement)
		}
		blocks[m.start] = block
	}
	return blocks, nil
}

func (c *RouteTicketCalculator) cheapestSplitPlan(steps []ViaStep, original []int) (splitPathPlan, []split.RouteReplacement, error) {
	plan, changes, err := c.conventionalSplitPlan(steps, original)
	if err == nil {
		err = plan.addSelections(c.graph, c.edition2028)
	}
	return plan, changes, err
}

func (c *RouteTicketCalculator) conventionalSplitPlan(steps []ViaStep, original []int) (splitPathPlan, []split.RouteReplacement, error) {
	selections, err := c.selectionBlocks(steps, original)
	if err != nil {
		return splitPathPlan{}, nil, err
	}
	blocks := []*splitReplacement{}
	for i := 0; i < len(steps)-1; {
		block := selections[i]
		if block == nil {
			block, err = replacementAtForEdition(steps, i, c.graph, c.edition2028)
			if err != nil {
				return splitPathPlan{}, nil, err
			}
		}
		if block == nil {
			i++
			continue
		}
		blocks = append(blocks, block)
		i = block.end
	}
	target, err := resolveConventionalReplacements(original, blocks, c.graph)
	if err != nil {
		return splitPathPlan{}, nil, err
	}
	changes := []split.RouteReplacement{}
	changeRules := []string{}
	for _, b := range blocks {
		status := "replaced"
		if b.disabled {
			status = "retained_duplicate"
		}
		for _, section := range b.sections {
			last := len(changes) - 1
			if last >= 0 && changes[last].To == section.from && changes[last].Status == status && changeRules[last] == section.ruleName {
				changes[last].To = section.to
				continue
			}
			changes = append(changes, split.RouteReplacement{From: section.from, To: section.to, Status: status})
			changeRules = append(changeRules, section.ruleName)
		}
	}
	return newSplitPathPlan(original, target, blocks), changes, nil
}

// 分割候補を作る段階では、重複を生む置換だけを取り消す。
// 運賃計算のための近郊区間や特定区間の補正は分割後の各乗車券で行う。
func resolveConventionalReplacements(original []int, blocks []*splitReplacement, g graph.Graph) ([]int, error) {
	if len(original) == 0 {
		return nil, nil
	}
	for {
		assembled := []int{original[0]}
		owners := []int{-1}
		appendOriginal := func(path []int) {
			assembled = append(assembled, path...)
			for range path {
				owners = append(owners, -1)
			}
		}
		at := 0
		for index, b := range blocks {
			appendOriginal(original[at+1 : b.start+1])
			if b.disabled {
				appendOriginal(original[b.start+1 : b.end+1])
			} else {
				// 選択乗車によって発着駅自体が変わる場合も、重複時に復元できるようにする。
				if b.path[0] != original[b.start] {
					assembled[len(assembled)-1] = b.path[0]
					owners[len(owners)-1] = index
				}
				assembled = append(assembled, b.path[1:]...)
				for j := 1; j < len(b.path); j++ {
					// 元から存在する接続駅には印を付けない。
					if j == len(b.path)-1 && b.path[j] == original[b.end] {
						owners = append(owners, -1)
					} else {
						owners = append(owners, index)
					}
				}
			}
			at = b.end
		}
		appendOriginal(original[at+1:])
		if !hasDuplicateTicketStation(assembled, g) {
			return assembled, nil
		}
		seen := map[int]int{}
		disabled := false
		for position, id := range assembled {
			if isPrivateTicketInterior(assembled, position, g) {
				continue
			}
			if previous, exists := seen[id]; exists {
				// 終点で閉じる環状・6の字は既存の重複判定と同様に許容します。
				if position == len(assembled)-1 && (len(assembled) < 3 || id != assembled[len(assembled)-3] || isPrivateTicketInterior(assembled, len(assembled)-3, g)) {
					continue
				}
				for _, occurrence := range []int{previous, position} {
					if index := owners[occurrence]; index >= 0 && !blocks[index].disabled {
						blocks[index].disabled = true
						disabled = true
					}
				}
			}
			seen[id] = position
		}
		if !disabled {
			return nil, domain.ErrDuplicateRoute
		}
	}
}
