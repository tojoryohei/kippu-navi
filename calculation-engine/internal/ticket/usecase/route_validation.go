package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"slices"
)

// newInputPathCorrector は、重複判定だけに使う補正を構成します。
// 第43条の2の接続条件は、検証用の展開で駅列が変わる前に判定します。
func newInputPathCorrector() PathCorrector {
	return newInputPathCorrectorWith(NewShinkansenOverlapCorrector(), newOverlapMappings(), addArticle16_2Mappings)
}

func newInputPathCorrectorWith(overlap *ShinkansenOverlapCorrector, mappings overlapMappings, addMappings func(overlapMappings)) PathCorrector {
	sanyo := sanyoShinShimonosekiToKokura()
	kagoshima := kagoshimaKokuraToHakata()

	// 運賃計算・経由印字・分割候補用の置換には追加しません。
	overlap.mappings = mappings
	overlap.mappings.addAdjacent(
		sanyo,
		kagoshima,

		// 第43条の2で片側・両側の折り返しを控除した後に残る区間
		section(kagoshima, "小倉", "吉塚"),
		section(kagoshima, "西小倉", "博多"),
		section(kagoshima, "西小倉", "吉塚"),
	)
	addMappings(overlap.mappings)
	return NewPipelineCorrector(NewRule43_2Corrector(), &conventionalPathCorrector{overlap})
}

// section は定義済みの駅列から両端の駅を含む区間を取り出します。
func section(stations []string, from, to string) []string {
	start := slices.Index(stations, from)
	end := slices.Index(stations, to)
	if start < 0 || end <= start {
		panic("駅列に指定区間が存在しません: " + from + "〜" + to)
	}
	return stations[start : end+1]
}

var ticketOverlapCorrector = newInputPathCorrector()

func (c *RouteTicketCalculator) validateInputPath(path []int) error {
	if c.edition2028 {
		return validateTicketOverlap2028(path, c.graph)
	}
	return validateTicketOverlap(path, c.graph)
}

// 新幹線と在来線の重複は、特例を反映した展開後の駅列でも検証する。
func validateTicketOverlap(path []int, g graph.Graph) error {
	return validateTicketOverlapWith(path, g, ticketOverlapCorrector)
}

func validateTicketOverlapForEdition(path []int, g graph.Graph, edition2028 bool) error {
	if edition2028 {
		return validateTicketOverlap2028(path, g)
	}
	return validateTicketOverlap(path, g)
}

func validateTicketOverlapWith(path []int, g graph.Graph, corrector PathCorrector) error {
	if hasDuplicateTicketStation(path, g) {
		return domain.ErrDuplicateRoute
	}
	expanded, err := corrector.Correct(append([]int(nil), path...), g)
	if err != nil {
		return err
	}
	if hasDuplicateTicketStation(expanded, g) {
		return domain.ErrDuplicateRoute
	}
	return nil
}

// 第16条の2第2項の15区間は、重複判定に限って展開する。
func addArticle16_2Mappings(m overlapMappings) {
	for _, endpoints := range [][2]string{
		{"三島", "静岡"}, {"名古屋", "米原"}, {"新大阪", "西明石"},
		{"福山", "三原"}, {"三原", "広島"}, {"広島", "徳山"},
		{"（北）福島", "仙台"}, {"仙台", "一ノ関"}, {"北上", "盛岡"},
		{"熊谷", "高崎"}, {"高崎", "越後湯沢"}, {"長岡", "新潟"},
		{"博多", "久留米"}, {"筑後船小屋", "熊本"},
	} {
		for _, rule := range splitConventionalRules {
			start, end := slices.Index(rule.Shinkansen, endpoints[0]), slices.Index(rule.Shinkansen, endpoints[1])
			if start < 0 || end <= start {
				continue
			}
			shinkansen := rule.Shinkansen[start : end+1]
			local := section(rule.Conventional, endpoints[0], endpoints[1])
			m.addReturn(shinkansen, local)
			if endpoints[1] == "徳山" {
				// 分割用は第69条適用後の岩徳線経由。補正禁止時の山陽本線も照合する。
				i, j := slices.Index(local, "岩国"), slices.Index(local, "櫛ケ浜")
				m.addReturn(shinkansen, slices.Concat(local[:i], sanyoIwakuniToKushigahama(), local[j+1:]))
			}
			break
		}
	}
	// 一ノ関・北上間は分割用の置換対象外。
	m.addReturn([]string{"一ノ関", "水沢江刺", "北上"}, tohokuIchinosekiToKitakami())
}

func hasDuplicateTicketStation(path []int, g graph.Graph) bool {
	if g == nil {
		return domain.HasDuplicateStation(path)
	}
	return domain.HasDuplicateStationOnMixedRoute(path, func(from, to int) bool {
		return isPrivateTicketEdge(from, to, g)
	})
}

func isPrivateTicketInterior(path []int, i int, g graph.Graph) bool {
	return g != nil && domain.PrivateInteriorStation(path, i, func(from, to int) bool {
		return isPrivateTicketEdge(from, to, g)
	})
}

func isPrivateTicketEdge(from, to int, g graph.Graph) bool {
	for _, edge := range g.GetEdges(from) {
		if edge.ToID == to {
			return edge.Company == domain.Other
		}
	}
	return false
}
