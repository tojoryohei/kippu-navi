package usecase

import (
	"calculation-engine/internal/domain"
	passdomain "calculation-engine/internal/pass/domain"
	"calculation-engine/internal/pass/fare"
	"fmt"
)

// FareRate は定期運賃と運賃計算キロ（0.1km単位）の比を保持する。
type FareRate struct {
	Amount   int
	Distance domain.DeciKilo
}

func (r FareRate) LessThan(other FareRate) bool {
	return int64(r.Amount)*int64(other.Distance) < int64(other.Amount)*int64(r.Distance)
}

// MinimumFareRates は1・3・6箇月の順に運賃表・特例運賃・調整運賃の最小キロ単価を返す。
// 該当する運賃がない期間はキロ単価がゼロになる。
func (u *CalculateAmount) MinimumFareRates() ([3]FareRate, error) {
	return u.minimumRates()
}

func (r *FareRate) consider(amount int, distance domain.DeciKilo) {
	candidate := FareRate{Amount: amount, Distance: distance}
	if amount > 0 && (r.Amount == 0 || candidate.LessThan(*r)) {
		*r = candidate
	}
}

// 自動検索では通常・ICともに同じ下限を使い、事前計算時に全区間で検証する。
func (u *CalculateAmount) computeMinimumRates() ([3]FareRate, error) {
	var rates [3]FareRate
	periods := [...]int{1, 3, 6}

	// 100kmを超える運賃は100km分の繰り返しと端数の合計になる。
	// 運賃表は区間によって異なる加算料金を含めずに比較する。
	scanTable := func(calc fare.Calculator, lineType domain.LineType) error {
		for km := 1; km <= 100; km++ {
			d := domain.DeciKilo(km * 10)
			for i, months := range periods {
				amount, err := calc.Calculate(passdomain.PassFareParams{
					LineType: lineType, EigyoKilo: d, GiseiKilo: d, Months: months,
				})
				if err != nil {
					return fmt.Errorf("運賃表のキロ単価計算に失敗: %T %dkm %d箇月: %w", calc, km, months, err)
				}
				rates[i].consider(amount, d)
			}
		}
		return nil
	}
	for calc := range u.reg.Calculators() {
		for _, lineType := range [...]domain.LineType{domain.LineTypeTrunkOnly, domain.LineTypeLocalOnly} {
			if err := scanTable(calc, lineType); err != nil {
				return rates, err
			}
		}
	}
	if u.trainSpecificCalc != nil {
		if err := scanTable(u.trainSpecificCalc, domain.LineTypeTrunkOnly); err != nil {
			return rates, err
		}
	}

	// 登録経路はバリアフリー料金を含む実際の発売額で比較する。
	for _, matcher := range []*fare.PathMatcher{u.specificFarePathMatcher, u.adjustedFarePathMatcher} {
		for path, price := range matcher.Paths {
			summary, err := u.analyzePath(path)
			if err != nil {
				return rates, err
			}
			for i, months := range periods {
				// 調整運賃は期間によって設定がない場合がある。
				if matcher == u.adjustedFarePathMatcher {
					value, err := price.GetByMonths(months)
					if err != nil {
						return rates, err
					}
					if value == 0 {
						continue
					}
				}
				result, err := u.calculateFare(path, summary, months)
				if err != nil {
					return rates, err
				}
				amount := result.TotalAmount()
				if amount <= 0 || summary.totalGisei <= 0 {
					return rates, fmt.Errorf("登録経路のキロ単価が不正です: %s〜%s %d箇月 %d円/%dデシキロ", u.graph.GetName(path[0]), u.graph.GetName(path[len(path)-1]), months, amount, summary.totalGisei)
				}
				rates[i].consider(amount, summary.totalGisei)
			}
		}
	}
	return rates, nil
}
