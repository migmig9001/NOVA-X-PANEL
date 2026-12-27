package service

import (
	"testing"

	"github.com/mhsanaei/3x-ui/v3/internal/xray"
)

func TestTrafficMultiplier(t *testing.T) {
	for in, want := range map[string]float64{"": 1, "1.5": 1.5, "abc": 1, "-2": 1, "NaN": 1, "Inf": 1} {
		t.Setenv("XUI_TRAFFIC_MULTIPLIER", in)
		if got := trafficMultiplier(); got != want {
			t.Errorf("%q: got %v, want %v", in, got, want)
		}
	}
	c := []*xray.ClientTraffic{{Up: 100, Down: 1000}}
	applyTrafficMultiplier(c, 1.5)
	if c[0].Up != 150 || c[0].Down != 1500 {
		t.Errorf("got %d/%d", c[0].Up, c[0].Down)
	}
}
