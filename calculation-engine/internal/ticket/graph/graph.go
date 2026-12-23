package graph

import (
	"maps"
	"slices"

	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
)

// FastGraph は高速な探索に最適化された駅ネットワークを表します。
type FastGraph struct {
	Edges              [][]ticketdomain.TicketEdge
	PhysicalEdgeCounts []int
}

// StationNameIDMapper は駅名(文字列)と数値ID間の変換を処理します。
type StationNameIDMapper struct {
	NameToID map[string]int
	IDToName []string
}

// StationProvider は駅名と数値IDの相互変換を処理するためのインターフェースです。
type StationProvider interface {
	GetID(name string) (int, bool)
	GetName(id int) string
	NumStations() int
	GetGroupID(stationID int) int
}

// TopologyProvider は駅間の接続情報を取得するためのインターフェースです。
type TopologyProvider interface {
	GetEdges(stationID int) []ticketdomain.TicketEdge
}

// PathFinder はグラフ上の経路探索を行うためのインターフェースです。
type PathFinder interface {
	FindShortestPathGisei(startID, endID int) (*PathResult, error)
	FindUnboundedKShortestPathsGisei(startID, endID int, maxGisei domain.DeciKilo) ([]*PathResult, error)
}

// Graph は駅データとネットワーク構造を統合して管理するためのインターフェースです。
type Graph interface {
	StationProvider
	TopologyProvider
	PathFinder
	Validate() error
}

// RailwayGraph は Graph インターフェースの具象実装です。
type RailwayGraph struct {
	*FastGraph
	*StationNameIDMapper
	cache             *pathCache
	physicalEdgesOnly bool
	GroupIDs          []int // 連結成分ごとのグループID
	DistGisei         []uint16
}

// Clone は駅対応と辺を複製した独立グラフを返します。年版ごとに辺属性を変えるときに使います。
func (g *RailwayGraph) Clone() *RailwayGraph {
	if g == nil {
		return nil
	}
	edges := make([][]ticketdomain.TicketEdge, len(g.Edges))
	for i, list := range g.Edges {
		edges[i] = slices.Clone(list)
	}
	return &RailwayGraph{
		FastGraph: &FastGraph{
			Edges:              edges,
			PhysicalEdgeCounts: slices.Clone(g.PhysicalEdgeCounts),
		},
		StationNameIDMapper: &StationNameIDMapper{
			NameToID: maps.Clone(g.NameToID),
			IDToName: slices.Clone(g.IDToName),
		},
		GroupIDs:  slices.Clone(g.GroupIDs),
		DistGisei: slices.Clone(g.DistGisei),
	}
}

// NewPhysicalGraphView はグラフ本体を共有し、物理エッジだけを返す探索用ビューを作成します。
func NewPhysicalGraphView(fullGraph *RailwayGraph) *RailwayGraph {
	return &RailwayGraph{
		FastGraph:           fullGraph.FastGraph,
		StationNameIDMapper: fullGraph.StationNameIDMapper,
		physicalEdgesOnly:   true,
		cache:               fullGraph.cache,
	}
}

// NewGraph は指定された初期容量で新しいグラフを作成します。
func NewGraph(capacity int) *RailwayGraph {
	return NewGraphWithMapper(capacity, &StationNameIDMapper{
		NameToID: make(map[string]int, capacity),
		IDToName: make([]string, 0, capacity),
	})
}

// NewGraphWithMapper は指定されたマッパーを共有する新しいグラフを作成します。
func NewGraphWithMapper(capacity int, mapper *StationNameIDMapper) *RailwayGraph {
	return &RailwayGraph{
		FastGraph: &FastGraph{
			Edges: make([][]ticketdomain.TicketEdge, 0, capacity),
		},
		StationNameIDMapper: mapper,
		GroupIDs:            make([]int, 0, capacity),
	}
}

// GetOrAddID は駅名からIDを取得し、存在しない場合は新しいIDを割り当てます。
func (g *RailwayGraph) GetOrAddID(name string) int {
	if id, exists := g.NameToID[name]; exists {
		return id
	}
	id := len(g.IDToName)
	g.NameToID[name] = id
	g.IDToName = append(g.IDToName, name)
	return id
}

// AddEdge はグラフに新しいエッジを追加します。
func (g *RailwayGraph) AddEdge(edge ticketdomain.TicketEdge) {
	from := edge.FromID
	for len(g.Edges) <= from {
		g.Edges = append(g.Edges, nil)
	}
	g.Edges[from] = append(g.Edges[from], edge)
}

// GetID は指定された駅名のIDを返します。
func (g *RailwayGraph) GetID(name string) (int, bool) {
	id, exists := g.NameToID[name]
	return id, exists
}

// GetName は指定されたIDの駅名を返します。
func (g *RailwayGraph) GetName(id int) string {
	if id < 0 || id >= len(g.IDToName) {
		return ""
	}
	return g.IDToName[id]
}

// NumStations はグラフ内の総駅数を返します。
func (g *RailwayGraph) NumStations() int {
	return len(g.IDToName)
}

// GetGroupID は指定されたIDの駅が属する連結成分のグループIDを返します。
func (g *RailwayGraph) GetGroupID(stationID int) int {
	if stationID < 0 || stationID >= len(g.GroupIDs) {
		return -1
	}
	return g.GroupIDs[stationID]
}

// GetEdges は指定された駅IDから伸びる全てのエッジを返します。
func (g *RailwayGraph) GetEdges(stationID int) []ticketdomain.TicketEdge {
	if stationID < 0 || stationID >= len(g.Edges) {
		return nil
	}
	edges := g.Edges[stationID]
	if !g.physicalEdgesOnly {
		return edges
	}
	if stationID >= len(g.PhysicalEdgeCounts) {
		return nil
	}
	return edges[:g.PhysicalEdgeCounts[stationID]]
}

// getSearchEdges は経路探索で使用する物理エッジだけを返します。
// 運賃計算用のフルグラフを受け取った場合でも、virtual_edge.json の
// 仮想エッジを探索候補に含めないようにします。
func (g *RailwayGraph) getSearchEdges(stationID int) []ticketdomain.TicketEdge {
	if stationID < 0 || stationID >= len(g.Edges) {
		return nil
	}

	edges := g.Edges[stationID]
	// 物理エッジだけで構築されたグラフ（テスト用の NewGraph など）には
	// 境界情報がないため、登録済みの全エッジを探索対象にします。
	if g.PhysicalEdgeCounts == nil {
		return edges
	}
	if stationID >= len(g.PhysicalEdgeCounts) {
		return nil
	}

	count := g.PhysicalEdgeCounts[stationID]
	if count > len(edges) {
		count = len(edges)
	}
	return edges[:count]
}

// Validate はグラフの整合性を検証し、各駅のグループIDを計算します。
func (g *RailwayGraph) Validate() error {
	numStations := len(g.IDToName)
	if numStations == 0 {
		return domain.ErrEmptyGraph
	}

	g.GroupIDs = make([]int, numStations)
	for i := range g.GroupIDs {
		g.GroupIDs[i] = -1
	}

	currentGroupID := 0
	for i := 0; i < numStations; i++ {
		if g.GroupIDs[i] == -1 {
			g.bfsAssignGroup(i, currentGroupID)
			currentGroupID++
		}
	}

	return nil
}

func (g *RailwayGraph) bfsAssignGroup(startNode, groupID int) {
	queue := []int{startNode}
	g.GroupIDs[startNode] = groupID

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		for _, edge := range g.getSearchEdges(node) {
			neighbor := edge.ToID
			if g.GroupIDs[neighbor] == -1 {
				g.GroupIDs[neighbor] = groupID
				queue = append(queue, neighbor)
			}
		}
	}
}
