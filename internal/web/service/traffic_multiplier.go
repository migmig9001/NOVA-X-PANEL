package service

import (
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/mhsanaei/3x-ui/v3/internal/xray"
)

// trafficMultiplier reads XUI_TRAFFIC_MULTIPLIER (e.g. 1.5). Unset or invalid means 1.
func trafficMultiplier() float64 {
	m, err := strconv.ParseFloat(strings.TrimSpace(os.Getenv("XUI_TRAFFIC_MULTIPLIER")), 64)
	if err != nil || !(m > 0) || m > 100 {
		return 1
	}
	return m
}

// scaleBytes returns the charged size of n real bytes.
func scaleBytes(n int64, m float64) int64 {
	if m == 1 {
		return n
	}
	return int64(math.Round(float64(n) * m))
}

// applyTrafficMultiplier scales the usage charged to clients.
func applyTrafficMultiplier(traffics []*xray.ClientTraffic, m float64) {
	for _, t := range traffics {
		t.Up = scaleBytes(t.Up, m)
		t.Down = scaleBytes(t.Down, m)
	}
}
