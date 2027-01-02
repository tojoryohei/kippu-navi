package usecase

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/fare"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"math"
)

// 近郊区間の補正で入力経路が消えた駅対について、元経路が候補に勝てなくなる
// 擬制キロを記録する。入力経路への包含判定は各券で異なるので共有しない。
type suburbanExtensionBounds struct {
	corrector  *SuburbanAreaCorrector
	table      *SuburbanTable
	graph      graph.Graph
	inputGisei domain.DeciKilo
	cache      *pricingSearchCache
	input      []int
	floors     []int
	zones      *graphio.SpecialZoneRegistry
}

func (s *discountExtensionSearch) newSuburbanExtensionBounds(summary *routeSummary) *suburbanExtensionBounds {
	c := s.corrector
	// 最初の補正が近郊区間で、幹線を含み営業キロが10kmを超えるときだけ、
	// 東日本の幹線・幹地混在の運賃を擬制キロで比較できる。
	if !summary.hasTrunk || summary.jrEigyo <= 100 {
		return nil
	}
	if p, ok := c.(*PipelineCorrector); ok && len(p.correctors) > 0 {
		c = p.correctors[0]
	}
	corrector, ok := c.(*SuburbanAreaCorrector)
	if !ok {
		return nil
	}
	for _, e := range summary.edges {
		if e.Company != domain.JREast || e.SuburbanArea != domain.SuburbanAreaTokyo || e.IsTrainSpecificSection {
			return nil
		}
	}
	s.pricingSearch.suburbanLimits.reset(corrector.table)
	return &suburbanExtensionBounds{
		corrector: corrector,
		table:     corrector.table, graph: s.graph, inputGisei: summary.jrGisei, input: s.input,
		cache: s.pricingSearch, zones: s.evaluator.zones,
	}
}

func (b *suburbanExtensionBounds) record(path, chosen []int) {
	g := b.graph
	key := [2]int{path[0], path[len(path)-1]}
	if b.corrector.fareEval == nil || b.cache.suburbanLimits.get(key[0], key[1]) != 0 {
		return
	}
	b.cache.suburbanLimits.set(key, keepSuburbanPair)
	if area, ok := pureJRSuburbanArea(path, g); !ok || area != domain.SuburbanAreaTokyo {
		return
	}
	actual, _, ok := suburbanPathDistances(path, g)
	if !ok {
		return
	}
	b.recordChoice(key, chosen, actual)
}

func (b *suburbanExtensionBounds) recordChoice(key [2]int, chosen []int, actual domain.DeciKilo) {
	g := b.graph
	if area, ok := pureJRSuburbanArea(chosen, g); !ok || area != domain.SuburbanAreaTokyo {
		return
	}
	entry := b.table.lookup(domain.SuburbanAreaTokyo, key[0], key[1])
	amount, chosenKilo := int(entry.fare), domain.DeciKilo(entry.gisei)
	if amount == 0 {
		var err error
		amount, err = b.corrector.fareEval(chosen)
		if err != nil {
			return
		}
		var ok bool
		chosenKilo, _, ok = suburbanPathDistances(chosen, g)
		if !ok {
			return
		}
	}
	if limit := b.limit(key, chosenKilo, actual, amount); limit > 0 {
		b.cache.suburbanChoices.store(key, suburbanChoice{chosen, limit})
		b.setLimit(key, limit)
	}
}

func (b *suburbanExtensionBounds) limit(key [2]int, chosen, actual domain.DeciKilo, amount int) domain.DeciKilo {
	// 近郊区間の片側の市内・山手線内適用は駅対で決まるため、適用されるなら
	// 元経路にも同じ運賃が使われる。同じ市内への再入場だけは経路に依存する。
	// 適用後の運賃が比較対象より安くなり得る場合は、元経路を残す。
	if amount > b.cache.reentryFloor && b.sameZone(key) {
		return 0
	}
	return suburbanLimit(chosen, actual, amount)
}

func (b *suburbanExtensionBounds) sameZone(key [2]int) bool {
	if bits := b.cache.zoneBits; uint(key[0]) < uint(len(bits)) && uint(key[1]) < uint(len(bits)) {
		return bits[key[0]]&bits[key[1]] != 0
	}
	if b.zones != nil {
		for _, z := range b.zones.FindZonesByStation(b.graph.GetName(key[0])) {
			if isStationInSet(b.graph.GetName(key[1]), z.Stations) {
				return true
			}
		}
	}
	return false
}

func suburbanLimit(chosenKilo, actual domain.DeciKilo, amount int) domain.DeciKilo {
	// selectCheapestCandidate は同額でも擬制キロの短い候補を優先する。
	// 同距離では入力を維持し得るので、必ず0.1km以上長い場合に限る。
	// 元経路の距離までに下限を確認できなければ記録せず、通常の探索を続ける。
	for k := chosenKilo + 1; k <= actual; k = (k+9)/10*10 + 1 {
		f, err := fare.CalculateEastFare(ticketdomain.TicketFareParams{LineType: domain.LineTypeTrunkOnly, EigyoKilo: k, GiseiKilo: k})
		if err != nil {
			return 0
		}
		if f >= amount {
			return k
		}
	}
	return 0
}

// 同じ発着駅で比較対象となる近郊区間の別経路は、利用区間や分割位置に
// 依存しない。券ごとに入力経路との一致と登録運賃の有無を再確認する。
type suburbanChoice struct {
	path  []int
	limit domain.DeciKilo
}

const maxSuburbanChoices = 16_384

// 分割位置が進むと必要な駅対も変わるため、上限に達したら登録順に入れ替える。
type suburbanChoiceCache struct {
	entries map[uint64]suburbanChoice
	order   []uint64
	next    int
}

// 発着の向きは保持する。32ビットに収まらないIDでは結果を共有しない。
func suburbanPairKey(pair [2]int) (uint64, bool) {
	if uint(pair[0]) > math.MaxUint32 || uint(pair[1]) > math.MaxUint32 {
		return 0, false
	}
	return uint64(pair[0])<<32 | uint64(pair[1]), true
}

func (c *suburbanChoiceCache) lookup(pair [2]int) (suburbanChoice, bool) {
	key, ok := suburbanPairKey(pair)
	if !ok {
		return suburbanChoice{}, false
	}
	q, ok := c.entries[key]
	return q, ok
}

func (c *suburbanChoiceCache) store(pair [2]int, choice suburbanChoice) {
	key, ok := suburbanPairKey(pair)
	if !ok {
		return
	}
	if c.entries == nil {
		c.entries = make(map[uint64]suburbanChoice)
	}
	if _, exists := c.entries[key]; !exists {
		if len(c.order) < maxSuburbanChoices {
			c.order = append(c.order, key)
		} else {
			delete(c.entries, c.order[c.next])
			c.order[c.next] = key
			c.next = (c.next + 1) % maxSuburbanChoices
		}
	}
	c.entries[key] = choice
}

// 除外できる最小擬制キロを発着別に記録する。0は未判定、負値は除外不可。
const keepSuburbanPair domain.DeciKilo = -1

type suburbanLimits struct {
	rank     []int
	rows     []suburbanLimitRow
	used     []int
	fallback map[[2]int]domain.DeciKilo
}

type suburbanLimitRow struct {
	values []domain.DeciKilo
	used   bool
}

// 券が変わったら前回書き込んだ行だけを消し、確保した配列は使い回す。
func (l *suburbanLimits) reset(table *SuburbanTable) {
	for _, i := range l.used {
		clear(l.rows[i].values)
		l.rows[i].used = false
	}
	l.used = l.used[:0]
	clear(l.fallback)
	l.rank = nil
	if table != nil {
		area := &table.areas[domain.SuburbanAreaTokyo]
		l.rank = area.rank
		if n := len(area.stations) + 1; len(l.rows) != n {
			l.rows = make([]suburbanLimitRow, n)
		}
	}
}

// 区域内の通番は1始まり。どちらかが0のときは駅IDで照会する。
func (l *suburbanLimits) indices(from, to int) (int, int) {
	if uint(from) >= uint(len(l.rank)) || uint(to) >= uint(len(l.rank)) {
		return 0, 0
	}
	return l.rank[from], l.rank[to]
}

func (l *suburbanLimits) get(from, to int) domain.DeciKilo {
	i, j := l.indices(from, to)
	if i == 0 || j == 0 {
		return l.fallback[[2]int{from, to}]
	}
	if row := l.rows[i].values; row != nil {
		return row[j]
	}
	return 0
}

func (l *suburbanLimits) set(key [2]int, limit domain.DeciKilo) {
	i, j := l.indices(key[0], key[1])
	if i == 0 || j == 0 {
		// 単駅指定・表のないグラフ・区域外の駅は従来どおり駅IDで管理する。
		if l.fallback == nil {
			l.fallback = make(map[[2]int]domain.DeciKilo)
		}
		l.fallback[key] = limit
		return
	}
	row := &l.rows[i]
	if !row.used {
		if row.values == nil {
			row.values = make([]domain.DeciKilo, len(l.rows))
		}
		row.used = true
		l.used = append(l.used, i)
	}
	row.values[j] = limit
}

func (b *suburbanExtensionBounds) setLimit(key [2]int, k domain.DeciKilo) {
	// 特定・調整運賃で元経路が逆転し得る駅対は残す。
	for _, special := range b.cache.specialPaths(key) {
		if containsPricingInput(special, b.input) {
			b.cache.suburbanLimits.set(key, keepSuburbanPair)
			return
		}
	}
	b.cache.suburbanLimits.set(key, k)
}

func (b *suburbanExtensionBounds) reject(from, to int, k domain.DeciKilo) bool {
	if k <= 0 {
		return false
	}
	// 近郊区間内の同一駅発着は補正時に必ず不成立となる。
	if from == to {
		return true
	}
	key := [2]int{from, to}
	if limit := b.cache.suburbanLimits.get(from, to); limit != 0 {
		return limit > 0 && k >= limit
	}
	if q, ok := b.cache.suburbanChoices.lookup(key); ok && !containsPricingInput(q.path, b.input) {
		b.setLimit(key, q.limit)
		return b.excluded(from, to, k)
	}
	v := b.table.lookup(domain.SuburbanAreaTokyo, from, to)
	chosen := domain.DeciKilo(v.gisei)
	if v.fare == 0 || k <= chosen || !b.cannotContain(from, to, chosen) {
		return false
	}
	limit := b.limit(key, chosen, k, int(v.fare))
	if limit == 0 {
		return false
	}
	b.setLimit(key, limit)
	return b.excluded(from, to, k)
}

// 表がないときは、発駅が確定した着側の走査に限り、未訪問の駅対でも
// 元経路を加える前の補正候補を調べる。発着の全組合せの先読みは避ける。
func (b *suburbanExtensionBounds) rejectDestination(from, to int, k domain.DeciKilo) bool {
	if b.reject(from, to, k) {
		return true
	}
	if b.table != nil || b.cache.suburbanLimits.get(from, to) != 0 || b.corrector.fareEval == nil {
		return false
	}
	key := [2]int{from, to}
	b.cache.suburbanLimits.set(key, keepSuburbanPair)
	fixed := b.corrector.fixedSuburbanCandidates(b.graph, domain.SuburbanAreaTokyo, from, to)
	if len(fixed) == 0 {
		return false
	}
	chosen := b.corrector.selectCheapestCandidate(fixed, b.graph)
	if containsPricingInput(chosen, b.input) {
		return false
	}
	b.recordChoice(key, chosen, k)
	return b.excluded(from, to, k)
}

// 入力経路を含むには、両端を最短でつないでもこの距離が必要。
// 比較対象は表の採用経路の長さ。両端の下限に使えるのは最短距離と
// 確定した値だけで、等距離の場合は駅列を調べるまで除外しない。
func (b *suburbanExtensionBounds) cannotContain(from, to int, chosen domain.DeciKilo) bool {
	length := b.inputGisei
	for _, p := range [2][2]int{{from, b.input[0]}, {b.input[len(b.input)-1], to}} {
		if length > chosen {
			return true
		}
		v := b.table.lookup(domain.SuburbanAreaTokyo, p[0], p[1])
		if v.fare != 0 && b.table.onlyGiseiCandidate(p[0], p[1]) {
			length += domain.DeciKilo(v.gisei)
		}
	}
	return length > chosen
}

func (b *suburbanExtensionBounds) excluded(from, to int, k domain.DeciKilo) bool {
	limit := b.cache.suburbanLimits.get(from, to)
	return limit > 0 && k >= limit
}

// 探索中の券が変わっても使える辺の下限と、到達可能な駅の作業領域。
type tokyoExtensionGraph struct {
	edges                 [][]tokyoExtensionEdge
	origins, destinations extensionReach
	onPath                []uint32
	generation            uint32
}

type tokyoExtensionEdge struct {
	to       int
	distance extensionDistance
}

type extensionReach struct {
	queue    []int
	distance []domain.DeciKilo
}

func (s *discountExtensionSearch) tokyoGraph() *tokyoExtensionGraph {
	if t := s.pricingSearch.tokyo; t != nil {
		return t
	}
	n := s.physical.NumStations()
	t := &tokyoExtensionGraph{edges: make([][]tokyoExtensionEdge, n), onPath: make([]uint32, n)}
	t.origins.distance = make([]domain.DeciKilo, n)
	t.destinations.distance = make([]domain.DeciKilo, n)
	s.pricingSearch.tokyo = t
	return t
}

// 発側は逆向きに辺をたどる。並行路線などで駅列から求める会社・距離が
// 方向によって異なるときは、近郊区間の下限を使わない。
func (s *discountExtensionSearch) tokyoEdge(e ticketdomain.TicketEdge) bool {
	if e.SuburbanArea != domain.SuburbanAreaTokyo || (!e.IsLocal && e.EigyoKilo != e.GiseiKilo) {
		return false
	}
	for _, rev := range s.graph.GetEdges(e.ToID) {
		if rev.ToID == e.FromID {
			return rev.Company == e.Company && rev.SuburbanArea == e.SuburbanArea && rev.IsLocal == e.IsLocal &&
				rev.IsTrainSpecificSection == e.IsTrainSpecificSection && rev.EigyoKilo == e.EigyoKilo && rev.GiseiKilo == e.GiseiKilo
		}
	}
	return false
}

func (t *tokyoExtensionGraph) loadEdges(s *discountExtensionSearch, id int) []tokyoExtensionEdge {
	edges := s.physical.GetEdges(id)
	out := make([]tokyoExtensionEdge, 0, len(edges))
	for _, e := range edges {
		if e.Company == domain.Other && s.options.DiscountID == "disability" {
			continue
		}
		out = append(out, tokyoExtensionEdge{e.ToID, s.addEdge(extensionDistance{onlyEast: true}, e)})
	}
	t.edges[id] = out
	return out
}

// 現在の着駅で補正に失敗しても、その先で入力が残ることがある。
// 下限運賃で届く発着駅の全組が既知の不成立条件を満たすときだけ打ち切る。
func (b *suburbanExtensionBounds) closed(s *discountExtensionSearch, branch extensionBranch) bool {
	p := branch.path
	if !b.excluded(p[0], p[len(p)-1], branch.distance.tokyoGisei) {
		return false
	}
	t := s.tokyoGraph()
	t.markPath(p)
	if branch.side == originOnly && !t.scan(s, branch, true) {
		return false
	}
	return t.scan(s, branch, false)
}

// 発着両側の走査で同じ駅列を使う。環状線で再訪できる終着駅は印を付けない。
func (t *tokyoExtensionGraph) markPath(path []int) {
	t.generation++
	if t.generation == 0 {
		clear(t.onPath)
		t.generation = 1
	}
	for _, id := range path[:len(path)-1] {
		t.onPath[id] = t.generation
	}
}

// 既に延長した部分は太線区間も含めて実際の擬制キロを使う。これから
// 延ばす部分は運賃計算距離と擬制キロのどちらも下回る距離で到達範囲を広めに取る。
// 発側の探索中は、先に列挙した全発駅と着駅を組み合わせて両端延長も検査する。
func (t *tokyoExtensionGraph) scan(s *discountExtensionSearch, branch extensionBranch, origin bool) bool {
	p := branch.path
	start, prev, r := p[len(p)-1], p[len(p)-2], &t.destinations
	if origin {
		start, prev, r = p[0], p[1], &t.origins
	}
	for _, v := range r.queue {
		r.distance[v] = 0
	}
	r.queue = append(r.queue[:0], start)
	// 0 は未到達。太線区間では運賃計算上の距離が0でも到達済みなので1を足す。
	r.distance[start] = 1
	// 着側だけを走査するときは発駅が変わらない。未判定・索引外は
	// reject に戻し、特定運賃や入力経路の包含判定も従来どおり行う。
	limits := &s.suburban.cache.suburbanLimits
	var row []domain.DeciKilo
	if branch.side != originOnly && uint(p[0]) < uint(len(limits.rank)) && limits.rank[p[0]] != 0 {
		row = limits.rows[limits.rank[p[0]]].values
	}
	for i := 0; i < len(r.queue); i++ {
		u := r.queue[i]
		if u != start && t.onPath[u] == t.generation {
			continue
		}
		out := t.edges[u]
		if out == nil {
			out = t.loadEdges(s, u)
		}
		reached := r.distance[u] - 1
		for _, e := range out {
			v := e.to
			if u == start && v == prev {
				continue
			}
			d := reached + e.distance.minJR
			if e.distance.tokyoGisei < 0 {
				dist := branch.distance
				dist.minJR += d
				dist.minEast += reached + e.distance.minEast
				// 域外・私鉄への延長が可能なら近郊区間の比較だけでは判定できない。
				if !s.prune(s.extensionFloor(dist), branch.side, branch.added+d) {
					return false
				}
				continue
			}
			if old := r.distance[v]; old != 0 && old <= d+1 {
				continue
			}
			minJR := branch.distance.minJR + d
			band := int((minJR + 9) / 10)
			floors := s.suburban.floors
			if band < len(floors) && floors[band] != 0 {
				if s.prune(floors[band], branch.side, branch.added+d) {
					continue
				}
			} else if s.pruneEast(minJR, branch.side, branch.added+d) {
				continue
			}
			k := branch.distance.tokyoGisei + d
			if origin {
				if v != p[len(p)-1] && t.onPath[v] == t.generation {
					continue
				}
				if !s.suburban.reject(v, p[len(p)-1], k) {
					return false
				}
			} else if branch.side == originOnly {
				for _, from := range t.origins.queue {
					extra := t.origins.distance[from] - 1
					if s.suburban.reject(from, v, k+extra) {
						continue
					}
					if !s.pruneEast(minJR+extra, bothEnds, branch.added+d+extra) {
						return false
					}
				}
			} else {
				var limit domain.DeciKilo
				if row != nil && uint(v) < uint(len(limits.rank)) {
					limit = row[limits.rank[v]]
				}
				if limit != 0 {
					if limit < 0 || k < limit {
						return false
					}
				} else if !s.suburban.rejectDestination(p[0], v, k) {
					return false
				}
			}
			r.distance[v] = d + 1
			r.queue = append(r.queue, v)
		}
	}
	return true
}

// 東日本だけの経路では両距離が等しく、下限は同じキロ帯で共通。
func (s *discountExtensionSearch) pruneEast(k domain.DeciKilo, side extensionSide, d domain.DeciKilo) bool {
	i := int((k + 9) / 10)
	if i >= len(s.suburban.floors) {
		s.suburban.floors = append(s.suburban.floors, make([]int, i+1-len(s.suburban.floors))...)
	}
	f := s.suburban.floors[i]
	if f == 0 {
		f = s.extensionFloor(extensionDistance{minJR: k, minEast: k})
		s.suburban.floors[i] = f
	}
	return s.prune(f, side, d)
}
