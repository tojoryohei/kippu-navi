package pass_test

import (
	"encoding/json"
	"testing"

	"calculation-engine/internal/pass/data"
	"calculation-engine/internal/pass/infra/graphio"
	"calculation-engine/internal/pass/usecase"
)

func TestGetViaStations_Integration(t *testing.T) {
	loader := &graphio.JSONLoader{}
	g, err := loader.Load(data.GetEdgesReader())
	if err != nil {
		t.Fatalf("グラフの読み込みに失敗: %v", err)
	}

	// 経由印字はWASMで利用する。HTTP用JSONLoaderは路線コードを保持しないため、
	// このテストではWASMと同様に駅間データからコードを補う。
	var records []struct {
		Line     string `json:"line"`
		Station0 string `json:"station0"`
		Station1 string `json:"station1"`
	}
	if err := json.NewDecoder(data.GetEdgesReader()).Decode(&records); err != nil {
		t.Fatal(err)
	}
	for _, record := range records {
		from, _ := g.GetID(record.Station0)
		to, _ := g.GetID(record.Station1)
		for _, pair := range [][2]int{{from, to}, {to, from}} {
			for i := range g.Edges[pair[0]] {
				if g.Edges[pair[0]][i].ToID == pair[1] {
					g.Edges[pair[0]][i].Line = record.Line
				}
			}
		}
	}

	tests := []struct {
		name string
		path []string
		want []string
	}{
		{
			name: "四ツ谷から新松戸（御茶水支線・御徒町経由）",
			path: []string{"四ツ谷", "市ケ谷", "飯田橋", "水道橋", "御茶ノ水", "秋葉原", "御徒町", "上野", "鶯谷", "日暮里", "三河島", "南千住", "北千住", "綾瀬", "亀有", "金町", "松戸", "北松戸", "馬橋", "新松戸"},
			want: []string{"[近]総武", "御徒町", "三河島"},
		},
		{
			name: "御徒町から四ツ谷（御茶水支線経由）",
			path: []string{"御徒町", "秋葉原", "御茶ノ水", "水道橋", "飯田橋", "市ケ谷", "四ツ谷"},
			want: []string{"[近]総武", "水道橋"},
		},
		{
			name: "東京から亀戸（秋葉原経由）",
			path: []string{"東京", "神田", "秋葉原", "浅草橋", "両国", "錦糸町", "亀戸"},
			want: []string{"[近]東北", "両国", "錦糸町"},
		},
		{
			name: "東京から四ツ谷（省略しない中央特例）",
			path: []string{"東京", "神田", "御茶ノ水", "水道橋", "飯田橋", "市ケ谷", "四ツ谷"},
			want: []string{"[近]中央", "水道橋"},
		},
		{
			name: "亀戸から四ツ谷（省略しない総武特例）",
			path: []string{"亀戸", "錦糸町", "両国", "浅草橋", "秋葉原", "御茶ノ水", "水道橋", "飯田橋", "市ケ谷", "四ツ谷"},
			want: []string{"両国", "[近]総武", "水道橋"},
		},
		{
			name: "四ツ谷から秋葉原（特例終端が着駅）",
			path: []string{"四ツ谷", "市ケ谷", "飯田橋", "水道橋", "御茶ノ水", "秋葉原"},
			want: []string{"[近]総武"},
		},
		{
			name: "東京から御茶ノ水（特例終端が着駅）",
			path: []string{"東京", "神田", "御茶ノ水"},
			want: []string{"[近]中央"},
		},
		{
			name: "東京から秋葉原（特例終端が着駅）",
			path: []string{"東京", "神田", "秋葉原"},
			want: []string{"[近]東北"},
		},
		{
			name: "館山から勝浦",
			path: []string{"館山", "九重", "千倉", "（房）千歳", "南三原", "和田浦", "江見", "太海", "安房鴨川", "安房天津", "安房小湊", "行川アイランド", "上総興津", "鵜原", "勝浦"},
			want: []string{"安房天津"},
		},
		{
			name: "東京から黒磯（東北線経由）",
			path: []string{"東京", "神田", "秋葉原", "御徒町", "上野", "鶯谷", "日暮里", "西日暮里", "田端", "上中里", "王子", "東十条", "赤羽", "川口", "西川口", "蕨", "南浦和", "浦和", "北浦和", "与野", "さいたま新都心", "大宮", "土呂", "東大宮", "蓮田", "白岡", "新白岡", "久喜", "東鷲宮", "栗橋", "古河", "野木", "間々田", "小山", "小金井", "自治医大", "石橋", "雀宮", "宇都宮", "岡本", "宝積寺", "氏家", "蒲須坂", "片岡", "矢板", "（北）野崎", "西那須野", "那須塩原", "黒磯"},
			want: []string{"[近]東北", "御徒町", "王子", "尾久", "川口", "北赤羽", "土呂", "小金井", "岡本", "氏家"},
		},
		{
			name: "品川から横浜",
			path: []string{"品川", "大井町", "大森", "蒲田", "川崎", "鶴見", "新子安", "東神奈川", "横浜"},
			want: []string{"東海道線", "新子安", "東神奈川"},
		},
		{
			name: "越中島から神田",
			path: []string{"越中島", "八丁堀", "東京", "神田"},
			want: []string{"東京"},
		},
		{
			name: "神田から越中島",
			path: []string{"神田", "東京", "八丁堀", "越中島"},
			want: []string{"八丁堀"},
		},
		{
			name: "東京から神田",
			path: []string{"東京", "神田"},
			want: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pathIDs := make([]int, len(tt.path))
			for i, p := range tt.path {
				id, ok := g.GetID(p)
				if !ok {
					t.Fatalf("駅が見つかりません: %s", p)
				}
				pathIDs[i] = id
			}

			vias := usecase.GetFareVia(g, pathIDs)
			t.Logf("[%s] 経由印字: %v", tt.name, vias)

			if len(vias) != len(tt.want) {
				t.Errorf("GetFareVia()の要素数 = %d、期待値%d。実際: %v、期待値: %v", len(vias), len(tt.want), vias, tt.want)
			} else {
				for i, v := range vias {
					if v != tt.want[i] {
						t.Errorf("GetFareVia()[%d] = %s, 期待値 %s", i, v, tt.want[i])
					}
				}
			}
		})
	}
}
