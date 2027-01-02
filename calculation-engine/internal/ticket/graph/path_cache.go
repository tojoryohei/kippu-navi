package graph

import (
	"calculation-engine/internal/domain"
	"slices"
	"sync"
)

// 近郊区間の補正・中心駅からの延長判定では、同じ駅対を繰り返し調べる。
// 運賃や入力経路を含めず、不変の物理グラフから決まる最短路だけを保存する。
const maxCachedPaths = 8192

type pathCache struct {
	sync.RWMutex
	entries   map[pathKey]cachedPath
	order     []pathKey
	next      int
	trees     map[suburbanTreeKey]func() []int32
	treeOrder [64]suburbanTreeKey
	nextTree  int
}

type suburbanTreeKey struct {
	from int
	area domain.SuburbanAreaID
}

type pathKey struct {
	from, to int
	area     domain.SuburbanAreaID
	kind     int
}
type cachedPath struct {
	path *PathResult
	err  error
}

// EnablePathCache はグラフ構築後、並列検索を開始する前に呼び出す。
func (g *RailwayGraph) EnablePathCache() {
	g.cache = &pathCache{
		entries: make(map[pathKey]cachedPath),
		trees:   make(map[suburbanTreeKey]func() []int32),
	}
}

// 同じ発駅からの最短経路木を共有する。全駅分の前駅IDを持つため直近64件に限る。
// 探索はロックの外で行い、同じ木を待つ検索だけが完成を待つ。
func (c *pathCache) suburbanTree(key suburbanTreeKey, build func() []int32) []int32 {
	c.Lock()
	get := c.trees[key]
	if get == nil {
		if len(c.trees) == len(c.treeOrder) {
			delete(c.trees, c.treeOrder[c.nextTree])
		}
		c.treeOrder[c.nextTree] = key
		c.nextTree = (c.nextTree + 1) % len(c.treeOrder)
		get = sync.OnceValue(build)
		c.trees[key] = get
	}
	c.Unlock()
	return get()
}

func (g *RailwayGraph) cached(key pathKey, find func() (*PathResult, error)) (*PathResult, error) {
	c := g.cache
	if c == nil {
		return find()
	}
	c.RLock()
	entry, ok := c.entries[key]
	c.RUnlock()
	if !ok {
		entry.path, entry.err = find()
		c.Lock()
		// 同時に同じ駅対を計算した場合も登録順に一度だけ追加する。
		if existing, found := c.entries[key]; found {
			entry = existing
		} else {
			if len(c.order) < maxCachedPaths {
				c.order = append(c.order, key)
			} else {
				delete(c.entries, c.order[c.next])
				c.order[c.next] = key
				c.next = (c.next + 1) % maxCachedPaths
			}
			c.entries[key] = entry
		}
		c.Unlock()
	}
	if entry.path == nil {
		return nil, entry.err
	}
	p := *entry.path
	p.StationIDs = slices.Clone(p.StationIDs)
	return &p, entry.err
}
