package pass_test

import (
	"testing"

	"calculation-engine/internal/domain"
	"calculation-engine/internal/pass/data"
	passdomain "calculation-engine/internal/pass/domain"
	fare "calculation-engine/internal/pass/fare"
	"calculation-engine/internal/pass/graph"
	"calculation-engine/internal/pass/infra/fareio"
	"calculation-engine/internal/pass/infra/graphio"
	"calculation-engine/internal/pass/usecase"
)

func setup2028(t *testing.T) (*usecase.CalculateAmount, graph.Graph) {
	t.Helper()

	loader := &graphio.JSONLoader{}
	g, err := loader.Load(data.GetEdgesReader())
	if err != nil {
		t.Fatalf("データのロードに失敗しました: %v", err)
	}

	calcs, err := fareio.New2028Calculators(g)
	if err != nil {
		t.Fatalf("2028年版運賃計算レジストリの初期化に失敗しました: %v", err)
	}

	addonFareReg := fare.NewAddonRegistry()
	addonFareReg.Register("南千歳", "新千歳空港", passdomain.PassPrice{OneMonth: 660, ThreeMonth: 1880, SixMonth: 3180})
	addonFareReg.Register("日根野", "りんくうタウン", passdomain.PassPrice{OneMonth: 4690, ThreeMonth: 13320, SixMonth: 22440})
	addonFareReg.Register("日根野", "関西空港", passdomain.PassPrice{OneMonth: 6640, ThreeMonth: 18900, SixMonth: 31820})
	addonFareReg.Register("りんくうタウン", "関西空港", passdomain.PassPrice{OneMonth: 5010, ThreeMonth: 14250, SixMonth: 24000})
	addonFareReg.Register("児島", "宇多津", passdomain.PassPrice{OneMonth: 1610, ThreeMonth: 4600, SixMonth: 8170})
	addonFareReg.Register("田吉", "宮崎空港", passdomain.PassPrice{OneMonth: 3840, ThreeMonth: 10960, SixMonth: 18680})

	addonChargeReg := fare.NewAddonRegistry()
	addonChargeReg.Register("博多", "博多南", passdomain.PassPrice{OneMonth: 4680, ThreeMonth: 13340, SixMonth: 25270})

	if err := addonFareReg.ResolveIDs(func(name string) (int, bool) {
		return g.GetID(name)
	}); err != nil {
		t.Fatalf("加算運賃のID解決に失敗しました: %v", err)
	}
	if err := addonChargeReg.ResolveIDs(func(name string) (int, bool) {
		return g.GetID(name)
	}); err != nil {
		t.Fatalf("加算料金のID解決に失敗しました: %v", err)
	}

	u := usecase.NewCalculateAmount(
		g,
		calcs.Registry,
		addonFareReg,
		addonChargeReg,
		calcs.TrainSpecific,
		calcs.SpecificRoute,
		calcs.AdjustedRoute,
		nil,
	)
	u.Enable2028()
	return u, g
}

func Test2028PassAmountCalculation(t *testing.T) {
	if testing.Short() {
		t.Skip("統合テストをスキップします")
	}

	u, g := setup2028(t)
	current, currentGraph := setup(t)

	getIDs := func(graph graph.Graph, names ...string) []int {
		ids := make([]int, len(names))
		for i, name := range names {
			id, ok := graph.GetID(name)
			if !ok {
				t.Fatalf("駅名が見つかりません: %s", name)
			}
			ids[i] = id
		}
		return ids
	}

	tests := []struct {
		name   string
		path   []string
		months int
		want   usecase.CalculationResult
	}{
		{
			name:   "大阪〜新大阪（電車特定区間・加算運賃込み）",
			path:   []string{"大阪", "新大阪"},
			months: 1,
			want: usecase.CalculationResult{
				// 営業キロ 3.8km -> 4km。運賃表 6,000円 + 加算運賃 280円
				Fare:           6280,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 38,
			},
		},
		{
			name:   "大阪〜新大阪 6箇月",
			path:   []string{"大阪", "新大阪"},
			months: 6,
			want: usecase.CalculationResult{
				Fare:           31140,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 38,
			},
		},
		{
			name:   "相生〜有年（JR西日本幹線）",
			path:   []string{"相生", "有年"},
			months: 1,
			want: usecase.CalculationResult{
				// 営業キロ 7.6km -> 8km。幹線運賃表 6,980円
				Fare:           6980,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 76,
			},
		},
		{
			name:   "相生〜西相生（JR西日本地方交通線）",
			path:   []string{"相生", "西相生"},
			months: 1,
			want: usecase.CalculationResult{
				// 営業キロ 3.0km -> 3km。地方交通線運賃表 5,660円
				Fare:           5660,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 30,
			},
		},
		{
			name:   "大阪〜京都（特定運賃・加算運賃込み）",
			path:   []string{"大阪", "新大阪", "東淀川", "吹田", "岸辺", "千里丘", "茨木", "ＪＲ総持寺", "摂津富田", "高槻", "島本", "（東）山崎", "長岡京", "向日町", "（東）桂川", "西大路", "京都"},
			months: 1,
			want: usecase.CalculationResult{
				// 公表額 19,000円。JSONは加算運賃280円を除いた 18,720円
				Fare:           19000,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 428,
			},
		},
		{
			name:   "大阪〜神戸（特定運賃・加算運賃込み）",
			path:   []string{"大阪", "塚本", "尼崎", "立花", "甲子園口", "西宮", "さくら夙川", "芦屋", "甲南山手", "摂津本山", "（東）住吉", "六甲道", "摩耶", "灘", "三ノ宮", "元町", "神戸"},
			months: 1,
			want: usecase.CalculationResult{
				Fare:           18270,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 331,
			},
		},
		{
			name:   "大阪〜長岡京（改定後が特定運賃）",
			path:   []string{"大阪", "新大阪", "東淀川", "吹田", "岸辺", "千里丘", "茨木", "ＪＲ総持寺", "摂津富田", "高槻", "島本", "（東）山崎", "長岡京"},
			months: 1,
			want: usecase.CalculationResult{
				Fare:           19000,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 327,
			},
		},
		{
			name:   "岸辺〜西大路 1箇月（特定運賃が0のため運賃表）",
			path:   []string{"岸辺", "千里丘", "茨木", "ＪＲ総持寺", "摂津富田", "高槻", "島本", "（東）山崎", "長岡京", "向日町", "（東）桂川", "西大路"},
			months: 1,
			want: usecase.CalculationResult{
				// 公表額 18,740円。JSONの1箇月は0
				Fare:           18740,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 303,
			},
		},
		{
			name:   "大阪〜摂津富田（改定後が灰色のため運賃表）",
			path:   []string{"大阪", "新大阪", "東淀川", "吹田", "岸辺", "千里丘", "茨木", "ＪＲ総持寺", "摂津富田"},
			months: 1,
			want: usecase.CalculationResult{
				Fare:           10770,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 183,
			},
		},
		{
			name:   "大阪〜山崎（改定後が灰色のため運賃表）",
			path:   []string{"大阪", "新大阪", "東淀川", "吹田", "岸辺", "千里丘", "茨木", "ＪＲ総持寺", "摂津富田", "高槻", "島本", "（東）山崎"},
			months: 1,
			want: usecase.CalculationResult{
				Fare:           16500,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 287,
			},
		},
		{
			name:   "京都〜奈良（改定後が灰色のため運賃表）",
			path:   []string{"京都", "東福寺", "稲荷", "ＪＲ藤森", "桃山", "六地蔵", "木幡", "黄檗", "宇治", "ＪＲ小倉", "（奈）新田", "城陽", "長池", "山城青谷", "山城多賀", "玉水", "棚倉", "上狛", "木津", "平城山", "奈良"},
			months: 1,
			want: usecase.CalculationResult{
				Fare:           24850,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 417,
			},
		},
		{
			name:   "東京〜新宿は2028年版でもJR東日本の現行運賃",
			path:   []string{"東京", "神田", "御茶ノ水", "水道橋", "飯田橋", "市ケ谷", "四ツ谷", "信濃町", "千駄ケ谷", "代々木", "新宿"},
			months: 1,
			want: usecase.CalculationResult{
				Fare:           7840,
				BarrierFreeFee: 0,
				Charge:         0,
				TotalEigyoKilo: 103,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := u.Execute(getIDs(g, tt.path...), tt.months)
			if err != nil {
				t.Fatalf("Execute() エラー = %v", err)
			}
			tt.want.Distances = expectedDistances(g, getIDs(g, tt.path...))
			for company, distance := range tt.want.Distances {
				tt.want.TotalGiseiKilo += distance.GiseiKilo
				if domain.CompanyID(company) != domain.Other {
					tt.want.JREigyoKilo += distance.EigyoKilo
					tt.want.JRGiseiKilo += distance.GiseiKilo
				}
			}
			if *got != tt.want {
				t.Errorf("Execute() = %+v, 期待値 %+v", *got, tt.want)
			}
		})
	}

	t.Run("現行版の大阪〜京都は据え置き", func(t *testing.T) {
		got, err := current.Execute(getIDs(currentGraph, "大阪", "新大阪", "東淀川", "吹田", "岸辺", "千里丘", "茨木", "ＪＲ総持寺", "摂津富田", "高槻", "島本", "（東）山崎", "長岡京", "向日町", "（東）桂川", "西大路", "京都"), 1)
		if err != nil {
			t.Fatal(err)
		}
		if got.Fare != 16840 || got.BarrierFreeFee != 300 {
			t.Fatalf("現行版の大阪〜京都 = %+v", got)
		}
	})
}
