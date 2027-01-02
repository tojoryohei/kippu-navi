package ticket_test

import (
	"bytes"
	"calculation-engine/internal/ticket/data"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/infra/graphio"
	"calculation-engine/internal/ticket/usecase"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestSuburbanSplitAndCheapestUseNormalPath(t *testing.T) {
	calc, g := setupTicketAmount(t)
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	evaluator := usecase.NewTicketSegmentEvaluator(calc, usecase.NewSpecialZoneApplier(g, zones), usecase.NewPostZoneCleanupCorrector(), zones, g)
	fareEval := func(path []int) (int, error) {
		r, _, err := evaluator.ExecuteWithMode(path, "normal")
		if err != nil {
			return 0, err
		}
		return r.TotalAmount(), nil
	}
	corrector := usecase.NewSuburbanAreaCorrector(fareEval)
	evaluator.SetSplitCorrector(corrector, nil)
	var path []int
	for _, name := range []string{"東京", "神田", "秋葉原", "御徒町", "上野", "鶯谷", "日暮里", "西日暮里", "田端", "駒込", "巣鴨", "大塚", "池袋", "目白", "高田馬場", "新大久保", "新宿"} {
		id, ok := g.GetID(name)
		if !ok {
			t.Fatal(name)
		}
		path = append(path, id)
	}
	normal, err := corrector.Correct(path, g)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Equal(path, normal) {
		t.Fatal("迂回経路が補正されません")
	}
	want, wantPath, err := evaluator.ExecuteWithMode(normal, "normal")
	if err != nil {
		t.Fatal(err)
	}
	cheapest, _, err := usecase.SelectCheapestPathWithRouteExtensionsAndPreShinkansenPath(path, g, corrector, nil, zones, fareEval)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cheapest, normal) {
		t.Fatalf("最安=%v 通常=%v", cheapest, normal)
	}
	got, gotPath, err := evaluator.ExecuteForSplit(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalAmount() != want.TotalAmount() || !slices.Equal(gotPath, wantPath) {
		t.Fatalf("分割評価が通常と異なります: %d %v / %d %v", got.TotalAmount(), gotPath, want.TotalAmount(), wantPath)
	}
	input := make([]usecase.ViaStep, len(path))
	for i, id := range path {
		input[i] = usecase.ViaStep{StationName: g.GetName(id), LineName: "ヤマテ"}
	}
	wantVia := []string{"中央東"}
	for _, mode := range []string{"normal", "cheapest"} {
		via := usecase.GetCalculatedFareVia(mode, input, path, gotPath, got.FinalPath, g, zones)
		if !slices.Equal(via, wantVia) {
			t.Fatalf("%s 経由=%v, 期待値 %v", mode, via, wantVia)
		}
	}
	if via := usecase.GetAutomaticFareViaForResult(g, gotPath, got.FinalPath); !slices.Equal(via, wantVia) {
		t.Fatalf("分割の経由=%v", via)
	}

	shortest, err := g.FindShortestPathGisei(path[0], path[len(path)-1])
	if err != nil {
		t.Fatal(err)
	}
	cached, cachedPath, err := evaluator.ExecuteForSplit(shortest.StationIDs)
	if err != nil {
		t.Fatal(err)
	}
	if cached.TotalAmount() != got.TotalAmount() || !slices.Equal(cachedPath, gotPath) {
		t.Fatalf("事前計算候補と不一致: %d %v / %d %v", cached.TotalAmount(), cachedPath, got.TotalAmount(), gotPath)
	}
	t.Run("サーバーの近郊区間表と都度計算の一致", func(t *testing.T) {
		const file = "../../../data/precomputed/ticket.bin"
		if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
			t.Skip("サーバー用の表が未生成です")
		}
		if _, _, _, err := data.LoadPrecomputedFares(file); err != nil {
			t.Fatal(err)
		}
		defer data.ClosePrecomputedFares()
		if len(data.SuburbanData()) == 0 {
			t.Skip("近郊区間表を含まない旧形式です")
		}
		r := bytes.NewReader(data.SuburbanData())
		table, err := usecase.ReadSuburbanTable(r, g.(*graph.RailwayGraph), 2026, nil)
		if err != nil || r.Len() != 0 {
			t.Fatalf("近郊区間表の読み込み: %v 残り%dバイト", err, r.Len())
		}
		evaluator.SetSuburbanTable(corrector, table)
		corrected, err := corrector.Correct(path, g)
		if err != nil || !slices.Equal(corrected, normal) {
			t.Fatalf("表あり=%v 表なし=%v エラー=%v", corrected, normal, err)
		}
	})
}

func TestSplitSegmentOutsideSuburbanUsesNormalCorrection(t *testing.T) {
	calc, g := setupTicketAmount(t)
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	evaluator := usecase.NewTicketSegmentEvaluator(calc, usecase.NewSpecialZoneApplier(g, zones), usecase.NewPostZoneCleanupCorrector(), zones, g)
	corrector := usecase.NewPipelineCorrector(
		usecase.NewSuburbanAreaCorrector(func(path []int) (int, error) {
			res, _, err := evaluator.ExecuteWithMode(path, "normal")
			if err != nil {
				return 0, err
			}
			return res.TotalAmount(), nil
		}),
		usecase.NewShinkansenOverlapCorrector(), usecase.NewRule43_2Corrector(),
		usecase.NewRule69Corrector(), usecase.NewRule157Corrector(),
	)
	evaluator.SetSplitCorrector(corrector, nil)
	var path []int
	// 分割後の1枚が近郊区間外まで延び、赤羽〜大宮を埼京線で通る候補。
	for _, pair := range [][2]string{{"浜松", "東京"}, {"東京", "赤羽"}} {
		from, _ := g.GetID(pair[0])
		to, _ := g.GetID(pair[1])
		part, err := g.FindShortestPathGisei(from, to)
		if err != nil {
			t.Fatal(err)
		}
		path = append(path, part.StationIDs[:len(part.StationIDs)-1]...)
	}
	for _, name := range []string{"赤羽", "北赤羽", "浮間舟渡", "戸田公園", "（北）戸田", "北戸田", "武蔵浦和", "中浦和", "南与野", "与野本町", "北与野", "大宮", "土呂"} {
		id, ok := g.GetID(name)
		if !ok {
			t.Fatal(name)
		}
		path = append(path, id)
	}
	original := slices.Clone(path)
	if usecase.IsSuburbanAreaComplete(path, g) {
		t.Fatal("近郊区間外の候補が必要です")
	}
	corrected, err := corrector.Correct(slices.Clone(path), g)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Equal(corrected, path) {
		t.Fatal("通常補正で埼京線経由が変わりません")
	}
	want, wantPath, err := evaluator.ExecuteWithMode(corrected, "normal")
	if err != nil {
		t.Fatal(err)
	}
	got, gotPath, err := evaluator.ExecuteForSplit(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalAmount() != want.TotalAmount() || !slices.Equal(gotPath, wantPath) {
		t.Fatalf("分割後の評価が通常補正と不一致: %d %v / %d %v", got.TotalAmount(), gotPath, want.TotalAmount(), wantPath)
	}
	if !slices.Equal(path, original) {
		t.Fatal("候補経路が書き換えられました")
	}
}

func TestRule69PairFareAndLazySplit(t *testing.T) {
	calc, g := setupTicketAmount(t)
	zones, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	evaluator := usecase.NewTicketSegmentEvaluator(calc, usecase.NewSpecialZoneApplier(g, zones), usecase.NewPostZoneCleanupCorrector(), zones, g)
	evaluator.SetSplitCorrector(usecase.NewRule69Corrector(), nil)
	physical := graph.NewPhysicalGraphView(g.(*graph.RailwayGraph))
	hakodate, _ := g.GetID("函館")
	higashimori, _ := g.GetID("東森")
	mori, _ := g.GetID("森")
	for _, pair := range [][2]int{{hakodate, higashimori}, {higashimori, hakodate}} {
		start, end := pair[0], pair[1]
		// 最短の森経由だけを評価すると1,380円になる。事前計算でも鹿部経由を含める。
		search := usecase.NewSearchOptimalSplit(physical, evaluator, zones)
		if fare, ok := search.NewFareBatch().Worker().Fare(start, end); !ok || fare != 1210 {
			t.Fatalf("事前計算 %v = %d, ok=%v", pair, fare, ok)
		}
		plans, err := search.Execute(start, end, 0)
		if err != nil || len(plans) != 1 || !slices.Equal(plans[0], pair[:]) {
			t.Fatalf("遅延評価 %v = %v, err=%v", pair, plans, err)
		}
		segments, err := search.GetCheapestUnsplitSegments(start, end)
		if err != nil || len(segments) != 1 {
			t.Fatalf("復元 %v = %v, err=%v", pair, segments, err)
		}
		seg := segments[0]
		if seg.Result.TotalAmount() != 1210 || !slices.Contains(seg.Path, mori) || slices.Contains(seg.SourcePath, mori) {
			t.Fatalf("利用区間と券面が不一致: %+v", seg)
		}
	}
}
