//go:build js && wasm

package main

import (
	"encoding/json"
	"errors"
	"syscall/js"
	"time"
)

type passRouteRequest struct {
	StationNames    []string `json:"stationNames"`
	Months          int      `json:"months"`
	IsIc            bool     `json:"isIc"`
	CalculationMode string   `json:"calculationMode"`
	FareEdition     string   `json:"fareEdition"`
}

type reconstructionRequest struct {
	SplitPaths [][]string `json:"splitPaths"`
	Months     int        `json:"months"`
	IsIc       bool       `json:"isIc"`
}

type automaticRequest struct {
	From            string   `json:"from"`
	To              string   `json:"to"`
	Months          int      `json:"months"`
	IsIc            bool     `json:"isIc"`
	MaxSplits       int      `json:"maxSplits"`
	NoSplitStations []string `json:"noSplitStations"`
}

func (req automaticRequest) resolve(g interface{ GetID(string) (int, bool) }, ic bool) (start, end, maxSections int, locked []int, err error) {
	if ic {
		maxSections = 2
	} else if req.MaxSplits < 0 || req.MaxSplits > 10 {
		return 0, 0, 0, nil, errors.New("maxSplitsは0以上10以下で指定してください")
	} else if req.MaxSplits > 0 {
		maxSections = req.MaxSplits + 1
	}
	start, okStart := g.GetID(req.From)
	end, okEnd := g.GetID(req.To)
	if !okStart || !okEnd {
		return 0, 0, 0, nil, errors.New("存在しない駅名が含まれています")
	}
	if start == end {
		return 0, 0, 0, nil, errors.New("乗車駅と降車駅が同じです")
	}
	seen := map[int]bool{}
	for _, name := range req.NoSplitStations {
		id, ok := g.GetID(name)
		if !ok {
			return 0, 0, 0, nil, errors.New("存在しない分割禁止駅名が含まれています")
		}
		if !seen[id] {
			locked = append(locked, id)
			seen[id] = true
		}
	}
	return start, end, maxSections, locked, nil
}

func decodeRequest(args []js.Value, req any) error {
	if len(args) < 1 {
		return errors.New("リクエストが不正です")
	}
	return json.Unmarshal([]byte(args[0].String()), req)
}

func jsonResponse(value any) any {
	data, err := json.Marshal(value)
	if err != nil {
		return wasmError(err)
	}
	return js.ValueOf(string(data))
}

func timedResponse(value any, start time.Time) any {
	return jsonResponse(struct {
		Data any     `json:"data"`
		Time float64 `json:"time"`
	}{value, float64(time.Since(start).Microseconds()) / 1000})
}
