package sports

import (
	"fmt"
	"math"
	"slices"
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
	base := PersonalBest{Sport: s.Sport.String(), ActivityID: activityID, StartedAt: s.StartTime.UTC().Format(time.RFC3339)}
	// Pool distance comes from counted lengths; record distance is too coarse there.
	if s.Sport == fit.SportSwimming && s.PoolLength > 0 {
		if lengths := a.SessionLengths(s); len(lengths) > 0 {
			return poolBests(base, lengths, s.PoolLength)
		}
	}
	records := a.SessionRecords(s)
	bests := make([]PersonalBest, 0, 5)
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
		if s.Sport == fit.SportCycling {
			best.Detail = fmt.Sprintf("%.1f km/h", float64(km)*3600/seconds)
		}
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

func poolBests(base PersonalBest, lengths []fit.Length, poolLength float64) []PersonalBest {
	bests := make([]PersonalBest, 0, 6)
	for _, meters := range []int{50, 100, 200, 400, 1000, 1500} {
		count := int(math.Round(float64(meters) / poolLength))
		// Skip distances this pool can't measure, such as 50 m in a 25 yd pool.
		if count < 1 || math.Abs(float64(count)*poolLength-float64(meters)) > 0.5 {
			continue
		}
		seconds := fastestLengths(lengths, count).Seconds()
		if seconds == 0 {
			continue
		}
		best := base
		best.Key = fmt.Sprintf("swim-%dm", meters)
		best.Label = fmt.Sprintf("Fastest %d m", meters)
		best.RawValue = seconds
		best.Value = swimTime(seconds)
		best.Detail = swimTime(seconds*100/float64(meters)) + " /100m"
		bests = append(bests, best)
	}
	return bests
}

// fastestLengths returns the quickest run of count lengths swum without rest or drills.
func fastestLengths(lengths []fit.Length, count int) time.Duration {
	shortest := shortestPlausibleLength(lengths)
	var best, window time.Duration
	run := 0
	for i, l := range lengths {
		if !swum(l) || l.TimerTime < shortest {
			run, window = 0, 0
			continue
		}
		// Start times have 1s resolution, so only a larger gap is a rest.
		if run > 0 && l.StartTime.Sub(lengths[i-1].StartTime.Add(lengths[i-1].ElapsedTime)) > time.Second {
			run, window = 0, 0
		}
		run++
		window += l.TimerTime
		if run > count {
			window -= lengths[i-count].TimerTime
			run = count
		}
		if run == count && (best == 0 || window < best) {
			best = window
		}
	}
	return best
}

// shortestPlausibleLength rejects the fragments a watch records when it splits one length in two.
func shortestPlausibleLength(lengths []fit.Length) time.Duration {
	var times []time.Duration
	for _, l := range lengths {
		if swum(l) {
			times = append(times, l.TimerTime)
		}
	}
	if len(times) == 0 {
		return 0
	}
	slices.Sort(times)
	return times[len(times)/2] * 6 / 10
}

func swum(l fit.Length) bool {
	return l.Active && l.TimerTime > 0 && !(l.HasStroke && l.Stroke == fit.StrokeDrill)
}

func swimTime(seconds float64) string {
	tenths := int(math.Round(seconds * 10))
	return fmt.Sprintf("%d:%02d.%d", tenths/600, tenths/10%60, tenths%10)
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
