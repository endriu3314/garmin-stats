package sports

import (
	"time"

	"app/support/fit"
)

type HeartRateZone struct {
	Zone    int
	Low     uint8
	High    uint8
	Time    time.Duration
	Percent float64
}

func HeartRateZones(a fit.Activity, i int, fallback []uint8) ([]HeartRateZone, bool) {
	var boundaries []uint8
	var times []time.Duration
	recorded := false
	if t, ok := a.SessionTimeInZone(i); ok {
		recorded = true
		boundaries = t.HeartRateZoneHighBoundary
		times = t.TimeInHeartRateZone
	} else if len(fallback) > 0 && i < len(a.Sessions) {
		boundaries = fallback
		times = fit.TimeInHeartRateZones(a.SessionRecords(a.Sessions[i]), fallback)
	} else {
		return nil, false
	}

	var total time.Duration
	for _, t := range times {
		total += t
	}
	if total == 0 {
		return nil, recorded
	}

	zones := make([]HeartRateZone, len(boundaries))
	for k := range zones {
		zones[k] = HeartRateZone{Zone: k, High: boundaries[k]}
		if k > 0 {
			zones[k].Low = boundaries[k-1]
		}
		if k < len(times) {
			zones[k].Time = times[k]
		}
	}
	for k := len(boundaries); k < len(times); k++ {
		zones[len(zones)-1].Time += times[k]
	}
	for k := range zones {
		zones[k].Percent = float64(zones[k].Time) / float64(total) * 100
	}
	return zones, recorded
}
