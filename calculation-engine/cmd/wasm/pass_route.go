//go:build js && wasm

package main

import (
	"errors"
	"syscall/js"
	"time"

	passusecase "calculation-engine/internal/pass/usecase"
	"calculation-engine/internal/split"
)

// calculateRoutePass は、運賃計算と経路指定分割で定期券の補正・運賃評価を共用します。
func calculateRoutePass(this js.Value, args []js.Value) interface{} {
	start := time.Now()
	if !passGraphInitialized {
		return wasmError(errors.New("定期券グラフが初期化されていません"))
	}
	var req passRouteRequest
	if err := decodeRequest(args, &req); err != nil {
		return wasmError(err)
	}
	calc := passBaseAmountCalc
	if req.IsIc {
		calc = passIcAmountCalc
	} else if normalizeFareEdition(req.FareEdition) == "2028" {
		calc = passBaseAmountCalc2028
	}
	// 経由表示は従来のpassWasmGraphと同じ全路線のグラフを使う。
	calculator := passusecase.NewRoutePassCalculator(passBaseGraph, calc, bypassRules, wholeSectionRules)
	path, err := calculator.ResolvePath(req.StationNames)
	if err != nil {
		return wasmError(err)
	}
	result, err := calculator.CalculateWithDistances(path, req.Months, req.CalculationMode)
	if err != nil {
		return wasmError(err)
	}
	return timedResponse(result, start)
}

func calculateRouteSplitPass(this js.Value, args []js.Value) interface{} {
	start := time.Now()
	if !passGraphInitialized {
		return wasmError(errors.New("定期券グラフが初期化されていません"))
	}
	var req struct {
		passRouteRequest
		split.RouteSplitOptions
		CandidatesOnly bool `json:"candidatesOnly"`
	}
	if err := decodeRequest(args, &req); err != nil {
		return wasmError(err)
	}
	calculator := passusecase.NewRoutePassCalculator(passBaseGraph, passBaseAmountCalc, bypassRules, wholeSectionRules)
	if req.CandidatesOnly {
		names, err := calculator.SplitCandidateDetails(req.StationNames, req.CalculationMode)
		if err != nil {
			return wasmError(err)
		}
		return jsonResponse(names)
	}
	if len(args) > 1 && args[1].Type() == js.TypeFunction {
		callback := args[1]
		req.Progress = func(progress split.Progress) {
			callback.Invoke(progress.Phase, progress.Completed, progress.Total)
		}
	}
	result, err := calculator.Split(req.StationNames, req.Months, req.CalculationMode, req.RouteSplitOptions)
	if err != nil {
		return wasmError(err)
	}
	return timedResponse(result, start)
}
