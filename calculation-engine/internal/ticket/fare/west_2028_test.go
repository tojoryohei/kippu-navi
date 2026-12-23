package fare

import (
	"calculation-engine/internal/domain"
	ticketdomain "calculation-engine/internal/ticket/domain"
	"testing"
)

func TestCalculateWest2028Fare(t *testing.T) {
	tests := []struct {
		name    string
		params  ticketdomain.TicketFareParams
		want    int
		wantErr bool
	}{
		{
			name: "幹線のみ 3km",
			params: ticketdomain.TicketFareParams{
				LineType:  domain.LineTypeTrunkOnly,
				EigyoKilo: domain.DeciKilo(30),
			},
			want:    180,
			wantErr: false,
		},
		{
			name: "幹線のみ 11km",
			params: ticketdomain.TicketFareParams{
				LineType:  domain.LineTypeTrunkOnly,
				EigyoKilo: domain.DeciKilo(110),
			},
			want:    270,
			wantErr: false,
		},
		{
			name: "地方交通線のみ 7km",
			params: ticketdomain.TicketFareParams{
				LineType:  domain.LineTypeLocalOnly,
				EigyoKilo: domain.DeciKilo(70),
			},
			want:    240,
			wantErr: false,
		},
		{
			name: "幹線・地方交通線混在 10km以下",
			params: ticketdomain.TicketFareParams{
				LineType:  domain.LineTypeMixed,
				EigyoKilo: domain.DeciKilo(90),
				GiseiKilo: domain.DeciKilo(100),
			},
			want:    240,
			wantErr: false,
		},
		{
			name: "幹線・地方交通線混在 11km以上",
			params: ticketdomain.TicketFareParams{
				LineType:  domain.LineTypeMixed,
				EigyoKilo: domain.DeciKilo(110),
				GiseiKilo: domain.DeciKilo(130),
			},
			want:    270,
			wantErr: false,
		},
		{
			name: "幹線のみ 160kmは特定額",
			params: ticketdomain.TicketFareParams{
				LineType:  domain.LineTypeTrunkOnly,
				EigyoKilo: domain.DeciKilo(1600),
			},
			want:    2860,
			wantErr: false,
		},
		{
			name: "幹線のみ 200kmは賃率",
			params: ticketdomain.TicketFareParams{
				LineType:  domain.LineTypeTrunkOnly,
				EigyoKilo: domain.DeciKilo(2000),
			},
			want:    3740,
			wantErr: false,
		},
		{
			name: "地方交通線のみ 20kmは特定額",
			params: ticketdomain.TicketFareParams{
				LineType:  domain.LineTypeLocalOnly,
				EigyoKilo: domain.DeciKilo(200),
			},
			want:    360,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateWest2028Fare(tt.params)
			if (err != nil) != tt.wantErr {
				t.Errorf("CalculateWest2028Fare() エラー = %v, エラー発生の期待値 %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("CalculateWest2028Fare() = %v, 期待値 %v", got, tt.want)
			}
		})
	}
}
