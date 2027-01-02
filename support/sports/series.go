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

	// Avg and Max cover moving time; Elapsed covers pauses too.
	Elapsed ChannelStats `json:"elapsed"`
}

type ChannelStats struct {
	Avg float64 `json:"avg"`
	Max float64 `json:"max"` // best (minimum) value for inverted channels
}

type Series struct {
	Time       []float64       `json:"time"`       // seconds since session start
	MovingTime []float64       `json:"movingTime"` // Time less the pauses before it
	Paused     []bool          `json:"paused"`     // recorded while the timer was stopped
	Distance   []float64       `json:"distance"`   // km
	Channels   []SeriesChannel `json:"channels"`
}

func BuildSeries(a fit.Activity, s fit.Session) Series {
	d := For(s.Sport)
	var records []fit.Record
	if d.HasMap() {
		records = a.SessionRecords(s)
	}
	return buildSeries(records, s.Summary, d.Gradients, a.SessionPauses(s))
}

func buildSeries(records []fit.Record, summary fit.Summary, gradients []Gradient, pauses fit.Pauses) Series {
	series := Series{Time: []float64{}, MovingTime: []float64{}, Paused: []bool{}, Distance: []float64{}, Channels: []SeriesChannel{}}
	if len(records) == 0 {
		return series
	}
	moving, elapsed := timeStats(records, summary, gradients, pauses)

	runs, gaps := seriesRuns(records, gradients, pauses)
	// The point budget can only be met if every run and gap fit.
	points := min(len(records)+gaps, max(maxSeriesPoints, len(runs)+gaps))
	cols := make([][]*float64, len(gradients))
	for i := range cols {
		cols[i] = make([]*float64, points)
	}
	extraPoints, extraRecords := points-gaps-len(runs), len(records)-len(runs)
	seen, allocated := 0, 0
	for i, run := range runs {
		if i > 0 {
			prev := runs[i-1][len(runs[i-1])-1]
			next := run[0]
			if gap := next.Timestamp.Sub(prev.Timestamp); gap > seriesPauseGap {
				midpoint := prev.Timestamp.Add(gap / 2)
				// A gap the timer explains takes no moving time, so it is not a break there.
				paused := gap-(pauses.Before(next.Timestamp)-pauses.Before(prev.Timestamp)) <= seriesPauseGap
				series.Time = append(series.Time, midpoint.Sub(summary.StartTime).Seconds())
				series.MovingTime = append(series.MovingTime, (midpoint.Sub(summary.StartTime) - pauses.Before(midpoint)).Seconds())
				series.Paused = append(series.Paused, paused)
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
			series.appendBucket(summary.StartTime, bucket, gradients, pauses, cols)
		}
	}
	for i, g := range gradients {
		if elapsed[i] == nil {
			continue
		}
		channel := SeriesChannel{
			Key: g.Key, Label: g.Label, Unit: g.Unit, Invert: g.Invert,
			Values:  cols[i],
			Elapsed: *elapsed[i],
		}
		if moving[i] != nil {
			channel.Avg, channel.Max = moving[i].Avg, moving[i].Max
		}
		series.Channels = append(series.Channels, channel)
	}
	return series
}

// timeStats returns channel stats for moving time and for elapsed time.
func timeStats(records []fit.Record, summary fit.Summary, gradients []Gradient, pauses fit.Pauses) (moving, elapsed []*ChannelStats) {
	running := slices.DeleteFunc(slices.Clone(records), func(r fit.Record) bool { return pauses.Contains(r.Timestamp) })
	wallClock := Segment{Summary: summary}.Elapsed().Summary
	return channelStats(running, summary, gradients), channelStats(records, wallClock, gradients)
}

// LapStats returns stats by channel key for the part of a session's records within
// a lap, for moving time and for elapsed time.
func LapStats(sport fit.Sport, records []fit.Record, lap fit.Summary, pauses fit.Pauses) (moving, elapsed map[string]ChannelStats) {
	d := For(sport)
	if !d.HasMap() {
		return map[string]ChannelStats{}, map[string]ChannelStats{}
	}
	within := fit.Activity{Records: records}.SessionRecords(fit.Session{Summary: lap})
	byKey := func(stats []*ChannelStats) map[string]ChannelStats {
		out := map[string]ChannelStats{}
		for i, s := range stats {
			if s != nil {
				out[d.Gradients[i].Key] = *s
			}
		}
		return out
	}
	m, e := timeStats(within, lap, d.Gradients, pauses)
	return byKey(m), byKey(e)
}

// channelStats is parallel to gradients, with nil where no record has a value.
func channelStats(records []fit.Record, summary fit.Summary, gradients []Gradient) []*ChannelStats {
	out := make([]*ChannelStats, len(gradients))
	for i, g := range gradients {
		var sum, extreme float64
		var count int
		for _, r := range records {
			v, ok := g.value(r)
			if !ok {
				continue
			}
			sum += v
			if count == 0 || (g.Invert && v < extreme) || (!g.Invert && v > extreme) {
				extreme = v
			}
			count++
		}
		if count == 0 {
			continue
		}
		avg := sum / float64(count)
		if g.summaryAvg != nil {
			if v, ok := g.summaryAvg(summary); ok {
				avg = v
			}
		}
		if g.summaryMax != nil {
			if v, ok := g.summaryMax(summary); ok {
				extreme = v
			}
		}
		out[i] = &ChannelStats{Avg: roundStat(avg, g.Unit), Max: roundStat(extreme, g.Unit)}
	}
	return out
}

func roundStat(v float64, unit string) float64 {
	if unit == "km/h" {
		return math.Round(v*10) / 10
	}
	return math.Round(v)
}

// seriesRuns splits records at gaps, missing values and timer stops or restarts,
// and counts the gaps.
func seriesRuns(records []fit.Record, gradients []Gradient, pauses fit.Pauses) ([][]fit.Record, int) {
	var runs [][]fit.Record
	start, gaps := 0, 0
	for i := 1; i < len(records); i++ {
		prev, next := records[i-1], records[i]
		gap := next.Timestamp.Sub(prev.Timestamp) > seriesPauseGap
		if gap {
			gaps++
		}
		timer := pauses.Before(prev.Timestamp) != pauses.Before(next.Timestamp) ||
			pauses.Contains(prev.Timestamp) != pauses.Contains(next.Timestamp)
		if gap || timer || slices.ContainsFunc(gradients, func(g Gradient) bool {
			_, hadValue := g.value(prev)
			_, hasValue := g.value(next)
			return hadValue != hasValue
		}) {
			runs = append(runs, records[start:i])
			start = i
		}
	}
	return append(runs, records[start:]), gaps
}

func (series *Series) appendBucket(start time.Time, bucket []fit.Record, gradients []Gradient, pauses fit.Pauses, cols [][]*float64) {
	j := len(series.Time)
	var t, moving, dist float64
	for _, r := range bucket {
		elapsed := r.Timestamp.Sub(start)
		t += elapsed.Seconds()
		moving += (elapsed - pauses.Before(r.Timestamp)).Seconds()
		dist += r.Distance
	}
	n := float64(len(bucket))
	series.Time = append(series.Time, math.Round(t/n))
	series.MovingTime = append(series.MovingTime, math.Round(moving/n))
	series.Paused = append(series.Paused, pauses.Contains(bucket[0].Timestamp))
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
