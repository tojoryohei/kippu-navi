package usecase

import "calculation-engine/internal/ticket/graph"

// 駅順が一致する連絡乗車券にだけ適用する。各列は会社線の駅、接続駅に続くJR側の駅順。
// 金額は発駅から各駅までの大人普通運賃。IRは10円未満切捨て、ハピラインは切上げ。
type transferFareTable struct {
	origin, boundary string
	stations         []string
	fares            []int
	roundChildUp     bool
}

// https://www.hapi-line.co.jp/timetable/fare
// https://www.ishikawa-railway.jp/station/kanazawa/
// https://www.ishikawa-railway.jp/station/kurikara/
var nanaoStations = []string{"中津幡", "本津幡", "能瀬", "宇野気", "横山", "高松", "免田", "宝達", "敷浪", "南羽咋", "羽咋", "千路", "金丸", "能登部", "良川", "能登二宮", "徳田", "七尾", "和倉温泉"}
var transferFareTables = []transferFareTable{
	{"福井", "越前花堂", []string{"六条", "足羽", "越前東郷", "一乗谷", "越前高田", "市波", "小和清水", "美山", "越前薬師", "越前大宮", "計石"}, []int{180, 220, 220, 260, 340, 340, 340, 430, 430, 520, 610}, true},
	{"金沢", "津幡", nanaoStations, []int{390, 390, 430, 450, 480, 480, 570, 660, 750, 750, 830, 920, 1010, 1100, 1100, 1230, 1230, 1230, 1410}, false},
	{"倶利伽羅", "津幡", nanaoStations, []int{330, 330, 370, 390, 420, 420, 510, 600, 690, 690, 770, 860, 950, 1040, 1040, 1170, 1170, 1170, 1350}, false},
}

type transferFare struct{ adult, child int }

func ordinaryTransferFare(path []int, section jrSection, g graph.Graph, base *CalculationResult) transferFare {
	// 会社線が片端の1辺を占め、残りがJR線の券を会社線側から読む。
	n := len(path)
	forward := section.start == 1 && section.end == n-1
	reverse := section.start == 0 && section.end == n-2
	if n < 3 || (!forward && !reverse) {
		return transferFare{}
	}
	name := func(i int) string {
		if reverse {
			i = n - 1 - i
		}
		return g.GetName(path[i])
	}
	origin, boundary := name(0), name(1)
	// 東京メトロ「営業のご案内」2026年3月14日版、北千住接続。
	if origin == "西日暮里" && boundary == "北千住" && (n == 4 || n == 5) && name(2) == "綾瀬" && name(3) == "亀有" && (n == 4 || name(4) == "金町") {
		child := (TicketPricingOptions{PassengerType: "child"}).price(base)
		return transferFare{base.TotalAmount() - 20, child.TotalAmount() - 10}
	}
	for _, t := range transferFareTables {
		if origin != t.origin || boundary != t.boundary || n-2 > len(t.stations) {
			continue
		}
		for i, station := range t.stations[:n-2] {
			if name(i+2) != station {
				return transferFare{}
			}
		}
		fare := t.fares[n-3]
		half := fare / 20 * 10
		if t.roundChildUp {
			half = (fare + 19) / 20 * 10
		}
		return transferFare{fare, half}
	}
	return transferFare{}
}
