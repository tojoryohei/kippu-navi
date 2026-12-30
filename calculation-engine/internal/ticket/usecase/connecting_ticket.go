package usecase

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"slices"
)

// WASMの在来線バイナリでは路線名を省略するので、経由印字と同じ駅間表を使う。
func connectionLine(g graph.Graph, edge *ticketdomain.TicketEdge) string {
	if edge.Line != "" {
		return edge.Line
	}
	loadViaData()
	return viaData.physicalLineByPair[stationPair(g.GetName(edge.FromID), g.GetName(edge.ToID))]
}

type transportKind uint8

const (
	jrOnly transportKind = iota
	privateOnly
	connectingTransport
	throughTransport
)

// start と end は最初と最後のJR辺の外端（駅の添字）。接続駅は両区間に含める。
type jrSection struct{ start, end int }

const chiyodaLine = "メトロ千代"

// 北千住〜綾瀬はグラフ上は常磐線。1枚の券の端で千代田線から綾瀬に
// 着く場合とその逆だけ、東京メトロとして計算する辺の位置を返す。
// 亀有・南千住方面へ続く券と、2駅間だけの発売制限はJRのまま扱う。
// https://www.tokyometro.jp/ticket/particularcase/ayase_kitasenju/index.html
func ayaseMetroEdge(path []int, g graph.StationProvider) int {
	if len(path) < 3 {
		return -1
	}
	last := len(path) - 1
	if g.GetName(path[0]) == "綾瀬" && g.GetName(path[1]) == "北千住" && g.GetName(path[2]) == "西日暮里" {
		return 0
	}
	if g.GetName(path[last]) == "綾瀬" && g.GetName(path[last-1]) == "北千住" && g.GetName(path[last-2]) == "西日暮里" {
		return last - 1
	}
	return -1
}

func classifyTransport(path []int, g graph.Graph) (transportKind, jrSection) {
	first, last := -1, -1
	metro := ayaseMetroEdge(path, g)
	for i := 0; i+1 < len(path); i++ {
		if i == metro || isPrivateTicketEdge(path[i], path[i+1], g) {
			continue
		}
		if first < 0 {
			first = i
		} else if last != i {
			return throughTransport, jrSection{}
		}
		last = i + 1
	}
	switch {
	case first < 0:
		return privateOnly, jrSection{}
	case first == 0 && last == len(path)-1:
		return jrOnly, jrSection{first, last}
	default:
		return connectingTransport, jrSection{first, last}
	}
}

// FinalPath に連絡券の実経路を残し、ゾーンを含むJR運賃計算経路を別に保持する。
type connectingTicket struct {
	jrSection
	jrFarePath   []int
	ordinaryFare transferFare
}

func (u *CalculateAmount) evaluateConnection(path []int, evaluate func([]int) (*CalculationResult, error)) (*CalculationResult, error) {
	// 発売制限は、切り出したJR区間ではなく乗車券全体に適用する。
	if domain.IsKitaSenjuAyasePath(path, u.graph.GetName) {
		return nil, domain.ErrRequestedSection
	}
	kind, section := classifyTransport(path, u.graph)
	if kind != connectingTransport {
		return evaluate(path)
	}
	res, err := evaluate(path[section.start : section.end+1])
	if err != nil {
		return nil, err
	}
	// 旅客連絡運輸規則第43条第2項で前後の会社線を通算する場合が
	// あるため、JR運賃の補正後も会社線は券全体の駅順から計算する。
	summary, err := analyzePath(u.graph, path)
	if err != nil {
		return nil, err
	}
	distance := summary.distances()[domain.Other]
	res.Distances[domain.Other] = distance
	res.TotalEigyoKilo += distance.EigyoKilo
	res.TotalGiseiKilo += distance.GiseiKilo
	if u.privateFareReg != nil {
		res.PrivateFareAmounts, err = u.calculatePrivateFareAmounts(summary.edges)
		if err != nil {
			return nil, err
		}
		for _, amount := range res.PrivateFareAmounts {
			res.Fare += amount.Adult
		}
	}
	fare := ordinaryTransferFare(path, section, u.graph, res)
	res.connection = &connectingTicket{jrSection: section, jrFarePath: res.FinalPath, ordinaryFare: fare}
	if fare.adult > 0 {
		res.Fare = fare.adult - res.BarrierFreeFee
	}
	res.FinalPath = path
	return res, nil
}

func (r *CalculationResult) ticketEndpoints() (int, int) {
	first, last := r.FinalPath[0], r.FinalPath[len(r.FinalPath)-1]
	if c := r.connection; c != nil {
		if c.start == 0 {
			first = c.jrFarePath[0]
		}
		if c.end == len(r.FinalPath)-1 {
			last = c.jrFarePath[len(c.jrFarePath)-1]
		}
	}
	return first, last
}

func (r *CalculationResult) printedVia(mode string, steps []ViaStep, source, printed []int, g graph.Graph, zones *graphio.SpecialZoneRegistry) []string {
	c := r.connection
	if c == nil {
		return getCalculatedFareVia(mode, steps, source, printed, r.FinalPath, g, zones, r.edition2028)
	}
	kind, section := classifyTransport(source, g)
	if kind != connectingTransport || len(steps) != len(source) {
		source = r.FinalPath
		section = c.jrSection
		steps = cheapestViaSteps(g, source)
	}
	jrVia := getCalculatedFareVia(mode, steps[section.start:section.end+1], source[section.start:section.end+1], c.jrFarePath, c.jrFarePath, g, zones, r.edition2028)
	var via []string
	loadViaData()
	if section.start > 0 {
		via = GetFareVia(steps[:section.start+1])
		printer := viaPrinter{}
		printer.appendPrivateStation(steps[section.start-1].LineName, steps[section.start].StationName)
		via = append(via, printer.render()...)
	}
	via = append(via, jrVia...)
	if section.end < len(steps)-1 {
		printer := viaPrinter{}
		printer.appendPrivateStation(steps[section.end].LineName, steps[section.end].StationName)
		via = append(via, printer.render()...)
		via = append(via, GetFareVia(steps[section.end:])...)
	}
	return slices.Compact(via)
}
