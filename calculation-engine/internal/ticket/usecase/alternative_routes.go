package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"slices"
)

func (c *ticketCandidates) inZone(id int, name string) bool {
	for _, z := range c.zones.StationToZones[c.graph.GetName(id)] {
		if z.Name == name {
			return true
		}
	}
	return false
}

type cityEndpoint struct {
	center int
	zone   string
}

func (c *ticketCandidates) endpoints(id int) []cityEndpoint {
	result := []cityEndpoint{{center: id}}
	if c.zones != nil {
		for _, z := range c.zones.StationToZones[c.graph.GetName(id)] {
			if center, ok := c.graph.GetID(graphio.ZoneCenterStations[z.Name]); ok && center != id {
				result = append(result, cityEndpoint{center, z.Name})
			}
		}
	}
	return result
}

// 中心駅発着の経路から、市内を出る直前・市内に入った直後の駅を求める。
func (c *ticketCandidates) connectCities(a, b int, from, to cityEndpoint, path []int, via string, add func([]int, string)) {
	i, j := 0, len(path)-1
	if from.zone != "" {
		for i < j && c.inZone(path[i+1], from.zone) {
			i++
		}
	}
	if to.zone != "" {
		for j > i && c.inZone(path[j-1], to.zone) {
			j--
		}
	}
	if i >= j {
		return
	}
	prefixes, insideFrom := c.cityLegs(a, path[i], from.zone)
	suffixes, insideTo := c.cityLegs(path[j], b, to.zone)
	for x, prefix := range prefixes {
		for y, suffix := range suffixes {
			kind := "市内限定接続"
			if x >= insideFrom || y >= insideTo {
				kind = "大阪市内通過特例"
			}
			if via != "" {
				kind += "＋" + via
			}
			add(slices.Concat(prefix, path[i+1:j], suffix), kind)
		}
	}
}

// 加美〜放出のように、市外（久宝寺）を通るほうが短い場合もある。
// 市内制度を適用するかどうかは結合後の運賃計算で判定する。
func (c *ticketCandidates) cityLegs(a, b int, zone string) ([][]int, int) {
	legs := c.legs(a, b, domain.Other, zone)
	inside := len(legs)
	if zone == "大阪市内" && a != b {
		for _, path := range c.shortest(a, b, domain.Other) {
			if !containsPath(legs, path) && c.osakaPassage(path) {
				legs = append(legs, path)
			}
		}
	}
	return legs, inside
}

// 市外の駅は久宝寺・尼崎の指定された通り抜けに限る。
func (c *ticketCandidates) osakaPassage(path []int) bool {
	for i := 1; i < len(path)-1; i++ {
		if !c.inZone(path[i], "大阪市内") && !isOsakaCityPassage(c.graph.GetName(path[i-1]), c.graph.GetName(path[i]), c.graph.GetName(path[i+1])) {
			return false
		}
	}
	return true
}

func (c *ticketCandidates) detourCandidates(a, b int, base [][]int, add, addCity func([]int, string)) {
	limit := c.limit(a, b)
	// 各脚の営業キロ最短は擬制キロ最短より長くなるため、結合後も上限を確認する。
	offerWithinLimit := func(p []int, kind string) {
		if containsPath(base, p) {
			return
		}
		var length domain.DeciKilo
		for i, v := range p[1:] {
			for _, e := range c.routes.PhysicalEdges(p[i]) {
				if e.ToID == v {
					length += e.GiseiKilo
					break
				}
			}
		}
		if length <= limit {
			add(p, kind)
		}
	}
	// 市内の接続で実際の経路が長くなっても、中心駅からの運賃計算距離は
	// 短くなることがあるため、接続後の全長では候補を絞らない。
	starts, ends := c.endpoints(a), c.endpoints(b)
	for _, from := range starts {
		for _, to := range ends {
			if from.zone == "" && to.zone == "" || from.center == to.center {
				continue
			}
			for _, p := range c.shortest(from.center, to.center, domain.Other) {
				c.connectCities(a, b, from, to, p, "", addCity)
			}
			// 市内接続と会社境界の変更を同時に必要とする場合もある。
			allowance := limit
			if a != from.center {
				allowance += c.tree(from.center, domain.Other, false).Distance[a]
			}
			if b != to.center {
				allowance += c.tree(to.center, domain.Other, false).Distance[b]
			}
			c.viaWaypoints(from.center, to.center, allowance, func(path []int, via string) {
				if !hasDuplicateTicketStation(path, c.graph) {
					c.connectCities(a, b, from, to, path, via, addCity)
				}
			})
		}
	}

	c.viaWaypoints(a, b, limit, offerWithinLimit)
	for _, p := range base {
		if c.allBarrierFree(p) {
			for _, e := range c.routes.FeeExits {
				c.viaEdge(a, b, e.FromID, e.ToID, e.GiseiKilo, limit, func(p []int) { offerWithinLimit(p, "バリアフリー料金回避") })
			}
			break
		}
	}
}

func (c *ticketCandidates) viaWaypoints(a, b int, limit domain.DeciKilo, offer func([]int, string)) {
	for _, v := range c.routes.Waypoints {
		kind := "会社境界経由"
		if c.graph.GetName(v) == "御殿場" {
			kind = "御殿場経由"
		}
		c.viaEdge(a, b, v, v, 0, limit, func(p []int) { offer(p, kind) })
	}
}

func (c *ticketCandidates) viaEdge(a, b, x, y int, step, limit domain.DeciKilo, offer func([]int)) {
	tail := c.tree(b, domain.Other, false).Distance
	if x == b || y == a || tail[y] < 0 || tail[y]+step > limit {
		return
	}
	head := c.tree(x, domain.Other, false).Distance[a]
	if head < 0 || head+step+tail[y] > limit {
		return
	}
	lefts, rights := c.shortest(a, x, domain.Other), c.shortest(y, b, domain.Other)
	// 塩尻などは境界までの最短経路自体が別の境界を越える。
	// 片側だけを対象会社の外に限定して、会社を跨ぐ地点を変える。
	if x == y {
		for _, company := range graph.SurchargeCompanies {
			groups := c.routes.Groups[company]
			if groups[a] == groups[x] && groups[b] != groups[x] {
				lefts = c.avoiding(lefts, a, x, company)
			}
			if groups[b] == groups[x] && groups[a] != groups[x] {
				rights = c.avoiding(rights, x, b, company)
			}
		}
	}
	for _, left := range lefts {
		for _, right := range rights {
			if x == y {
				right = right[1:]
			}
			offer(slices.Concat(left, right))
		}
	}
}

func (c *ticketCandidates) avoiding(paths [][]int, start, end int, company domain.CompanyID) [][]int {
	for _, p := range c.shortest(start, end, company) {
		if !containsPath(paths, p) {
			paths = append(paths, p)
		}
	}
	return paths
}

func (c *ticketCandidates) allBarrierFree(path []int) bool {
	for i, v := range path[1:] {
		for _, e := range c.routes.PhysicalEdges(path[i]) {
			if e.ToID == v {
				if !e.IsBarrierFreeSection {
					return false
				}
				break
			}
		}
	}
	return true
}
