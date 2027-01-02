package sports

import (
	"fmt"
	"math"
	"slices"
	"time"

	"app/support/fit"
)

type Segment struct {
	Sport fit.Sport
	fit.Summary
	Lengths    []fit.Length
	Records    []fit.Record
	PoolLength float64
}

// Elapsed restates a segment's duration and average speed against wall-clock time.
func (s Segment) Elapsed() Segment {
	if s.ElapsedTime-s.TimerTime >= time.Second && s.Distance > 0 {
		s.AvgSpeed = s.Distance / s.ElapsedTime.Seconds()
	}
	s.TimerTime = max(s.TimerTime, s.ElapsedTime)
	return s
}

func SessionSegment(a fit.Activity, s fit.Session) Segment {
	return Segment{
		Sport:      s.Sport,
		Summary:    s.Summary,
		Lengths:    a.SessionLengths(s),
		Records:    a.SessionRecords(s),
		PoolLength: s.PoolLength,
	}
}

func LapSegments(a fit.Activity, s fit.Session) []Segment {
	laps := a.SessionLaps(s)
	segs := make([]Segment, 0, len(laps))
	for _, l := range laps {
		segs = append(segs, Segment{
			Sport:      s.Sport,
			Summary:    l.Summary,
			Lengths:    a.LapLengths(l),
			PoolLength: s.PoolLength,
		})
	}
	return segs
}

func LengthSegments(lap Segment) []Segment {
	segs := make([]Segment, 0, len(lap.Lengths))
	for _, l := range lap.Lengths {
		seg := Segment{
			Sport:      lap.Sport,
			PoolLength: lap.PoolLength,
			Lengths:    []fit.Length{l},
			Summary: fit.Summary{
				StartTime:   l.StartTime,
				ElapsedTime: l.ElapsedTime,
				TimerTime:   l.TimerTime,
				AvgSpeed:    l.AvgSpeed,
				AvgCadence:  l.Cadence,
			},
		}
		if l.Active {
			seg.Distance = lap.PoolLength
		}
		segs = append(segs, seg)
	}
	return segs
}

type Metric struct {
	Key   string
	Label string
	value func(Segment) (string, bool)
}

func (m Metric) Value(seg Segment) (string, bool) {
	return m.value(seg)
}

func metric(key, label string, value func(Segment) (string, bool)) Metric {
	return Metric{Key: key, Label: label, value: value}
}

var (
	metricStart = metric("start", "Start", func(s Segment) (string, bool) {
		return s.StartTime.UTC().Format("2006-01-02 15:04"), !s.StartTime.IsZero()
	})
	metricDuration = metric("duration", "Duration", func(s Segment) (string, bool) {
		return s.TimerTime.Round(time.Second).String(), s.TimerTime > 0
	})
	metricElapsed = metric("elapsed", "Elapsed", func(s Segment) (string, bool) {
		return s.ElapsedTime.Round(time.Second).String(), s.ElapsedTime > 0
	})
	metricDistanceKm = metric("distance", "Distance", func(s Segment) (string, bool) {
		return fmt.Sprintf("%.2f km", s.Distance/1000), s.Distance > 0
	})
	metricDistanceM = metric("distance", "Distance", func(s Segment) (string, bool) {
		return fmt.Sprintf("%.0f m", s.Distance), s.Distance > 0
	})
	metricSpeedKmh = metric("pace", "Speed", func(s Segment) (string, bool) {
		return fmt.Sprintf("%.1f km/h", s.AvgSpeed*3.6), s.AvgSpeed > 0
	})
	metricMaxSpeedKmh = metric("maxSpeed", "Max speed", func(s Segment) (string, bool) {
		return fmt.Sprintf("%.1f km/h", s.MaxSpeed*3.6), s.MaxSpeed > 0
	})
	metricPaceKm = metric("pace", "Pace", func(s Segment) (string, bool) {
		return minSec(1000/s.AvgSpeed) + " /km", s.AvgSpeed > 0
	})
	metricPace100m = metric("pace", "Pace", func(s Segment) (string, bool) {
		return minSec(100/s.AvgSpeed) + " /100m", s.AvgSpeed > 0
	})
	metricSwolf = metric("swolf", "SWOLF", func(s Segment) (string, bool) {
		sw := fit.Swolf(s.Lengths)
		return fmt.Sprintf("%d", sw), sw > 0
	})
	metricStroke = metric("stroke", "Stroke", func(s Segment) (string, bool) {
		if len(s.Lengths) == 0 {
			return "", false
		}
		var stroke fit.SwimStroke
		active := 0
		for _, l := range s.Lengths {
			if !l.Active {
				continue
			}
			active++
			if !l.HasStroke {
				return "", false
			}
			if active == 1 {
				stroke = l.Stroke
			} else if l.Stroke != stroke {
				return "mixed", true
			}
		}
		if active == 0 {
			return "Rest", true
		}
		return stroke.String(), true
	})
	metricStrokes = metric("strokes", "Strokes", func(s Segment) (string, bool) {
		var total uint16
		for _, l := range s.Lengths {
			if l.Active {
				total += l.Strokes
			}
		}
		return fmt.Sprintf("%d", total), total > 0
	})
	metricStrokeRate = metric("strokeRate", "Stroke rate", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d spm", s.AvgCadence), s.AvgCadence > 0
	})
	metricPoolLength = metric("poolLength", "Pool length", func(s Segment) (string, bool) {
		return fmt.Sprintf("%.0f m", s.PoolLength), s.PoolLength > 0
	})
	metricAvgHR = metric("avgHeartRate", "Avg HR", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d bpm", s.AvgHeartRate), s.AvgHeartRate > 0
	})
	metricMaxHR = metric("maxHeartRate", "Max HR", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d bpm", s.MaxHeartRate), s.MaxHeartRate > 0
	})
	metricCalories = metric("calories", "Calories", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d kcal", s.Calories), s.Calories > 0
	})
	metricAscent = metric("ascent", "Ascent", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d m", s.TotalAscent), s.TotalAscent > 0
	})
	metricDescent = metric("descent", "Descent", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d m", s.TotalDescent), s.TotalDescent > 0
	})
	metricCadenceRpm = metric("cadence", "Cadence", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d rpm", s.AvgCadence), s.AvgCadence > 0
	})
	metricMaxCadenceRpm = metric("maxCadence", "Max cadence", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d rpm", s.MaxCadence), s.MaxCadence > 0
	})
	metricCadenceSpm = metric("cadence", "Cadence", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d spm", 2*int(s.AvgCadence)), s.AvgCadence > 0
	})
	metricMaxCadenceSpm = metric("maxCadence", "Max cadence", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d spm", 2*int(s.MaxCadence)), s.MaxCadence > 0
	})
	metricAvgPower = metric("power", "Avg power", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d W", s.AvgPower), s.HasAvgPower
	})
	metricMaxPower = metric("maxPower", "Max power", func(s Segment) (string, bool) {
		return fmt.Sprintf("%d W", s.MaxPower), s.HasMaxPower
	})
	metricAvgTemp = metric("avgTemperature", "Avg temp", func(s Segment) (string, bool) {
		var sum float64
		var count int
		for _, r := range s.Records {
			if r.HasTemperature {
				sum += float64(r.Temperature)
				count++
			}
		}
		if count == 0 {
			return "", false
		}
		return fmt.Sprintf("%.1f °C", sum/float64(count)), true
	})
)

func minSec(seconds float64) string {
	total := int(math.Round(seconds))
	return fmt.Sprintf("%d:%02d", total/60, total%60)
}

type Definition struct {
	Summary   []Metric
	Laps      []Metric
	Lengths   []Metric
	Gradients []Gradient
}

func (d Definition) HasMap() bool {
	return len(d.Gradients) > 0
}

func For(s fit.Sport) Definition {
	switch s {
	case fit.SportSwimming:
		return swimming
	case fit.SportCycling:
		return cycling
	case fit.SportRunning:
		return running
	case fit.SportWalking:
		return walking
	default:
		return generic
	}
}

func (d Definition) Lookup(key string) (Metric, bool) {
	for _, m := range d.Summary {
		if m.Key == key {
			return m, true
		}
	}
	return Metric{}, false
}

var swimming = Definition{
	Summary: []Metric{metricDuration, metricElapsed, metricDistanceM, metricPace100m, metricSwolf, metricPoolLength, metricAvgHR, metricMaxHR, metricCalories, metricAvgTemp},
	Laps:    []Metric{metricStart, metricDuration, metricDistanceM, metricPace100m, metricSwolf, metricAvgHR, metricMaxHR},
	Lengths: []Metric{metricStroke, metricDuration, metricPace100m, metricStrokes, metricSwolf, metricStrokeRate},
}

var cycling = Definition{
	Summary:   []Metric{metricDuration, metricElapsed, metricDistanceKm, metricSpeedKmh, metricMaxSpeedKmh, metricCadenceRpm, metricMaxCadenceRpm, metricAvgPower, metricMaxPower, metricAscent, metricDescent, metricAvgHR, metricMaxHR, metricCalories, metricAvgTemp},
	Laps:      []Metric{metricStart, metricDuration, metricDistanceKm, metricSpeedKmh, metricCadenceRpm, metricAvgPower, metricAvgHR, metricMaxHR},
	Gradients: []Gradient{gradientSpeedKmh, gradientHeartRate, gradientElevation, gradientCadenceRpm, gradientPower, gradientTemperature},
}

var walking = Definition{
	Summary:   []Metric{metricDuration, metricElapsed, metricDistanceKm, metricPaceKm, metricCadenceSpm, metricMaxCadenceSpm, metricAscent, metricDescent, metricAvgHR, metricMaxHR, metricCalories, metricAvgTemp},
	Laps:      []Metric{metricStart, metricDuration, metricDistanceKm, metricPaceKm, metricCadenceSpm, metricAvgHR, metricMaxHR},
	Gradients: []Gradient{gradientPaceKm, gradientHeartRate, gradientElevation, gradientCadenceSpm, gradientTemperature},
}

var running = Definition{
	Summary:   []Metric{metricDuration, metricElapsed, metricDistanceKm, metricPaceKm, metricCadenceSpm, metricMaxCadenceSpm, metricAvgPower, metricMaxPower, metricAscent, metricDescent, metricAvgHR, metricMaxHR, metricCalories, metricAvgTemp},
	Laps:      []Metric{metricStart, metricDuration, metricDistanceKm, metricPaceKm, metricCadenceSpm, metricAvgPower, metricAvgHR, metricMaxHR},
	Gradients: []Gradient{gradientPaceKm, gradientHeartRate, gradientElevation, gradientCadenceSpm, gradientPower, gradientTemperature},
}

var generic = Definition{
	Summary: []Metric{metricDuration, metricElapsed, metricDistanceKm, metricSpeedKmh, metricAvgHR, metricMaxHR, metricCalories, metricAvgTemp},
	Laps:    []Metric{metricStart, metricDuration, metricDistanceKm, metricSpeedKmh, metricAvgHR, metricMaxHR},
}

type Gradient struct {
	Key, Label, Unit string
	Invert           bool // true when a higher value means slower (pace), so fast colors like speed
	value            func(fit.Record) (float64, bool)
	summaryAvg       func(fit.Summary) (float64, bool)
	summaryMax       func(fit.Summary) (float64, bool)
}

func gradient(
	key, label, unit string,
	invert bool,
	value func(fit.Record) (float64, bool),
	summaryAvg, summaryMax func(fit.Summary) (float64, bool),
) Gradient {
	return Gradient{
		Key: key, Label: label, Unit: unit, Invert: invert,
		value: value, summaryAvg: summaryAvg, summaryMax: summaryMax,
	}
}

var (
	gradientSpeedKmh = gradient("speed", "Speed", "km/h", false,
		func(r fit.Record) (float64, bool) { return r.Speed * 3.6, r.HasSpeed || r.Speed > 0 },
		func(s fit.Summary) (float64, bool) { return s.AvgSpeed * 3.6, s.AvgSpeed > 0 },
		func(s fit.Summary) (float64, bool) { return s.MaxSpeed * 3.6, s.MaxSpeed > 0 },
	)
	gradientPaceKm = gradient("pace", "Pace", "/km", true,
		func(r fit.Record) (float64, bool) {
			if r.Speed < 0.5 {
				return 0, false
			}
			return 1000 / r.Speed, true
		},
		func(s fit.Summary) (float64, bool) {
			if s.AvgSpeed <= 0 {
				return 0, false
			}
			return 1000 / s.AvgSpeed, true
		},
		func(s fit.Summary) (float64, bool) {
			if s.MaxSpeed <= 0 {
				return 0, false
			}
			return 1000 / s.MaxSpeed, true
		},
	)
	gradientHeartRate = gradient("heartRate", "Heart rate", "bpm", false,
		func(r fit.Record) (float64, bool) { return float64(r.HeartRate), r.HeartRate > 0 },
		func(s fit.Summary) (float64, bool) { return float64(s.AvgHeartRate), s.AvgHeartRate > 0 },
		func(s fit.Summary) (float64, bool) { return float64(s.MaxHeartRate), s.MaxHeartRate > 0 },
	)
	gradientElevation = gradient("elevation", "Elevation", "m", false,
		func(r fit.Record) (float64, bool) { return r.Altitude, r.HasAltitude },
		nil, nil,
	)
	gradientCadenceRpm = gradient("cadence", "Cadence", "rpm", false,
		func(r fit.Record) (float64, bool) { return float64(r.Cadence), r.Cadence > 0 },
		func(s fit.Summary) (float64, bool) { return float64(s.AvgCadence), s.AvgCadence > 0 },
		func(s fit.Summary) (float64, bool) { return float64(s.MaxCadence), s.MaxCadence > 0 },
	)
	gradientCadenceSpm = gradient("cadence", "Cadence", "spm", false,
		func(r fit.Record) (float64, bool) { return 2 * float64(r.Cadence), r.Cadence > 0 },
		func(s fit.Summary) (float64, bool) { return 2 * float64(s.AvgCadence), s.AvgCadence > 0 },
		func(s fit.Summary) (float64, bool) { return 2 * float64(s.MaxCadence), s.MaxCadence > 0 },
	)
	gradientPower = gradient("power", "Power", "W", false,
		func(r fit.Record) (float64, bool) { return float64(r.Power), r.HasPower },
		func(s fit.Summary) (float64, bool) { return float64(s.AvgPower), s.HasAvgPower },
		func(s fit.Summary) (float64, bool) { return float64(s.MaxPower), s.HasMaxPower },
	)
	gradientTemperature = gradient("temperature", "Temperature", "°C", false,
		func(r fit.Record) (float64, bool) { return float64(r.Temperature), r.HasTemperature },
		nil, nil,
	)
)

type RouteGradient struct {
	Key    string     `json:"key"`
	Label  string     `json:"label"`
	Unit   string     `json:"unit"`
	Invert bool       `json:"invert"`
	Values []*float64 `json:"values"` // parallel to the owning Points/Time; null where the record lacks the value
}

type Route struct {
	Points    [][2]float64    `json:"points"`
	Time      []float64       `json:"time"`
	Gradients []RouteGradient `json:"gradients"`
}

func BuildRoute(a fit.Activity, s fit.Session) Route {
	route := Route{Points: make([][2]float64, 0), Time: make([]float64, 0), Gradients: make([]RouteGradient, 0)}
	d := For(s.Sport)
	if !d.HasMap() {
		return route
	}
	var records []fit.Record
	for _, r := range a.SessionRecords(s) {
		if r.HasPosition {
			records = append(records, r)
		}
	}
	compareTime := func(a, b fit.Record) int { return a.Timestamp.Compare(b.Timestamp) }
	if !slices.IsSortedFunc(records, compareTime) {
		slices.SortStableFunc(records, compareTime)
	}
	cols := make([][]*float64, len(d.Gradients))
	for i := range cols {
		cols[i] = make([]*float64, len(records))
	}
	for j, r := range records {
		route.Points = append(route.Points, [2]float64{
			math.Round(r.Latitude*1e5) / 1e5,
			math.Round(r.Longitude*1e5) / 1e5,
		})
		route.Time = append(route.Time, math.Round(r.Timestamp.Sub(s.StartTime).Seconds()))
		for i, g := range d.Gradients {
			if v, ok := g.value(r); ok {
				v = math.Round(v*10) / 10
				cols[i][j] = &v
			}
		}
	}
	for i, g := range d.Gradients {
		if !slices.ContainsFunc(cols[i], func(v *float64) bool { return v != nil }) {
			continue
		}
		route.Gradients = append(route.Gradients, RouteGradient{
			Key: g.Key, Label: g.Label, Unit: g.Unit, Invert: g.Invert, Values: cols[i],
		})
	}
	return route
}

type Value struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
}

func Values(metrics []Metric, seg Segment) []Value {
	vals := make([]Value, 0, len(metrics))
	for _, m := range metrics {
		if v, ok := m.Value(seg); ok {
			vals = append(vals, Value{Key: m.Key, Label: m.Label, Value: v})
		}
	}
	return vals
}
