package sports

import (
	"fmt"
	"math"
	"time"

	"app/support/fit"
)

const maxTrendRecordGap = 10 * time.Second

type PersonalBest struct {
	Key        string  `json:"key"`
	Label      string  `json:"label"`
	Sport      string  `json:"sport"`
	Value      string  `json:"value"`
	RawValue   float64 `json:"rawValue"`
	Detail     string  `json:"detail"`
	ActivityID string  `json:"activityId"`
	StartedAt  string  `json:"startedAt"`
}

func SessionBests(activityID string, a fit.Activity, s fit.Session) []PersonalBest {
	records := a.SessionRecords(s)
	bests := make([]PersonalBest, 0, 5)
	base := PersonalBest{Sport: s.Sport.String(), ActivityID: activityID, StartedAt: s.StartTime.UTC().Format(time.RFC3339)}
	for _, km := range []int{1, 5, 10} {
		seconds := fastestDistance(records, float64(km*1000))
		if seconds == 0 {
			continue
		}
		best := base
		best.Key = fmt.Sprintf("distance-%dk", km)
		best.Label = fmt.Sprintf("Fastest %d km", km)
		best.RawValue = seconds
		best.Value = bestTime(seconds)
		best.Detail = bestTime(seconds/float64(km)) + " /km"
		bests = append(bests, best)
	}

	for _, minutes := range []int{20, 5} {
		watts := bestAveragePower(records, float64(minutes*60))
		if watts == 0 {
			continue
		}
		best := base
		best.Key = fmt.Sprintf("power-%dm", minutes)
		best.Label = fmt.Sprintf("Best %d-min power", minutes)
		best.RawValue = watts
		best.Value = fmt.Sprintf("%.0f W", watts)
		best.Detail = "Average power"
		bests = append(bests, best)
	}
	return bests
}

func HeartRateZoneSeconds(a fit.Activity, index int, fallback []uint8) [6]int {
	zones, _ := HeartRateZones(a, index, fallback)
	var times [6]time.Duration
	for _, zone := range zones {
		times[min(zone.Zone, len(times)-1)] += zone.Time
	}
	var result [6]int
	for i, duration := range times {
		result[i] = int(duration.Round(time.Second).Seconds())
	}
	return result
}

func fastestDistance(records []fit.Record, distance float64) float64 {
	best := math.Inf(1)
	validDistance := func(r fit.Record) bool { return r.Distance > 0 || (r.Distance == 0 && r.HasDistance) }
	for start := 0; start < len(records); {
		if !validDistance(records[start]) {
			start++
			continue
		}
		end := start + 1
		for end < len(records) && validDistance(records[end]) &&
			records[end].Distance >= records[end-1].Distance && continuous(records[end-1], records[end]) {
			end++
		}
		segment := records[start:end]
		left, right := 0, 1
		// The elapsed time is linear between windows with an endpoint at a sample.
		for i, r := range segment {
			finish := r.Distance + distance
			if finish <= segment[len(segment)-1].Distance {
				for segment[right].Distance < finish {
					right++
				}
				best = min(best, secondsAtDistance(segment[right-1], segment[right], finish, r.Timestamp))
			}
			begin := r.Distance - distance
			if begin >= segment[0].Distance {
				for left+1 < i && segment[left+1].Distance <= begin {
					left++
				}
				if segment[left].Distance == begin {
					best = min(best, r.Timestamp.Sub(segment[left].Timestamp).Seconds())
				} else {
					best = min(best, -secondsAtDistance(segment[left], segment[left+1], begin, r.Timestamp))
				}
			}
		}
		start = end
	}
	if math.IsInf(best, 1) {
		return 0
	}
	return best
}

func secondsAtDistance(a, b fit.Record, distance float64, origin time.Time) float64 {
	fraction := (distance - a.Distance) / (b.Distance - a.Distance)
	return a.Timestamp.Sub(origin).Seconds() + fraction*b.Timestamp.Sub(a.Timestamp).Seconds()
}

func bestAveragePower(records []fit.Record, seconds float64) float64 {
	var best float64
	energy := make([]float64, len(records))
	for start := 0; start+1 < len(records); {
		end := start
		energy[start] = 0
		for end+1 < len(records) && (records[end].HasPower || records[end].Power > 0) &&
			continuous(records[end], records[end+1]) {
			dt := records[end+1].Timestamp.Sub(records[end].Timestamp).Seconds()
			energy[end+1] = energy[end] + float64(records[end].Power)*dt
			end++
		}

		if records[end].Timestamp.Sub(records[start].Timestamp).Seconds() >= seconds {
			left, right := start, start+1
			for i := start; i <= end; i++ {
				at := records[i].Timestamp
				if records[end].Timestamp.Sub(at).Seconds() >= seconds {
					for records[right].Timestamp.Sub(at).Seconds() < seconds {
						right++
					}
					partial := seconds - records[right-1].Timestamp.Sub(at).Seconds()
					total := energy[right-1] - energy[i] + partial*float64(records[right-1].Power)
					best = max(best, total/seconds)
				}
				if at.Sub(records[start].Timestamp).Seconds() >= seconds {
					for at.Sub(records[left+1].Timestamp).Seconds() > seconds {
						left++
					}
					partial := at.Sub(records[left].Timestamp).Seconds() - seconds
					total := energy[i] - energy[left] - partial*float64(records[left].Power)
					best = max(best, total/seconds)
				}
			}
		}
		start = end + 1
	}
	return best
}

func continuous(a, b fit.Record) bool {
	dt := b.Timestamp.Sub(a.Timestamp)
	return !a.Timestamp.IsZero() && dt > 0 && dt <= maxTrendRecordGap
}

func bestTime(seconds float64) string {
	t := int(math.Round(seconds))
	if t >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", t/3600, t/60%60, t%60)
	}
	return fmt.Sprintf("%d:%02d", t/60, t%60)
}
