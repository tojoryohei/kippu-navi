package usecase

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/fare"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/fareio"
	"calculation-engine/internal/ticket/infra/graphio"
	"fmt"
	"math"
)

type floorStation struct {
	eastOnly, local, train, yamanote bool
	center, extension                int
}

type ticketFloor struct {
	stations  []floorStation
	discounts map[[2]int]int
}

// 検証と端末で同じ物理グラフ・特例を参照する。初回の通し券通知までは作らない。
func (u *SearchOptimalSplit) splitFloor() (*ticketFloor, error) {
	u.initFloor.Do(func() {
		u.floor, u.floorErr = u.buildSplitFloor()
	})
	return u.floor, u.floorErr
}

func (u *SearchOptimalSplit) buildSplitFloor() (*ticketFloor, error) {
	g, ok := u.graph.(*graph.RailwayGraph)
	if !ok || u.zones == nil || u.zones.FindZoneByName("東京山手線内") == nil {
		return nil, fmt.Errorf("運賃下限に必要な物理グラフまたは特例ゾーンがありません")
	}
	registry, err := fareio.NewRegistry()
	if err != nil {
		return nil, err
	}
	stations := make([]floorStation, g.NumStations())
	routes := u.candidates().routes
	for i := range stations {
		s := &stations[i]
		edges := routes.PhysicalEdges(i)
		s.eastOnly = len(edges) > 0
		for _, e := range edges {
			s.eastOnly = s.eastOnly && e.Company == domain.JREast
			s.local = s.local || e.IsLocal
			s.train = s.train || e.IsTrainSpecificSection
		}
	}
	// 中心駅と分岐駅を始点とする距離だけを初期化中に共有する。
	trees := make(map[int][]domain.DeciKilo)
	distances := func(id int) []domain.DeciKilo {
		if trees[id] == nil {
			trees[id], _ = g.FindAllShortestPathsGisei(id)
		}
		return trees[id]
	}
	inYamanote := make([]bool, len(stations))
	for _, zone := range u.zones.Zones {
		center, ok := g.GetID(graphio.ZoneCenterStations[zone.Name])
		if !ok {
			return nil, fmt.Errorf("%sの中心駅がありません", zone.Name)
		}
		ds := distances(center)
		for _, name := range zone.Stations {
			if i, ok := g.GetID(name); ok {
				stations[i].center = max(stations[i].center, int(ds[i]))
				if zone.Name == "東京山手線内" {
					inYamanote[i] = true
					stations[i].yamanote = true
				}
			}
		}
	}
	// 第69条・第157条の両方向を調べ、短絡による短縮量を多めに見積もる。
	// 山手線内につながる途中駅（尾久など）には100km側も許す。
	for i, stops := range u.sections {
		s := &stations[i]
		for _, stop := range stops {
			k := stop.path[0]
			ds := distances(k)
			last := len(stop.path) - 1
			s.extension = max(s.extension, int(ds[i]-ds[stop.path[last]]))
			if inYamanote[k] && stop.index > 0 && stop.index < last {
				s.yamanote = true
				s.extension = max(s.extension, s.center)
			}
		}
	}
	for _, name := range []string{"新大阪", "北新地"} {
		if i, ok := g.GetID(name); ok {
			stations[i].extension = max(stations[i].extension, stations[i].center)
		}
	}
	f := &ticketFloor{stations: stations, discounts: make(map[[2]int]int)}
	for _, list := range [][]ticketdomain.PathAndFare{registry.GetSpecificFares(), registry.GetAdjustedFares()} {
		for _, v := range list {
			a, okA := g.GetID(v.Path[0])
			b, okB := g.GetID(v.Path[len(v.Path)-1])
			if !okA || !okB {
				continue
			}
			for _, pair := range [][2]int{{a, b}, {b, a}} {
				if old, ok := f.discounts[pair]; !ok || v.Fare < old {
					f.discounts[pair] = v.Fare
				}
			}
		}
	}
	return f, nil
}

// lower は1枚専用。最短経路の運賃よりも低くなり得る運賃を含めて比較する。
// 距離の閾値と短距離の上限は現行表で全駅対を検証する探索用の値。
func (f *ticketFloor) lower(a, b, d int) int {
	if d <= 0 {
		return fareFloor(d)
	}
	base := singleFareFloor(d)
	x, y := f.stations[a], f.stations[b]
	threshold := 2001
	if x.yamanote || y.yamanote {
		threshold = 1001
	}
	km := domain.DeciKilo(min(d, max(threshold, d-x.center-y.center)) - x.extension - y.extension)
	if km <= 0 {
		return base
	}
	p := ticketdomain.TicketFareParams{LineType: domain.LineTypeTrunkOnly, EigyoKilo: km, GiseiKilo: km}
	calc := fare.CalculateStandardFare
	// 長距離では両端が東日本だけに接続していても他社経由があり得る。
	if x.eastOnly && y.eastOnly && d <= 1000 {
		calc = fare.CalculateEastFare
	}
	low, err := calc(p)
	if err != nil {
		return base
	}
	if x.train && y.train {
		v, err := fare.NewTrainSpecificSectionCalculator().Calculate(p)
		if err != nil {
			return base
		}
		if v > 0 {
			low = min(low, v)
		}
	}
	if x.local && y.local {
		p.LineType = domain.LineTypeLocalOnly
		p.EigyoKilo = km * 10 / 11
		v, err := calc(p)
		if err != nil {
			return base
		}
		low = min(low, v)
	}
	if km <= 110 {
		low = min(low, 200)
	}
	if km <= 66 {
		low = min(low, 190)
	}
	if v, ok := f.discounts[[2]int{a, b}]; ok {
		low = min(low, v)
	}
	return max(base, low)
}

// ValidateSplitFareBounds は全有効駅対について実際に探索する向きの下限を検証する。
func (u *SearchOptimalSplit) ValidateSplitFareBounds(fares []int32, distances []uint16) error {
	n := u.graph.NumStations()
	if len(fares) != n*n || len(distances) != len(fares) {
		return fmt.Errorf("運賃表・距離表とグラフの駅数が異なります")
	}
	f, err := u.splitFloor()
	if err != nil {
		return err
	}
	for i, v := range fares {
		if v == math.MaxInt32 {
			continue
		}
		a, b, d := i/n, i%n, int(distances[i])
		if v <= 0 || d == math.MaxUint16 {
			return fmt.Errorf("運賃表が不正です: %s→%s 距離%d 運賃%d円", u.graph.GetName(a), u.graph.GetName(b), d, v)
		}
		if lower := f.lower(a, b, d); lower > int(v) {
			return fmt.Errorf("分割探索の下限違反: %s→%s 距離%d 下限%d円 運賃%d円", u.graph.GetName(a), u.graph.GetName(b), d, lower, v)
		}
	}
	return nil
}
