package main

import (
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/usecase"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

const waypointPath = "internal/ticket/usecase/waypoint_groups.json"

// 方向別の値下がり実績を無向辺にして、経由駅ごとに連結成分を二分する。
// 逆方向や同じ成分内の未観測の組も候補にし、採否は各方向の運賃で決める。
func buildWaypointGroups(pairs []surveyPair) ([]usecase.WaypointGroup, error) {
	byVia := make(map[string]map[string][]string)
	for _, p := range pairs {
		if byVia[p.Via] == nil {
			byVia[p.Via] = make(map[string][]string)
		}
		adj := byVia[p.Via]
		adj[p.From] = append(adj[p.From], p.To)
		adj[p.To] = append(adj[p.To], p.From)
	}
	groups := []usecase.WaypointGroup{}
	for _, via := range slices.Sorted(maps.Keys(byVia)) {
		adj := byVia[via]
		side := make(map[string]int8)
		for _, start := range slices.Sorted(maps.Keys(adj)) {
			if side[start] != 0 {
				continue
			}
			group := usecase.WaypointGroup{Via: []string{via}}
			queue := []string{start}
			side[start] = 1
			for len(queue) > 0 {
				u := queue[0]
				queue = queue[1:]
				if side[u] > 0 {
					group.A = append(group.A, u)
				} else {
					group.B = append(group.B, u)
				}
				for _, v := range adj[u] {
					if side[v] == side[u] {
						return nil, fmt.Errorf("%s経由の駅グループを二分できません: %s〜%s", via, u, v)
					}
					if side[v] == 0 {
						side[v] = -side[u]
						queue = append(queue, v)
					}
				}
			}
			slices.Sort(group.A)
			slices.Sort(group.B)
			groups = append(groups, group)
		}
	}
	return groups, validateWaypointGroups(groups)
}

func validateWaypointGroups(groups []usecase.WaypointGroup) error {
	if groups == nil {
		return fmt.Errorf("経由駅のグループが未生成です")
	}
	seen := make(map[[2]string]bool)
	count := make(map[string]int)
	for _, group := range groups {
		via := strings.Join(group.Via, "→")
		count[via]++
		if len(group.Via) == 0 || len(group.A) == 0 || len(group.B) == 0 || count[via] > 127 {
			return fmt.Errorf("経由駅グループが不正です: %s", via)
		}
		for i, name := range group.Via {
			if name == "" || slices.Contains(group.Via[:i], name) {
				return fmt.Errorf("経由駅が不正または重複しています: %s", via)
			}
		}
		for _, side := range [][]string{group.A, group.B} {
			for _, name := range side {
				key := [2]string{via, name}
				if name == "" || slices.Contains(group.Via, name) || seen[key] {
					return fmt.Errorf("%s経由の駅が不正または重複しています: %s", via, name)
				}
				seen[key] = true
			}
		}
	}
	return nil
}

// 全国調査で自動生成するのは会社境界駅・御殿場を単独で経由するグループ。
// それ以外はDFSの結果から手動で選んだ経由順と発着駅を引き継ぐ。
func checkRegistry(g *graph.RailwayGraph) ([]usecase.WaypointGroup, error) {
	data, err := os.ReadFile(waypointPath)
	if err != nil {
		return nil, err
	}
	if !usecase.WaypointGroupsCurrent(data) {
		return nil, fmt.Errorf("経由駅グループがビルド時と異なります。再ビルドしてください")
	}
	var groups []usecase.WaypointGroup
	if err := json.Unmarshal(data, &groups); err != nil {
		return nil, err
	}
	if err := validateWaypointGroups(groups); err != nil {
		return nil, err
	}
	routes := graph.NewTicketRoutes(g)
	var manual []usecase.WaypointGroup
	for _, group := range groups {
		for _, names := range [][]string{group.Via, group.A, group.B} {
			for _, name := range names {
				if id, ok := g.GetID(name); !ok || len(routes.PhysicalEdges(id)) == 0 {
					return nil, fmt.Errorf("経由駅グループの駅が見つかりません: %s", name)
				}
			}
		}
		id, _ := g.GetID(group.Via[0])
		if len(group.Via) > 1 || !slices.Contains(routes.Waypoints, id) {
			manual = append(manual, group)
		}
	}
	return manual, nil
}
