package main

import (
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/usecase"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

// 入力の変更が並列化と保存処理だけだと確認した旧版と現行版の組だけを許可する。
// 互換性の確認記録は調査ディレクトリと同様にローカルで管理する。
func resumeSurvey(g *graph.RailwayGraph, batch *usecase.FareBatch, src, hash string) error {
	old := filepath.Base(filepath.Clean(src))
	dst := filepath.Join(surveyRoot, hash)
	if old != hash {
		approved, e := os.ReadFile(filepath.Join(surveyRoot, "compatible-"+hash+".txt"))
		if e != nil || strings.TrimSpace(string(approved)) != old {
			return fmt.Errorf("調査入力の互換性が未確認です: %s → %s", old, hash)
		}
	}
	progress := newProgress(g)
	missing, err := importRows(g, src, dst, progress)
	if err != nil {
		return err
	}
	if missing >= 0 {
		log.Printf("再利用 %d発駅、%s発を着駅別に%d並列で再開: %s", progress.saved, g.GetName(missing), runtime.GOMAXPROCS(0), dst)
		if err := parallelOrigin(g, batch, missing, dst, progress, (*usecase.FareWorker).SurveyWithSource); err != nil {
			return err
		}
	}
	return surveyAt(g, batch, hash)
}

func importRows(g *graph.RailwayGraph, src, dst string, progress *surveyProgress) (int, error) {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return -1, err
	}
	missing := -1
	for a := range g.NumStations() {
		row, err := readRow(src, a)
		if os.IsNotExist(err) && filepath.Clean(src) != dst {
			row, err = readRow(dst, a)
		}
		if os.IsNotExist(err) && len(g.GetEdges(a)) > 0 {
			if missing >= 0 {
				return -1, fmt.Errorf("着駅並列で再開できるのは未保存の発駅が1駅以下の場合です")
			}
			missing = a
			continue
		}
		if err != nil {
			return -1, err
		}
		total := 0
		for _, n := range row.Counts {
			total += n
		}
		active := len(g.GetEdges(a)) > 0
		if row.Origin != g.GetName(a) || len(row.Fares) != g.NumStations() || row.Counts == nil || active && total != progress.origins-1 {
			return -1, fmt.Errorf("保存済みの発駅 %d の駅名・駅数・集計が一致しません", a)
		}
		if filepath.Clean(src) != dst {
			if err := saveJSON(filepath.Join(dst, fmt.Sprintf("%d.json", a)), row); err != nil {
				return -1, err
			}
		}
		if active {
			progress.saveOrigin(row.Counts)
		}
	}
	return missing, nil
}

type destinationResult struct {
	From, To string
	Fare     int32
	Mode     usecase.ExtraSearch
	Source   string
}

func parallelOrigin(g *graph.RailwayGraph, batch *usecase.FareBatch, a int, dir string, p *surveyProgress, evaluate func(*usecase.FareWorker, int, int) (usecase.ExtraSearch, int, string)) error {
	partial := filepath.Join(dir, "destinations", fmt.Sprint(a))
	if err := os.MkdirAll(partial, 0755); err != nil {
		return err
	}
	row := surveyRow{Origin: g.GetName(a), Counts: make(map[string]int), Fares: make([]int32, g.NumStations())}
	results := make([]destinationResult, len(row.Fares))
	var jobs []int
	for b := range results {
		row.Fares[b] = math.MaxInt32
		if b == a || len(g.GetEdges(b)) == 0 {
			continue
		}
		data, err := os.ReadFile(filepath.Join(partial, fmt.Sprintf("%d.json", b)))
		if os.IsNotExist(err) {
			jobs = append(jobs, b)
			continue
		}
		if err != nil {
			return err
		}
		r := &results[b]
		if json.Unmarshal(data, r) != nil || r.From != row.Origin || r.To != g.GetName(b) || r.Source == "" || r.Fare <= 0 {
			return fmt.Errorf("着駅 %s の保存データが不正です", g.GetName(b))
		}
		switch r.Mode {
		case usecase.NoExtra, usecase.LowerFare, usecase.LowerVia, usecase.LowerManual:
		default:
			return fmt.Errorf("着駅 %s の探索区分が不正です", g.GetName(b))
		}
		p.resumed++
		p.counts[r.Source]++
	}
	log.Printf("%s発 再利用 %d着駅、残り %d着駅", row.Origin, p.origins-1-len(jobs), len(jobs))
	var next atomic.Int64
	var wg sync.WaitGroup
	var fail sync.Once
	var firstErr error
	for range min(runtime.GOMAXPROCS(0), len(jobs)) {
		wg.Go(func() {
			w := batch.Worker()
			for {
				i := int(next.Add(1)) - 1
				if i >= len(jobs) {
					return
				}
				b := jobs[i]
				to := g.GetName(b)
				p.begin(w, row.Origin, to)
				mode, amount, source := evaluate(w, a, b)
				if amount == math.MaxInt {
					amount = math.MaxInt32
					source = "運賃なし"
				}
				r := destinationResult{row.Origin, to, int32(amount), mode, source}
				if err := saveJSON(filepath.Join(partial, fmt.Sprintf("%d.json", b)), r); err != nil {
					fail.Do(func() { firstErr = err; next.Store(int64(len(jobs))) })
					return
				}
				results[b] = r
				p.finish(w, source)
			}
		})
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	p.reportUntil(done, filepath.Join(dir, "candidate-counts.json"))
	if firstErr != nil {
		return firstErr
	}
	// 並列実行の完了順によらず従来と同じ着駅ID順で格納する。
	for b, r := range results {
		if b == a || len(g.GetEdges(b)) == 0 {
			continue
		}
		row.Fares[b] = r.Fare
		row.Counts[r.Source]++
		if r.Mode != usecase.NoExtra {
			row.Pairs = append(row.Pairs, newSurveyPair(r.From, r.To, r.Mode, r.Source))
		}
	}
	return saveJSON(filepath.Join(dir, fmt.Sprintf("%d.json", a)), row)
}
