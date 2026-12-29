package sports_test

import (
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
