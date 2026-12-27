package main

import (
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/usecase"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type comparison struct {
	checked, lower, missedLower, missed, cheaper int
	differences                                  [][]string
}

// 旧調査の保存済み行だけを読む。DFSや経由駅グループによる補完は行わない。
func compareRow(g *graph.RailwayGraph, a int, row surveyRow, base func(int, int) int) (comparison, error) {
	var result comparison
	if a < 0 || a >= g.NumStations() || row.Origin != g.GetName(a) || len(row.Fares) != g.NumStations() {
		return result, fmt.Errorf("駅IDまたは駅数が異なります: %d (%s)", a, row.Origin)
	}
	lower := make(map[int]bool)
	for _, p := range row.Pairs {
		b, ok := g.GetID(p.To)
		if !ok || p.From != row.Origin {
			return result, fmt.Errorf("旧調査の駅対が不正です: %v", p)
		}
		if p.Mode == usecase.LowerFare || p.Mode == usecase.LowerVia || p.Mode == usecase.LowerManual {
			lower[b] = true
		}
	}
	for b, old := range row.Fares {
		if a == b || old <= 0 || old == math.MaxInt32 {
			continue
		}
		result.checked++
		if lower[b] {
			result.lower++
		}
		now := base(a, b)
		if now == int(old) {
			continue
		}
		if now > int(old) {
			result.missed++
			if lower[b] {
				result.missedLower++
			}
		} else {
			result.cheaper++
		}
		amount := strconv.Itoa(now)
		if now == math.MaxInt {
			amount = "計算不可"
		}
		result.differences = append(result.differences, []string{row.Origin, g.GetName(b), strconv.Itoa(int(old)), amount, strconv.FormatBool(lower[b])})
	}
	return result, nil
}

func compareSaved(g *graph.RailwayGraph, batch *usecase.FareBatch, dir string, out io.Writer) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var ids []int
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSuffix(entry.Name(), ".json"))
		if err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return fmt.Errorf("保存済みの調査結果がありません: %s", dir)
	}
	slices.Sort(ids)
	log.Printf("保存済みの%d発駅を比較します（DFSなし）", len(ids))
	report := csv.NewWriter(out)
	if err := report.Write([]string{"発駅", "着駅", "旧調査最安額", "新基本候補額", "旧値下がり対象"}); err != nil {
		return err
	}
	var total comparison
	// 発駅を並列処理し、差分は発駅ID順に出力する。
	workers := runtime.GOMAXPROCS(0)
	for start := 0; start < len(ids); start += workers {
		block := ids[start:min(start+workers, len(ids))]
		rows := make([]comparison, len(block))
		errors := make([]error, len(block))
		var wg sync.WaitGroup
		for i, a := range block {
			wg.Go(func() {
				row, err := readRow(dir, a)
				if err != nil {
					errors[i] = err
					return
				}
				rows[i], errors[i] = compareRow(g, a, row, batch.Worker().BaseFare)
			})
		}
		wg.Wait()
		for i, r := range rows {
			if errors[i] != nil {
				return errors[i]
			}
			total.checked += r.checked
			total.lower += r.lower
			total.missedLower += r.missedLower
			total.missed += r.missed
			total.cheaper += r.cheaper
			if err := report.WriteAll(r.differences); err != nil {
				return err
			}
		}
		log.Printf("比較済み %d/%d 発駅 | %d駅対 | 旧値下がり %d件のうち未達 %d件 | 全体の未達 %d件、改善 %d件", start+len(block), len(ids), total.checked, total.lower, total.missedLower, total.missed, total.cheaper)
	}
	return nil
}
