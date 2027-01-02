package graphio_test

import (
	"calculation-engine/internal/domain"
	"calculation-engine/internal/ticket/infra/graphio"
	"reflect"
	"testing"
)

func TestSpecialZoneRegistry(t *testing.T) {
	reg, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}

	t.Run("FindZonesByStation", func(t *testing.T) {
		tests := []struct {
			station   string
			wantZones []string // 期待されるゾーン名のリスト
		}{
			{
				station:   "新宿",
				wantZones: []string{"東京都区内", "東京山手線内"},
			},
			{
				station:   "池袋",
				wantZones: []string{"東京都区内", "東京山手線内"},
			},
			{
				station:   "存在しない駅",
				wantZones: nil, // 存在しない駅
			},
		}

		for _, tt := range tests {
			t.Run(tt.station, func(t *testing.T) {
				zones := reg.FindZonesByStation(tt.station)
				var gotNames []string
				for _, z := range zones {
					gotNames = append(gotNames, z.Name)
				}
				if !reflect.DeepEqual(gotNames, tt.wantZones) {
					t.Errorf("FindZonesByStation() = %v, 期待値 %v", gotNames, tt.wantZones)
				}
			})
		}
	})

	t.Run("FindZoneByName", func(t *testing.T) {
		tests := []struct {
			name        string
			wantNil     bool
			wantMinDist domain.DeciKilo
		}{
			{"東京都区内", false, 2000},
			{"存在しないゾーン", true, 0},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				zone := reg.FindZoneByName(tt.name)
				if (zone == nil) != tt.wantNil {
					t.Errorf("FindZoneByName() nilを返したか = %v, 期待値 %v", zone == nil, tt.wantNil)
					return
				}
				if zone != nil && zone.MinDistanceDeciKilo != tt.wantMinDist {
					t.Errorf("FindZoneByName() MinDistance = %v, 期待値 %v", zone.MinDistanceDeciKilo, tt.wantMinDist)
				}
			})
		}
	})
}

func TestFindZoneByNameReturnsIndependentCopy(t *testing.T) {
	reg, err := graphio.LoadSpecialZones()
	if err != nil {
		t.Fatal(err)
	}
	const name = "東京都区内"
	zone := reg.FindZoneByName(name)
	station := zone.Stations[0]
	zone.Name = ""
	zone.Stations[0] = ""
	if got := reg.FindZoneByName(name); got == nil || got.Stations[0] != station {
		t.Fatal("取得した区域の変更が定義に反映されました")
	}
}
