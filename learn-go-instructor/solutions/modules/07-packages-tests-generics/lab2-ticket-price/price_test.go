package price

import (
	"errors"
	"testing"
)

func TestPrice(t *testing.T) {
	tests := []struct {
		name    string
		age     int
		weekend bool
		want    int
		err     error
	}{
		{"negative age", -1, false, 0, ErrBadAge},
		{"newborn", 0, false, 0, nil},
		{"oldest free child", 4, false, 0, nil},
		{"free stays free on weekends", 4, true, 0, nil},
		{"youngest paying child", 5, false, 500, nil},
		{"oldest child", 12, false, 500, nil},
		{"youngest adult", 13, false, 1000, nil},
		{"oldest adult", 64, false, 1000, nil},
		{"youngest senior", 65, false, 700, nil},
		{"child on a weekend", 5, true, 700, nil},
		{"adult on a weekend", 30, true, 1200, nil},
		{"senior on a weekend", 65, true, 900, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Price(tt.age, tt.weekend)
			if got != tt.want || !errors.Is(err, tt.err) {
				t.Errorf("Price(%d, %t) = %d, %v, want %d, %v", tt.age, tt.weekend, got, err, tt.want, tt.err)
			}
		})
	}
}
