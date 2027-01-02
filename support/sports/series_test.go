package sports_test

import (
	"slices"
	"testing"
	"time"

	"app/support/fit"
	"app/support/sports"
)

func TestBuildSeriesDownsamples(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	a := fit.Activity{
		Sessions: []fit.Session{{
			Sport:   fit.SportCycling,
			Summary: fit.Summary{StartTime: start, ElapsedTime: 2400 * time.Second},
		}},
	}
	for i := 0; i < 1200; i++ {
		a.Records = append(a.Records, fit.Record{
			Timestamp: start.Add(time.Duration(2*i) * time.Second),
			Distance:  float64(10 * i), // meters
			Speed:     float64(i + 1),  // m/s
		})
	}

	series := sports.BuildSeries(a, a.Sessions[0])
	if len(series.Time) != 600 || len(series.Distance) != 600 {
		t.Fatalf("got %d time / %d distance points, want 600", len(series.Time), len(series.Distance))
	}
	if len(series.Channels) != 1 || series.Channels[0].Key != "speed" {
		t.Fatalf("channels = %+v, want a single speed channel", series.Channels)
	}
	if len(series.Channels[0].Values) != 600 {
		t.Fatalf("speed values = %d, want 600", len(series.Channels[0].Values))
	}

	// 1200 records / 600 buckets: the first point averages records 0 and 1.
	if series.Time[0] != 1 {
		t.Errorf("time[0] = %v, want 1 (mean of 0s, 2s)", series.Time[0])
	}
	if series.Distance[0] != 0.005 {
		t.Errorf("distance[0] = %v, want 0.005 km (mean of 0m, 10m)", series.Distance[0])
	}
	if got := *series.Channels[0].Values[0]; got != 5.4 {
		t.Errorf("speed[0] = %v, want 5.4 km/h (mean of 1, 2 m/s)", got)
	}
}

func TestBuildSeriesMissingCyclingSpeed(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	s := fit.Session{Sport: fit.SportCycling, Summary: fit.Summary{StartTime: start, ElapsedTime: time.Minute}}
	a := fit.Activity{Records: []fit.Record{
		{Timestamp: start, HeartRate: 120},
		{Timestamp: start.Add(10 * time.Second), HeartRate: 125},
	}}
	series := sports.BuildSeries(a, s)
	if len(series.Channels) != 1 || series.Channels[0].Key != "heartRate" {
		t.Fatalf("channels = %+v, want only heart rate", series.Channels)
	}

	a.Records[1].HasSpeed = true
	series = sports.BuildSeries(a, s)
	if !slices.Equal(series.Time, []float64{0, 10}) || len(series.Channels) != 2 || series.Channels[0].Key != "speed" {
		t.Fatalf("series = %+v, want two points with speed and heart rate", series)
	}
	values := series.Channels[0].Values
	if len(values) != 2 || values[0] != nil || values[1] == nil || *values[1] != 0 {
		t.Errorf("speed values = %v, want [nil, 0]", values)
	}
}

func TestBuildSeriesKeepsMissingSamplesWhenDownsampling(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	s := fit.Session{Sport: fit.SportCycling, Summary: fit.Summary{StartTime: start, ElapsedTime: 1200 * time.Second}}
	a := fit.Activity{}
	for i := range 1200 {
		a.Records = append(a.Records, fit.Record{
			Timestamp: start.Add(time.Duration(i) * time.Second),
			Speed:     5,
			HeartRate: 120,
		})
	}
	a.Records[1].HeartRate = 0

	series := sports.BuildSeries(a, s)
	if len(series.Time) != 600 || len(series.Channels) != 2 {
		t.Fatalf("got %d points and %d channels, want 600 points and 2 channels", len(series.Time), len(series.Channels))
	}
	speed, heartRate := series.Channels[0], series.Channels[1]
	if !slices.Equal(series.Time[:2], []float64{0, 1}) || heartRate.Values[0] == nil ||
		heartRate.Values[1] != nil || heartRate.Values[2] == nil || speed.Values[1] == nil {
		t.Errorf("want a heart rate break at 1s, with speed still present")
	}
}

func TestBuildSeriesDoesNotAverageAcrossPauses(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	s := fit.Session{Sport: fit.SportCycling, Summary: fit.Summary{StartTime: start, ElapsedTime: 1300 * time.Second}}
	a := fit.Activity{}
	for i := range 1200 {
		elapsed, speed, heartRate := i, 5.0, uint8(120)
		if i >= 599 {
			elapsed, speed, heartRate = i+30, 10, 150
		}
		a.Records = append(a.Records, fit.Record{
			Timestamp: start.Add(time.Duration(elapsed) * time.Second),
			Distance:  float64(i * 10),
			Speed:     speed,
			HeartRate: heartRate,
		})
	}

	series := sports.BuildSeries(a, s)
	if len(series.Time) != 600 || len(series.Distance) != 600 || len(series.Channels) != 2 {
		t.Fatalf("got %d time / %d distance points and %d channels, want 600 points and 2 channels",
			len(series.Time), len(series.Distance), len(series.Channels))
	}
	gap := slices.Index(series.Time, 613.5)
	if gap <= 0 || gap >= len(series.Time)-1 || series.Distance[gap] != 5.985 {
		t.Fatalf("want a gap at 613.5s / 5.985 km between the runs; time index = %d", gap)
	}
	for i, want := range [][2]float64{{18, 36}, {120, 150}} {
		channel := series.Channels[i]
		for j, v := range channel.Values {
			switch {
			case j == gap:
				if v != nil {
					t.Errorf("%s[%d] = %v, want nil", channel.Key, j, *v)
				}
			case j < gap:
				if v == nil || *v != want[0] {
					t.Fatalf("%s[%d] should be %v before the pause", channel.Key, j, want[0])
				}
			default:
				if v == nil || *v != want[1] {
					t.Fatalf("%s[%d] should be %v after the pause", channel.Key, j, want[1])
				}
			}
		}
	}
}

func TestBuildSeriesEmptySession(t *testing.T) {
	series := sports.BuildSeries(fit.Activity{}, fit.Session{Sport: fit.SportCycling})
	if len(series.Time) != 0 || len(series.Distance) != 0 || len(series.Channels) != 0 {
		t.Errorf("series = %+v, want no points or channels", series)
	}
}
