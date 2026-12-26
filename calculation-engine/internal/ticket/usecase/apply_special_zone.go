package usecase

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"slices"
)

// AppliedZoneInfo は特例ゾーンが適用された仮想経路とその閾値を保持します。
type AppliedZoneInfo struct {
	TransformedPath []int
	ThresholdKilo   domain.DeciKilo
}

// SpecialZoneApplier は経路に対して特定都区市内などの特例を適用する役割を担います。
type SpecialZoneApplier struct {
	graph               graph.Graph
	zoneRegistry        *graphio.SpecialZoneRegistry
	unifyOsakaCityRules bool
	boundaries          map[string]zoneBoundary
}

type zoneBoundary struct {
	stations []string
	inside   []bool
}

// NewSpecialZoneApplier は新しい SpecialZoneApplier を作成します。
func NewSpecialZoneApplier(g graph.Graph, reg *graphio.SpecialZoneRegistry) *SpecialZoneApplier {
	a := &SpecialZoneApplier{graph: g, zoneRegistry: reg}
	if _, ok := g.(*graph.RailwayGraph); ok && reg != nil {
		a.boundaries = make(map[string]zoneBoundary)
		for i := range reg.Zones {
			z := &reg.Zones[i]
			if len(z.Stations) == 0 || z.Name == "東京山手線内" {
				continue
			}
			inside := make([]bool, g.NumStations())
			for _, name := range z.Stations {
				if id, ok := g.GetID(name); ok && id >= 0 && id < len(inside) {
					inside[id] = true
				}
			}
			a.boundaries[z.Name] = zoneBoundary{slices.Clone(z.Stations), inside}
		}
	}
	return a
}

func isStationInSet(stationName string, stations []string) bool {
	for _, s := range stations {
		if s == stationName {
			return true
		}
	}
	return false
}

// Apply は指定された経路に出発地・到着地の特例ゾーンを適用し、成功した場合は仮想経路を返します。
func (s *SpecialZoneApplier) Apply(path []int, originZone, destZone *ticketdomain.SpecialZone) (*AppliedZoneInfo, bool) {
	return s.apply(path, originZone, destZone, s.zoneChangesWithOsakaPassage)
}

// ApplyUncorrect は補正禁止モードの発着ゾーンを適用します。
func (s *SpecialZoneApplier) ApplyUncorrect(path []int, originZone, destZone *ticketdomain.SpecialZone) (*AppliedZoneInfo, bool) {
	if s.unifyOsakaCityRules {
		return s.apply(path, originZone, destZone, s.zoneChangesWithOsakaPassage)
	}
	return s.apply(path, originZone, destZone, s.zoneChangesWithoutOsakaPassage)
}

// UnifyOsakaCityRules は2028年版で、大阪市内の適用条件を通常モードと補正禁止モードで揃えます。
func (s *SpecialZoneApplier) UnifyOsakaCityRules() {
	s.unifyOsakaCityRules = true
}

// applySuburban は、純粋なJR近郊区間内完結経路に対して、中心駅までの
// 最短擬制キロ経路を使った片側の特例ゾーンを適用します。
// 通常モードの境界判定（大阪市内の市外通過特例と東京山手線内の第70条駅）を
// そのまま利用し、変換後の経路には境界駅を残します。
func (s *SpecialZoneApplier) applySuburban(path []int, areaID domain.SuburbanAreaID, options ...SingleStationOptions) (*AppliedZoneInfo, bool) {
	if len(path) < 2 || s.graph == nil || s.zoneRegistry == nil || areaID == domain.SuburbanAreaNone {
		return nil, false
	}

	opts := singleStationOptions(options)
	startName := s.graph.GetName(path[0])
	endName := s.graph.GetName(path[len(path)-1])

	// 東京山手線内を先に判定します。
	if yamanote := s.zoneRegistry.FindZoneByName("東京山手線内"); yamanote != nil {
		centerID, centerOK := s.graph.GetID("東京")
		stationsInYamanote := ticketdomain.IsYamanoteStation
		if !opts.ArrivalSingleStation && centerOK && !stationsInYamanote(startName) && stationsInYamanote(endName) {
			if shortest, ok := s.findShortestGiseiSuburban(path[0], centerID, areaID); ok &&
				shortest.EigyoKilo > yamanote.MinDistanceDeciKilo && shortest.EigyoKilo <= yamanote.MaxDistanceDeciKilo {
				if info, applied := s.applyDestinationZone(shortest.StationIDs, yamanote, s.zoneChangesWithOsakaPassage); applied {
					return info, true
				}
			}
		}
		if !opts.DepartureSingleStation && centerOK && stationsInYamanote(startName) && !stationsInYamanote(endName) {
			if shortest, ok := s.findShortestGiseiSuburban(centerID, path[len(path)-1], areaID); ok &&
				shortest.EigyoKilo > yamanote.MinDistanceDeciKilo && shortest.EigyoKilo <= yamanote.MaxDistanceDeciKilo {
				if info, applied := s.applyOriginZone(shortest.StationIDs, yamanote, s.zoneChangesWithOsakaPassage); applied {
					return info, true
				}
			}
		}
	}

	// 都市ゾーンは定義順に評価します。東京山手線内は上で処理済みです。
	for i := range s.zoneRegistry.Zones {
		zone := &s.zoneRegistry.Zones[i]
		if zone.Name == "東京山手線内" {
			continue
		}
		centerName, ok := graphio.ZoneCenterStations[zone.Name]
		if !ok {
			continue
		}
		centerID, ok := s.graph.GetID(centerName)
		if !ok {
			continue
		}
		stationsInZone := func(name string) bool { return isStationInSet(name, zone.Stations) }
		if !opts.ArrivalSingleStation && !stationsInZone(startName) && stationsInZone(endName) {
			if shortest, found := s.findShortestGiseiSuburban(path[0], centerID, areaID); found && shortest.EigyoKilo > zone.MinDistanceDeciKilo {
				if info, applied := s.applyDestinationZone(shortest.StationIDs, zone, s.zoneChangesWithOsakaPassage); applied {
					return info, true
				}
			}
		}
		if !opts.DepartureSingleStation && stationsInZone(startName) && !stationsInZone(endName) {
			if shortest, found := s.findShortestGiseiSuburban(centerID, path[len(path)-1], areaID); found && shortest.EigyoKilo > zone.MinDistanceDeciKilo {
				if info, applied := s.applyOriginZone(shortest.StationIDs, zone, s.zoneChangesWithOsakaPassage); applied {
					return info, true
				}
			}
		}
	}

	return nil, false
}

func (s *SpecialZoneApplier) findShortestGiseiSuburban(startID, endID int, areaID domain.SuburbanAreaID) (*graph.PathResult, bool) {
	if startID < 0 || endID < 0 {
		return nil, false
	}
	f, ok := s.graph.(interface {
		FindShortestPathGiseiSuburban(int, int, domain.SuburbanAreaID) (*graph.PathResult, error)
	})
	if !ok {
		return nil, false
	}
	result, err := f.FindShortestPathGiseiSuburban(startID, endID, areaID)
	if err != nil || result == nil || len(result.StationIDs) < 2 {
		return nil, false
	}
	// FindShortestPathWithFilter は探索コストだけを返し、営業キロを
	// 後続計算に委ねています。片側特例の閾値判定では営業キロが必要なため、
	// 物理経路のエッジからここで合計します。
	if eigyo, ok := s.pathEigyoKilo(result.StationIDs, areaID); ok && eigyo > 0 {
		resultCopy := *result
		resultCopy.EigyoKilo = eigyo
		result = &resultCopy
	}
	return result, true
}

func (s *SpecialZoneApplier) pathEigyoKilo(path []int, areaID domain.SuburbanAreaID) (domain.DeciKilo, bool) {
	var total domain.DeciKilo
	for i := 0; i < len(path)-1; i++ {
		var selected *domain.Edge
		for _, candidate := range s.graph.GetEdges(path[i]) {
			if candidate.ToID != path[i+1] || candidate.Company == domain.Other {
				continue
			}
			if candidate.SuburbanArea == areaID {
				edge := candidate.Edge
				selected = &edge
				break
			}
		}
		if selected == nil {
			return 0, false
		}
		total += selected.EigyoKilo
	}
	return total, true
}

// zoneBoundaryContains は運賃計算と経由印字に共通するゾーン境界を判定します。
func zoneBoundaryContains(zone *ticketdomain.SpecialZone, name string) bool {
	if zone.Name == "東京山手線内" {
		return ticketdomain.IsArticle70Station(name)
	}
	return isStationInSet(name, zone.Stations)
}

func (s *SpecialZoneApplier) zoneChangesWithOsakaPassage(path []int, zone *ticketdomain.SpecialZone) []int {
	return s.zoneChanges(path, zone, true)
}

func (s *SpecialZoneApplier) zoneChangesWithoutOsakaPassage(path []int, zone *ticketdomain.SpecialZone) []int {
	return s.zoneChanges(path, zone, false)
}

func (s *SpecialZoneApplier) zoneChanges(path []int, zone *ticketdomain.SpecialZone, allowOsakaPassage bool) []int {
	if len(path) < 2 {
		return nil
	}
	// 登録された駅列と同一の場合に限り、駅IDで境界を判定する。
	boundary := s.boundaries[zone.Name]
	indexed := boundary.inside != nil && slices.Equal(zone.Stations, boundary.stations)
	contains := func(id int) bool {
		if indexed && id >= 0 && id < len(boundary.inside) {
			return boundary.inside[id]
		}
		return zoneBoundaryContains(zone, s.graph.GetName(id))
	}
	var changes []int
	osaka := allowOsakaPassage && zone.Name == "大阪市内"
	current := contains(path[0])
	for i := 0; i+1 < len(path); i++ {
		next := contains(path[i+1])
		if osaka && i > 0 && isOsakaCityPassage(s.graph.GetName(path[i-1]), s.graph.GetName(path[i]), s.graph.GetName(path[i+1])) {
			if len(changes) > 0 {
				changes = changes[:len(changes)-1]
			}
		} else if current != next {
			changes = append(changes, i)
		}
		current = next
	}
	return changes
}

func isOsakaCityPassage(prev, curr, next string) bool {
	return (curr == "尼崎" && ((prev == "加島" && next == "塚本") || (prev == "塚本" && next == "加島"))) ||
		(curr == "久宝寺" && ((prev == "加美" && next == "新加美") || (prev == "新加美" && next == "加美")))
}

type zoneApplicationSide uint8

const (
	zoneApplicationDestination zoneApplicationSide = iota
	zoneApplicationOrigin
)

// applyDestinationZone は着駅側のゾーン適用を行います。
func (s *SpecialZoneApplier) applyDestinationZone(path []int, zone *ticketdomain.SpecialZone, zoneChanges func([]int, *ticketdomain.SpecialZone) []int) (*AppliedZoneInfo, bool) {
	return s.applyZone(path, zone, zoneApplicationDestination, zoneChanges)
}

// applyOriginZone は発駅側のゾーン適用を行います。
func (s *SpecialZoneApplier) applyOriginZone(path []int, zone *ticketdomain.SpecialZone, zoneChanges func([]int, *ticketdomain.SpecialZone) []int) (*AppliedZoneInfo, bool) {
	return s.applyZone(path, zone, zoneApplicationOrigin, zoneChanges)
}

// applyZone は方向に応じたゾーン適用の共通処理です。
func (s *SpecialZoneApplier) applyZone(path []int, zone *ticketdomain.SpecialZone, side zoneApplicationSide, zoneChanges func([]int, *ticketdomain.SpecialZone) []int) (*AppliedZoneInfo, bool) {
	if len(path) < 2 || zone == nil {
		return nil, false
	}

	switch side {
	case zoneApplicationDestination:
		destName := s.graph.GetName(path[len(path)-1])
		if !isStationInSet(destName, zone.Stations) {
			return nil, false
		}

		changingIdx := zoneChanges(path, zone)
		if len(changingIdx) != 1 && len(changingIdx) != 2 {
			return nil, false
		}

		zoneID, ok := s.graph.GetID(zone.Name)
		if !ok {
			return nil, false
		}

		lastChange := changingIdx[len(changingIdx)-1]
		prefix := path[:lastChange+2]
		newPath := make([]int, 0, len(prefix)+1)
		newPath = append(newPath, prefix...)
		newPath = append(newPath, zoneID)
		return &AppliedZoneInfo{
			TransformedPath: newPath,
			ThresholdKilo:   zone.MinDistanceDeciKilo,
		}, true

	case zoneApplicationOrigin:
		originName := s.graph.GetName(path[0])
		if !isStationInSet(originName, zone.Stations) {
			return nil, false
		}

		changingIdx := zoneChanges(path, zone)
		if len(changingIdx) != 1 && len(changingIdx) != 2 {
			return nil, false
		}

		zoneID, ok := s.graph.GetID(zone.Name)
		if !ok {
			return nil, false
		}

		firstChange := changingIdx[0]
		suffix := path[firstChange:]
		newPath := make([]int, 0, 1+len(suffix))
		newPath = append(newPath, zoneID)
		newPath = append(newPath, suffix...)
		return &AppliedZoneInfo{
			TransformedPath: newPath,
			ThresholdKilo:   zone.MinDistanceDeciKilo,
		}, true

	default:
		return nil, false
	}
}

func (s *SpecialZoneApplier) apply(path []int, originZone, destZone *ticketdomain.SpecialZone, zoneChanges func([]int, *ticketdomain.SpecialZone) []int) (*AppliedZoneInfo, bool) {
	if len(path) < 2 {
		return nil, false
	}

	newPath := make([]int, len(path))
	copy(newPath, path)

	var threshold domain.DeciKilo
	appliedAny := false

	// 着駅適用
	if info, ok := s.applyDestinationZone(newPath, destZone, zoneChanges); ok {
		newPath = info.TransformedPath
		if info.ThresholdKilo > threshold {
			threshold = info.ThresholdKilo
		}
		appliedAny = true
	}

	// 発駅適用
	if info, ok := s.applyOriginZone(newPath, originZone, zoneChanges); ok {
		newPath = info.TransformedPath
		if info.ThresholdKilo > threshold {
			threshold = info.ThresholdKilo
		}
		appliedAny = true
	}

	if !appliedAny {
		return nil, false
	}

	return &AppliedZoneInfo{
		TransformedPath: newPath,
		ThresholdKilo:   threshold,
	}, true
}
