package fare

import (
	ticketdomain "calculation-engine/internal/ticket/domain"
	"fmt"
)

// CalculateShikokuFare は、四国旅客鉄道会社（JR四国）向けの運賃計算ロジックです。
func CalculateShikokuFare(params ticketdomain.TicketFareParams) (int, error) {
	jrEigyoKilo, err := params.EigyoKilo.ToCeiledKm()
	if err != nil {
		return 0, fmt.Errorf("CalculateShikokuFare（営業キロ）: %w", err)
	}
	jrGiseiKilo, err := params.GiseiKilo.ToCeiledKm()
	if err != nil {
		return 0, fmt.Errorf("CalculateShikokuFare（擬制キロ）: %w", err)
	}

	if jrGiseiKilo == 0 {
		return 0, nil
	}

	// 第84条の４ 四国旅客鉄道会社線内の営業キロが10キロメートルまでの普通旅客運賃
	if jrEigyoKilo <= 10 {
		if jrGiseiKilo <= 3 {
			return 190, nil
		}
		if jrGiseiKilo <= 6 {
			return 240, nil
		}
		if jrGiseiKilo <= 10 {
			return 280, nil
		}
	}

	// 第77条の４ 四国旅客鉄道会社内の幹線内相互発着の大人普通旅客運賃
	// 第77条の９ 四国旅客鉄道会社内の地方交通線内相互発着の大人普通旅客運賃
	// 第81条の４ 四国旅客鉄道会社内の幹線と地方交通線を連続して乗車する場合の大人普通旅客運賃

	// （1）営業キロが11キロメートルから100キロメートルまでの場合
	if jrGiseiKilo <= 15 {
		return 330, nil
	}
	if jrGiseiKilo <= 20 {
		return 430, nil
	}
	if jrGiseiKilo <= 25 {
		return 530, nil
	}
	if jrGiseiKilo <= 30 {
		return 630, nil
	}
	if jrGiseiKilo <= 35 {
		return 740, nil
	}
	if jrGiseiKilo <= 40 {
		return 850, nil
	}
	if jrGiseiKilo <= 45 {
		return 980, nil
	}
	if jrGiseiKilo <= 50 {
		return 1080, nil
	}
	if jrGiseiKilo <= 60 {
		return 1240, nil
	}
	if jrGiseiKilo <= 70 {
		return 1430, nil
	}
	if jrGiseiKilo <= 80 {
		return 1640, nil
	}
	if jrGiseiKilo <= 90 {
		return 1830, nil
	}
	if jrGiseiKilo <= 100 {
		return 2010, nil
	}

	// （2）営業キロが100キロメートルを超える場合
	splitKilo, err := calculateSplitKiloOfTrunk(jrGiseiKilo)
	if err != nil {
		return 0, err
	}
	if jrGiseiKilo <= 200 {
		return round1000(round10000(1920*splitKilo)*11/10) / 100, nil
	}
	if jrGiseiKilo <= 300 {
		return round1000(round10000(1920*200+1620*(splitKilo-200))*11/10) / 100, nil
	}
	if jrGiseiKilo <= 600 {
		return round1000(round10000(1920*200+1620*100+1285*(splitKilo-300))*11/10) / 100, nil
	}
	return round1000(round10000(1920*200+1620*100+1285*300+705*(splitKilo-600))*11/10) / 100, nil
}
