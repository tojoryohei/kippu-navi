package graphio_test

import (
	"bytes"
	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	"calculation-engine/internal/pass/graph"
	"calculation-engine/internal/pass/infra/graphio"
	"encoding/gob"
	"errors"
	"strings"
	"testing"
)

// newTestGraph はテスト用の共通グラフを構築します。
//
//	A --(100)--> B --(200)--> C
//	A --(400)--------------> C
func newTestGraph() (graph.Graph, int, int, int) {
	g := graph.NewGraph(10)

	startID := g.GetOrAddID("A")
	midID := g.GetOrAddID("B")
	endID := g.GetOrAddID("C")

	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{FromID: startID, ToID: midID, GiseiKilo: 100, EigyoKilo: 100}})
	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{FromID: midID, ToID: endID, GiseiKilo: 200, EigyoKilo: 200}})
	g.AddEdge(passdomain.PassEdge{Edge: domain.Edge{FromID: startID, ToID: endID, GiseiKilo: 400, EigyoKilo: 400}})

	return g, startID, midID, endID
}

func TestSaveAndLoadBinary(t *testing.T) {
	g, startID, _, endID := newTestGraph()

	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(g); err != nil {
		t.Fatalf("バイナリのエンコードに失敗しました: %v", err)
	}

	loader := &graphio.GobLoader{}
	g2, err := loader.Load(&buf)
	if err != nil {
		t.Fatalf("バイナリ読み込みに失敗しました: %v", err)
	}

	if g2.GetGroupID(startID) == 0 || g2.GetGroupID(startID) != g2.GetGroupID(endID) {
		t.Fatal("連結成分の復元に失敗しました")
	}
	res, err := g2.FindShortestPathGisei(startID, endID)
	if err != nil {
		t.Fatalf("読み込み後の経路探索に失敗しました: %v", err)
	}
	if res.GiseiKilo != 300 {
		t.Errorf("読み込み後の最短距離が不正です: 実際 %v, 期待値 300", res.GiseiKilo)
	}
}

func TestGobLoader_Load_InvalidData(t *testing.T) {
	loader := &graphio.GobLoader{}
	reader := strings.NewReader("not a gob data")
	_, err := loader.Load(reader)
	if err == nil {
		t.Error("不正なデータに対してエラーが返されませんでした")
	}
}

func TestSaveBinary_InvalidGraph(t *testing.T) {
	var buf bytes.Buffer
	err := graphio.SaveBinary(&graph.RailwayGraph{}, &buf)

	if err == nil {
		t.Error("不正なグラフに対してエラーが返されませんでした")
	}
	if !errors.Is(err, graph.ErrInvalidGraph) {
		t.Errorf("期待するエラーと異なります: 実際 %v, 期待値 %v", err, graph.ErrInvalidGraph)
	}
}
