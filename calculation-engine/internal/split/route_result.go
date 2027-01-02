package split

type RouteFare struct {
	present             func() RouteFare
	AppliedDiscount     string   `json:"appliedDiscount,omitempty"`
	DiscountApplied     bool     `json:"discountApplied"`
	TotalEigyoKilo      int      `json:"totalEigyoKilo"`
	DepartureStation    string   `json:"departureStation"`
	ArrivalStation      string   `json:"arrivalStation"`
	PrintedViaLines     []string `json:"printedViaLines"`
	Fare                int      `json:"fare"`
	ValidDays           int      `json:"validDays"`
	StopoverRestriction string   `json:"stopoverRestriction"`
}

// PendingRouteFare は分割比較に必要な金額と距離だけを確定する。
// 券面の作成は復元時に行い、比較後に割引額や適用した割引を上書きしない。
func PendingRouteFare(amount, eigyo int, present func() RouteFare) RouteFare {
	return RouteFare{Fare: amount, TotalEigyoKilo: eigyo, present: present}
}

type RouteSplitSegment struct {
	DepartureStation string    `json:"departureStation"`
	ArrivalStation   string    `json:"arrivalStation"`
	Fare             RouteFare `json:"fare"`
}
type RouteSplitPlan struct {
	Segments  []RouteSplitSegment `json:"segments"`
	TotalFare int                 `json:"totalFare"`
}
type RouteReplacement struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Status string `json:"status"`
}
type RouteSplitCandidates struct {
	Names        []string           `json:"names"`
	Replacements []RouteReplacement `json:"replacements,omitempty"`
}
type RouteSplitResult struct {
	Replacements []RouteReplacement `json:"replacements,omitempty"`
	Normal       RouteFare          `json:"normal"`
	Results      []RouteSplitPlan   `json:"results"`
}
