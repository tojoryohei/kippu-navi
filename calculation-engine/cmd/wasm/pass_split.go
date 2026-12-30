//go:build js && wasm

package main

import (
	"errors"
	"fmt"
	"slices"
	"syscall/js"

	"calculation-engine/internal/domain"
	passgraph "calculation-engine/internal/pass/graph"
	passusecase "calculation-engine/internal/pass/usecase"
)

type passSplitSegmentResponse struct {
	Path           []string                       `json:"path"`
	Via            []string                       `json:"via"`
	Result         *passusecase.CalculationResult `json:"result"`
	TotalAmount    int                            `json:"totalAmount"`
	TotalEigyoKilo domain.DeciKilo                `json:"totalEigyoKilo"`
	Start          string                         `json:"start"`
	End            string                         `json:"end"`
}

type passSplitResultResponse struct {
	TotalAmount int                        `json:"totalAmount"`
	Segments    []passSplitSegmentResponse `json:"segments"`
}

type passSplitClientResponse struct {
	Normal  passSplitResultResponse   `json:"normal"`
	Results []passSplitResultResponse `json:"results"`
}

type passOutput struct {
	graph     *passgraph.RailwayGraph
	evaluator *passusecase.PassSegmentEvaluator
	months    int
	emit      func(any)
	cache     map[[2]int][]passSplitSegmentResponse
	response  passSplitClientResponse
	err       error
}

func newPassOutput(months int, isIc bool, emit func(any)) (*passOutput, error) {
	if months != 1 && months != 3 && months != 6 {
		return nil, domain.ErrInvalidMonths
	}
	g, calc := passBaseGraph, passBaseAmountCalc
	if isIc {
		g, calc = icGraph, passIcAmountCalc
	}
	return &passOutput{graph: g, evaluator: passusecase.NewPassSegmentEvaluator(g, calc, bypassRules, wholeSectionRules), months: months, emit: emit, cache: make(map[[2]int][]passSplitSegmentResponse)}, nil
}

func (o *passOutput) segment(seg passusecase.SplitSegment) passSplitSegmentResponse {
	names := make([]string, len(seg.Path))
	for i, id := range seg.Path {
		names[i] = o.graph.GetName(id)
	}
	return passSplitSegmentResponse{
		Path: names, Via: passusecase.GetFareVia(o.graph, seg.Path), Result: seg.Result, TotalAmount: seg.Result.TotalAmount(), TotalEigyoKilo: seg.Result.TotalEigyoKilo,
		Start: o.graph.GetName(seg.StartStationID), End: o.graph.GetName(seg.EndStationID)}
}

func (o *passOutput) send(ids []int) {
	if o.err != nil {
		return
	}
	if o.response.Normal.Segments == nil {
		seg, err := o.evaluator.CalculateUnsplitFare(ids[0], ids[len(ids)-1], o.months)
		if err != nil {
			o.err = err
			return
		}
		o.response.Normal = passSplitResultResponse{TotalAmount: seg.Result.TotalAmount(), Segments: []passSplitSegmentResponse{o.segment(seg)}}
	}
	choices := make([][]passSplitSegmentResponse, len(ids)-1)
	for i := range choices {
		key := [2]int{ids[i], ids[i+1]}
		if _, ok := o.cache[key]; !ok {
			segs, err := o.evaluator.GetCheapestUnsplitSegments(key[0], key[1], o.months)
			if err != nil {
				o.err = err
				return
			}
			for _, seg := range segs {
				o.cache[key] = append(o.cache[key], o.segment(seg))
			}
		}
		choices[i] = o.cache[key]
	}
	visitCombinations(choices, func(combo []passSplitSegmentResponse) {
		plan := passSplitResultResponse{Segments: combo}
		for _, seg := range combo {
			plan.TotalAmount += seg.TotalAmount
		}
		if o.emit != nil {
			o.emit(passSplitClientResponse{Normal: o.response.Normal, Results: []passSplitResultResponse{plan}})
			return
		}
		plan.Segments = slices.Clone(combo)
		o.response.Results = append(o.response.Results, plan)
	})
}

func (o *passOutput) finish() any {
	if o.err != nil {
		return automaticSplitError(o.err)
	}
	if o.emit != nil {
		return jsonResponse(map[string]bool{"streamed": true})
	}
	return jsonResponse(o.response)
}

func reconstructAndCalculatePass(_ js.Value, args []js.Value) any {
	if !passGraphInitialized {
		return wasmError(errors.New("定期券グラフが初期化されていません"))
	}
	var req reconstructionRequest
	if err := decodeRequest(args, &req); err != nil {
		return wasmError(err)
	}
	if len(req.SplitPaths) == 0 || len(req.SplitPaths[0]) < 2 {
		return wasmError(domain.ErrInvalidPath)
	}
	out, err := newPassOutput(req.Months, req.IsIc, resultCallback(args, 1))
	if err != nil {
		return wasmError(err)
	}
	first := req.SplitPaths[0]
	for _, path := range req.SplitPaths {
		if len(path) < 2 || path[0] != first[0] || path[len(path)-1] != first[len(first)-1] {
			return wasmError(errors.New("各経路の発着駅を揃えてください"))
		}
		ids := make([]int, len(path))
		for i, name := range path {
			id, ok := out.graph.GetID(name)
			if !ok {
				return wasmError(fmt.Errorf("駅が見つかりません: %s", name))
			}
			ids[i] = id
		}
		out.send(ids)
		if out.err != nil {
			break
		}
	}
	return out.finish()
}

func calculateOptimalSplitPass(_ js.Value, args []js.Value) any {
	if !passGraphInitialized {
		return wasmError(errors.New("定期券グラフが初期化されていません"))
	}
	var req automaticRequest
	if err := decodeRequest(args, &req); err != nil {
		return wasmError(err)
	}
	out, err := newPassOutput(req.Months, req.IsIc, resultCallback(args, 1))
	if err != nil {
		return wasmError(err)
	}
	g := out.graph
	start, end, maxSections, locked, err := req.resolve(g, req.IsIc)
	if err != nil {
		return wasmError(err)
	}
	if g.GetGroupID(start) == 0 || g.GetGroupID(start) != g.GetGroupID(end) {
		return automaticSplitError(domain.ErrNoPathExists)
	}
	// IC定期券の探索には事前計算と同じ基底グラフの運賃計算器を使う。
	search := passusecase.NewOnDemandSearch(g, passBaseAmountCalc, bypassRules, maxSections)
	_, err = search.ExecuteWithOptions(start, end, req.Months, maxSections, locked, out.send)
	if err != nil {
		return automaticSplitError(err)
	}
	return out.finish()
}
