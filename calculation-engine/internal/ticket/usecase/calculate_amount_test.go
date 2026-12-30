package usecase_test

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/fare"
	ticketgraph "calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/fareio"
	"calculation-engine/internal/ticket/usecase"
	"testing"
)

func TestCalculateAmount_Execute(t *testing.T) {
	g := ticketgraph.NewGraph(20)

	id := func(name string) int { return g.GetOrAddID(name) }

	g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
		FromID: id("A"), ToID: id("B"),
		EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JREast,
	}})
	g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
		FromID: id("B"), ToID: id("C"),
		EigyoKilo: 200, GiseiKilo: 200, IsLocal: false, Company: domain.JRCentral,
	}})
	g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
		FromID: id("X"), ToID: id("Y"),
		EigyoKilo: 50, GiseiKilo: 50, IsLocal: false, Company: domain.JREast,
	}})

	g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
		FromID: id("A"), ToID: id("河原田"),
		EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JRCentral,
	}})
	g.AddEdge(ticketdomain.TicketEdge{Line: "伊勢鉄道線", Edge: domain.Edge{
		FromID: id("河原田"), ToID: id("津"),
		EigyoKilo: 223, GiseiKilo: 223, IsLocal: false, Company: domain.Other,
	}})
	g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
		FromID: id("津"), ToID: id("D"),
		EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JRCentral,
	}})

	reg := fare.NewRegistry()

	trainSpecificCalc := fare.NewTrainSpecificSectionCalculator()

	specificMatcher := fare.NewPathMatcher()
	_ = specificMatcher.Insert([]int{id("X"), id("Y")}, 500)

	adjustedMatcher := fare.NewPathMatcher()

	addonFareReg := fare.NewAddonRegistry()
	privateReg, _ := fareio.NewPrivateFareRegistry()
	calc := usecase.NewCalculateAmount(g, reg, addonFareReg, trainSpecificCalc, specificMatcher, adjustedMatcher, privateReg, nil)

	t.Run("特定区間運賃に合致", func(t *testing.T) {
		res, err := calc.Execute([]int{id("X"), id("Y")})
		if err != nil {
			t.Fatalf("Execute() エラー = %v", err)
		}
		if res.Fare != 500 {
			t.Errorf("500を期待しましたが、実際は%dでした", res.Fare)
		}
	})

	t.Run("北新地置換後も営業キロは物理経路を使う", func(t *testing.T) {
		kitashinchiPath := []string{"北新地", "新福島", "海老江", "御幣島", "加島", "尼崎"}
		originalDistances := []domain.DeciKilo{12, 12, 26, 17, 22}
		for i, distance := range originalDistances {
			g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
				FromID: id(kitashinchiPath[i]), ToID: id(kitashinchiPath[i+1]),
				EigyoKilo: distance, GiseiKilo: distance, IsLocal: false, Company: domain.JRCentral,
			}})
		}
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: id("大阪"), ToID: id("塚本"), EigyoKilo: 34, GiseiKilo: 34,
			IsLocal: false, Company: domain.JRCentral,
		}})
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: id("塚本"), ToID: id("尼崎"), EigyoKilo: 43, GiseiKilo: 43,
			IsLocal: false, Company: domain.JRCentral,
		}})

		res, err := calc.Execute([]int{id("北新地"), id("新福島"), id("海老江"), id("御幣島"), id("加島"), id("尼崎")})
		if err != nil {
			t.Fatalf("Execute() エラー = %v", err)
		}
		if got := res.Distances[domain.JRCentral]; got.EigyoKilo != 89 || got.GiseiKilo != 77 {
			t.Errorf("北新地ルール適用後は営業キロ89・換算キロ77を期待しましたが、実際は%+vでした", got)
		}
		if res.JRGiseiKilo != 77 || res.TotalGiseiKilo != 77 {
			t.Errorf("換算キロの集計が不正です: %+v", res)
		}
		if res.JREigyoKilo != 89 {
			t.Errorf("JR実経路の営業キロ合計は89を期待しましたが、実際は%dでした", res.JREigyoKilo)
		}
		if res.TotalEigyoKilo != 89 {
			t.Errorf("実経路全体の営業キロ合計は89を期待しましたが、実際は%dでした", res.TotalEigyoKilo)
		}
	})

	t.Run("通過連絡運輸（私鉄区間を含む）", func(t *testing.T) {
		res, err := calc.Execute([]int{id("A"), id("河原田"), id("津"), id("D")})
		if err != nil {
			t.Fatalf("Execute() エラー = %v", err)
		}
		// A-河原田: 10km, 津-D: 10km -> JR合計20km
		// 20kmの本州幹線運賃は330円
		// 私鉄区間（河原田-津）は520円（private-fares.jsonに定義）
		// 合計: 330 + 520 = 850円
		if res.Fare != 850 {
			t.Errorf("期待値 850 (JR 330 + 私鉄 520), 実際 %d", res.Fare)
		}
		if res.TotalGiseiKilo != 423 || res.JRGiseiKilo != 200 || res.TotalEigyoKilo != 423 || res.Distances[domain.Other].EigyoKilo != 223 {
			t.Errorf("私鉄22.3kmを含む全経路は42.3km、実際は%+v", res)
		}
		if res.JREigyoKilo != 200 {
			t.Errorf("JR区間の営業キロ合計は200を期待しましたが、実際は%dでした", res.JREigyoKilo)
		}
	})

	t.Run("70条特例の補正ロジック（通過）", func(t *testing.T) {
		// グラフに新しいエッジを追加 (T1 -> T2 -> T3 -> T4)
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: id("T1"), ToID: id("T2"), EigyoKilo: 10, GiseiKilo: 10, IsLocal: false, Company: domain.JREast,
		}, IsBoldLineArea: false})
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: id("T2"), ToID: id("T3"), EigyoKilo: 10, GiseiKilo: 10, IsLocal: false, Company: domain.JREast,
		}, IsBoldLineArea: true})
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: id("T3"), ToID: id("T4"), EigyoKilo: 10, GiseiKilo: 10, IsLocal: false, Company: domain.JREast,
		}, IsBoldLineArea: false})

		// T2からT3へは、より短い別経路 T2->TX->T3 が定義されているとする
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: id("T2"), ToID: id("TX"), EigyoKilo: 2, GiseiKilo: 2, IsLocal: false, Company: domain.JREast,
		}, IsBoldLineArea: true})
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
			FromID: id("TX"), ToID: id("T3"), EigyoKilo: 3, GiseiKilo: 3, IsLocal: false, Company: domain.JREast,
		}, IsBoldLineArea: true})

		article70Routes := ticketdomain.NewArticle70Routes(map[string]map[string][]string{
			"T3": {
				"T2": {"T2", "TX", "T3"},
			},
		})

		corrector := usecase.NewArticle70Corrector(article70Routes)

		raw, err := calc.Execute([]int{id("T1"), id("T2"), id("T3"), id("T4")})
		if err != nil {
			t.Fatal(err)
		}
		if raw.JREigyoKilo != 30 {
			t.Fatalf("補正前の距離 = %d、期待値30", raw.JREigyoKilo)
		}

		corrected, err := corrector.Correct([]int{id("T1"), id("T2"), id("T3"), id("T4")}, g)
		if err != nil {
			t.Fatal(err)
		}
		res, err := calc.Execute(corrected)
		if err != nil {
			t.Fatalf("Execute() エラー = %v", err)
		}

		// 経路が [T1, T2, TX, T3, T4] に補正されて運賃計算に使われているはず
		// 運賃のキロ程は補正後の (10 + 2 + 3 + 10 = 25km) で計算される
		if res.JREigyoKilo != 25 {
			t.Errorf("営業キロ合計は25を期待しましたが、実際は%dでした", res.JREigyoKilo)
		}
	})

	t.Run("70条特例の補正ロジック（エリア内完結は補正しない）", func(t *testing.T) {
		article70Routes := ticketdomain.NewArticle70Routes(map[string]map[string][]string{
			"T3": {
				"T2": {"T2", "TX", "T3"},
			},
		})
		corrector := usecase.NewArticle70Corrector(article70Routes)

		// T2からT3へエリア内完結の移動
		corrected, err := corrector.Correct([]int{id("T2"), id("T3")}, g)
		if err != nil {
			t.Fatal(err)
		}
		res, err := calc.Execute(corrected)
		if err != nil {
			t.Fatalf("Execute() エラー = %v", err)
		}

		// 経路は補正されず [T2, T3] のまま
		expectedPath := []int{id("T2"), id("T3")}
		if len(res.FinalPath) != len(expectedPath) {
			t.Fatalf("経路長の期待値は%dですが、実際は%dでした", len(expectedPath), len(res.FinalPath))
		}
		for i, p := range expectedPath {
			if res.FinalPath[i] != p {
				t.Errorf("インデックス %d: 期待値 %v, 実際 %v", i, p, res.FinalPath[i])
			}
		}
	})
	t.Run("70条特例の補正ロジック（実際の駅名による迂回経路）", func(t *testing.T) {
		// 千葉(外) -> 錦糸町(境界) -> 秋葉原 -> 新宿 -> 品川(境界) -> 横浜(外) という迂回経路
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: id("千葉"), ToID: id("錦糸町"), EigyoKilo: 200, GiseiKilo: 200, IsLocal: false, Company: domain.JREast}, IsBoldLineArea: false})
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: id("錦糸町"), ToID: id("秋葉原"), EigyoKilo: 50, GiseiKilo: 50, IsLocal: false, Company: domain.JREast}, IsBoldLineArea: true})
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: id("秋葉原"), ToID: id("新宿"), EigyoKilo: 50, GiseiKilo: 50, IsLocal: false, Company: domain.JREast}, IsBoldLineArea: true})
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: id("新宿"), ToID: id("品川"), EigyoKilo: 100, GiseiKilo: 100, IsLocal: false, Company: domain.JREast}, IsBoldLineArea: true})
		g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{FromID: id("品川"), ToID: id("横浜"), EigyoKilo: 200, GiseiKilo: 200, IsLocal: false, Company: domain.JREast}, IsBoldLineArea: false})

		// 補正後の最短経路の各駅のエッジ（錦糸町〜品川）: 合計90デシキロ(9km)
		shortestNodes := []string{"錦糸町", "馬喰町", "新日本橋", "東京", "有楽町", "新橋", "浜松町", "田町", "高輪ゲートウェイ", "品川"}
		for i := 0; i < len(shortestNodes)-1; i++ {
			g.AddEdge(ticketdomain.TicketEdge{Edge: domain.Edge{
				FromID: id(shortestNodes[i]), ToID: id(shortestNodes[i+1]), EigyoKilo: 10, GiseiKilo: 10, IsLocal: false, Company: domain.JREast,
			}, IsBoldLineArea: true})
		}

		article70Routes := ticketdomain.NewArticle70Routes(map[string]map[string][]string{
			"品川": {
				"錦糸町": shortestNodes,
			},
		})
		corrector := usecase.NewArticle70Corrector(article70Routes)

		corrected, err := corrector.Correct([]int{id("千葉"), id("錦糸町"), id("秋葉原"), id("新宿"), id("品川"), id("横浜")}, g)
		if err != nil {
			t.Fatal(err)
		}
		res, err := calc.Execute(corrected)
		if err != nil {
			t.Fatalf("Execute() エラー = %v", err)
		}

		// 迂回経路(錦糸町〜品川: 20km)が最短(錦糸町〜品川: 9km)に補正されるため、
		// 運賃計算キロは 20(千葉〜錦糸町) + 9(最短) + 20(品川〜横浜) = 49km (490デシキロ)
		if res.JREigyoKilo != 490 {
			t.Errorf("営業キロ合計は490を期待しましたが、実際は%dでした", res.JREigyoKilo)
		}
	})
}
