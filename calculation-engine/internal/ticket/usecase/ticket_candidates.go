package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"slices"
	"sync"
	"sync/atomic"
)

type treeKey struct {
	end     int
	exclude domain.CompanyID
	eigyo   bool
	zone    string
	section *ticketSection
}

// 探索中の可変データはワーカーごとに持ち、バッチ処理だけで最短経路木を共有する。
type ticketCandidates struct {
	*SearchOptimalSplit
	routes   *graph.TicketRoutes
	trees    map[treeKey]graph.DestinationTree
	shared   *sync.Map
	scratch  graph.TreeScratch
	leg      []int
	centers  map[int][]int
	visited  []bool
	dfsPaths atomic.Uint64
}

func (u *SearchOptimalSplit) candidates() *ticketCandidates {
	c := &ticketCandidates{
		SearchOptimalSplit: u,
		trees:              make(map[treeKey]graph.DestinationTree),
		centers:            make(map[int][]int),
		visited:            make([]bool, u.graph.NumStations()),
	}
	u.initRoutes.Do(func() {
		u.routes = graph.NewTicketRoutes(u.graph)
		u.waypoints = indexWaypoints(u.graph, u.routes)
	})
	c.routes = u.routes
	return c
}

func (c *ticketCandidates) tree(end int, exclude domain.CompanyID, eigyo bool) graph.DestinationTree {
	return c.routeTree(treeKey{end: end, exclude: exclude, eigyo: eigyo})
}

func (c *ticketCandidates) routeTree(k treeKey) graph.DestinationTree {
	t, ok := c.trees[k]
	if !ok {
		build := func() graph.DestinationTree {
			var inside func(int) bool
			if k.section != nil {
				inside = func(id int) bool { return !slices.Contains(k.section.path[1:], id) }
			} else if k.zone != "" {
				inside = func(id int) bool { return c.inZone(id, k.zone) }
			}
			return c.routes.To(k.end, k.exclude, k.eigyo, &c.scratch, inside)
		}
		if c.shared == nil {
			t = build()
		} else {
			// ワーカー間で公開するのは完成した木のみ。作業配列は共有しない。
			if cached, ok := c.shared.Load(k); ok {
				t = cached.(graph.DestinationTree)
			} else {
				cached, _ := c.shared.LoadOrStore(k, build())
				t = cached.(graph.DestinationTree)
			}
		}
		c.trees[k] = t
	}
	return t
}

func (c *ticketCandidates) city(id int) []int {
	if ids, ok := c.centers[id]; ok {
		return ids
	}
	var ids []int
	if c.zones != nil {
		for _, zone := range c.zones.StationToZones[c.graph.GetName(id)] {
			if center, ok := c.graph.GetID(graphio.ZoneCenterStations[zone.Name]); ok && center != id && !slices.Contains(ids, center) {
				ids = append(ids, center)
			}
		}
	}
	c.centers[id] = ids
	return ids
}

func (c *ticketCandidates) bounded(start, end int, emit func([]int)) {
	if start == end {
		emit([]int{start})
		return
	}
	d := c.tree(end, domain.Other, false).Distance
	if d[start] < 0 {
		return
	}
	// 長距離でもWASMの呼び出しスタックを使い切らないよう、駅ごとにDFSの再開位置を持つ。
	type frame struct {
		nextEdge int
		left     domain.DeciKilo
	}
	path := []int{start}
	stack := []frame{{left: c.limit(start, end)}}
	c.visited[start] = true
	for len(stack) > 0 {
		i := len(stack) - 1
		u := path[i]
		f := &stack[i]
		edges := c.routes.PhysicalEdges(u)
		if f.nextEdge == len(edges) {
			c.visited[u] = false
			path = path[:i]
			stack = stack[:i]
			continue
		}

		e := edges[f.nextEdge]
		f.nextEdge++
		v := e.ToID
		if c.visited[v] || d[v] < 0 || e.GiseiKilo+d[v] > f.left {
			continue
		}
		if v == end {
			c.dfsPaths.Add(1)
			emit(append(path, v))
			continue
		}
		c.visited[v] = true
		path = append(path, v)
		stack = append(stack, frame{left: f.left - e.GiseiKilo})
	}
}

func (c *ticketCandidates) shortest(start, end int, exclude domain.CompanyID) [][]int {
	return c.legs(start, end, exclude, "")
}

func (c *ticketCandidates) legs(start, end int, exclude domain.CompanyID, zone string) [][]int {
	return c.legsTo(start, treeKey{end: end, exclude: exclude, zone: zone})
}

func (c *ticketCandidates) legsTo(start int, key treeKey) [][]int {
	end := key.end
	var paths [][]int
	for _, eigyo := range []bool{false, true} {
		key.eigyo = eigyo
		t := c.routeTree(key)
		if start != end && t.Next[start] == 0 {
			continue
		}
		path := append(c.leg[:0], start)
		for x := start; x != end; {
			x = int(t.Next[x]) - 1
			path = append(path, x)
		}
		// 2種類の最短経路が重なる場合は1本だけを保存する。
		c.leg = path
		if !containsPath(paths, path) {
			paths = append(paths, slices.Clone(path))
		}
	}
	return paths
}

func (c *ticketCandidates) joinShortest(path, stops []int, offer func([]int)) {
	if len(stops) == 0 {
		offer(path)
		return
	}
	if slices.Contains(path, stops[0]) {
		return
	}
	for _, leg := range c.shortest(path[len(path)-1], stops[0], domain.Other) {
		c.joinShortest(slices.Concat(path, leg[1:]), stops[1:], offer)
	}
}

func (c *ticketCandidates) addAlternatives(paths [][]int, start, end int, sources *[]string, cityPaths *[][]int) [][]int {
	add := func(p []int, kind string) {
		if !containsPath(paths, p) && !hasDuplicateTicketStation(p, c.graph) && validatePhysicalPath(c.graph, p) == nil {
			paths = append(paths, p)
			if sources != nil {
				*sources = append(*sources, kind)
			}
		}
	}
	// 中心駅経由での制度の適用可否は運賃評価に委ねる。
	join := func(stops []int) {
		c.joinShortest([]int{start}, stops, func(path []int) { add(path, "中心駅経由") })
	}
	for _, a := range c.city(start) {
		join([]int{a, end})
		for _, b := range c.city(end) {
			join([]int{a, b, end})
		}
	}
	for _, b := range c.city(end) {
		join([]int{b, end})
	}

	// 通常の最短経路が会社を通らなければ、除外してもその経路をそのまま利用できる。
	var used [domain.CompanyCount]bool
	for _, p := range c.shortest(start, end, domain.Other) {
		for i, x := range p[1:] {
			for _, edge := range c.routes.PhysicalEdges(p[i]) {
				if edge.ToID == x {
					used[edge.Company] = true
					break
				}
			}
		}
	}
	for _, company := range graph.SurchargeCompanies {
		groups := c.routes.Groups[company]
		if !used[company] || groups[start] != groups[end] {
			continue
		}
		for _, p := range c.shortest(start, end, company) {
			add(p, "会社加算回避")
		}
	}
	addCity := add
	if cityPaths != nil {
		addCity = func(p []int, kind string) {
			// 最短経路などと同じ駅列でも、市内接続で生成できたことを重複排除前に記録する。
			*cityPaths = append(*cityPaths, p)
			add(p, kind)
		}
	}
	c.detourCandidates(start, end, paths, add, addCity)
	return paths
}

func (c *ticketCandidates) limit(start, end int) domain.DeciKilo {
	width := ticketCandidateDetour
	for _, id := range []int{start, end} {
		for _, center := range c.city(id) {
			width = max(width, c.tree(center, domain.Other, false).Distance[id])
		}
	}
	return c.tree(end, domain.Other, false).Distance[start] + width
}
