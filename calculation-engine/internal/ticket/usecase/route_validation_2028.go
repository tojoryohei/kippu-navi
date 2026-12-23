package usecase

import (
	"calculation-engine/internal/ticket/graph"
	"slices"
)

func newInputPathCorrector2028() PathCorrector {
	return newInputPathCorrectorWith(New2028ShinkansenOverlapCorrector(), new2028OverlapMappings(), addArticle16_2Mappings2028)
}

var ticketOverlapCorrector2028 = newInputPathCorrector2028()

func validateTicketOverlap2028(path []int, g graph.Graph) error {
	return validateTicketOverlapWith(path, g, ticketOverlapCorrector2028)
}

// 2028年版の第16条の2第2項は、米原・相生間の新幹線と在来線を別線として扱うため、
// 新大阪〜西明石間を重複判定用の展開対象から外します。
func addArticle16_2Mappings2028(m overlapMappings) {
	for _, endpoints := range [][2]string{
		{"三島", "静岡"}, {"名古屋", "米原"},
		{"福山", "三原"}, {"三原", "広島"}, {"広島", "徳山"},
		{"（北）福島", "仙台"}, {"仙台", "一ノ関"}, {"北上", "盛岡"},
		{"熊谷", "高崎"}, {"高崎", "越後湯沢"}, {"長岡", "新潟"},
		{"博多", "久留米"}, {"筑後船小屋", "熊本"},
	} {
		for _, rule := range splitConventionalRules2028 {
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
