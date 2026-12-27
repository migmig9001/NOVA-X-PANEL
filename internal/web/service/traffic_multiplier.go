package service

import (
	"math"

	"gorm.io/gorm"

	"github.com/mhsanaei/3x-ui/v3/internal/database/model"
	"github.com/mhsanaei/3x-ui/v3/internal/xray"
)

func normalizeMultiplier(m float64) float64 {
	if !(m > 0) || m > 100 {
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

func inboundMultiplier(tx *gorm.DB, tag string) (float64, error) {
	var values []float64
	err := tx.Model(&model.Inbound{}).Where("tag = ? AND node_id IS NULL", tag).
		Pluck("COALESCE(traffic_multiplier, 1)", &values).Error
	if err != nil || len(values) == 0 {
		return 1, err
	}
	return normalizeMultiplier(values[0]), nil
}

// applyClientMultipliers scales client usage. Xray reports usage per user, not
// per inbound, so a user on several enabled inbounds is charged the lowest one.
func applyClientMultipliers(tx *gorm.DB, traffics []*xray.ClientTraffic) error {
	for _, t := range traffics {
		var values []float64
		err := tx.Model(&model.Inbound{}).
			Joins("JOIN client_inbounds ON client_inbounds.inbound_id = inbounds.id").
			Joins("JOIN clients ON clients.id = client_inbounds.client_id").
			Where("clients.email = ? AND inbounds.node_id IS NULL AND inbounds.enable = ?", t.Email, true).
			Pluck("COALESCE(inbounds.traffic_multiplier, 1)", &values).Error
		if err != nil {
			return err
		}
		m := 0.0
		for _, v := range values {
			if v = normalizeMultiplier(v); m == 0 || v < m {
				m = v
			}
		}
		m = normalizeMultiplier(m)
		t.Up, t.Down = scaleBytes(t.Up, m), scaleBytes(t.Down, m)
	}
	return nil
}
