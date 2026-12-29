package sports

import (
	"math"
	"slices"

	"app/support/fit"
)

const maxSeriesPoints = 600

type Series struct {
	Time     []float64       `json:"time"`     // seconds since session start
	Distance []float64       `json:"distance"` // km
	Channels []RouteGradient `json:"channels"`
}

func BuildSeries(a fit.Activity, s fit.Session) Series {
	return buildSeries(a.SessionRecords(s), s, ForSession(a, s).Gradients)
}

func buildSeries(records []fit.Record, s fit.Session, gradients []Gradient) Series {
	series := Series{Time: []float64{}, Distance: []float64{}, Channels: []RouteGradient{}}
	if len(gradients) == 0 {
		return series
	}
	buckets := min(len(records), maxSeriesPoints)
	cols := make([][]*float64, len(gradients))
	for i := range cols {
		cols[i] = make([]*float64, buckets)
	}
	for j := 0; j < buckets; j++ {
		bucket := records[j*len(records)/buckets : (j+1)*len(records)/buckets]
		var t, dist float64
		sums := make([]float64, len(gradients))
		counts := make([]int, len(gradients))
		for _, r := range bucket {
			t += r.Timestamp.Sub(s.StartTime).Seconds()
			dist += r.Distance
			for i, g := range gradients {
				if v, ok := g.value(r); ok {
					sums[i] += v
					counts[i]++
				}
			}
		}
		n := float64(len(bucket))
		series.Time = append(series.Time, math.Round(t/n))
		series.Distance = append(series.Distance, math.Round(dist/n)/1000)
		for i := range gradients {
			if counts[i] > 0 {
				v := math.Round(sums[i]/float64(counts[i])*10) / 10
				cols[i][j] = &v
			}
		}
	}
	for i, g := range gradients {
		if !slices.ContainsFunc(cols[i], func(v *float64) bool { return v != nil }) {
			continue
		}
		series.Channels = append(series.Channels, RouteGradient{
			Key: g.Key, Label: g.Label, Unit: g.Unit, Invert: g.Invert, Values: cols[i],
		})
	}
	return series
}
