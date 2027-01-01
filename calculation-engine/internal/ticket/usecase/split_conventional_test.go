package usecase

import (
	"calculation-engine/internal/ticket/graph"
	"slices"
	"testing"
)

func Test2028SplitConventionalCorridorsSplitTokaidoSanyo(t *testing.T) {
	names := map[string]splitConventionalRule{}
	for _, rule := range splitConventionalRules2028 {
		names[rule.Name] = rule
	}
	if _, ok := names["東海道・山陽"]; ok {
		t.Fatal("2028年版に東海道・山陽の通し区間が残っています")
	}
	east, west := names["東海道・山陽（東）"], names["東海道・山陽（西）"]
	if east.Name == "" || west.Name == "" {
		t.Fatal("2028年版の東海道・山陽（東）または（西）がありません")
	}
	if east.Shinkansen[0] != "熱海" || east.Shinkansen[len(east.Shinkansen)-1] != "米原" {
		t.Fatalf("東海道・山陽（東）の新幹線区間 = %v", east.Shinkansen)
	}
	if west.Shinkansen[0] != "相生" || west.Shinkansen[len(west.Shinkansen)-1] != "新下関" {
		t.Fatalf("東海道・山陽（西）の新幹線区間 = %v", west.Shinkansen)
	}
	for _, station := range []string{"京都", "新大阪", "新神戸", "西明石", "姫路"} {
		if slices.Contains(east.Shinkansen, station) || slices.Contains(west.Shinkansen, station) {
			t.Fatalf("米原・相生間の%sが2028年の置換区間に残っています", station)
		}
	}
}

func TestSplitReplacementMissingDataIsError(t *testing.T) {
	g := graph.NewGraph(3)
	for _, name := range []string{"三島", "（東）新富士", "静岡"} {
		g.GetOrAddID(name)
	}
	_, err := replacementAt([]ViaStep{{StationName: "三島", LineName: "シンカ"}, {StationName: "（東）新富士", LineName: "シンカ"}, {StationName: "静岡"}}, 0, g)
	if err == nil {
		t.Fatal("在来線データの欠落がエラーになっていません")
	}
}

func TestConventionalReplacementCollisionAndLoops(t *testing.T) {
	for _, tc := range []struct {
		name     string
		original []int
		blocks   []*splitReplacement
		want     []int
		disabled []bool
	}{
		{"複数置換の衝突と独立区間", []int{1, 2, 3, 4, 5, 6}, []*splitReplacement{{start: 0, end: 1, path: []int{1, 9, 2}}, {start: 2, end: 3, path: []int{3, 9, 4}}, {start: 4, end: 5, path: []int{5, 8, 6}}}, []int{1, 2, 3, 4, 5, 8, 6}, []bool{true, true, false}},
		{"環状", []int{1, 2, 3, 1}, []*splitReplacement{{start: 0, end: 1, path: []int{1, 8, 2}}}, []int{1, 8, 2, 3, 1}, []bool{false}},
		{"6の字", []int{1, 2, 3, 4, 2}, []*splitReplacement{{start: 0, end: 1, path: []int{1, 8, 2}}}, []int{1, 8, 2, 3, 4, 2}, []bool{false}},
		{"終端折返し", []int{1, 2, 3}, []*splitReplacement{{start: 0, end: 1, path: []int{1, 3, 2}}}, []int{1, 2, 3}, []bool{true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := slices.Clone(tc.original)
			got, err := resolveConventionalReplacements(tc.original, tc.blocks, nil)
			if err != nil || !slices.Equal(got, tc.want) {
				t.Fatalf("実際 %v, %v; 期待値 %v", got, err, tc.want)
			}
			if !slices.Equal(original, tc.original) {
				t.Fatal("入力経路が変更されました")
			}
			for i, block := range tc.blocks {
				if block.disabled != tc.disabled[i] {
					t.Fatalf("区間%dの取り消し = %v", i, block.disabled)
				}
			}
		})
	}
}
