package ticket_test

import (
	"calculation-engine/internal/graphdata"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/fareio"
	"calculation-engine/internal/ticket/infra/graphio"
	"calculation-engine/internal/ticket/usecase"
	"io"
	"testing"
)

func setupAutomaticTicket(t testing.TB) (*usecase.SearchOptimalSplit, *usecase.RouteTicketCalculator, graph.Graph) {
	t.Helper()
	calc, g := setupTicketAmount(t)
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(graphdata.GetArticle70RoutesReader())
	if err != nil {
		t.Fatal(err)
	}
	routes, err := ticketdomain.LoadArticle70RoutesFromBytes(data)
	if err != nil {
		t.Fatal(err)
	}
	extensions, err := usecase.NewRouteExtensionMatcherIDs(fareio.GetGeneratedRouteExtensions(), g)
	if err != nil {
		t.Fatal(err)
	}
	evaluator := usecase.NewTicketSegmentEvaluator(calc, usecase.NewSpecialZoneApplier(g, zones), usecase.NewPostZoneCleanupCorrector(), zones, g)
	corrector := usecase.NewPipelineCorrector(usecase.NewSuburbanAreaCorrector(func(p []int) (int, error) {
		res, _, err := evaluator.ExecuteWithMode(p, "normal")
		if err != nil {
			return 0, err
		}
		return res.TotalAmount(), nil
	}), usecase.NewShinkansenOverlapCorrector(), usecase.NewRule43_2Corrector(), usecase.NewRule69Corrector(), usecase.NewRule157Corrector(), usecase.NewArticle70Corrector(routes))
	evaluator.SetSplitCorrector(corrector, extensions)
	g.(*graph.RailwayGraph).EnablePathCache()
	physical := graph.NewPhysicalGraphView(g.(*graph.RailwayGraph))
	if err := physical.Validate(); err != nil {
		t.Fatal(err)
	}
	physical.AssignGroupIDs()
	return usecase.NewSearchOptimalSplit(physical, evaluator, zones), usecase.NewRouteTicketCalculator(g, corrector, evaluator, extensions, zones), physical
}

func TestAutomaticTicketAlternatives(t *testing.T) {
	search, calculator, g := setupAutomaticTicket(t)
	worker := search.NewFareBatch().Worker()
	for _, tc := range []struct {
		from, to string
		fare     int
	}{
		{"函館", "東森", 1210}, {"沼津", "尾久", 2380}, {"下曽根", "阿蘇", 4950},
		{"須波", "坂", 1170},
		{"須波", "矢野", 1170},
		{"穂積", "高蔵寺", 1170}, {"井原市", "児島", 3740},
		// 市内の接続後に距離上限を超える経路。山手〜兵庫は会社境界の変更も必要。
		{"御幣島", "福山", 4070}, {"山手", "兵庫", 8960},
		// 距離上限外の熱海経由、同距離で新宿側を通る御殿場経由、辰野を避ける塩尻経由。
		{"渋川", "高津", 10450}, {"荻窪", "新大阪", 8980}, {"下地", "飯森", 5570},
		// 塩尻・熱海・甲府・辰野経由で追加した各グループを両方向で確認する。
		{"みどり湖", "新所原", 4520}, {"下地", "松本", 4530},
		{"伊東", "駄科", 5740}, {"美乃坂本", "鴨宮", 6070},
		{"逢妻", "酒折", 5180}, {"愛野", "村井", 5190},
		{"井原市", "土師", 4840}, {"奥新川", "田沢湖", 4180}, {"国府津", "岡崎", 4510}, {"国府津", "刈谷", 4840},
	} {
		t.Run(tc.from+tc.to, func(t *testing.T) {
			a, _ := g.GetID(tc.from)
			b, _ := g.GetID(tc.to)
			for range 2 {
				mode, ref := worker.Survey(a, b)
				before := worker.DFSPaths()
				table, ok := worker.Fare(a, b)
				if worker.DFSPaths() != before {
					t.Fatal("事前計算でDFSが実行されました")
				}
				if !ok || table != ref {
					t.Fatalf("事前計算=%d 参照=%d 区分=%s", table, ref, mode)
				}
				if tc.from == "井原市" && tc.to == "児島" && mode != usecase.LowerFare {
					t.Fatalf("追加探索区分=%s", mode)
				}
				if tc.from == "みどり湖" && tc.to == "新所原" && mode != usecase.LowerVia {
					t.Fatalf("塩尻経由が自動生成の対象にならず、追加探索区分=%s", mode)
				}
				if tc.from == "下曽根" && tc.to == "阿蘇" && mode != usecase.NoExtra {
					t.Fatalf("市内接続だけで最安にならず、追加探索区分=%s", mode)
				}
				fare, _, err := search.CalculateUnsplitFare(a, b, calculator)
				if err != nil || fare.Fare != tc.fare || table != fare.Fare {
					t.Fatalf("分割前 = %d, 期待値 %d, err=%v", fare.Fare, tc.fare, err)
				}
				a, b = b, a
			}
		})
	}
}

// 全国調査で自動生成しない経由順を確認する。第157条の着駅側の補完で片方向だけ安くなる場合がある。
func TestManualWaypointGroups(t *testing.T) {
	search, calculator, g := setupAutomaticTicket(t)
	worker := search.NewFareBatch().Worker()
	for _, tc := range []struct {
		from, to         string
		forward, reverse int
	}{
		{"のの岳", "（陽）下松", 15950, 15950}, // 御殿場・柳井
		{"三瀬", "小屋浦", 15400, 15400},    // 御殿場・呉
		{"高尾", "（陽）下松", 12310, 12310},  // 熱海・柳井
		{"三瀬", "岩鼻", 16610, 16720},     // 御殿場・床波
		{"国分寺", "道ノ尾", 16020, 16060},   // 御殿場・浦上
		{"群馬大津", "道ノ尾", 17270, 17380},  // 御殿場・浦上
		{"上今井", "（長）高田", 18700, 18810}, // 豊橋・浦上
		{"伊那本郷", "岩鼻", 11880, 11900},   // 豊橋・床波
		{"浦上", "大草", 340, 450},         // 喜々津
		{"下曽我", "美乃坂本", 6070, 6070},    // （中）金山
	} {
		a, _ := g.GetID(tc.from)
		b, _ := g.GetID(tc.to)
		for direction, want := range []int{tc.forward, tc.reverse} {
			mode, surveyed, source := worker.SurveyWithSource(a, b)
			if surveyed != want || mode == usecase.LowerVia || direction == 0 && mode != usecase.LowerManual {
				t.Errorf("%s→%s: 調査=%d 期待値=%d 区分=%s 候補=%s", g.GetName(a), g.GetName(b), surveyed, want, mode, source)
			}
			table, ok := worker.Fare(a, b)
			fare, _, err := search.CalculateUnsplitFare(a, b, calculator)
			if !ok || table != want || err != nil || fare.Fare != want {
				t.Errorf("%s→%s: 事前計算=%d 分割前=%d 期待値=%d err=%v", g.GetName(a), g.GetName(b), table, fare.Fare, want, err)
			}
			a, b = b, a
		}
	}
}

func TestBaseFareWithoutRegistry(t *testing.T) {
	search, _, g := setupAutomaticTicket(t)
	w := search.NewFareBatch().Worker()
	for _, tc := range []struct {
		from, to string
		want     int
	}{
		{"沼津", "尾久", 2380},
		{"須波", "坂", 1170},
		{"須波", "矢野", 1170},
		{"穂積", "高蔵寺", 1170},
		{"前谷地", "長津田", 7480},
		{"伊那福岡", "浅野", 4620},
		{"寺田町", "佐倉", 9570},
		{"京町温泉", "下曽根", 6600},
		{"豊橋", "有明", 4870},
		{"都府楼南", "塚目", 17930},
		{"マキノ", "長津田", 7750},
		{"沼津", "北戸田", 2740},
		{"徳和", "尾久", 7770},
		{"加美", "大府", 3410},
	} {
		a, _ := g.GetID(tc.from)
		b, _ := g.GetID(tc.to)
		for range 2 {
			if got := w.BaseFare(a, b); got != tc.want {
				t.Errorf("%s→%s: %d円、期待 %d円", g.GetName(a), g.GetName(b), got, tc.want)
			}
			a, b = b, a
		}
	}
	if w.DFSPaths() != 0 {
		t.Error("基本候補でDFSが実行されました")
	}
}

// 赤羽から尾久で打ち切るより、日暮里まで補って東京山手線内着にすると安い。
func TestRule69ExtensionIntoNewZone(t *testing.T) {
	search, _, g := setupAutomaticTicket(t)
	a, _ := g.GetID("沼津")
	b, _ := g.GetID("尾久")
	w := search.NewFareBatch().Worker()
	for range 2 {
		if _, got := w.Survey(a, b); got != 2380 {
			t.Errorf("%s→%s: %d円、期待 2380円", g.GetName(a), g.GetName(b), got)
		}
		a, b = b, a
	}
}

func TestSurveyCandidateSources(t *testing.T) {
	search, _, g := setupAutomaticTicket(t)
	w := search.NewFareBatch().Worker()
	for _, tc := range []struct {
		from, to string
		want     int
		source   string
	}{
		{"加美", "大府", 3410, "大阪市内通過特例"},
		{"沼津", "北戸田", 2740, "第69条接続＋市内限定接続＋会社境界経由"},
		{"沼津", "尾久", 2380, "第69条接続＋延長区間回避"},
		{"本川内", "現川", 340, "第157条接続"},
		// 横浜市内で戸塚へ接続し、浦上側から着駅に戻ると通常の距離上限を超える。
		{"山手", "道ノ尾", 15690, "第157条接続"},
		{"本郷台", "（長）高田", 15690, "第157条接続"},
		{"群馬大津", "道ノ尾", 17270, "手動登録（御殿場→浦上）"},
		{"（陽）下松", "のの岳", 15950, "手動登録（柳井→御殿場）"},
		{"下曽我", "美乃坂本", 6070, "手動登録（（中）金山）"},
		{"須波", "坂", 1170, "迂回区間内直接接続"},
		{"東京", "神田", 160, "擬制キロ最短"},
		{"函館", "東森", 1210, "第69条接続＋擬制キロ最短"},
	} {
		a, _ := g.GetID(tc.from)
		b, _ := g.GetID(tc.to)
		_, amount, source := w.SurveyWithSource(a, b)
		if amount != tc.want || source != tc.source {
			t.Errorf("%s→%s %d円 %s", tc.from, tc.to, amount, source)
		}
	}
}
