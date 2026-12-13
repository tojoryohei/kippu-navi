package ticket_test

import (
	"errors"
	"io"
	"reflect"
	"testing"

	"calculation-engine/internal/domain"
	"calculation-engine/internal/graphdata"
	"calculation-engine/internal/ticket/infra/graphio"
	"calculation-engine/internal/ticket/usecase"
)

func TestSuburbanAreaCorrector_Integration(t *testing.T) {
	// 1. グラフのロード
	loader := &graphio.JSONLoader{}
	_, g, err := loader.LoadSeparatedGraphs(
		[]io.Reader{graphdata.GetEdgesReader()},
		graphdata.GetFareGraphEdgeReaders(),
	)
	if err != nil {
		t.Fatalf("グラフデータのロードに失敗しました: %v", err)
	}

	c := usecase.NewSuburbanAreaCorrector(nil)

	// ID取得用ヘルパー
	getID := func(name string) int {
		id, ok := g.GetID(name)
		if !ok {
			t.Fatalf("駅が見つかりません: %s", name)
		}
		return id
	}

	// パス構築用ヘルパー
	buildPath := func(names ...string) []int {
		path := make([]int, len(names))
		for i, n := range names {
			path[i] = getID(n)
		}
		return path
	}

	tests := []struct {
		name           string
		inputNames     []string
		expectedNames  []string
		expectComplete bool
		expectError    error
	}{
		{
			name:           "近郊区間内の同駅発着は要求区間誤り",
			inputNames:     []string{"神田", "秋葉原", "御茶ノ水", "神田"},
			expectComplete: true,
			expectError:    domain.ErrRequestedSection,
		},
		{
			name:           "東京近郊区間完結の場合、最短経路に補正される",
			inputNames:     []string{"神田", "秋葉原", "御茶ノ水"}, // 秋葉原経由
			expectedNames:  []string{"神田", "御茶ノ水"},        // 最短経路 (直通)
			expectComplete: true,                          // edges.jsonに正しいSuburbanAreaが設定されているためtrueになる
		},
		{
			name:           "東京駅を跨ぐ場合（品川-東京間が新幹線直通エッジなのでfalse）",
			inputNames:     []string{"品川", "東京", "神田"},
			expectedNames:  []string{"品川", "東京", "神田"}, // そのまま
			expectComplete: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			inputPath := buildPath(tc.inputNames...)
			expectedPath := buildPath(tc.expectedNames...)

			// IsSuburbanAreaCompleteのテスト
			gotComplete := usecase.IsSuburbanAreaComplete(inputPath, g)
			if gotComplete != tc.expectComplete {
				t.Errorf("IsSuburbanAreaCompleteの期待値は%vですが、実際は%vでした", tc.expectComplete, gotComplete)
			}

			// 補正処理のテスト
			gotPath, err := c.Correct(inputPath, g)
			if tc.expectError != nil {
				if !errors.Is(err, tc.expectError) {
					t.Fatalf("エラー = %v, 期待値 %v", err, tc.expectError)
				}
				return
			}
			if err != nil {
				t.Fatalf("予期しないエラーが発生しました: %v", err)
			}

			// 完結している場合は最短経路に、そうでない場合は元の経路そのままになる
			if tc.expectComplete {
				if !reflect.DeepEqual(gotPath, expectedPath) {
					t.Errorf("経路の期待値は%vですが、実際は%vでした", expectedPath, gotPath)
				}
			} else {
				if !reflect.DeepEqual(gotPath, inputPath) {
					t.Errorf("経路が変更されないことを期待しました: 期待値%v、実際%v", inputPath, gotPath)
				}
			}
		})
	}
}

func TestSuburbanLocalLineFare(t *testing.T) {
	calculator, g := setupPricedRoute(t)
	// 王寺経由より営業キロも擬制キロも長い桜井経由が、地方交通線のみの運賃で安くなる。
	for _, destination := range []string{"紀伊小倉", "布施屋", "千旦"} {
		t.Run(destination, func(t *testing.T) {
			from, _ := g.GetID("奈良")
			to, _ := g.GetID(destination)
			path, err := g.FindShortestPathGisei(from, to)
			if err != nil {
				t.Fatal(err)
			}
			got, err := calculator.CalculateWithPricing(path.StationIDs, nil, "normal", usecase.TicketPricingOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if got.Fare != 1880 {
				t.Errorf("奈良→%sの運賃 = %d円、期待値 1880円", destination, got.Fare)
			}
		})
	}
}
