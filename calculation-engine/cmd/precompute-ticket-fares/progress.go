package main

import (
	"calculation-engine/internal/ticket/graph"
	"calculation-engine/internal/ticket/usecase"
	"fmt"
	"log"
	"maps"
	"sync"
	"time"
)

// 発駅の保存を待たずに、処理中の駅対と完了した駅対を別々に報告する。
type surveyProgress struct {
	counts                    map[string]int
	mu                        sync.Mutex
	started                   time.Time
	total, origins            int
	completed, resumed, saved int
	active                    map[*usecase.FareWorker]activePair
}

type activePair struct {
	from, to     string
	since        time.Time
	initialPaths uint64
}

func newProgress(g *graph.RailwayGraph) *surveyProgress {
	n := 0
	for id := range g.NumStations() {
		if len(g.GetEdges(id)) > 0 {
			n++
		}
	}
	return &surveyProgress{counts: make(map[string]int), started: time.Now(), total: n * (n - 1), origins: n, active: make(map[*usecase.FareWorker]activePair)}
}

func (p *surveyProgress) begin(w *usecase.FareWorker, from, to string) {
	p.mu.Lock()
	p.active[w] = activePair{from, to, time.Now(), w.DFSPaths()}
	p.mu.Unlock()
}

func (p *surveyProgress) finish(w *usecase.FareWorker, source string) {
	p.mu.Lock()
	delete(p.active, w)
	p.completed++
	p.counts[source]++
	p.mu.Unlock()
}

func (p *surveyProgress) saveOrigin(resumed map[string]int) {
	p.mu.Lock()
	p.saved++
	if resumed != nil {
		for name, n := range resumed {
			p.counts[name] += n
		}
		p.resumed += p.origins - 1
	}
	p.mu.Unlock()
}

func (p *surveyProgress) status() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	elapsed := time.Since(p.started)
	done := p.completed + p.resumed
	percent := 100 * float64(done) / float64(max(1, p.total))
	msg := fmt.Sprintf("経過 %s | 駅対 %d/%d (%.3f%%、再利用 %d) | 保存済み発駅 %d/%d | 今回 %.1f駅対/秒",
		elapsed.Truncate(time.Second), done, p.total, percent, p.resumed, p.saved, p.origins, float64(p.completed)/elapsed.Seconds())
	var oldest activePair
	var paths uint64
	for worker, pair := range p.active {
		if oldest.since.IsZero() || pair.since.Before(oldest.since) {
			oldest = pair
			paths = worker.DFSPaths() - pair.initialPaths
		}
	}
	if !oldest.since.IsZero() {
		msg += fmt.Sprintf(" | 処理中の最長 %s→%s %s (DFS %d経路)", oldest.from, oldest.to, time.Since(oldest.since).Round(time.Second), paths)
	}
	return msg
}

func (p *surveyProgress) snapshot() map[string]int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return maps.Clone(p.counts)
}

func (p *surveyProgress) reportUntil(finished <-chan struct{}, summary string) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			log.Print(p.status())
			if err := saveJSON(summary, p.snapshot()); err != nil {
				log.Printf("採用件数の途中保存に失敗: %v", err)
			}
		case <-finished:
			log.Print(p.status())
			return
		}
	}
}
