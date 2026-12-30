//go:build js && wasm

package main

import (
	"errors"
	"syscall/js"
	"time"

	"calculation-engine/internal/split"
	ticketusecase "calculation-engine/internal/ticket/usecase"
)

func calculateRouteTicket(this js.Value, args []js.Value) interface{} {
	start := time.Now()
	if !ticketGraphInitialized {
		return wasmError(errors.New("乗車券グラフが初期化されていません"))
	}
	var req ticketRouteRequest
	if err := decodeRequest(args, &req); err != nil {
		return wasmError(err)
	}
	calculator, restore := ticketCalculatorForEdition(req.FareEdition)
	defer restore()
	pathIDs, err := calculator.ResolvePath(req.ViaSteps())
	if err != nil {
		return wasmError(err)
	}
	fare, err := calculator.CalculateWithPricing(pathIDs, req.ViaSteps(), req.CalculationMode, req.TicketPricingOptions, req.SingleStationOptions)
	if err != nil {
		return wasmError(err)
	}

	return timedResponse(struct {
		ticketusecase.PricedRouteTicketFare
		TotalAmount int `json:"totalAmount"`
	}{fare, fare.Fare}, start)
}

func calculateRouteSplitTicket(this js.Value, args []js.Value) interface{} {
	start := time.Now()
	if !ticketGraphInitialized {
		return wasmError(errors.New("乗車券グラフが初期化されていません"))
	}
	var req struct {
		ticketRouteRequest
		split.RouteSplitOptions
		CandidatesOnly bool `json:"candidatesOnly"`
	}
	if err := decodeRequest(args, &req); err != nil {
		return wasmError(err)
	}
	calculator := ticketusecase.NewRouteTicketCalculator(ticketFullGraph, ticketCorrector, ticketSegmentEvaluator, ticketRouteExtensions, ticketZoneRegistry)
	if req.CandidatesOnly {
		names, err := calculator.SplitCandidateDetails(req.ViaSteps(), req.CalculationMode)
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
	result, err := calculator.SplitWithPricing(req.ViaSteps(), req.CalculationMode, req.TicketPricingOptions, req.RouteSplitOptions)
	if err != nil {
		return wasmError(err)
	}
	return timedResponse(result, start)
}
