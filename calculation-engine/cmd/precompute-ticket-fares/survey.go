package main

import (
	"bytes"
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/usecase"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
)

const surveyRoot = "data/precomputed/ticket-survey"

func inputHash(manual []usecase.WaypointGroup) (string, error) {
	h := sha256.New()
	// 登録表のうち手動登録だけが調査の入力。自動生成分の更新後も同じ結果を照合する。
	if err := json.NewEncoder(h).Encode(manual); err != nil {
		return "", err
	}
	for _, root := range []string{"go.mod", "cmd/precompute-ticket-fares", "internal/domain", "internal/graphdata", "internal/ticket"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			name := filepath.ToSlash(path)
			if d.IsDir() || name == waypointPath || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			if ext := filepath.Ext(path); ext != ".go" && ext != ".json" && ext != ".mod" {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(h, "%s\x00%x\n", name, sha256.Sum256(data))
			return err
		})
		if err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// 過去の調査結果では同額の別経路も記録しているため、中間ファイルだけ区分を保持する。
type surveyPair struct {
	From string              `json:"from"`
	To   string              `json:"to"`
	Mode usecase.ExtraSearch `json:"mode"`
	Via  string              `json:"via,omitempty"`
}

func newSurveyPair(from, to string, mode usecase.ExtraSearch, source string) surveyPair {
	p := surveyPair{From: from, To: to, Mode: mode}
	if mode == usecase.LowerVia {
		p.Via = source
	}
	return p
}

type surveyRow struct {
	Counts map[string]int
	Origin string
	Fares  []int32
	Pairs  []surveyPair
}

func saveJSON(path string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return writeJSON(path, data)
}

// 登録表はグループごとに差分を確認できるように1行ずつ出力する。
func saveGroups(groups []usecase.WaypointGroup) error {
	if len(groups) == 0 {
		return writeJSON(waypointPath, []byte("[]"))
	}
	rows := make([][]byte, len(groups))
	for i, group := range groups {
		row, err := json.Marshal(group)
		if err != nil {
			return err
		}
		rows[i] = row
	}
	data := append([]byte("[\n  "), bytes.Join(rows, []byte(",\n  "))...)
	return writeJSON(waypointPath, append(data, '\n', ']'))
}

func writeJSON(path string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".survey-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			if removeErr := os.Remove(tmp.Name()); removeErr != nil {
				log.Printf("一時ファイルの削除に失敗しました: %v", removeErr)
			}
		}
	}()
	_, err = tmp.Write(append(data, '\n'))
	if closeErr := tmp.Close(); err != nil {
		return err
	} else if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

func readRow(dir string, a int) (surveyRow, error) {
	var row surveyRow
	data, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%d.json", a)))
	if err != nil {
		return row, err
	}
	err = json.Unmarshal(data, &row)
	return row, err
}

func surveyRowFor(g *graph.RailwayGraph, w *usecase.FareWorker, a int, dir string, progress *surveyProgress) (surveyRow, error) {
	row, err := readRow(dir, a)
	if err == nil && row.Counts != nil && row.Origin == g.GetName(a) && len(row.Fares) == g.NumStations() {
		if len(g.GetEdges(a)) > 0 {
			progress.saveOrigin(row.Counts)
		}
		return row, nil
	}
	if err != nil && !os.IsNotExist(err) {
		return row, err
	}
	row = surveyRow{Counts: make(map[string]int), Origin: g.GetName(a), Fares: make([]int32, g.NumStations())}
	for b := range row.Fares {
		row.Fares[b] = math.MaxInt32
		if a == b || len(g.GetEdges(a)) == 0 || len(g.GetEdges(b)) == 0 {
			continue
		}
		progress.begin(w, row.Origin, g.GetName(b))
		mode, amount, source := w.SurveyWithSource(a, b)
		if amount == math.MaxInt {
			source = "運賃なし"
		}
		row.Counts[source]++
		progress.finish(w, source)
		if amount == math.MaxInt {
			continue
		}
		row.Fares[b] = int32(amount)
		if mode != usecase.NoExtra {
			row.Pairs = append(row.Pairs, newSurveyPair(row.Origin, g.GetName(b), mode, source))
		}
	}
	err = saveJSON(filepath.Join(dir, fmt.Sprintf("%d.json", a)), row)
	if err == nil && len(g.GetEdges(a)) > 0 {
		progress.saveOrigin(nil)
	}
	return row, err
}

// 再開時も保存済みのDFSの最安額を現在の経由駅で再現できるか確認する。
func checkDFSFares(g *graph.RailwayGraph, w *usecase.FareWorker, a int, row surveyRow) int {
	missed := 0
	for _, p := range row.Pairs {
		if p.Mode != usecase.LowerFare {
			continue
		}
		b, ok := g.GetID(p.To)
		if !ok {
			log.Printf("調査結果の駅が見つかりません: %s", p.To)
			missed++
			continue
		}
		if fare, found := w.Fare(a, b); !found || fare > int(row.Fares[b]) {
			log.Printf("経由駅の追加が必要です: %s→%s、DFS %d円", p.From, p.To, row.Fares[b])
			missed++
		}
	}
	return missed
}

func surveyAt(g *graph.RailwayGraph, batch *usecase.FareBatch, hash string) error {
	dir := filepath.Join(surveyRoot, hash)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	n := g.NumStations()
	parts := make([][]surveyPair, n)
	var missed atomic.Int64
	progress := newProgress(g)
	log.Printf("調査開始: 発駅 %d、全 %d 駅対（方向別）、%d並列、10秒ごとに進捗を表示", progress.origins, progress.total, runtime.GOMAXPROCS(0))
	var next atomic.Int64
	var wg sync.WaitGroup
	var firstErr error
	var fail sync.Once
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			worker := batch.Worker()
			for {
				a := int(next.Add(1)) - 1
				if a >= n {
					return
				}
				row, e := surveyRowFor(g, worker, a, dir, progress)
				if e != nil {
					fail.Do(func() { firstErr = e; next.Store(int64(n)) })
					return
				}
				missed.Add(int64(checkDFSFares(g, worker, a, row)))
				parts[a] = row.Pairs
			}
		})
	}
	finished := make(chan struct{})
	go func() { wg.Wait(); close(finished) }()
	summary := filepath.Join(dir, "candidate-counts.json")
	log.Printf("最安候補の採用件数（方向別、同額は先着順）: %s", summary)
	progress.reportUntil(finished, summary)
	counts := progress.snapshot()
	if err := saveJSON(summary, counts); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		log.Printf("採用 %s: %d駅対", name, counts[name])
	}
	if firstErr != nil {
		return firstErr
	}
	manual, err := checkRegistry(g)
	if err != nil {
		return err
	}
	current, err := inputHash(manual)
	if err != nil {
		return err
	}
	if hash != current {
		return fmt.Errorf("調査中に入力が変わりました。再実行してください")
	}
	if missed.Load() > 0 {
		return fmt.Errorf("DFSで安くなった%d駅対の経由駅を登録して再実行してください", missed.Load())
	}
	var via []surveyPair
	for _, row := range parts {
		for _, p := range row {
			if p.Mode == usecase.LowerVia {
				via = append(via, p)
			}
		}
	}
	groups, err := buildWaypointGroups(via)
	if err != nil {
		return err
	}
	log.Printf("経由駅で値下がり %d 駅対、自動生成 %d グループ、手動登録 %d グループ", len(via), len(groups), len(manual))
	return saveGroups(append(groups, manual...))
}

// ローカルの調査結果がある場合は、出力前に全駅対の金額を照合する。
// デプロイ環境には調査の中間ファイルを持ち込まない。
func verifyLocalSurvey(fares []int32, n int, manual []usecase.WaypointGroup) error {
	if _, err := os.Stat(surveyRoot); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	hash, err := inputHash(manual)
	if err != nil {
		return err
	}
	dir := filepath.Join(surveyRoot, hash)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	for a := range n {
		row, err := readRow(dir, a)
		if err != nil {
			return err
		}
		if !slices.Equal(row.Fares, fares[a*n:(a+1)*n]) {
			return fmt.Errorf("%s発の運賃表が調査結果と一致しません", row.Origin)
		}
	}
	return nil
}
