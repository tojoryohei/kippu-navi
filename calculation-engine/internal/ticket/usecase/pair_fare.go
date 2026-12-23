package usecase

import (
	"calculation-engine/internal/ticket/graph"

	"slices"
)

// Rule69Detours は迂回経路の途中駅から両分岐駅までの実乗駅列を保持する。
type Rule69Detours struct {
	g                  graph.Graph
	prefixes, suffixes map[int][][]int
}

func NewRule69Detours(g graph.Graph) *Rule69Detours {
	d := &Rule69Detours{g: g, prefixes: map[int][][]int{}, suffixes: map[int][][]int{}}
	for _, rule := range NewRule69Corrector().rules {
		for i := 1; i < len(rule.from)-1; i++ {
			id, ok := g.GetID(rule.from[i])
			if !ok {
				continue
			}
			// 片側だけを固定する組み合わせでは、他端をそのまま使う。
			if d.prefixes[id] == nil {
				d.prefixes[id] = [][]int{{id}}
				d.suffixes[id] = [][]int{{id}}
			}
			for _, names := range [][]string{rule.from[:i+1], rule.from[i:]} {
				out, err := resolveExtensionPath(names, g)
				if err != nil {
					continue
				}
				if out[0] != id {
					slices.Reverse(out)
				}
				if validatePhysicalPath(g, out) == nil {
					d.prefixes[id] = append(d.prefixes[id], out)
				}
				in := slices.Clone(out)
				slices.Reverse(in)
				if validatePhysicalPath(g, in) == nil {
					d.suffixes[id] = append(d.suffixes[id], in)
				}
			}
		}
	}
	return d
}

func (d *Rule69Detours) add(paths [][]int, start, end int, connections func(int, int) [][]int) [][]int {
	d.connections(start, end, func(from, to int, join func([]int)) {
		for _, path := range connections(from, to) {
			join(path)
		}
	}, func(path []int) {
		if !containsPath(paths, path) {
			paths = append(paths, path)
		}
	})
	return paths
}

func (d *Rule69Detours) connections(start, end int, walk func(int, int, func([]int)), emit func([]int)) {
	prefixes, suffixes := d.prefixes[start], d.suffixes[end]
	if prefixes == nil && suffixes == nil {
		return
	}
	if prefixes == nil {
		prefixes = [][]int{{start}}
	}
	if suffixes == nil {
		suffixes = [][]int{{end}}
	}
	for _, prefix := range prefixes {
		for _, suffix := range suffixes {
			if len(prefix) == 1 && len(suffix) == 1 {
				continue // 通常探索済み
			}
			// 距離上限は接続区間だけに適用し、結合後の駅列には適用しない。
			from, to := prefix[len(prefix)-1], suffix[0]
			walk(from, to, func(connection []int) {
				path := slices.Concat(prefix[:len(prefix)-1], connection, suffix[1:])
				if !hasDuplicateTicketStation(path, d.g) {
					emit(path)
				}
			})
		}
	}
}
