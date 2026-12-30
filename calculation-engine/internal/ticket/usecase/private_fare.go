package usecase

import (
	"fmt"

	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
)

// PrivateFareAmount は会社ごとの端数処理済みの大人・小児運賃と、適用可能な場合の学生割引運賃。
type PrivateFareAmount struct {
	Adult   int
	Child   int
	Student int
}

// 旅客連絡運輸規則第51条: 会社線は原則切上げ。
// IRいしかわは例外として切捨て。
// https://railway.jr-central.co.jp/ticket-rule/carriage/_pdf/07.pdf
func privateFareAmount(company string, adult int) PrivateFareAmount {
	child := (adult + 19) / 20 * 10
	if company == "いしかわ" {
		child = adult / 20 * 10
	}
	return PrivateFareAmount{Adult: adult, Child: child}
}

type privateFareSection struct {
	company, start, end string
	distance            domain.DeciKilo
}

// 旅客連絡運輸規則第43条第2項。しなの鉄道の前後をつなぐときだけ、
// 会社線の集計で信越本線（篠ノ井〜長野）を飛ばす。JR側は別に計算する。
func (u *CalculateAmount) nextShinanoSection(edges []*ticketdomain.TicketEdge, i int) int {
	j := i
	for j < len(edges) && connectionLine(u.graph, edges[j]) == "シンエ３" {
		j++
	}
	if j > i && j < len(edges) && edges[j].Company == domain.Other &&
		privateCompany(edges[j].Line) == "しなの鉄道" && edges[j].Line != edges[i-1].Line {
		return j
	}
	return i
}

// calculatePrivateFare は会社線を会社ごとに通算する。
// 呼び出しごとに1枚の乗車券を評価するため、特定運賃を分割券間に適用しない。
func (u *CalculateAmount) calculatePrivateFare(edges []*ticketdomain.TicketEdge) (int, error) {
	amounts, err := u.calculatePrivateFareAmounts(edges)
	if err != nil {
		return 0, err
	}
	total := 0
	for _, amount := range amounts {
		total += amount.Adult
	}
	return total, nil
}

func (u *CalculateAmount) calculatePrivateFareAmounts(edges []*ticketdomain.TicketEdge) ([]PrivateFareAmount, error) {
	var amounts []PrivateFareAmount
	for i := 0; i < len(edges); {
		if edges[i].Company != domain.Other {
			i++
			continue
		}
		loadViaData()
		startEdge := i
		var sections []privateFareSection
		for i < len(edges) && edges[i].Company == domain.Other {
			edge := edges[i]
			company := privateCompany(edge.Line)
			if company == "" {
				return nil, fmt.Errorf("私鉄の会社が未登録です: %s (%s - %s)", edge.Line, u.graph.GetName(edge.FromID), u.graph.GetName(edge.ToID))
			}
			start := u.graph.GetName(edge.FromID)
			end := u.graph.GetName(edge.ToID)
			if len(sections) > 0 && sections[len(sections)-1].company == company {
				sections[len(sections)-1].end = end
			} else {
				sections = append(sections, privateFareSection{company: company, start: start, end: end})
			}
			sections[len(sections)-1].distance += edge.EigyoKilo
			i++
			if company == "しなの鉄道" {
				i = u.nextShinanoSection(edges, i)
			}
		}
		startAmount := len(amounts)
		for _, section := range sections {
			f, ok := u.privateFareReg.GetFare(section.company, section.start, section.end)
			if !ok {
				return nil, fmt.Errorf("運賃が未登録です: %s: %s - %s", section.company, section.start, section.end)
			}
			// 綾瀬発着で西日暮里からJR線に乗り継ぐ連絡券のメトロ分。
			// https://www.tokyometro.jp/support/guide/operation/pdf/information_20260314.pdf#page=10
			if section.company == "東京地下鉄" &&
				(section.start == "綾瀬" && section.end == "西日暮里" && i < len(edges) ||
					section.end == "綾瀬" && section.start == "西日暮里" && startEdge > 0) {
				f = 180
			}
			amount := privateFareAmount(section.company, f)
			if section.distance > 1000 && (section.company == "青い森鉄道" || section.company == "近鉄線") {
				amount.Student = (f*8 + 99) / 100 * 10
			}
			amounts = append(amounts, amount)
		}
		// 根拠: https://www.ishikawa-railway.jp/station/tsubata/
		// 津幡―高岡の特定運賃。発着区間と会社境界が一致する場合だけ90円を控除。
		// 金沢―高岡・津幡―富山など、この区間を含む長距離の通算運賃には適用しない。
		if len(sections) == 2 {
			a, b := sections[0], sections[1]
			if a.company == "とやま鉄道" {
				a, b = privateFareSection{b.company, b.end, b.start, b.distance}, privateFareSection{a.company, a.end, a.start, a.distance}
			}
			if a.company == "いしかわ" && a.start == "津幡" && a.end == "倶利伽羅" && b.company == "とやま鉄道" && b.start == "倶利伽羅" && b.end == "高岡" {
				// 小児の特定運賃は従来どおり、合算後の特定運賃を折半して切捨てる。
				adult := amounts[startAmount].Adult + amounts[startAmount+1].Adult - 90
				combined := PrivateFareAmount{Adult: adult, Child: adult / 20 * 10}
				amounts = append(amounts[:startAmount], combined)
			}
		}
	}
	return amounts, nil
}
