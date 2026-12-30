//go:build js && wasm

package main

import (
	"errors"
	"fmt"
	"slices"
	"syscall/js"

	"calculation-engine/internal/domain"
	ticketusecase "calculation-engine/internal/ticket/usecase"
)

// ticketSplitPresentation は近郊区間内の計算済み結果をそのまま印字に使います。
func ticketSplitPresentation(seg ticketusecase.SplitSegment) ([]int, *ticketusecase.CalculationResult, []string) {
	if ticketusecase.IsSuburbanAreaComplete(seg.SourcePath, ticketFullGraph) {
		return seg.Path, seg.Result, ticketusecase.GetAutomaticFareViaForResult(ticketFullGraph, seg.Path, seg.Result.FinalPath)
	}
	// 評価済みの券面に再度補正をかけると事前計算と異なる運賃になり得る。
	return seg.Path, seg.Result, ticketusecase.GetSplitViaForResult(ticketFullGraph, seg.SourcePath, seg.Path)
}

type ticketSplitSegmentResponse struct {
	Path           []string                         `json:"path"`
	Via            []string                         `json:"via"`
	TotalAmount    int                              `json:"totalAmount"`
	Result         *ticketusecase.CalculationResult `json:"result"`
	TotalEigyoKilo domain.DeciKilo                  `json:"totalEigyoKilo"`
	Start          string                           `json:"start"`
	End            string                           `json:"end"`
}

type ticketSplitResultResponse struct {
	TotalAmount int                          `json:"totalAmount"`
	Segments    []ticketSplitSegmentResponse `json:"segments"`
}

type ticketSplitClientResponse struct {
	Replace     bool                        `json:"replace,omitempty"`
	Provisional bool                        `json:"provisional,omitempty"`
	Normal      ticketSplitResultResponse   `json:"normal"`
	Results     []ticketSplitResultResponse `json:"results"`
}

func unsplitTicketResponse(fare ticketusecase.RouteTicketFare, result *ticketusecase.CalculationResult, start, end int) ticketSplitResultResponse {
	pathNames := make([]string, len(result.FinalPath))
	for i, id := range result.FinalPath {
		pathNames[i] = ticketFullGraph.GetName(id)
	}
	return ticketSplitResultResponse{
		TotalAmount: fare.Fare,
		Segments: []ticketSplitSegmentResponse{{
			Path:   pathNames,
			Via:    fare.PrintedViaLines,
			Result: result, TotalAmount: result.TotalAmount(),
			TotalEigyoKilo: result.TotalEigyoKilo,
			Start:          ticketFullGraph.GetName(start),
			End:            ticketFullGraph.GetName(end),
		}},
	}
}

func calculateUnsplitTicket(search *ticketusecase.SearchOptimalSplit, start, end int) (ticketusecase.RouteTicketFare, *ticketusecase.CalculationResult, error) {
	calculator := ticketusecase.NewRouteTicketCalculator(ticketFullGraph, ticketCorrector, ticketSegmentEvaluator, ticketRouteExtensions, ticketZoneRegistry)
	return search.CalculateUnsplitFare(start, end, calculator)
}

func reconstructAndCalculateTicket(this js.Value, args []js.Value) interface{} {
	if !ticketGraphInitialized {
		return wasmError(errors.New("乗車券グラフが初期化されていません"))
	}
	var req reconstructionRequest
	if err := decodeRequest(args, &req); err != nil {
		return wasmError(err)
	}
	paths := req.SplitPaths
	if len(paths) == 0 || len(paths[0]) < 2 {
		return wasmError(domain.ErrInvalidPath)
	}
	first := paths[0]
	search := ticketusecase.NewSearchOptimalSplit(ticketSearchGraph, ticketSegmentEvaluator, ticketZoneRegistry)
	var out *ticketOutput
	for _, names := range paths {
		if len(names) < 2 || names[0] != first[0] || names[len(names)-1] != first[len(first)-1] {
			return wasmError(errors.New("各経路の発着駅を揃えてください"))
		}
		ids := make([]int, len(names))
		for i, name := range names {
			id, ok := ticketFullGraph.GetID(name)
			if !ok {
				return wasmError(fmt.Errorf("駅が見つかりません: %s", name))
			}
			ids[i] = id
		}
		if out == nil {
			a, b := ids[0], ids[len(ids)-1]
			fare, res, err := calculateUnsplitTicket(search, a, b)
			if err != nil {
				return automaticSplitError(err)
			}
			out = newTicketOutput(search, unsplitTicketResponse(fare, res, a, b), resultCallback(args, 1))
		}
		out.send(ids, false, false)
		if out.err != nil {
			break
		}
	}
	return out.finish()
}

// 検索中と確定後で、同じ駅対の券面と同額経路を使い回す。
type ticketOutput struct {
	search  *ticketusecase.SearchOptimalSplit
	normal  ticketSplitResultResponse
	cache   map[[2]int][]ticketSplitSegmentResponse
	emit    func(any)
	results []ticketSplitResultResponse
	err     error
}

func newTicketOutput(search *ticketusecase.SearchOptimalSplit, normal ticketSplitResultResponse, emit func(any)) *ticketOutput {
	return &ticketOutput{search: search, normal: normal, cache: make(map[[2]int][]ticketSplitSegmentResponse), emit: emit}
}

func (o *ticketOutput) segments(a, b int) ([]ticketSplitSegmentResponse, error) {
	key := [2]int{a, b}
	if cached, ok := o.cache[key]; ok {
		return cached, nil
	}
	candidates, err := o.search.GetCheapestUnsplitSegments(a, b)
	if err != nil {
		return nil, err
	}
	result := make([]ticketSplitSegmentResponse, 0, len(candidates))
	for _, seg := range candidates {
		path, calculated, via := ticketSplitPresentation(seg)
		names := make([]string, len(path))
		for i, id := range path {
			names[i] = ticketFullGraph.GetName(id)
		}
		result = append(result, ticketSplitSegmentResponse{
			Path: names, Via: via, Result: calculated, TotalAmount: calculated.TotalAmount(), TotalEigyoKilo: calculated.TotalEigyoKilo,
			Start: ticketFullGraph.GetName(a), End: ticketFullGraph.GetName(b),
		})
	}
	o.cache[key] = result
	return result, nil
}

func (o *ticketOutput) send(ids []int, provisional, replace bool) {
	if o.err != nil {
		return
	}
	choices := make([][]ticketSplitSegmentResponse, len(ids)-1)
	for i := range choices {
		choices[i], o.err = o.segments(ids[i], ids[i+1])
		if o.err != nil {
			return
		}
	}
	visitCombinations(choices, func(combo []ticketSplitSegmentResponse) {
		plan := ticketSplitResultResponse{Segments: combo}
		for _, seg := range combo {
			plan.TotalAmount += seg.TotalAmount
		}
		if o.emit == nil {
			// visitCombinations はコールバックのたびに同じ配列を書き換える。
			plan.Segments = slices.Clone(combo)
			o.results = append(o.results, plan)
			return
		}
		o.emit(ticketSplitClientResponse{Normal: o.normal, Results: []ticketSplitResultResponse{plan}, Provisional: provisional, Replace: replace})
		replace = false
	})
}

func (o *ticketOutput) finish() interface{} {
	if o.err != nil {
		return automaticSplitError(o.err)
	}
	if o.emit != nil {
		return jsonResponse(map[string]bool{"streamed": true})
	}
	return jsonResponse(ticketSplitClientResponse{Normal: o.normal, Results: o.results})
}

func calculateOptimalSplitTicket(this js.Value, args []js.Value) interface{} {
	if !ticketGraphInitialized {
		return wasmError(errors.New("乗車券グラフが初期化されていません"))
	}
	var req automaticRequest
	if err := decodeRequest(args, &req); err != nil {
		return wasmError(err)
	}
	startID, endID, maxSections, lockedStations, err := req.resolve(ticketFullGraph, false)
	if err != nil {
		return wasmError(err)
	}
	search := ticketusecase.NewSearchOptimalSplit(ticketSearchGraph, ticketSegmentEvaluator, ticketZoneRegistry)
	search.EnableFareBounds()
	normalFare, normalFareResult, err := calculateUnsplitTicket(search, startID, endID)
	if err != nil {
		return automaticSplitError(err)
	}
	out := newTicketOutput(search, unsplitTicketResponse(normalFare, normalFareResult, startID, endID), resultCallback(args, 1))
	var progress func([]int, bool)
	if out.emit != nil {
		progress = func(path []int, replace bool) { out.send(path, true, replace) }
	}
	// 未送信の暫定案も含めて確定集合を先頭から送り直す。
	first := true
	_, err = search.ExecuteWithProgress(startID, endID, maxSections, lockedStations, progress, func(path []int) {
		out.send(path, false, first)
		first = false
	})
	if err != nil {
		return automaticSplitError(err)
	}
	return out.finish()
}
