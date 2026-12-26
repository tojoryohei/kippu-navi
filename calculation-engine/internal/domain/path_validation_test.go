package domain

import "testing"

func TestHasDuplicateStation(t *testing.T) {
	tests := []struct {
		name string
		path []int
		want bool
	}{
		{name: "unique", path: []int{1, 2, 3}, want: false},
		{name: "duplicate in middle", path: []int{1, 2, 1, 3}, want: true},
		{name: "duplicate destination", path: []int{1, 2, 3, 2}, want: true},
		{name: "ring route destination matches origin", path: []int{1, 2, 3, 1}, want: false},
		{name: "figure-eight route destination matches an earlier station", path: []int{1, 2, 3, 4, 2}, want: false},
		{name: "same station", path: []int{1, 1}, want: false},
		{name: "empty", path: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasDuplicateStation(tt.path); got != tt.want {
				t.Fatalf("HasDuplicateStation(%v) = %v, 期待値 %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestDuplicateStationIDBoundaries(t *testing.T) {
	for _, id := range []int{-1, 0, 63, 64, 8191, 8192, 100000} {
		path := []int{id, 1, id, 2, 3}
		if !HasDuplicateStation(path) || HasDuplicateStationExcept(path, func(i int) bool { return i == 2 }) {
			t.Fatalf("駅ID %d の重複または除外の判定が不正です", id)
		}
	}
	if HasDuplicateStation([]int{0, 64, 8192, 63, 8191, -1, 1}) {
		t.Fatal("異なる駅を重複と判定しました")
	}
}
