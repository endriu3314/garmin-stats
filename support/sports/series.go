package sports

import (
	"math"
	"slices"
	"time"

	"app/support/fit"
)

const (
	maxSeriesPoints = 600
	seriesPauseGap  = 10 * time.Second
)

type SeriesChannel struct {
	Key    string     `json:"key"`
	Label  string     `json:"label"`
	Unit   string     `json:"unit"`
	Invert bool       `json:"invert"`
	Avg    float64    `json:"avg"`
	Max    float64    `json:"max"` // best (minimum) value when Invert is true
	Values []*float64 `json:"values"`
}

type Series struct {
	Time     []float64       `json:"time"`     // seconds since session start
	Distance []float64       `json:"distance"` // km
	Channels []SeriesChannel `json:"channels"`
}

func BuildSeries(a fit.Activity, s fit.Session) Series {
	d := For(s.Sport)
	var records []fit.Record
	if d.HasMap() {
		records = a.SessionRecords(s)
	}
	return buildSeries(records, s.Summary, d.Gradients)
}

func buildSeries(records []fit.Record, summary fit.Summary, gradients []Gradient) Series {
	series := Series{Time: []float64{}, Distance: []float64{}, Channels: []SeriesChannel{}}
	if len(records) == 0 {
		return series
	}
	totalSums := make([]float64, len(gradients))
	totalCounts := make([]int, len(gradients))
	extremes := make([]float64, len(gradients))
	for _, r := range records {
		for i, g := range gradients {
			if v, ok := g.value(r); ok {
				totalSums[i] += v
				if totalCounts[i] == 0 || (g.Invert && v < extremes[i]) || (!g.Invert && v > extremes[i]) {
					extremes[i] = v
				}
				totalCounts[i]++
			}
		}
	}

	runs, pauses := seriesRuns(records, gradients)
	// The point budget can only be met if every run and pause fit.
	points := min(len(records)+pauses, max(maxSeriesPoints, len(runs)+pauses))
	cols := make([][]*float64, len(gradients))
	for i := range cols {
		cols[i] = make([]*float64, points)
	}
	extraPoints, extraRecords := points-pauses-len(runs), len(records)-len(runs)
	seen, allocated := 0, 0
	for i, run := range runs {
		if i > 0 {
			prev := runs[i-1][len(runs[i-1])-1]
			next := run[0]
			if gap := next.Timestamp.Sub(prev.Timestamp); gap > seriesPauseGap {
				midpoint := prev.Timestamp.Add(gap / 2)
				series.Time = append(series.Time, midpoint.Sub(summary.StartTime).Seconds())
				series.Distance = append(series.Distance, (prev.Distance+next.Distance)/2000)
			}
		}
		buckets := 1
		if extraRecords > 0 {
			seen += len(run) - 1
			next := seen * extraPoints / extraRecords
			buckets += next - allocated
			allocated = next
		}
		for j := range buckets {
			bucket := run[j*len(run)/buckets : (j+1)*len(run)/buckets]
			series.appendBucket(summary.StartTime, bucket, gradients, cols)
		}
	}
	for i, g := range gradients {
		if totalCounts[i] == 0 {
			continue
		}
		avg := totalSums[i] / float64(totalCounts[i])
		if g.summaryAvg != nil {
			if v, ok := g.summaryAvg(summary); ok {
				avg = v
			}
		}
		extreme := extremes[i]
		if g.summaryMax != nil {
			if v, ok := g.summaryMax(summary); ok {
				extreme = v
			}
		}
		series.Channels = append(series.Channels, SeriesChannel{
			Key: g.Key, Label: g.Label, Unit: g.Unit, Invert: g.Invert,
			Avg:    roundStat(avg, g.Unit),
			Max:    roundStat(extreme, g.Unit),
			Values: cols[i],
		})
	}
	return series
}

func roundStat(v float64, unit string) float64 {
	if unit == "km/h" {
		return math.Round(v*10) / 10
	}
	return math.Round(v)
}

func seriesRuns(records []fit.Record, gradients []Gradient) ([][]fit.Record, int) {
	var runs [][]fit.Record
	start, pauses := 0, 0
	for i := 1; i < len(records); i++ {
		prev, next := records[i-1], records[i]
		pause := next.Timestamp.Sub(prev.Timestamp) > seriesPauseGap
		if pause {
			pauses++
		}
		if pause || slices.ContainsFunc(gradients, func(g Gradient) bool {
			_, hadValue := g.value(prev)
			_, hasValue := g.value(next)
			return hadValue != hasValue
		}) {
			runs = append(runs, records[start:i])
			start = i
		}
	}
	return append(runs, records[start:]), pauses
}

func (series *Series) appendBucket(start time.Time, bucket []fit.Record, gradients []Gradient, cols [][]*float64) {
	j := len(series.Time)
	var t, dist float64
	for _, r := range bucket {
		t += r.Timestamp.Sub(start).Seconds()
		dist += r.Distance
	}
	n := float64(len(bucket))
	series.Time = append(series.Time, math.Round(t/n))
	series.Distance = append(series.Distance, math.Round(dist/n)/1000)
	for i, g := range gradients {
		if _, ok := g.value(bucket[0]); !ok {
			continue
		}
		var sum float64
		for _, r := range bucket {
			v, _ := g.value(r)
			sum += v
		}
		v := math.Round(sum/n*10) / 10
		cols[i][j] = &v
	}
}
