package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"slices"
)

// 分割経路の列挙とは別に、乗車券1枚の比較で使う迂回区間を両方向で索引化する。
type ticketSection struct {
	path      []int // 接続側の分岐駅から延長先の分岐駅まで
	selection bool
}

type sectionStop struct {
	*ticketSection
	index int
}

func indexTicketSections(g graph.Graph) map[int][]sectionStop {
	out := map[int][]sectionStop{}
	if g == nil {
		return out
	}
	for _, group := range extensionSections {
		for _, rule := range group.rules.rules {
			if !group.allowOrigin && !rule.allowDestinationExtension {
				continue
			}
			ids, err := resolveExtensionPath(rule.from, g)
			if err != nil {
				continue
			}
			back := slices.Clone(ids)
			slices.Reverse(back)
			for _, path := range [][]int{ids, back} {
				if validatePhysicalPath(g, path) != nil {
					continue
				}
				section := &ticketSection{path: path, selection: !group.allowOrigin}
				for i, id := range path {
					out[id] = append(out[id], sectionStop{section, i})
				}
			}
		}
	}
	return out
}

func (c *ticketCandidates) sectionCandidates(a, b int, add func([]int, string)) {
	for _, stop := range c.sections[b] {
		tail := stop.path[:stop.index+1]
		if i := slices.Index(tail, a); i >= 0 {
			if stop.index > i && c.withinLimit(tail[i:], a, b) {
				add(tail[i:], "迂回区間内直接接続")
			}
			continue
		}
		if stop.index == 0 || stop.index == len(stop.path)-1 {
			continue
		}
		if stop.selection {
			// 第157条は着駅側だけを補う。市内接続の候補には結合後の全長制限をかけない。
			branch := tail[0]
			paths := c.shortest(a, branch, domain.Other)
			if len(paths) == 0 {
				continue
			}
			var cityPaths [][]int
			for _, leg := range c.addAlternatives(paths, a, branch, nil, &cityPaths) {
				p := slices.Concat(leg, tail[1:])
				if containsPath(cityPaths, leg) || c.withinLimit(p, a, b) {
					add(p, "第157条接続")
				}
			}
		} else {
			c.avoidExtension(a, stop, false, add)
		}
	}
	for _, stop := range c.sections[a] {
		if !stop.selection && stop.index > 0 && stop.index < len(stop.path)-1 && !slices.Contains(stop.path, b) {
			c.avoidExtension(b, stop, true, add)
		}
	}
}

func (c *ticketCandidates) withinLimit(p []int, a, b int) bool {
	length, ok := sectionGiseiKilo(p, c.graph)
	return ok && length <= c.limit(a, b)
}

// 例: 赤羽から尾久を通って日暮里まで延ばすには、赤羽までに日暮里を通らない経路が必要。
// 分岐駅を根とする木を共有し、会社境界・御殿場で接続する場合も同じ制約を使う。
func (c *ticketCandidates) avoidExtension(other int, stop sectionStop, reverse bool, add func([]int, string)) {
	branch := stop.path[0]
	if slices.Contains(stop.path, other) {
		return
	}
	start, end := other, branch
	if reverse {
		start, end = end, start
	}
	limit := c.limit(start, end)
	visit := func(via int) {
		// 分岐駅側だけを制約し、経由駅より外側の最短経路木は通常探索と共有する。
		var outer [][]int
		if reverse {
			outer = c.shortest(via, other, domain.Other)
		} else {
			outer = c.shortest(other, via, domain.Other)
		}
		for _, leg := range c.legsTo(via, treeKey{end: branch, exclude: domain.Other, section: stop.ticketSection}) {
			if reverse {
				slices.Reverse(leg)
			}
			for _, q := range outer {
				var conn []int
				if reverse {
					conn = slices.Concat(leg, q[1:])
				} else {
					conn = slices.Concat(q[:len(q)-1], leg)
				}
				if !c.withinLimit(conn, start, end) {
					continue
				}
				fixed := stop.path[1 : stop.index+1]
				if reverse {
					p := slices.Clone(fixed)
					slices.Reverse(p)
					conn = append(p, conn...)
				} else {
					conn = slices.Concat(conn, fixed)
				}
				add(conn, "第69条接続＋延長区間回避")
			}
		}
	}
	visit(other)
	for _, v := range c.routes.Waypoints {
		if v == start || v == end || slices.Contains(stop.path, v) {
			continue
		}
		l, r := c.tree(v, domain.Other, false).Distance[start], c.tree(end, domain.Other, false).Distance[v]
		if l >= 0 && r >= 0 && l+r <= limit {
			visit(v)
		}
	}
}
