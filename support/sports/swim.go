package sports

import (
	"cmp"
	"math"
	"slices"
	"time"

	"app/support/fit"
)

type SwimLength struct {
	Index    int     `json:"index"` // 1-based, active lengths only, across session
	Lap      int     `json:"lap"`   // 1-based lap number it belongs to
	Start    float64 `json:"start"` // seconds from session start
	Duration float64 `json:"duration"`
	Pace     float64 `json:"pace"` // seconds per 100m; 0 if no speed
	Strokes  int     `json:"strokes"`
	Swolf    int     `json:"swolf"` // timer seconds + strokes; 0 if strokes == 0
	Stroke   string  `json:"stroke"`

	ElapsedDuration float64 `json:"elapsedDuration"`
	ElapsedPace     float64 `json:"elapsedPace"`
}

type SwimInterval struct {
	Start    float64 `json:"start"` // seconds from session start
	Duration float64 `json:"duration"`
	Rest     bool    `json:"rest"`
	Paused   bool    `json:"paused"` // timer stopped; never also Rest
	Stroke   string  `json:"stroke"` // stroke of the run ("mixed" only when lengths report it)

	MovingStart    float64 `json:"movingStart"`
	MovingDuration float64 `json:"movingDuration"`
}

type SwimHeartRate struct {
	T       float64  `json:"t"` // seconds from session start
	MovingT float64  `json:"movingT"`
	Paused  bool     `json:"paused"`
	Bpm     *float64 `json:"bpm"`
}

type SwimStrokeTotal struct {
	Stroke   string  `json:"stroke"`
	Lengths  int     `json:"lengths"`
	Distance float64 `json:"distance"`
	Duration float64 `json:"duration"`

	ElapsedDuration float64 `json:"elapsedDuration"`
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
	if s.Sport != fit.SportSwimming {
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
		elapsed := Segment{Summary: fit.Summary{
			ElapsedTime: l.ElapsedTime, TimerTime: l.TimerTime, AvgSpeed: l.AvgSpeed,
		}, Lengths: []fit.Length{l}}
		elapsed.Distance = s.PoolLength
		elapsed = elapsed.Elapsed()
		sl.ElapsedDuration = elapsed.TimerTime.Seconds()
		if elapsed.AvgSpeed > 0 {
			sl.ElapsedPace = math.Round(1000/elapsed.AvgSpeed) / 10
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
		t.ElapsedDuration += sl.ElapsedDuration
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

	pauses := a.SessionPauses(s)
	swim.Intervals = splitAtPauses(coverPauses(swim.Intervals, s.StartTime, pauses), s.StartTime, pauses)

	hr := buildSeries(a.SessionRecords(s), s.Summary, []Gradient{gradientHeartRate}, pauses)
	if len(hr.Channels) > 0 {
		for i, bpm := range hr.Channels[0].Values {
			swim.HeartRate = append(swim.HeartRate, SwimHeartRate{
				T:       hr.Time[i],
				MovingT: hr.MovingTime[i],
				Paused:  hr.Paused[i],
				Bpm:     bpm,
			})
		}
	}

	for _, t := range totals {
		swim.Strokes = append(swim.Strokes, *t)
	}
	slices.SortFunc(swim.Strokes, func(a, b SwimStrokeTotal) int {
		return cmp.Compare(b.Distance, a.Distance)
	})

	return swim
}

// coverPauses stretches the timeline with rest so that pauses before the first
// length or after the last one fall inside it.
func coverPauses(intervals []SwimInterval, start time.Time, pauses fit.Pauses) []SwimInterval {
	if len(intervals) == 0 || len(pauses) == 0 {
		return intervals
	}
	if first := intervals[0].Start; pauses[0].Start.Sub(start).Seconds() < first {
		if !intervals[0].Rest {
			intervals = slices.Insert(intervals, 0, SwimInterval{Start: first, Rest: true})
		}
		intervals[0].Duration += intervals[0].Start
		intervals[0].Start = 0
	}
	last := &intervals[len(intervals)-1]
	end := last.Start + last.Duration
	if to := pauses[len(pauses)-1].End.Sub(start).Seconds(); to > end {
		if last.Rest {
			last.Duration += to - end
		} else {
			intervals = append(intervals, SwimInterval{Start: end, Duration: to - end, Rest: true})
		}
	}
	return intervals
}

// splitAtPauses cuts intervals where the timer stopped and restarted, and places
// each resulting piece on the moving-time axis.
func splitAtPauses(intervals []SwimInterval, start time.Time, pauses fit.Pauses) []SwimInterval {
	at := func(offset float64) time.Time {
		return start.Add(time.Duration(offset * float64(time.Second)))
	}
	out := []SwimInterval{}
	add := func(in SwimInterval, from, to float64) {
		if to <= from {
			return
		}
		piece := in
		piece.Start, piece.Duration = from, to-from
		piece.MovingStart = from - pauses.Before(at(from)).Seconds()
		piece.MovingDuration = to - pauses.Before(at(to)).Seconds() - piece.MovingStart
		out = append(out, piece)
	}
	for _, in := range intervals {
		from, end := in.Start, in.Start+in.Duration
		for _, p := range pauses {
			pauseStart := max(from, p.Start.Sub(start).Seconds())
			pauseEnd := min(end, p.End.Sub(start).Seconds())
			if pauseEnd <= pauseStart {
				continue
			}
			add(in, from, pauseStart)
			add(SwimInterval{Paused: true}, pauseStart, pauseEnd)
			from = pauseEnd
		}
		add(in, from, end)
	}
	return out
}
