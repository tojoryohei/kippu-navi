package fareio

import (
	_ "embed"
	"fmt"

	"calculation-engine/internal/domain"
	"calculation-engine/internal/pass/fare"
	"calculation-engine/internal/pass/graph"
)

//go:embed data/standard-trunk-fares-2028.json
var standardTrunkFares2028JSON []byte

//go:embed data/standard-local-fares-2028.json
var standardLocalFares2028JSON []byte

//go:embed data/train-specific-section-fares-2028.json
var trainSpecificSectionFares2028JSON []byte

//go:embed data/specific-fares-2028.json
var specificFares2028JSON []byte

// New2028Calculators は2028年版のJR西日本運賃表を使って運賃計算機を初期化します。
func New2028Calculators(g graph.Graph) (*Calculators, error) {
	return New2028CalculatorsWithOptions(g, false)
}

// New2028CalculatorsWithOptions は2028年版の運賃計算機を初期化します。
func New2028CalculatorsWithOptions(g graph.Graph, ignoreMissing bool) (*Calculators, error) {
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
	westTrunk, err := loadFareTable(standardTrunkFares2028JSON)
	if err != nil {
		return nil, fmt.Errorf("westTrunkFaresの読み込みに失敗: %w", err)
	}
	westLocal, err := loadFareTable(standardLocalFares2028JSON)
	if err != nil {
		return nil, fmt.Errorf("westLocalFaresの読み込みに失敗: %w", err)
	}

	trainSpecific, err := loadFareTable(trainSpecificSectionFares2028JSON)
	if err != nil {
		return nil, fmt.Errorf("trainSpecificSectionFaresの読み込みに失敗: %w", err)
	}

	reg := fare.NewRegistry()
	reg.Register(domain.JREast, fare.NewEastCalculator(eastTrunk, eastLocal))
	reg.Register(domain.JRHokkaido, fare.NewHokkaidoCalculator(hokkaidoTrunk, hokkaidoLocal))
	reg.Register(domain.JRKyushu, fare.NewKyushuCalculator(kyushu))
	reg.Register(domain.JRShikoku, fare.NewShikokuCalculator(shikoku))
	reg.Register(domain.JRCentral, fare.NewStandardCalculator(standardTrunk, standardLocal))
	reg.Register(domain.JRWest, fare.NewStandardCalculator(westTrunk, westLocal))
	reg.SetWestUsesStandardFare(false)

	trainSpecificCalc := fare.NewTrainSpecificSectionCalculator(trainSpecific)

	specificFares, err := loadPathAndFares(specificFares2028JSON, "特定運賃区間")
	if err != nil {
		return nil, fmt.Errorf("特定運賃区間の読み込みに失敗: %w", err)
	}
	specificSectionMatcher := fare.NewPathMatcher()
	if err := specificSectionMatcher.LoadFromDomainWithOptions(specificFares, g, ignoreMissing); err != nil {
		return nil, fmt.Errorf("特定運賃区間マッチャーの構築に失敗: %w", err)
	}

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
