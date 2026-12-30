package graph

// Validate はグラフの内部状態が正常であることを検証します。
// gobデシリアライズ後などにnilスライス・nilマップが残っていないかを確認します。
func (g *RailwayGraph) Validate() error {
	if g.FastGraph == nil || g.Edges == nil {
		return ErrInvalidGraph
	}
	if g.StationNameIDMapper == nil || g.NameToID == nil || g.IDToName == nil {
		return ErrInvalidGraph
	}
	if len(g.IDToName) == 0 || len(g.Edges) < len(g.IDToName) {
		return ErrInvalidGraph
	}
	for _, edges := range g.Edges[:g.NumStations()] {
		for _, edge := range edges {
			if edge.ToID < 0 || edge.ToID >= g.NumStations() {
				return ErrInvalidGraph
			}
		}
	}
	return nil
}

// AssignGroupIDs は連結した駅に1始まりのIDを割り当て、孤立駅を0にします。
func (g *RailwayGraph) AssignGroupIDs() {
	numStations := g.NumStations()
	// BFSにより連結成分を特定し、GroupIDsを割り当てる
	groupIDs := make([]int, numStations)
	currentGroupID := 1

	// 最大でも全駅数を超えないBFS用キューを1回だけ事前確保する
	queue := make([]int, 0, numStations)

	for i := 0; i < numStations; i++ {
		// すでにグループが割り当てられているか、エッジを持たない場合はスキップ
		if groupIDs[i] != 0 || len(g.Edges[i]) == 0 {
			continue
		}

		// キューの中身をリセットして始点を追加
		queue = append(queue[:0], i)
		groupIDs[i] = currentGroupID

		// head インデックスを使ってキューを読み進める
		head := 0
		for head < len(queue) {
			curr := queue[head]
			head++

			for _, edge := range g.Edges[curr] {
				if groupIDs[edge.ToID] == 0 {
					groupIDs[edge.ToID] = currentGroupID
					queue = append(queue, edge.ToID)
				}
			}
		}
		currentGroupID++
	}

	g.GroupIDs = groupIDs
}
