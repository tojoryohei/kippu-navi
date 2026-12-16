package usecase

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/graph"
	"slices"
)

// newInputPathCorrector は、重複判定だけに使う補正を構成します。
// 第43条の2の接続条件は、検証用の展開で駅列が変わる前に判定します。
func newInputPathCorrector() PathCorrector {
	overlap := NewShinkansenOverlapCorrector()
	sanyo := sanyoShinShimonosekiToKokura()
	kagoshima := kagoshimaKokuraToHakata()

	// 運賃計算・経由印字・分割候補用の置換には追加しません。
	overlap.mappings = append(overlap.mappings,
		sanyo,
		kagoshima,

		// 第43条の2で片側・両側の折り返しを控除した後に残る区間
		section(kagoshima, "小倉", "吉塚"),
		section(kagoshima, "西小倉", "博多"),
		section(kagoshima, "西小倉", "吉塚"),
	)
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
	return validateTicketOverlap(path, c.graph)
}

// 新幹線と在来線の重複は、特例を反映した展開後の駅列でも検証する。
func validateTicketOverlap(path []int, g graph.Graph) error {
	if hasDuplicateTicketStation(path, g) {
		return domain.ErrDuplicateRoute
	}
	expanded, err := ticketOverlapCorrector.Correct(append([]int(nil), path...), g)
	if err != nil {
		return err
	}
	if hasDuplicateTicketStation(expanded, g) || hasShinkansenReturn(expanded, g) {
		return domain.ErrDuplicateRoute
	}
	return nil
}

// 第16条の2第2項の区間では、新幹線・在来線とも両端間を通しで
// 乗車したときだけ復乗になる。途中駅発着・途中接続は別線のまま扱う。
// 分割用の駅列から、検証専用に往復の全駅列を両方向・両回りで作る。
var shinkansenReturns = func() map[string][][]string {
	paths := make(map[string][][]string)
	add := func(shinkansen, local []string) {
		for _, pair := range [][2][]string{{shinkansen, local}, {local, shinkansen}} {
			out, back := pair[0], pair[1]
			start, end := out[0], out[len(out)-1]
			paths[start] = append(paths[start], slices.Concat(out, reverseStrings(back)[1:]))
			paths[end] = append(paths[end], slices.Concat(reverseStrings(out), back[1:]))
		}
	}
	for _, section := range [][2]string{
		{"三島", "静岡"}, {"名古屋", "米原"}, {"新大阪", "西明石"},
		{"福山", "三原"}, {"三原", "広島"}, {"広島", "徳山"},
		{"（北）福島", "仙台"}, {"仙台", "一ノ関"}, {"北上", "盛岡"},
		{"熊谷", "高崎"}, {"高崎", "越後湯沢"}, {"長岡", "新潟"},
		{"博多", "久留米"}, {"筑後船小屋", "熊本"},
	} {
		for _, rule := range splitConventionalRules {
			start, end := slices.Index(rule.Shinkansen, section[0]), slices.Index(rule.Shinkansen, section[1])
			if start < 0 || end <= start {
				continue
			}
			shinkansen := rule.Shinkansen[start : end+1]
			from, to := slices.Index(rule.Conventional, section[0]), slices.Index(rule.Conventional, section[1])
			local := rule.Conventional[from : to+1]
			add(shinkansen, local)
			if section[1] == "徳山" {
				// 分割用は第69条適用後の岩徳線経由。補正禁止時の山陽本線も照合する。
				i, j := slices.Index(local, "岩国"), slices.Index(local, "櫛ケ浜")
				add(shinkansen, slices.Concat(local[:i], sanyoIwakuniToKushigahama(), local[j+1:]))
			}
			break
		}
	}
	// 一ノ関・北上間は分割用の置換対象外。
	add([]string{"一ノ関", "水沢江刺", "北上"}, tohokuIchinosekiToKitakami())
	return paths
}()

func hasShinkansenReturn(path []int, g graph.Graph) bool {
	if g == nil || len(path) == 0 {
		return false
	}
	// 終着駅以外で閉じる往復は通常の駅重複検査で検出済み。
	for _, loop := range shinkansenReturns[g.GetName(path[len(path)-1])] {
		if len(path) >= len(loop) && slices.EqualFunc(path[len(path)-len(loop):], loop, func(id int, name string) bool {
			return g.GetName(id) == name
		}) {
			return true
		}
	}
	return false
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
