package graph

import (
	"calculation-engine/internal/domain"
	"slices"
	"sync"
)

// 近郊区間の補正・中心駅からの延長判定では、同じ駅対を繰り返し調べる。
// 運賃や入力経路を含めず、不変の物理グラフから決まる最短路だけを保存する。
type pathCache struct {
	sync.RWMutex
	entries map[pathKey]cachedPath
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
	g.cache = &pathCache{entries: make(map[pathKey]cachedPath)}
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
		// 長時間稼働するAPIでも全駅対の駅列を保持しない。
		if len(c.entries) >= 8192 {
			clear(c.entries)
		}
		c.entries[key] = entry
		c.Unlock()
	}
	if entry.path == nil {
		return nil, entry.err
	}
	p := *entry.path
	p.StationIDs = slices.Clone(p.StationIDs)
	return &p, entry.err
}
