package fare

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"fmt"
)

// CalculateWest2028Fare は、西日本旅客鉄道会社（JR西日本）の2028年版普通運賃計算ロジックです。
func CalculateWest2028Fare(params ticketdomain.TicketFareParams) (int, error) {
	var targetKm int
	var err error

	switch params.LineType {
	case domain.LineTypeTrunkOnly:
		targetKm, err = params.EigyoKilo.ToCeiledKm()
		if err != nil {
			return 0, fmt.Errorf("CalculateWest2028Fare: %w", err)
		}

		if targetKm == 0 {
			return 0, nil
		}

		if targetKm <= 15 {
			if targetKm <= 3 {
				return 180, nil
			}
			if targetKm <= 6 {
				return 220, nil
			}
			if targetKm <= 10 {
				return 230, nil
			}
			return 270, nil
		}

		if 141 <= targetKm && targetKm <= 160 {
			return 2860, nil
		}
		if 381 <= targetKm && targetKm <= 400 {
			return 7260, nil
		}

		splitKilo, err := calculateSplitKiloOfTrunk(targetKm)
		if err != nil {
			return 0, err
		}

		if targetKm <= 100 {
			return round1000(ceil1000(1784*splitKilo)*11/10) / 100, nil
		}
		if targetKm <= 300 {
			return round1000(round10000(1784*splitKilo)*11/10) / 100, nil
		}
		if targetKm <= 600 {
			return round1000(round10000(1784*300+1449*(splitKilo-300))*11/10) / 100, nil
		}
		return round1000(round10000(1784*300+1449*300+869*(splitKilo-600))*11/10) / 100, nil

	case domain.LineTypeLocalOnly:
		targetKm, err = params.EigyoKilo.ToCeiledKm()
		if err != nil {
			return 0, fmt.Errorf("CalculateWest2028Fare: %w", err)
		}

		if targetKm == 0 {
			return 0, nil
		}

		if targetKm <= 15 {
			if targetKm <= 3 {
				return 180, nil
			}
			if targetKm <= 6 {
				return 220, nil
			}
			if targetKm <= 10 {
				return 240, nil
			}
			return 270, nil
		}

		if targetKm <= 20 {
			return 360, nil
		}
		if targetKm <= 23 {
			return 460, nil
		}
		if targetKm <= 28 {
			return 550, nil
		}
		if 33 <= targetKm && targetKm <= 37 {
			return 750, nil
		}
		if 42 <= targetKm && targetKm <= 46 {
			return 950, nil
		}
		if 47 <= targetKm && targetKm <= 55 {
			return 1090, nil
		}
		if 56 <= targetKm && targetKm <= 64 {
			return 1280, nil
		}
		if 65 <= targetKm && targetKm <= 73 {
			return 1470, nil
		}
		if 74 <= targetKm && targetKm <= 82 {
			return 1670, nil
		}
		if 83 <= targetKm && targetKm <= 91 {
			return 1870, nil
		}
		if 101 <= targetKm && targetKm <= 110 {
			return 2200, nil
		}
		if 129 <= targetKm && targetKm <= 146 {
			return 2860, nil
		}
		if 347 <= targetKm && targetKm <= 364 {
			return 7260, nil
		}
		if 365 <= targetKm && targetKm <= 382 {
			return 7590, nil
		}
		if 911 <= targetKm && targetKm <= 946 {
			return 14630, nil
		}
		if 983 <= targetKm && targetKm <= 1019 {
			return 15400, nil
		}

		splitKilo, err := calculateSplitKiloOfLocal(targetKm)
		if err != nil {
			return 0, err
		}

		if targetKm <= 100 {
			return round1000(ceil1000(1962*splitKilo)*11/10) / 100, nil
		}
		if targetKm <= 273 {
			return round1000(round10000(1962*splitKilo)*11/10) / 100, nil
		}
		if targetKm <= 546 {
			return round1000(round10000(1962*273+1594*(splitKilo-273))*11/10) / 100, nil
		}
		return round1000(round10000(1962*273+1594*273+956*(splitKilo-546))*11/10) / 100, nil

	case domain.LineTypeMixed:
		eigyoKm, err := params.EigyoKilo.ToCeiledKm()
		if err != nil {
			return 0, fmt.Errorf("CalculateWest2028Fare: %w", err)
		}
		if eigyoKm <= 10 {
			if eigyoKm <= 3 {
				return 180, nil
			}
			if eigyoKm <= 6 {
				return 220, nil
			}
			return 240, nil
		}

		targetKm, err = params.GiseiKilo.ToCeiledKm()
		if err != nil {
			return 0, fmt.Errorf("CalculateWest2028Fare: %w", err)
		}

		if targetKm == 0 {
			return 0, nil
		}

		if targetKm <= 15 {
			if targetKm <= 3 {
				return 180, nil
			}
			if targetKm <= 6 {
				return 220, nil
			}
			if targetKm <= 10 {
				return 230, nil
			}
			return 270, nil
		}

		if 141 <= targetKm && targetKm <= 160 {
			return 2860, nil
		}
		if 381 <= targetKm && targetKm <= 400 {
			return 7260, nil
		}

		splitKilo, err := calculateSplitKiloOfTrunk(targetKm)
		if err != nil {
			return 0, err
		}

		if targetKm <= 100 {
			return round1000(ceil1000(1784*splitKilo)*11/10) / 100, nil
		}
		if targetKm <= 300 {
			return round1000(round10000(1784*splitKilo)*11/10) / 100, nil
		}
		if targetKm <= 600 {
			return round1000(round10000(1784*300+1449*(splitKilo-300))*11/10) / 100, nil
		}
		return round1000(round10000(1784*300+1449*300+869*(splitKilo-600))*11/10) / 100, nil

	default:
		return 0, fmt.Errorf("CalculateWest2028Fare: %w", ErrInvalidLineType)
	}
}
