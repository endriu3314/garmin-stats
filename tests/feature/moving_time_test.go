package feature_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/support/fit"
	"app/support/sports"
	"app/tests"
)

const pausedStart = 1100000000

// pausedRideFixture is a 100 s ride paused from 30 s to 60 s, with one record inside the pause.
func pausedRideFixture() []byte {
	event := func(offset uint32, eventType byte) []byte {
		return fitDataRecord(0, fitU32(pausedStart+offset), []byte{0, eventType})
	}
	record := func(offset, distance uint32) []byte {
		return fitDataRecord(1, fitU32(pausedStart+offset), fitU32(distance*100), fitU32(5000), []byte{130})
	}
	summary := [][3]byte{{253, 4, 0x86}, {2, 4, 0x86}, {7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86}}
	values := [][]byte{fitU32(pausedStart + 100), fitU32(pausedStart), fitU32(100000), fitU32(70000), fitU32(35000)}
	return encodeFITFile(14,
		fitDefRecord(0, false, 21, [][3]byte{{253, 4, 0x86}, {0, 1, 0}, {1, 1, 0}}, nil),
		event(0, 0),
		fitDefRecord(1, false, 20, [][3]byte{{253, 4, 0x86}, {5, 4, 0x86}, {73, 4, 0x86}, {3, 1, 2}}, nil),
		record(0, 0), record(10, 50), record(30, 150),
		event(30, 4),
		record(45, 150),
		event(60, 0),
		record(60, 150), record(99, 350),
		event(100, 4),
		fitDefRecord(2, false, 18, append(slices.Clone(summary), [3]byte{5, 1, 0}, [3]byte{14, 2, 0x84}), nil),
		fitDataRecord(2, append(slices.Clone(values), []byte{2}, fitU16(5000))...),
		fitDefRecord(3, false, 19, append(slices.Clone(summary), [3]byte{13, 2, 0x84}), nil),
		fitDataRecord(3, append(slices.Clone(values), fitU16(5000))...),
	)
}

func TestSessionPauses(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	at := func(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }
	session := fit.Session{Summary: fit.Summary{StartTime: start, ElapsedTime: 100*time.Second + 500*time.Millisecond}}
	stop := func(s int) fit.TimerEvent { return fit.TimerEvent{Timestamp: at(s)} }
	run := func(s int) fit.TimerEvent { return fit.TimerEvent{Timestamp: at(s), Running: true} }

	for name, tt := range map[string]struct {
		events []fit.TimerEvent
		want   fit.Pauses
	}{
		"no events":             {nil, nil},
		"final stop":            {[]fit.TimerEvent{run(0), stop(100)}, nil},
		"repeated stops":        {[]fit.TimerEvent{run(0), stop(10), stop(15), run(20), run(25)}, fit.Pauses{{Start: at(10), End: at(20)}}},
		"never resumed":         {[]fit.TimerEvent{run(0), stop(90)}, fit.Pauses{{Start: at(90), End: at(100).Add(500 * time.Millisecond)}}},
		"clipped to session":    {[]fit.TimerEvent{stop(-50), run(5), stop(200), run(300)}, fit.Pauses{{Start: at(0), End: at(5)}}},
		"previous session stop": {[]fit.TimerEvent{stop(-50), run(0)}, nil},
		"out of order":          {[]fit.TimerEvent{run(40), stop(30)}, fit.Pauses{{Start: at(30), End: at(40)}}},
	} {
		a := fit.Activity{TimerEvents: tt.events}
		if got := a.SessionPauses(session); !slices.Equal(got, tt.want) {
			t.Errorf("%s: pauses = %v, want %v", name, got, tt.want)
		}
	}
}

func TestTimerEventsIgnoreOtherEvents(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, encodeFITFile(14,
		fitDefRecord(0, false, 21, [][3]byte{{253, 4, 0x86}, {0, 1, 0}, {1, 1, 0}}, nil),
		fitDataRecord(0, fitU32(pausedStart), []byte{0, 0}),
		fitDataRecord(0, fitU32(pausedStart+1), []byte{21, 0}),
		fitDataRecord(0, fitU32(pausedStart+2), []byte{0, 3}),
		fitDataRecord(0, fitU32(pausedStart+3), []byte{0, 1}),
	))[0])
	if len(a.TimerEvents) != 2 || !a.TimerEvents[0].Running || a.TimerEvents[1].Running {
		t.Errorf("timer events = %+v, want a start and a stop", a.TimerEvents)
	}
}

func TestBuildSeriesPauses(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, pausedRideFixture())[0])
	series := sports.BuildSeries(a, a.Sessions[0])

	if want := []float64{0, 10, 20, 30, 37.5, 45, 52.5, 60, 79.5, 99}; !slices.Equal(series.Time, want) {
		t.Errorf("time = %v, want %v", series.Time, want)
	}
	if want := []float64{0, 10, 20, 30, 30, 30, 30, 30, 49.5, 69}; !slices.Equal(series.MovingTime, want) {
		t.Errorf("moving time = %v, want %v", series.MovingTime, want)
	}
	if want := []bool{false, false, false, false, true, true, true, false, false, false}; !slices.Equal(series.Paused, want) {
		t.Errorf("paused = %v, want %v", series.Paused, want)
	}
}

func TestBuildSeriesDoesNotAverageAcrossPauses(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	at := func(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }
	a := fit.Activity{
		Sessions:    []fit.Session{{Sport: fit.SportCycling, Summary: fit.Summary{StartTime: start, ElapsedTime: 2000 * time.Second}}},
		TimerEvents: []fit.TimerEvent{{Timestamp: at(500)}, {Timestamp: at(1300), Running: true}},
	}
	for i := 0; i < 1200; i++ {
		offset := i
		if i > 500 {
			offset += 799
		}
		a.Records = append(a.Records, fit.Record{Timestamp: at(offset), Speed: 5})
	}

	series := sports.BuildSeries(a, a.Sessions[0])
	for i, v := range series.Time {
		if v > 500 && v < 1300 && (!series.Paused[i] || series.Channels[0].Values[i] != nil) {
			t.Errorf("point %d at %vs inside the pause is not an empty paused point", i, v)
		}
	}
}

func TestBuildSwimPauses(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, swimFixture())[0])
	s := a.Sessions[0]
	at := func(seconds int) time.Time { return s.StartTime.Add(time.Duration(seconds) * time.Second) }
	a.TimerEvents = []fit.TimerEvent{{Timestamp: at(200)}, {Timestamp: at(500), Running: true}}

	intervals := sports.BuildSwim(a, s).Intervals
	i := slices.IndexFunc(intervals, func(i sports.SwimInterval) bool { return i.Paused })
	if i < 1 || i+1 >= len(intervals) {
		t.Fatalf("intervals = %+v, want a pause splitting a rest", intervals)
	}
	before, paused, after := intervals[i-1], intervals[i], intervals[i+1]
	if paused.Start != 200 || paused.Duration != 300 || paused.MovingDuration != 0 || paused.Rest {
		t.Errorf("paused = %+v", paused)
	}
	if !before.Rest || before.Start+before.Duration != 200 {
		t.Errorf("before = %+v", before)
	}
	if !after.Rest || after.Start != 500 || after.MovingStart != 200 {
		t.Errorf("after = %+v", after)
	}
}

func TestBuildSwimPausesOutsideLengths(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	at := func(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }
	length := func(from int) fit.Length {
		return fit.Length{StartTime: at(from), ElapsedTime: 30 * time.Second, TimerTime: 30 * time.Second, Active: true}
	}
	paused := func(from, duration, moving float64) sports.SwimInterval {
		return sports.SwimInterval{Start: from, Duration: duration, Paused: true, MovingStart: moving}
	}
	active := func(from, duration, moving float64) sports.SwimInterval {
		return sports.SwimInterval{Start: from, Duration: duration, MovingStart: moving, MovingDuration: duration}
	}
	rest := func(from, duration, moving float64) sports.SwimInterval {
		i := active(from, duration, moving)
		i.Rest = true
		return i
	}

	for name, tt := range map[string]struct {
		events []fit.TimerEvent
		want   []sports.SwimInterval
	}{
		"gap between pause and lengths": {
			[]fit.TimerEvent{{Timestamp: at(0)}, {Timestamp: at(10), Running: true}, {Timestamp: at(120)}},
			[]sports.SwimInterval{paused(0, 10, 0), rest(10, 20, 0), active(30, 60, 20), rest(90, 30, 80), paused(120, 80, 110)},
		},
		"pause touching lengths": {
			[]fit.TimerEvent{{Timestamp: at(20)}, {Timestamp: at(30), Running: true}, {Timestamp: at(90)}},
			[]sports.SwimInterval{rest(0, 20, 0), paused(20, 10, 20), active(30, 60, 20), paused(90, 110, 80)},
		},
		"pause after session start": {
			[]fit.TimerEvent{{Timestamp: at(5)}, {Timestamp: at(10), Running: true}},
			[]sports.SwimInterval{rest(0, 5, 0), paused(5, 5, 5), rest(10, 20, 5), active(30, 60, 25)},
		},
	} {
		s := fit.Session{Sport: fit.SportSwimming, PoolLength: 25, Summary: fit.Summary{StartTime: start, ElapsedTime: 200 * time.Second}}
		a := fit.Activity{Sessions: []fit.Session{s}, Lengths: []fit.Length{length(30), length(60)}, TimerEvents: tt.events}
		if got := sports.BuildSwim(a, s).Intervals; !slices.Equal(got, tt.want) {
			t.Errorf("%s: intervals = %+v, want %+v", name, got, tt.want)
		}
	}
}

func TestActivityShowMovingAndElapsed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "paused.fit"), pausedRideFixture(), 0o644); err != nil {
		t.Fatal(err)
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/activities/paused").
		AssertOK().
		AssertProp("activity.sessions.0.metrics.0.value", "1m10s").
		AssertProp("activity.sessions.0.metrics.3.value", "18.0 km/h").
		AssertProp("activity.sessions.0.elapsedMetrics.0.value", "1m40s").
		AssertProp("activity.sessions.0.elapsedMetrics.3.value", "12.6 km/h").
		AssertProp("activity.sessions.0.laps.0.1", "1m10s").
		AssertProp("activity.sessions.0.laps.0.3", "18.0 km/h").
		AssertProp("activity.sessions.0.elapsedLaps.0.1", "1m40s").
		AssertProp("activity.sessions.0.elapsedLaps.0.3", "12.6 km/h").
		AssertProp("activity.sessions.0.pauses.0.start", 30.0).
		AssertProp("activity.sessions.0.pauses.0.duration", 30.0).
		AssertPropMissing("activity.sessions.0.pauses.1").
		AssertProp("activity.sessions.0.series.channels.0.avg", 18.0).
		AssertProp("activity.sessions.0.series.channels.0.elapsed.avg", 12.6).
		AssertProp("activity.sessions.0.elapsedLapStats.0.speed.avg", 12.6).
		AssertProp("activity.sessions.0.pausedTime", "30s")
}
