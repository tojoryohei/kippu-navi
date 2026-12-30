package graph

import (
	passdomain "calculation-engine/internal/pass/domain"
	"fmt"
)

// NewIcPassGraph はベースとなるグラフから IC定期券対応区間のみを抽出した新しいグラフを生成します。
func NewIcPassGraph(base *RailwayGraph) (*RailwayGraph, error) {
	if base == nil {
		return nil, fmt.Errorf("ベースグラフがnilです。")
	}

	numStations := base.NumStations()

	if len(base.Edges) < numStations {
		return nil, fmt.Errorf("ベースグラフの不整合: 駅数(%d)がエッジスライスのサイズ(%d)を超えています", numStations, len(base.Edges))
	}

	newFastGraph := &FastGraph{
		Edges: make([][]passdomain.PassEdge, numStations),
	}

	// 整合性が保証されているため、numStations まで安全に走査する
	for fromID := 0; fromID < numStations; fromID++ {
		baseEdges := base.Edges[fromID]
		if len(baseEdges) == 0 {
			continue
		}

		filteredEdges := make([]passdomain.PassEdge, 0, len(baseEdges))
		for _, edge := range baseEdges {
			if edge.IsIcPassArea {
				filteredEdges = append(filteredEdges, edge)
			}
		}

		if len(filteredEdges) > 0 {
			newFastGraph.Edges[fromID] = filteredEdges
		}
	}

	g := &RailwayGraph{FastGraph: newFastGraph, StationNameIDMapper: base.StationNameIDMapper}
	g.AssignGroupIDs()
	return g, nil
}
