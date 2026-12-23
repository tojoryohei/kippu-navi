package fare

import (
	ticketdomain "calculation-engine/internal/ticket/domain"
	"fmt"
)

// New2028TrainSpecificSectionCalculator は2028年版の電車特定区間運賃を返す計算器です。
func New2028TrainSpecificSectionCalculator() *TrainSpecificSectionCalculator {
	return &TrainSpecificSectionCalculator{edition2028: true}
}

// calculateTrainSpecificSectionFare2028 は2028年版の電車特定区間運賃を計算します。
// 加算運賃を含まない基本運賃です。
func calculateTrainSpecificSectionFare2028(params ticketdomain.TicketFareParams) (int, error) {
	targetKm, err := params.GiseiKilo.ToCeiledKm()
	if err != nil {
		return 0, fmt.Errorf("CalculateTrainSpecificFare: %w", err)
	}

	if targetKm == 0 {
		return 0, nil
	}

	if targetKm <= 15 {
		if targetKm <= 3 {
			return 170, nil
		}
		if targetKm <= 6 {
			return 200, nil
		}
		if targetKm <= 10 {
			return 220, nil
		}
		return 260, nil
	}

	splitKilo, err := calculateSplitKiloOfTrunk(targetKm)
	if err != nil {
		return 0, err
	}

	if targetKm <= 100 {
		return round1000(ceil1000(1707*splitKilo)*11/10) / 100, nil
	}
	if targetKm <= 300 {
		return round1000(round10000(1707*splitKilo)*11/10) / 100, nil
	}
	if targetKm <= 600 {
		return round1000(round10000(1707*300+1387*(splitKilo-300))*11/10) / 100, nil
	}
	return round1000(round10000(1707*300+1387*300+1387*(splitKilo-600))*11/10) / 100, nil
}
