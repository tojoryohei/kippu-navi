package graph

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"errors"
	"slices"
	"sync"
	"testing"
)

func TestSuburbanTreeMatchesSingleDestinationSearch(t *testing.T) {
	g := NewGraph(5)
	for _, name := range []string{"A", "B", "C", "D", "E"} {
		g.GetOrAddID(name)
	}
	add := func(from, to int, gisei, eigyo domain.DeciKilo, area domain.SuburbanAreaID) {
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: from, ToID: to, GiseiKilo: gisei, EigyoKilo: eigyo, SuburbanArea: area,
		}})
	}
	// D までは擬制キロが同じで、後から見つかる C 経由の方が営業キロが短い。
	add(0, 1, 10, 10, domain.SuburbanAreaTokyo)
	add(1, 3, 30, 30, domain.SuburbanAreaTokyo)
	add(0, 2, 20, 18, domain.SuburbanAreaTokyo)
	add(2, 3, 20, 18, domain.SuburbanAreaTokyo)
	add(0, 3, 15, 15, domain.SuburbanAreaOsaka)
	uncached := g.Clone()
	g.EnablePathCache()

	var wg sync.WaitGroup
	for _, area := range []domain.SuburbanAreaID{domain.SuburbanAreaTokyo, domain.SuburbanAreaOsaka} {
		for to := range g.NumStations() {
			wg.Go(func() {
				want, err := uncached.FindShortestPathGiseiSuburban(0, to, area)
				got, gotErr := g.FindShortestPathGiseiSuburban(0, to, area)
				if errors.Is(err, domain.ErrNoPathExists) && errors.Is(gotErr, domain.ErrNoPathExists) {
					return
				}
				if err != nil || gotErr != nil || !slices.Equal(got.StationIDs, want.StationIDs) {
					t.Errorf("近郊区間=%d 着駅=%d: 単独=%v %v 共有=%v %v", area, to, want, err, got, gotErr)
				}
			})
		}
	}
	wg.Wait()
}

func TestPathCacheEvictsOnlyOldestPair(t *testing.T) {
	g := NewGraph(0)
	g.EnablePathCache()
	for i := 0; i <= maxCachedPaths; i++ {
		_, err := g.cached(pathKey{to: i}, func() (*PathResult, error) { return nil, domain.ErrNoPathExists })
		if !errors.Is(err, domain.ErrNoPathExists) {
			t.Fatalf("駅対 %d: 期待した経路なしのエラーが返りませんでした: %v", i, err)
		}
	}
	if len(g.cache.entries) != maxCachedPaths {
		t.Fatalf("保持件数=%d", len(g.cache.entries))
	}
	if _, ok := g.cache.entries[pathKey{to: 0}]; ok {
		t.Fatal("最初の駅対が残っています")
	}
	for _, i := range []int{1, maxCachedPaths} {
		if _, ok := g.cache.entries[pathKey{to: i}]; !ok {
			t.Fatalf("駅対 %d が消えました", i)
		}
	}
}
