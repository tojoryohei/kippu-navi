package usecase

import (
	"bytes"
	"calculation-engine/internal/ticket/graph"
	_ "embed"
	"encoding/json"
	"slices"
	"sync"
)

// WaypointGroup は駅IDの割り振りに依存しない調査結果。ViaはAからBへ向かうときの経由順。
type WaypointGroup struct {
	Via []string `json:"via"`
	A   []string `json:"a"`
	B   []string `json:"b"`
}

// IsManual は全国調査で再生成する単独の会社境界駅・御殿場経由以外を識別する。
func (group WaypointGroup) IsManual(g graph.Graph, routes *graph.TicketRoutes) bool {
	if len(group.Via) != 1 {
		return true
	}
	id, ok := g.GetID(group.Via[0])
	return !ok || !slices.Contains(routes.Waypoints, id)
}

//go:embed waypoint_groups.json
var waypointData []byte

// WaypointGroupsCurrent は長時間の調査中に登録表が編集されていないか確認する。
func WaypointGroupsCurrent(data []byte) bool { return bytes.Equal(data, waypointData) }

var waypointGroups = sync.OnceValue(func() []WaypointGroup {
	var groups []WaypointGroup
	if err := json.Unmarshal(waypointData, &groups); err != nil {
		panic(err)
	}
	return groups
})

// 正負が逆で絶対値が等しければ、同じ連結成分の反対側にある。0は対象外。
type waypointIndex struct {
	via, reverse []int
	side         []int8
	components   int8
	manual       bool
}

func indexWaypoints(g graph.Graph, routes *graph.TicketRoutes) []waypointIndex {
	var index []waypointIndex
groups:
	for _, group := range waypointGroups() {
		via := make([]int, len(group.Via))
		for i, name := range group.Via {
			id, ok := g.GetID(name)
			if !ok {
				continue groups
			}
			via[i] = id
		}
		i := slices.IndexFunc(index, func(w waypointIndex) bool { return slices.Equal(w.via, via) })
		if i < 0 {
			i = len(index)
			reverse := slices.Clone(via)
			slices.Reverse(reverse)
			index = append(index, waypointIndex{
				via: via, reverse: reverse, side: make([]int8, g.NumStations()),
				manual: group.IsManual(g, routes),
			})
		}
		w := &index[i]
		w.components++
		for _, name := range group.A {
			if id, ok := g.GetID(name); ok {
				w.side[id] = w.components
			}
		}
		for _, name := range group.B {
			if id, ok := g.GetID(name); ok {
				w.side[id] = -w.components
			}
		}
	}
	return index
}
