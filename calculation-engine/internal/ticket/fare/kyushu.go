package fare

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"fmt"
)

// CalculateKyushuFare は、九州旅客鉄道会社（JR九州）向けの運賃計算ロジックです。
func CalculateKyushuFare(params ticketdomain.TicketFareParams) (int, error) {
	jrEigyoKilo, err := params.EigyoKilo.ToCeiledKm()
	if err != nil {
		return 0, fmt.Errorf("CalculateKyushuFare（営業キロ）: %w", err)
	}
	jrGiseiKilo, err := params.GiseiKilo.ToCeiledKm()
	if err != nil {
		return 0, fmt.Errorf("CalculateKyushuFare（擬制キロ）: %w", err)
	}

	if jrGiseiKilo == 0 {
		return 0, nil
	}

	// 第84条の５ 九州旅客鉄道会社線内の営業キロが10キロメートルまでの普通旅客運賃
	if jrGiseiKilo == 4 && jrEigyoKilo == 3 {
		return 210, nil
	}
	if jrGiseiKilo == 11 && jrEigyoKilo == 10 {
		return 320, nil
	}
	if jrGiseiKilo <= 3 {
		return 200, nil
	}
	if jrGiseiKilo <= 6 {
		return 240, nil
	}
	if jrGiseiKilo <= 10 {
		return 270, nil
	}

	switch params.LineType {
	case domain.LineTypeTrunkOnly:
		// 第77条の５ 九州旅客鉄道会社内の幹線内相互発着の大人普通旅客運賃
		// （1）営業キロが11キロメートルから100キロメートルまでの場合
		if jrEigyoKilo <= 15 {
			return 340, nil
		}
		if jrEigyoKilo <= 20 {
			return 450, nil
		}
		if jrEigyoKilo <= 25 {
			return 560, nil
		}
		if jrEigyoKilo <= 30 {
			return 660, nil
		}
		if jrEigyoKilo <= 35 {
			return 760, nil
		}
		if jrEigyoKilo <= 40 {
			return 870, nil
		}
		if jrEigyoKilo <= 45 {
			return 990, nil
		}
		if jrEigyoKilo <= 50 {
			return 1090, nil
		}
		if jrEigyoKilo <= 60 {
			return 1300, nil
		}
		if jrEigyoKilo <= 70 {
			return 1510, nil
		}
		if jrEigyoKilo <= 80 {
			return 1730, nil
		}
		if jrEigyoKilo <= 90 {
			return 1930, nil
		}
		if jrEigyoKilo <= 100 {
			return 2130, nil
		}

		// （2）営業キロが100キロメートルを超える場合
		// 別表第２号イの３ 九州旅客鉄道株式会社線の大人普通旅客運賃の特定額
		if 301 <= jrEigyoKilo && jrEigyoKilo <= 320 {
			return 6600, nil
		}
		if 321 <= jrEigyoKilo && jrEigyoKilo <= 340 {
			return 6820, nil
		}
		if 341 <= jrEigyoKilo && jrEigyoKilo <= 360 {
			return 7150, nil
		}
		if 381 <= jrEigyoKilo && jrEigyoKilo <= 400 {
			return 7700, nil
		}
		if 421 <= jrEigyoKilo && jrEigyoKilo <= 440 {
			return 8250, nil
		}
		if 441 <= jrEigyoKilo && jrEigyoKilo <= 460 {
			return 8580, nil
		}
		if 461 <= jrEigyoKilo && jrEigyoKilo <= 480 {
			return 8800, nil
		}
		if 481 <= jrEigyoKilo && jrEigyoKilo <= 500 {
			return 9130, nil
		}
		if 521 <= jrEigyoKilo && jrEigyoKilo <= 540 {
			return 9680, nil
		}
		if 561 <= jrEigyoKilo && jrEigyoKilo <= 580 {
			return 10230, nil
		}
		if 581 <= jrEigyoKilo && jrEigyoKilo <= 600 {
			return 10560, nil
		}
		if 641 <= jrEigyoKilo && jrEigyoKilo <= 680 {
			return 11110, nil
		}
		if 681 <= jrEigyoKilo && jrEigyoKilo <= 720 {
			return 11440, nil
		}
		if 721 <= jrEigyoKilo && jrEigyoKilo <= 760 {
			return 11770, nil
		}
		if 841 <= jrEigyoKilo && jrEigyoKilo <= 880 {
			return 12650, nil
		}
		if 881 <= jrEigyoKilo && jrEigyoKilo <= 920 {
			return 12980, nil
		}
		if 921 <= jrEigyoKilo && jrEigyoKilo <= 960 {
			return 13310, nil
		}
		if 961 <= jrEigyoKilo && jrEigyoKilo <= 1000 {
			return 13640, nil
		}
		if 1081 <= jrEigyoKilo && jrEigyoKilo <= 1120 {
			return 14520, nil
		}
		if 1121 <= jrEigyoKilo && jrEigyoKilo <= 1160 {
			return 14850, nil
		}
		if 1161 <= jrEigyoKilo && jrEigyoKilo <= 1200 {
			return 15180, nil
		}
		if 1201 <= jrEigyoKilo && jrEigyoKilo <= 1240 {
			return 15510, nil
		}
		if 1321 <= jrEigyoKilo && jrEigyoKilo <= 1360 {
			return 16390, nil
		}
		if 1361 <= jrEigyoKilo && jrEigyoKilo <= 1400 {
			return 16720, nil
		}
		if 1401 <= jrEigyoKilo && jrEigyoKilo <= 1440 {
			return 17050, nil
		}
		if 1521 <= jrEigyoKilo && jrEigyoKilo <= 1560 {
			return 17930, nil
		}
		if 1561 <= jrEigyoKilo && jrEigyoKilo <= 1600 {
			return 18260, nil
		}
		if 1601 <= jrEigyoKilo && jrEigyoKilo <= 1640 {
			return 18590, nil
		}
		if 1641 <= jrEigyoKilo && jrEigyoKilo <= 1680 {
			return 18920, nil
		}
		if 1761 <= jrEigyoKilo && jrEigyoKilo <= 1800 {
			return 19800, nil
		}
		if 1801 <= jrEigyoKilo && jrEigyoKilo <= 1840 {
			return 20130, nil
		}
		if 1841 <= jrEigyoKilo && jrEigyoKilo <= 1880 {
			return 20460, nil
		}
		if 1961 <= jrEigyoKilo && jrEigyoKilo <= 2000 {
			return 21340, nil
		}

		splitKilo, err := calculateSplitKiloOfTrunk(jrEigyoKilo)
		if err != nil {
			return 0, err
		}
		if jrEigyoKilo <= 300 {
			return round1000(round10000(1975*splitKilo)*11/10) / 100, nil
		}
		if jrEigyoKilo <= 600 {
			return round1000(round10000(1975*300+1285*(splitKilo-300))*11/10) / 100, nil
		}
		return round1000(round10000(1975*300+1285*300+705*(splitKilo-600))*11/10) / 100, nil

	case domain.LineTypeLocalOnly:
		// 第77条の１０ 九州旅客鉄道会社線内の地方交通線内相互発着の大人普通旅客運賃
		if jrGiseiKilo == 11 {
			return 320, nil
		}
		if jrGiseiKilo == 16 {
			return 360, nil
		}
		if jrGiseiKilo == 17 && jrEigyoKilo == 15 {
			return 360, nil
		}
		if jrGiseiKilo == 21 {
			return 470, nil
		}
		if jrGiseiKilo == 22 {
			return 470, nil
		}
		if jrGiseiKilo == 26 && jrEigyoKilo == 23 {
			return 580, nil
		}
		if jrGiseiKilo == 31 && jrEigyoKilo == 28 {
			return 700, nil
		}
		if jrGiseiKilo == 36 && jrEigyoKilo == 32 {
			return 840, nil
		}
		if jrGiseiKilo == 41 && jrEigyoKilo == 37 {
			return 940, nil
		}
		if jrGiseiKilo == 46 && jrEigyoKilo == 41 {
			return 1070, nil
		}
		if jrGiseiKilo == 51 && jrEigyoKilo == 46 {
			return 1170, nil
		}
		if jrGiseiKilo == 61 && jrEigyoKilo == 55 {
			return 1380, nil
		}
		if jrGiseiKilo == 71 && jrEigyoKilo == 64 {
			return 1610, nil
		}
		if jrGiseiKilo == 81 && jrEigyoKilo == 73 {
			return 1730, nil
		}
		if jrGiseiKilo == 91 && jrEigyoKilo == 82 {
			return 1950, nil
		}
		if jrGiseiKilo == 101 && jrEigyoKilo == 91 {
			return 2130, nil
		}
		if jrGiseiKilo == 121 {
			return 2670, nil
		}
		if jrGiseiKilo == 141 && jrEigyoKilo == 128 {
			return 3150, nil
		}
		if jrGiseiKilo == 161 && jrEigyoKilo == 146 {
			return 3580, nil
		}
		if jrGiseiKilo == 181 && jrEigyoKilo == 164 {
			return 4120, nil
		}

		// （1）擬制キロが11キロメートルから100キロメートルまでの場合
		if jrGiseiKilo <= 15 {
			return 340, nil
		}
		if jrGiseiKilo <= 20 {
			return 450, nil
		}
		if jrGiseiKilo <= 25 {
			return 560, nil
		}
		if jrGiseiKilo <= 30 {
			return 660, nil
		}
		if jrGiseiKilo <= 35 {
			return 760, nil
		}
		if jrGiseiKilo <= 40 {
			return 870, nil
		}
		if jrGiseiKilo <= 45 {
			return 990, nil
		}
		if jrGiseiKilo <= 50 {
			return 1090, nil
		}
		if jrGiseiKilo <= 60 {
			return 1300, nil
		}
		if jrGiseiKilo <= 70 {
			return 1510, nil
		}
		if jrGiseiKilo <= 80 {
			return 1730, nil
		}
		if jrGiseiKilo <= 90 {
			return 1930, nil
		}
		if jrGiseiKilo <= 100 {
			return 2130, nil
		}

		// （2）擬制キロが100キロメートルを超える場合
		// 別表第２号イの３ 九州旅客鉄道株式会社線の大人普通旅客運賃の特定額
		if 301 <= jrGiseiKilo && jrGiseiKilo <= 320 {
			return 6600, nil
		}
		if 321 <= jrGiseiKilo && jrGiseiKilo <= 340 {
			return 6820, nil
		}
		if 341 <= jrGiseiKilo && jrGiseiKilo <= 360 {
			return 7150, nil
		}
		if 381 <= jrGiseiKilo && jrGiseiKilo <= 400 {
			return 7700, nil
		}
		if 421 <= jrGiseiKilo && jrGiseiKilo <= 440 {
			return 8250, nil
		}
		if 441 <= jrGiseiKilo && jrGiseiKilo <= 460 {
			return 8580, nil
		}
		if 461 <= jrGiseiKilo && jrGiseiKilo <= 480 {
			return 8800, nil
		}
		if 481 <= jrGiseiKilo && jrGiseiKilo <= 500 {
			return 9130, nil
		}
		if 521 <= jrGiseiKilo && jrGiseiKilo <= 540 {
			return 9680, nil
		}
		if 561 <= jrGiseiKilo && jrGiseiKilo <= 580 {
			return 10230, nil
		}
		if 581 <= jrGiseiKilo && jrGiseiKilo <= 600 {
			return 10560, nil
		}
		if 641 <= jrGiseiKilo && jrGiseiKilo <= 680 {
			return 11110, nil
		}
		if 681 <= jrGiseiKilo && jrGiseiKilo <= 720 {
			return 11440, nil
		}
		if 721 <= jrGiseiKilo && jrGiseiKilo <= 760 {
			return 11770, nil
		}
		if 841 <= jrGiseiKilo && jrGiseiKilo <= 880 {
			return 12650, nil
		}
		if 881 <= jrGiseiKilo && jrGiseiKilo <= 920 {
			return 12980, nil
		}
		if 921 <= jrGiseiKilo && jrGiseiKilo <= 960 {
			return 13310, nil
		}
		if 961 <= jrGiseiKilo && jrGiseiKilo <= 1000 {
			return 13640, nil
		}
		if 1081 <= jrGiseiKilo && jrGiseiKilo <= 1120 {
			return 14520, nil
		}
		if 1121 <= jrGiseiKilo && jrGiseiKilo <= 1160 {
			return 14850, nil
		}
		if 1161 <= jrGiseiKilo && jrGiseiKilo <= 1200 {
			return 15180, nil
		}
		if 1201 <= jrGiseiKilo && jrGiseiKilo <= 1240 {
			return 15510, nil
		}
		if 1321 <= jrGiseiKilo && jrGiseiKilo <= 1360 {
			return 16390, nil
		}
		if 1361 <= jrGiseiKilo && jrGiseiKilo <= 1400 {
			return 16720, nil
		}
		if 1401 <= jrGiseiKilo && jrGiseiKilo <= 1440 {
			return 17050, nil
		}
		if 1521 <= jrGiseiKilo && jrGiseiKilo <= 1560 {
			return 17930, nil
		}
		if 1561 <= jrGiseiKilo && jrGiseiKilo <= 1600 {
			return 18260, nil
		}
		if 1601 <= jrGiseiKilo && jrGiseiKilo <= 1640 {
			return 18590, nil
		}
		if 1641 <= jrGiseiKilo && jrGiseiKilo <= 1680 {
			return 18920, nil
		}
		if 1761 <= jrGiseiKilo && jrGiseiKilo <= 1800 {
			return 19800, nil
		}
		if 1801 <= jrGiseiKilo && jrGiseiKilo <= 1840 {
			return 20130, nil
		}
		if 1841 <= jrGiseiKilo && jrGiseiKilo <= 1880 {
			return 20460, nil
		}
		if 1961 <= jrGiseiKilo && jrGiseiKilo <= 2000 {
			return 21340, nil
		}

		splitKilo, err := calculateSplitKiloOfTrunk(jrGiseiKilo)
		if err != nil {
			return 0, err
		}
		if jrGiseiKilo <= 300 {
			return round1000(round10000(1975*splitKilo)*11/10) / 100, nil
		}
		if jrGiseiKilo <= 600 {
			return round1000(round10000(1975*300+1285*(splitKilo-300))*11/10) / 100, nil
		}
		return round1000(round10000(1975*300+1285*300+705*(splitKilo-600))*11/10) / 100, nil

	case domain.LineTypeMixed:
		// 第81条の５ 九州旅客鉄道会社内の幹線と地方交通線を連続して乗車する場合の大人普通旅客運賃
		// （1）擬制キロが11キロメートルから100キロメートルまでの場合
		if jrGiseiKilo <= 15 {
			return 340, nil
		}
		if jrGiseiKilo <= 20 {
			return 450, nil
		}
		if jrGiseiKilo <= 25 {
			return 560, nil
		}
		if jrGiseiKilo <= 30 {
			return 660, nil
		}
		if jrGiseiKilo <= 35 {
			return 760, nil
		}
		if jrGiseiKilo <= 40 {
			return 870, nil
		}
		if jrGiseiKilo <= 45 {
			return 990, nil
		}
		if jrGiseiKilo <= 50 {
			return 1090, nil
		}
		if jrGiseiKilo <= 60 {
			return 1300, nil
		}
		if jrGiseiKilo <= 70 {
			return 1510, nil
		}
		if jrGiseiKilo <= 80 {
			return 1730, nil
		}
		if jrGiseiKilo <= 90 {
			return 1930, nil
		}
		if jrGiseiKilo <= 100 {
			return 2130, nil
		}

		// （2）擬制キロが100キロメートルを超える場合
		// 別表第２号イの３ 九州旅客鉄道株式会社線の大人普通旅客運賃の特定額
		if 301 <= jrGiseiKilo && jrGiseiKilo <= 320 {
			return 6600, nil
		}
		if 321 <= jrGiseiKilo && jrGiseiKilo <= 340 {
			return 6820, nil
		}
		if 341 <= jrGiseiKilo && jrGiseiKilo <= 360 {
			return 7150, nil
		}
		if 381 <= jrGiseiKilo && jrGiseiKilo <= 400 {
			return 7700, nil
		}
		if 421 <= jrGiseiKilo && jrGiseiKilo <= 440 {
			return 8250, nil
		}
		if 441 <= jrGiseiKilo && jrGiseiKilo <= 460 {
			return 8580, nil
		}
		if 461 <= jrGiseiKilo && jrGiseiKilo <= 480 {
			return 8800, nil
		}
		if 481 <= jrGiseiKilo && jrGiseiKilo <= 500 {
			return 9130, nil
		}
		if 521 <= jrGiseiKilo && jrGiseiKilo <= 540 {
			return 9680, nil
		}
		if 561 <= jrGiseiKilo && jrGiseiKilo <= 580 {
			return 10230, nil
		}
		if 581 <= jrGiseiKilo && jrGiseiKilo <= 600 {
			return 10560, nil
		}
		if 641 <= jrGiseiKilo && jrGiseiKilo <= 680 {
			return 11110, nil
		}
		if 681 <= jrGiseiKilo && jrGiseiKilo <= 720 {
			return 11440, nil
		}
		if 721 <= jrGiseiKilo && jrGiseiKilo <= 760 {
			return 11770, nil
		}
		if 841 <= jrGiseiKilo && jrGiseiKilo <= 880 {
			return 12650, nil
		}
		if 881 <= jrGiseiKilo && jrGiseiKilo <= 920 {
			return 12980, nil
		}
		if 921 <= jrGiseiKilo && jrGiseiKilo <= 960 {
			return 13310, nil
		}
		if 961 <= jrGiseiKilo && jrGiseiKilo <= 1000 {
			return 13640, nil
		}
		if 1081 <= jrGiseiKilo && jrGiseiKilo <= 1120 {
			return 14520, nil
		}
		if 1121 <= jrGiseiKilo && jrGiseiKilo <= 1160 {
			return 14850, nil
		}
		if 1161 <= jrGiseiKilo && jrGiseiKilo <= 1200 {
			return 15180, nil
		}
		if 1201 <= jrGiseiKilo && jrGiseiKilo <= 1240 {
			return 15510, nil
		}
		if 1321 <= jrGiseiKilo && jrGiseiKilo <= 1360 {
			return 16390, nil
		}
		if 1361 <= jrGiseiKilo && jrGiseiKilo <= 1400 {
			return 16720, nil
		}
		if 1401 <= jrGiseiKilo && jrGiseiKilo <= 1440 {
			return 17050, nil
		}
		if 1521 <= jrGiseiKilo && jrGiseiKilo <= 1560 {
			return 17930, nil
		}
		if 1561 <= jrGiseiKilo && jrGiseiKilo <= 1600 {
			return 18260, nil
		}
		if 1601 <= jrGiseiKilo && jrGiseiKilo <= 1640 {
			return 18590, nil
		}
		if 1641 <= jrGiseiKilo && jrGiseiKilo <= 1680 {
			return 18920, nil
		}
		if 1761 <= jrGiseiKilo && jrGiseiKilo <= 1800 {
			return 19800, nil
		}
		if 1801 <= jrGiseiKilo && jrGiseiKilo <= 1840 {
			return 20130, nil
		}
		if 1841 <= jrGiseiKilo && jrGiseiKilo <= 1880 {
			return 20460, nil
		}
		if 1961 <= jrGiseiKilo && jrGiseiKilo <= 2000 {
			return 21340, nil
		}

		splitKilo, err := calculateSplitKiloOfTrunk(jrGiseiKilo)
		if err != nil {
			return 0, err
		}
		if jrGiseiKilo <= 300 {
			return round1000(round10000(1975*splitKilo)*11/10) / 100, nil
		}
		if jrGiseiKilo <= 600 {
			return round1000(round10000(1975*300+1285*(splitKilo-300))*11/10) / 100, nil
		}
		return round1000(round10000(1975*300+1285*300+705*(splitKilo-600))*11/10) / 100, nil

	default:
		return 0, fmt.Errorf("CalculateKyushuFare: %w", ErrInvalidLineType)
	}
}
