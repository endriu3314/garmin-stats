package sports

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"app/support/fit"
)

func IsOpenWater(a fit.Activity, s fit.Session) bool {
	if s.Sport != fit.SportSwimming {
		return false
	}
	if s.SubSport == fit.SubSportOpenWater {
		return true
	}
	return s.SubSport != fit.SubSportLapSwimming && len(a.SessionLengths(s)) == 0 &&
		slices.ContainsFunc(a.SessionRecords(s), func(r fit.Record) bool { return r.HasPosition })
}

func OpenWaterMetrics(a fit.Activity, s fit.Session) []Value {
	if !IsOpenWater(a, s) {
		return nil
	}
	var metrics []Value
	distance := s.Distance
	if distance <= 0 {
		for _, r := range a.SessionRecords(s) {
			distance = max(distance, r.Distance)
		}
	}
	if distance > 0 {
		metrics = append(metrics, Value{"distance", "Distance", fmt.Sprintf("%.0f m", distance)})
	}
	speed := s.AvgSpeed
	if speed <= 0 && s.TimerTime > 0 {
		speed = distance / s.TimerTime.Seconds()
	}
	if speed > 0 {
		metrics = append(metrics, Value{"pace", "Average pace", minSec(100/speed) + " /100m"})
	}
	if s.AvgCadence > 0 {
		metrics = append(metrics, Value{"strokeRate", "Average stroke rate", fmt.Sprintf("%d spm", s.AvgCadence)})
	}
	if s.TotalCycles != nil {
		metrics = append(metrics, Value{"strokes", "Total strokes", fmt.Sprintf("%.0f", *s.TotalCycles)})
	}
	return metrics
}

type SwimLength struct {
	Index    int     `json:"index"` // 1-based, active lengths only, across session
	Lap      int     `json:"lap"`   // 1-based lap number it belongs to
	Start    float64 `json:"start"` // seconds from session start
	Duration float64 `json:"duration"`
	Pace     float64 `json:"pace"` // seconds per 100m; 0 if no speed
	Strokes  int     `json:"strokes"`
	Swolf    int     `json:"swolf"` // timer seconds + strokes; 0 if strokes == 0
	Stroke   string  `json:"stroke"`
}

type SwimInterval struct {
	Start    float64 `json:"start"` // seconds from session start
	Duration float64 `json:"duration"`
	Rest     bool    `json:"rest"`
	Stroke   string  `json:"stroke"` // stroke of the run ("mixed" only when lengths report it)
}

type SwimHeartRate struct {
	T   float64 `json:"t"` // seconds from session start
	Bpm int     `json:"bpm"`
}

type SwimStrokeTotal struct {
	Stroke   string  `json:"stroke"`
	Lengths  int     `json:"lengths"`
	Distance float64 `json:"distance"`
	Duration float64 `json:"duration"`
}

type Swim struct {
	Lengths   []SwimLength      `json:"lengths"`
	Intervals []SwimInterval    `json:"intervals"`
	HeartRate []SwimHeartRate   `json:"heartRate"`
	Strokes   []SwimStrokeTotal `json:"strokes"`
}

func BuildSwim(a fit.Activity, s fit.Session) Swim {
	swim := Swim{
		Lengths:   []SwimLength{},
		Intervals: []SwimInterval{},
		HeartRate: []SwimHeartRate{},
		Strokes:   []SwimStrokeTotal{},
	}
	if s.Sport != fit.SportSwimming || s.SubSport == fit.SubSportOpenWater {
		return swim
	}
	lengths := a.SessionLengths(s)
	if len(lengths) == 0 {
		return swim
	}

	lapOf := make(map[uint16]int)
	for i, l := range a.SessionLaps(s) {
		for _, le := range a.LapLengths(l) {
			lapOf[le.Index] = i + 1
		}
	}

	totals := make(map[string]*SwimStrokeTotal)
	for _, l := range lengths {
		if !l.Active {
			continue
		}
		sl := SwimLength{
			Index:    len(swim.Lengths) + 1,
			Lap:      lapOf[l.Index],
			Start:    l.StartTime.Sub(s.StartTime).Seconds(),
			Duration: l.TimerTime.Seconds(),
			Strokes:  int(l.Strokes),
		}
		if l.AvgSpeed > 0 {
			sl.Pace = math.Round(1000/l.AvgSpeed) / 10
		}
		if l.Strokes > 0 {
			sl.Swolf = int(math.Round(l.TimerTime.Seconds() + float64(l.Strokes)))
		}
		stroke := ""
		if l.HasStroke {
			stroke = l.Stroke.String()
			sl.Stroke = stroke
		}
		swim.Lengths = append(swim.Lengths, sl)

		t := totals[stroke]
		if t == nil {
			t = &SwimStrokeTotal{Stroke: stroke}
			totals[stroke] = t
		}
		t.Lengths++
		t.Distance += s.PoolLength
		t.Duration += l.TimerTime.Seconds()
	}

	pushRest := func(start, duration float64) {
		if duration <= 0 {
			return
		}
		if n := len(swim.Intervals); n > 0 && swim.Intervals[n-1].Rest {
			swim.Intervals[n-1].Duration += duration
		} else {
			swim.Intervals = append(swim.Intervals, SwimInterval{Start: start, Duration: duration, Rest: true})
		}
	}
	prevEnd := s.StartTime
	for i, l := range lengths {
		start := l.StartTime.Sub(s.StartTime).Seconds()
		if i > 0 {
			if gap := l.StartTime.Sub(prevEnd).Seconds(); gap > 1 {
				pushRest(prevEnd.Sub(s.StartTime).Seconds(), gap)
			}
		}
		if l.Active {
			stroke := ""
			if l.HasStroke {
				stroke = l.Stroke.String()
			}
			if n := len(swim.Intervals); n > 0 && !swim.Intervals[n-1].Rest && swim.Intervals[n-1].Stroke == stroke {
				swim.Intervals[n-1].Duration += l.ElapsedTime.Seconds()
			} else {
				swim.Intervals = append(swim.Intervals, SwimInterval{Start: start, Duration: l.ElapsedTime.Seconds(), Stroke: stroke})
			}
		} else {
			pushRest(start, l.ElapsedTime.Seconds())
		}
		prevEnd = l.StartTime.Add(l.ElapsedTime)
	}

	for _, r := range a.SessionRecords(s) {
		if r.HeartRate > 0 {
			swim.HeartRate = append(swim.HeartRate, SwimHeartRate{
				T:   r.Timestamp.Sub(s.StartTime).Seconds(),
				Bpm: int(r.HeartRate),
			})
		}
	}
	if len(swim.HeartRate) > 600 {
		hr := make([]SwimHeartRate, 0, 600)
		step := float64(len(swim.HeartRate)-1) / 599
		for i := 0; i < 600; i++ {
			hr = append(hr, swim.HeartRate[int(math.Round(float64(i)*step))])
		}
		swim.HeartRate = hr
	}

	for _, t := range totals {
		swim.Strokes = append(swim.Strokes, *t)
	}
	slices.SortFunc(swim.Strokes, func(a, b SwimStrokeTotal) int {
		return cmp.Compare(b.Distance, a.Distance)
	})

	return swim
}
