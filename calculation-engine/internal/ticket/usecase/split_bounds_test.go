package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/graphdata"
	"calculation-engine/internal/ticket/data"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"errors"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"
)

// 実額だけを表で代用し、候補の絞り込みから確定通知まで端末と同じ処理を通す。
func compareBounded(t *testing.T, u *SearchOptimalSplit, f []int32, start, end, limit int, locked []int, bounds *splitBounds, budget int) [][]int {
	t.Helper()
	u.SetPrecomputedFares(f)
	want, err := u.ExecuteWithOptions(start, end, limit, locked)
	u.SetPrecomputedFares(nil)
	n := u.graph.NumStations()
	edges := &splitEdges{n: n, bounds: bounds, pendingBytes: budget}
	edges.evaluate = func(a, b int) (int, bool) {
		v := f[a*n+b]
		return int(v), v != math.MaxInt32
	}
	var progress [][]int
	got, gotErr := u.runSplit(start, end, limit, locked, edges, func(path []int, replace bool) {
		if replace {
			progress = nil
		}
		progress = append(progress, path)
	}, nil)
	if !errors.Is(gotErr, err) || !reflect.DeepEqual(got, want) || !reflect.DeepEqual(progress, want) {
		t.Fatalf("%s→%s 上限%d 禁止%v: got=%v 途中=%v err=%v want=%v err=%v", u.graph.GetName(start), u.graph.GetName(end), limit, locked, got, progress, gotErr, want, err)
	}
	return got
}

func TestSplitBoundedTies(t *testing.T) {
	g := graph.NewGraph(4)
	for _, name := range []string{"S", "A", "B", "T"} {
		g.GetOrAddID(name)
	}
	for i := range 3 {
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: i, ToID: i + 1, GiseiKilo: 10}})
	}
	u := NewSearchOptimalSplit(g, nil, nil)
	f := unavailableFares(4)
	f[1], f[2], f[3], f[6], f[7], f[11] = 200, 500, 900, 300, 1000, 400
	// A→T の1枚下限1000円を残額に使うと A→B→T の同額案を落とす。
	for _, direct := range []int32{900, math.MaxInt32, 890} {
		f[3] = direct
		for _, budget := range []int{0, 1 << 20} {
			for _, pending := range []int{0, 1 << 20} {
				for _, limit := range []int{0, 1, 2, 3} {
					for _, lock := range [][]int{nil, {1}, {2}, {1, 2}} {
						b := newSplitBounds(graph.NewTicketRoutes(g), 3, func(a, b, d int) int { return int(f[a*4+b]) })
						b.matrixBytes = budget
						compareBounded(t, u, f, 0, 3, limit, lock, b, pending)
						if (limit == 1 || limit == 2) && b.index != nil {
							t.Fatal("最大2枚のとき逆探索は不要")
						}
					}
				}
			}
		}
	}
}

func TestSplitBoundedRealPairs(t *testing.T) {
	const file = "../../../data/precomputed/ticket.bin"
	if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
		t.Skip("サーバー用運賃表なし")
	}
	f, ds, size, err := data.LoadPrecomputedTicketFares(file)
	if err != nil {
		t.Fatal(err)
	}
	defer data.ClosePrecomputedTicketFares()
	g, _, err := (&graphio.JSONLoader{}).LoadSeparatedGraphs([]io.Reader{graphdata.GetEdgesReader()}, graphdata.GetFareGraphEdgeReaders())
	if err != nil {
		t.Fatal(err)
	}
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	for _, z := range zones.Zones {
		g.GetOrAddID(z.Name)
	}
	routes, err := ticketdomain.LoadZoneRoutes("../../graphdata/zone_routes.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range routes.ZoneNames() {
		g.GetOrAddID(name)
	}
	u := NewSearchOptimalSplit(g, nil, zones)
	n := int(size)
	if g.NumStations() != n {
		t.Fatal("駅数不一致")
	}
	floor, err := u.splitFloor()
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(4, 9))
	count, solutions := 0, 0
	for c := 0; c < 160; {
		a, b := rng.IntN(n), rng.IntN(n)
		if a == b || ds[a*n+b] > 3500 || f[a*n+b] == math.MaxInt32 {
			continue
		}
		limit := []int{0, 2, 3, 4}[c%4]
		var lock []int
		for {
			bounds := newSplitBounds(u.routes, b, floor.lower)
			if c%5 == 0 {
				bounds.matrixBytes = 0
			}
			paths := compareBounded(t, u, f, a, b, limit, lock, bounds, splitPendingBytes)
			count++
			solutions += len(paths)
			if len(lock) > 0 || len(paths[0]) < 3 {
				break
			}
			lock = []int{paths[0][1]}
		}
		c++
	}
	t.Logf("%d条件 %d案", count, solutions)
}
