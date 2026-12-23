package main

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/usecase"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDestinationResume(t *testing.T) {
	g := graph.NewGraph(5)
	for _, name := range []string{"A", "B", "C", "D", "仮想駅"} {
		g.GetOrAddID(name)
	}
	for i := range 4 {
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: i, ToID: (i + 1) % 4, GiseiKilo: 10, EigyoKilo: 10}})
	}
	dir := t.TempDir()
	batch := usecase.NewSearchOptimalSplit(g, nil, nil).NewFareBatch()
	run := func(want []int) {
		t.Helper()
		p := newProgress(g)
		var called [5]int
		err := parallelOrigin(g, batch, 0, dir, p, func(_ *usecase.FareWorker, a, b int) (usecase.ExtraSearch, int, string) {
			called[b]++
			switch b {
			case 1:
				return usecase.LowerFare, 300, "DFS"
			case 2:
				return usecase.NoExtra, math.MaxInt, ""
			}
			return usecase.NoExtra, 500, "擬制キロ最短"
		})
		if err != nil {
			t.Fatal(err)
		}
		row, err := readRow(dir, 0)
		if err != nil || !reflect.DeepEqual(called[:], want) || !reflect.DeepEqual(row.Fares, []int32{math.MaxInt32, 300, math.MaxInt32, 500, math.MaxInt32}) || len(row.Pairs) != 1 || row.Pairs[0].To != "B" || !reflect.DeepEqual(p.snapshot(), map[string]int{"DFS": 1, "運賃なし": 1, "擬制キロ最短": 1}) || !reflect.DeepEqual(p.snapshot(), row.Counts) {
			t.Fatalf("calls=%v row=%+v err=%v", called, row, err)
		}
	}
	run([]int{0, 1, 1, 1, 0})
	for _, f := range []string{"0.json", "destinations/0/3.json"} {
		if err := os.Remove(filepath.Join(dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	run([]int{0, 0, 0, 1, 0})
}
