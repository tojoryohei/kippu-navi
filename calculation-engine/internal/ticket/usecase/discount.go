package usecase

import (
	"calculation-engine/internal/domain"
	"fmt"
)

// TicketPricingOptions は乗車券の運賃・経路指定分割計算で使用する年齢区分と割引。
// 未指定の既存呼び出しは大人・割引なしとなる。
type TicketPricingOptions struct {
	PassengerType string `json:"passengerType"`
	DiscountID    string `json:"discountId"`
}

type TicketDiscount struct {
	ID           string
	Name         string
	Companies    []domain.CompanyID
	Percent      int
	MinEigyoKilo domain.DeciKilo // この値を超えた場合に適用。0は距離条件なし。
	AllowChild   bool
}

var allJRCompanies = []domain.CompanyID{domain.JRHokkaido, domain.JREast, domain.JRCentral, domain.JRWest, domain.JRShikoku, domain.JRKyushu}

var TicketDiscounts = []TicketDiscount{
	{"student", "学割", allJRCompanies, 20, 1000, false},
	{"zipangu20", "ジパング2割", allJRCompanies, 20, 1000, false},
	{"zipangu30", "ジパング3割", allJRCompanies, 30, 1000, false},
	{"disability", "身障（単独）", allJRCompanies, 50, 1000, true},
	{"otona05", "大人休日05", []domain.CompanyID{domain.JRHokkaido, domain.JREast}, 5, 1000, false},
	{"otona30", "大人休日30", []domain.CompanyID{domain.JRHokkaido, domain.JREast}, 30, 1000, false},
	{"east40", "東優4割", []domain.CompanyID{domain.JREast}, 40, 0, true},
	{"central10", "海優1割", []domain.CompanyID{domain.JRCentral}, 10, 0, true},
	{"central20", "海優2割", []domain.CompanyID{domain.JRCentral}, 20, 0, true},
	{"west50", "西優5割", []domain.CompanyID{domain.JRWest}, 50, 0, true},
}

func (o TicketPricingOptions) Normalize() (TicketPricingOptions, error) {
	if o.PassengerType == "" {
		o.PassengerType = "adult"
	}
	if o.DiscountID == "" {
		o.DiscountID = "none"
	}
	if o.PassengerType != "adult" && o.PassengerType != "child" {
		return o, fmt.Errorf("不明な年齢区分です: %s", o.PassengerType)
	}
	if o.DiscountID != "none" {
		d := o.discount()
		if d == nil {
			return o, fmt.Errorf("不明な割引です: %s", o.DiscountID)
		}
		if o.PassengerType == "child" && !d.AllowChild {
			o.DiscountID = "none"
		}
	}
	return o, nil
}

func (o TicketPricingOptions) discount() *TicketDiscount {
	for i := range TicketDiscounts {
		if TicketDiscounts[i].ID == o.DiscountID {
			return &TicketDiscounts[i]
		}
	}
	return nil
}

func (d *TicketDiscount) allows(companies []domain.CompanyID) bool {
	if len(companies) == 0 {
		return false
	}
	for _, c := range companies {
		allowed := false
		for _, target := range d.Companies {
			if c == target {
				allowed = true
				break
			}
		}
		if !allowed {
			return false
		}
	}
	return true
}

// price は新しい結果を返し、キャッシュされた基準運賃を書き換えない。
func (o TicketPricingOptions) price(base *CalculationResult) *CalculationResult {
	res := *base
	// JR線内の株主優待は、会社線と1枚で購入する乗継運賃には適用しない。
	// 境界で分けたJR単独券は、その券を評価するときに優待の対象になる。
	if base.connection != nil && base.connection.ordinaryFare.adult > 0 && (o.DiscountID == "west50" || o.DiscountID == "east40") {
		o.DiscountID = "none"
	}
	jr := base.JRFare + base.BarrierFreeFee + base.AddonFee
	private := 0
	if o.PassengerType == "child" {
		jr = jr / 20 * 10
	}
	for _, amount := range base.PrivateFareAmounts {
		if o.PassengerType == "child" {
			private += amount.Child
		} else if o.DiscountID == "student" && amount.Student > 0 {
			private += amount.Student
			res.AppliedDiscount = "studentPrivate"
		} else {
			private += amount.Adult
		}
	}
	if d := o.discount(); d != nil && d.allows(base.JRCompanies) && (d.MinEigyoKilo == 0 || o.discountEligibilityKilo(base) > d.MinEigyoKilo) {
		if d.ID == "student" && res.AppliedDiscount == "studentPrivate" {
			res.AppliedDiscount = "studentBoth"
		} else {
			res.AppliedDiscount = d.ID
		}
		jr = jr * (100 - d.Percent) / 1000 * 10
	}
	res.DiscountApplied = res.AppliedDiscount != ""
	res.Fare = jr + private
	if c := base.connection; c != nil && c.ordinaryFare.adult > 0 && !res.DiscountApplied {
		res.Fare = c.ordinaryFare.adult
		if o.PassengerType == "child" {
			res.Fare = c.ordinaryFare.child
		}
	}
	// 料金は上記で合算・端数整理済み。TotalAmountで二重加算しない。
	res.BarrierFreeFee = 0
	res.AddonFee = 0
	return &res
}

// discountEligibilityKilo は割引の距離条件に用いる営業キロを返す。
func (o TicketPricingOptions) discountEligibilityKilo(base *CalculationResult) domain.DeciKilo {
	if o.DiscountID == "disability" {
		return base.TotalPathEigyoKilo
	}
	return base.TotalEigyoKilo
}
