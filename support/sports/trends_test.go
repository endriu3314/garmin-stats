package sports

import (
	"math"
	"testing"
	"time"

	"app/support/fit"
)

func TestSessionBests(t *testing.T) {
	start := time.Date(2024, 11, 8, 12, 0, 0, 0, time.UTC)
	session := fit.Session{
		Sport:   fit.SportCycling,
		Summary: fit.Summary{StartTime: start, ElapsedTime: 1301 * time.Second},
	}
	activity := fit.Activity{}
	for second := 0; second <= 1300; second += 5 {
		activity.Records = append(activity.Records, fit.Record{
			Timestamp:   start.Add(time.Duration(second) * time.Second),
			Distance:    float64(second * 9),
			HasDistance: true,
			Power:       240,
			HasPower:    true,
		})
	}
	bests := SessionBests("ride", activity, session)
	want := []struct {
		key, value string
		raw        float64
	}{
		{"distance-1k", "1:51", 1000.0 / 9},
		{"distance-5k", "9:16", 5000.0 / 9},
		{"distance-10k", "18:31", 10000.0 / 9},
		{"power-20m", "240 W", 240},
		{"power-5m", "240 W", 240},
	}
	if len(bests) != len(want) {
		t.Fatalf("bests = %+v", bests)
	}
	for i, best := range bests {
		if best.Key != want[i].key || best.Value != want[i].value || math.Abs(best.RawValue-want[i].raw) > 1e-8 ||
			best.Sport != "cycling" || best.ActivityID != "ride" || best.StartedAt != "2024-11-08T12:00:00Z" {
			t.Errorf("best %d = %+v, want %+v for ride", i, best, want[i])
		}
	}
}

func TestFastestDistanceInterpolatesStart(t *testing.T) {
	at := time.Unix(1700000000, 0)
	records := []fit.Record{
		{Timestamp: at, HasDistance: true},
		{Timestamp: at.Add(10 * time.Second), Distance: 300},
		{Timestamp: at.Add(16 * time.Second), Distance: 1200},
	}
	if got := fastestDistance(records, 1000); math.Abs(got-28.0/3) > 1e-8 {
		t.Errorf("fastest distance = %v, want %v", got, 28.0/3)
	}
}

func TestFastestDistanceIncludesBriefStops(t *testing.T) {
	at := time.Unix(1700000000, 0)
	records := []fit.Record{
		{Timestamp: at, HasDistance: true},
		{Timestamp: at.Add(3 * time.Second), HasDistance: true},
		{Timestamp: at.Add(8 * time.Second), Distance: 400},
		{Timestamp: at.Add(12 * time.Second), Distance: 400},
		{Timestamp: at.Add(17 * time.Second), Distance: 1000},
		{Timestamp: at.Add(20 * time.Second), Distance: 1000},
	}
	if got := fastestDistance(records, 1000); got != 14 {
		t.Errorf("fastest distance with stops = %v, want 14", got)
	}
}

func TestBestAveragePowerWeightsSamplesAndIncludesZero(t *testing.T) {
	at := time.Unix(1700000000, 0)
	records := []fit.Record{
		{Timestamp: at, HasPower: true},
		{Timestamp: at.Add(8 * time.Second), Power: 300},
		{Timestamp: at.Add(11 * time.Second), Power: 100},
		{Timestamp: at.Add(14 * time.Second)},
	}
	if got := bestAveragePower(records, 10); got != 120 {
		t.Errorf("best average power = %v, want 120", got)
	}
	records[0].HasPower = false
	if got := bestAveragePower(records, 10); got != 0 {
		t.Errorf("best average power with missing data = %v, want no best", got)
	}
}

func TestTrendsIgnoreIncompleteWindows(t *testing.T) {
	at := time.Unix(1700000000, 0)
	before := fit.Record{Timestamp: at, Distance: 100, Power: 200}
	for _, tc := range []struct {
		name string
		next fit.Record
	}{
		{"gap", fit.Record{Timestamp: at.Add(20 * time.Minute), Distance: 1500, Power: 200}},
		{"short", fit.Record{Timestamp: at.Add(10 * time.Second), Distance: 500, Power: 200}},
		{"reset", fit.Record{Timestamp: at.Add(time.Second), HasDistance: true, Power: 200}},
		{"non-monotonic timestamp", fit.Record{Timestamp: at, Distance: 1500, Power: 200}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			records := []fit.Record{before, tc.next}
			if got := fastestDistance(records, 1000); got != 0 {
				t.Errorf("fastest distance = %v, want no best", got)
			}
			if got := bestAveragePower(records, 1200); got != 0 {
				t.Errorf("best average power = %v, want no best", got)
			}
		})
	}
}

func TestPoolBestsStopAtRestsAndDrills(t *testing.T) {
	start := time.Date(2024, 11, 8, 12, 0, 0, 0, time.UTC)
	session := fit.Session{
		Sport:      fit.SportSwimming,
		PoolLength: 25,
		Summary:    fit.Summary{StartTime: start, ElapsedTime: time.Hour},
	}
	activity := fit.Activity{}
	at := start
	add := func(seconds int, active bool, stroke fit.SwimStroke, restAfter int) {
		d := time.Duration(seconds) * time.Second
		activity.Lengths = append(activity.Lengths, fit.Length{
			StartTime: at, ElapsedTime: d, TimerTime: d, Active: active, Stroke: stroke, HasStroke: active,
		})
		at = at.Add(d + time.Duration(restAfter)*time.Second)
	}
	add(30, true, fit.StrokeFreestyle, 0)
	add(28, true, fit.StrokeFreestyle, 20) // unrecorded rest
	add(20, true, fit.StrokeFreestyle, 0)
	add(5, false, 0, 0) // idle length
	add(21, true, fit.StrokeFreestyle, 0)
	add(1, true, fit.StrokeDrill, 0)
	add(22, true, fit.StrokeFreestyle, 0)
	add(26, true, fit.StrokeBackstroke, 0)

	bests := SessionBests("swim", activity, session)
	if len(bests) != 1 || bests[0].Key != "swim-50m" || bests[0].RawValue != 48 ||
		bests[0].Value != "0:48.0" || bests[0].Detail != "1:36.0 /100m" {
		t.Errorf("bests = %+v, want only a 48s 50 m", bests)
	}

	// A length split in two by the watch must not become a record.
	add(11, true, fit.StrokeFreestyle, 0)
	add(12, true, fit.StrokeFreestyle, 0)
	if got := SessionBests("swim", activity, session); got[0].RawValue != 48 {
		t.Errorf("bests with a split length = %+v, want 48s to stand", got)
	}

	session.PoolLength = 22.86
	for _, best := range SessionBests("swim", activity, session) {
		t.Errorf("unexpected best in a yard pool: %+v", best)
	}
}
