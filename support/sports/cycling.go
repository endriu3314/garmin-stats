package sports

import (
	"fmt"
	"slices"
	"sort"
	"time"

	"app/support/fit"
)

type CyclingPower struct {
	NormalizedPower          *float64     `json:"normalizedPower,omitempty"`
	LeftBalance              *float64     `json:"leftBalance,omitempty"`
	Curve                    []PowerPoint `json:"curve"`
	Zones                    []PowerZone  `json:"zones"`
	ZonesSource              string       `json:"zonesSource,omitempty"`
	FunctionalThresholdPower *float64     `json:"functionalThresholdPower,omitempty"`
	Laps                     []PowerLap   `json:"laps,omitempty"`
}

type PowerLap struct {
	Number          int      `json:"number"`
	NormalizedPower *float64 `json:"normalizedPower,omitempty"`
	LeftBalance     *float64 `json:"leftBalance,omitempty"`
}

type PowerPoint struct {
	Seconds int     `json:"seconds"`
	Watts   float64 `json:"watts"`
}

type PowerZone struct {
	Range   string  `json:"range"`
	Time    string  `json:"time"`
	Percent float64 `json:"percent"`
}

func BuildCyclingPower(a fit.Activity, i int, fallback func() ([]uint16, string)) *CyclingPower {
	s := a.Sessions[i]
	if s.Sport != fit.SportCycling {
		return nil
	}
	records := a.SessionRecords(s)
	power := &CyclingPower{
		NormalizedPower: s.NormalizedPower,
		LeftBalance:     s.LeftBalance,
		Curve:           powerCurve(records),
	}
	for j, l := range a.SessionLaps(s) {
		if l.NormalizedPower != nil || l.LeftBalance != nil {
			power.Laps = append(power.Laps, PowerLap{Number: j + 1, NormalizedPower: l.NormalizedPower, LeftBalance: l.LeftBalance})
		}
	}
	if power.LeftBalance == nil {
		var sum float64
		var n int
		for _, r := range records {
			if r.LeftBalance != nil {
				sum += *r.LeftBalance
				n++
			}
		}
		if n > 0 {
			avg := sum / float64(n)
			power.LeftBalance = &avg
		}
	}
	t := a.SessionPowerZones(i)
	power.FunctionalThresholdPower = t.FunctionalThresholdPower
	power.Zones = powerZones(t.PowerZoneHighBoundary, t.TimeInPowerZone)
	if len(power.Zones) > 0 {
		power.ZonesSource = "Recorded by device"
	} else if hasPowerIntervals(records) {
		bounds := t.PowerZoneHighBoundary
		source := "Calculated from power samples using zones from this activity"
		if len(bounds) == 0 && fallback != nil {
			var id string
			bounds, id = fallback()
			source = "Calculated from power samples using zones from " + id
		}
		if len(bounds) > 0 {
			times := make([]time.Duration, len(bounds)+1)
			for j := 0; j+1 < len(records); j++ {
				if dt := powerInterval(records[j], records[j+1]); dt > 0 {
					slot := sort.Search(len(bounds), func(k int) bool { return records[j].Power <= bounds[k] })
					times[slot] += dt
				}
			}
			power.Zones = powerZones(bounds, times)
			power.ZonesSource = source
		}
	}
	if power.NormalizedPower == nil && power.LeftBalance == nil && len(power.Curve) == 0 && len(power.Zones) == 0 && len(power.Laps) == 0 {
		return nil
	}
	return power
}

func powerZones(bounds []uint16, times []time.Duration) []PowerZone {
	zones := make([]PowerZone, 0, len(times))
	var total time.Duration
	for _, t := range times {
		total += t
	}
	if total == 0 {
		return zones
	}
	for i, t := range times {
		z := PowerZone{Time: t.Round(time.Second).String(), Percent: float64(t) / float64(total) * 100}
		switch {
		case len(bounds) == 0:
		case i == 0:
			z.Range = fmt.Sprintf("≤ %d W", bounds[i])
		case i < len(bounds):
			z.Range = fmt.Sprintf("%d–%d W", int(bounds[i-1])+1, bounds[i])
		case i == len(bounds):
			z.Range = fmt.Sprintf("> %d W", bounds[i-1])
		}
		zones = append(zones, z)
	}
	return zones
}

func powerInterval(cur, next fit.Record) time.Duration {
	if !cur.HasPower && cur.Power == 0 {
		return 0
	}
	dt := next.Timestamp.Sub(cur.Timestamp)
	if dt <= 0 || dt > 10*time.Second {
		return 0
	}
	return dt
}

func hasPowerIntervals(records []fit.Record) bool {
	for i := 0; i+1 < len(records); i++ {
		if powerInterval(records[i], records[i+1]) > 0 {
			return true
		}
	}
	return false
}

func powerCurve(records []fit.Record) []PowerPoint {
	durations := [...]int{5, 15, 30, 60, 120, 300, 600, 1200, 3600}
	best := [len(durations)]float64{}
	fits := [len(durations)]bool{}
	for start := 0; start+1 < len(records); {
		times, work := []float64{0}, []float64{0}
		for end := start; end+1 < len(records); end++ {
			dt := powerInterval(records[end], records[end+1]).Seconds()
			start = end + 1
			if dt == 0 {
				break
			}
			times = append(times, times[len(times)-1]+dt)
			work = append(work, work[len(work)-1]+dt*float64(records[end].Power))
		}
		total := times[len(times)-1]
		if total < float64(durations[0]) {
			continue
		}
		workAt := func(t float64) float64 {
			i, exact := slices.BinarySearch(times, t)
			if exact {
				return work[i]
			}
			return work[i-1] + (t-times[i-1])*(work[i]-work[i-1])/(times[i]-times[i-1])
		}
		for i, seconds := range durations {
			d := float64(seconds)
			if d > total {
				break
			}
			fits[i] = true
			// The rolling integral can peak only when a window edge meets a sample boundary.
			for j, t := range times {
				if t+d <= total {
					best[i] = max(best[i], (workAt(t+d)-work[j])/d)
				}
				if t >= d {
					best[i] = max(best[i], (work[j]-workAt(t-d))/d)
				}
			}
		}
	}
	curve := make([]PowerPoint, 0, len(durations))
	for i, d := range durations {
		if fits[i] {
			curve = append(curve, PowerPoint{Seconds: d, Watts: best[i]})
		}
	}
	return curve
}
