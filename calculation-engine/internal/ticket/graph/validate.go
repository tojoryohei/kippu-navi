package graph

import "calculation-engine/internal/domain"

// Validate は駅データの有無を検証します。
func (g *RailwayGraph) Validate() error {
	if len(g.IDToName) == 0 {
		return domain.ErrEmptyGraph
	}
	return nil
}

// AssignGroupIDs は探索対象の辺で連結した駅に1始まりのIDを割り当てます。
func (g *RailwayGraph) AssignGroupIDs() {
	g.GroupIDs = make([]int, g.NumStations())
	groupID := 0
	for i := range g.GroupIDs {
		if g.GroupIDs[i] == 0 && len(g.getSearchEdges(i)) > 0 {
			groupID++
			g.bfsAssignGroup(i, groupID)
		}
	}
}

func (g *RailwayGraph) bfsAssignGroup(startNode, groupID int) {
	queue := []int{startNode}
	g.GroupIDs[startNode] = groupID

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		for _, edge := range g.getSearchEdges(node) {
			neighbor := edge.ToID
			if g.GroupIDs[neighbor] == 0 {
				g.GroupIDs[neighbor] = groupID
				queue = append(queue, neighbor)
			}
		}
	}
}
