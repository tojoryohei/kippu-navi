package fareio

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"

	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	"calculation-engine/internal/pass/fare"
	"calculation-engine/internal/pass/graph"
)

//go:embed data/east-trunk-fares.json
var eastTrunkFaresJSON []byte

//go:embed data/east-local-fares.json
var eastLocalFaresJSON []byte

//go:embed data/hokkaido-trunk-fares.json
var hokkaidoTrunkFaresJSON []byte

//go:embed data/hokkaido-local-fares.json
var hokkaidoLocalFaresJSON []byte

//go:embed data/kyushu-fares.json
var kyushuFaresJSON []byte

//go:embed data/shikoku-fares.json
var shikokuFaresJSON []byte

//go:embed data/standard-trunk-fares.json
var standardTrunkFaresJSON []byte

//go:embed data/standard-local-fares.json
var standardLocalFaresJSON []byte

//go:embed data/train-specific-section-fares.json
var trainSpecificSectionFaresJSON []byte

//go:embed data/specific-fares.json
var specificFaresJSON []byte

//go:embed data/adjusted-fares.json
var adjustedFaresJSON []byte

func loadFareTable(data []byte) ([101]passdomain.PassPrice, error) {
	var table [101]passdomain.PassPrice
	var slice []passdomain.PassPrice

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&slice); err != nil {
		return table, err
	}

	if _, err := decoder.Token(); err != io.EOF {
		return table, fmt.Errorf("JSONデータの末尾に予期せぬデータが含まれています")
	}

	if len(slice) != 101 {
		return table, fmt.Errorf("運賃テーブルの要素数が不正です（期待値: 101, 実際: %d）", len(slice))
	}

	copy(table[:], slice)
	return table, nil
}

// Calculators は初期化済みの各種計算機を保持します。
type Calculators struct {
	Registry      *fare.Registry
	TrainSpecific *fare.TrainSpecificSectionCalculator
	SpecificRoute *fare.PathMatcher
	AdjustedRoute *fare.PathMatcher
}

// NewCalculatorsWithOptions は JSON データをデコードし、全ての運賃計算機を初期化して返します。
// ignoreMissing が true の場合、特定運賃等の ID 解決エラーを無視してスキップします（モックテスト用）。
func NewCalculatorsWithOptions(g graph.Graph, ignoreMissing bool) (*Calculators, error) {
	return initRegistryWithOptions(g, ignoreMissing)
}

func initRegistryWithOptions(g graph.Graph, ignoreMissing bool) (*Calculators, error) {
	eastTrunk, err := loadFareTable(eastTrunkFaresJSON)
	if err != nil {
		return nil, fmt.Errorf("eastTrunkFaresの読み込みに失敗: %w", err)
	}
	eastLocal, err := loadFareTable(eastLocalFaresJSON)
	if err != nil {
		return nil, fmt.Errorf("eastLocalFaresの読み込みに失敗: %w", err)
	}

	hokkaidoTrunk, err := loadFareTable(hokkaidoTrunkFaresJSON)
	if err != nil {
		return nil, fmt.Errorf("hokkaidoTrunkFaresの読み込みに失敗: %w", err)
	}
	hokkaidoLocal, err := loadFareTable(hokkaidoLocalFaresJSON)
	if err != nil {
		return nil, fmt.Errorf("hokkaidoLocalFaresの読み込みに失敗: %w", err)
	}

	kyushu, err := loadFareTable(kyushuFaresJSON)
	if err != nil {
		return nil, fmt.Errorf("kyushuFaresの読み込みに失敗: %w", err)
	}

	shikoku, err := loadFareTable(shikokuFaresJSON)
	if err != nil {
		return nil, fmt.Errorf("shikokuFaresの読み込みに失敗: %w", err)
	}

	standardTrunk, err := loadFareTable(standardTrunkFaresJSON)
	if err != nil {
		return nil, fmt.Errorf("standardTrunkFaresの読み込みに失敗: %w", err)
	}
	standardLocal, err := loadFareTable(standardLocalFaresJSON)
	if err != nil {
		return nil, fmt.Errorf("standardLocalFaresの読み込みに失敗: %w", err)
	}

	trainSpecific, err := loadFareTable(trainSpecificSectionFaresJSON)
	if err != nil {
		return nil, fmt.Errorf("trainSpecificSectionFaresの読み込みに失敗: %w", err)
	}

	reg := fare.NewRegistry()
	reg.Register(domain.JREast, fare.NewEastCalculator(eastTrunk, eastLocal))
	reg.Register(domain.JRHokkaido, fare.NewHokkaidoCalculator(hokkaidoTrunk, hokkaidoLocal))
	reg.Register(domain.JRKyushu, fare.NewKyushuCalculator(kyushu))
	reg.Register(domain.JRShikoku, fare.NewShikokuCalculator(shikoku))
	reg.Register(domain.JRCentral, fare.NewStandardCalculator(standardTrunk, standardLocal))
	reg.Register(domain.JRWest, fare.NewStandardCalculator(standardTrunk, standardLocal))

	trainSpecificCalc := fare.NewTrainSpecificSectionCalculator(trainSpecific)

	// 特定運賃区間
	specificFares, err := loadPathAndFares(specificFaresJSON, "特定運賃区間")
	if err != nil {
		return nil, fmt.Errorf("特定運賃区間の読み込みに失敗: %w", err)
	}
	specificSectionMatcher := fare.NewPathMatcher()
	if err := specificSectionMatcher.LoadFromDomainWithOptions(specificFares, g, ignoreMissing); err != nil {
		return nil, fmt.Errorf("特定運賃区間マッチャーの構築に失敗: %w", err)
	}

	// 調整運賃区間
	adjustedFares, err := loadPathAndFares(adjustedFaresJSON, "調整運賃区間")
	if err != nil {
		return nil, fmt.Errorf("調整運賃区間の読み込みに失敗: %w", err)
	}
	adjustedFareMatcher := fare.NewPathMatcher()
	if err := adjustedFareMatcher.LoadFromDomainWithOptions(adjustedFares, g, ignoreMissing); err != nil {
		return nil, fmt.Errorf("調整運賃区間マッチャーの構築に失敗: %w", err)
	}

	return &Calculators{
		Registry:      reg,
		TrainSpecific: trainSpecificCalc,
		SpecificRoute: specificSectionMatcher,
		AdjustedRoute: adjustedFareMatcher,
	}, nil
}

// NewCalculators はJSONデータをデコードし、全ての運賃計算機を初期化して返します。
func NewCalculators(g graph.Graph) (*Calculators, error) {
	return NewCalculatorsWithOptions(g, false)
}
