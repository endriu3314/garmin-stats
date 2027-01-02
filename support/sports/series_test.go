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
	// Full-resolution stats across speeds 1..1200 m/s (3.6..4320 km/h) when session summary has none.
	if got := series.Channels[0].Avg; got != 2161.8 {
		t.Errorf("speed avg = %v, want 2161.8 km/h", got)
	}
	if got := series.Channels[0].Max; got != 4320 {
		t.Errorf("speed max = %v, want 4320 km/h (full-resolution peak, not bucket mean)", got)
	}
}

func TestBuildSeriesFullResolutionStatsWithSpikesAndMissingValues(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	a := fit.Activity{
		Sessions: []fit.Session{{
			Sport:   fit.SportCycling,
			Summary: fit.Summary{StartTime: start, ElapsedTime: 2400 * time.Second},
		}},
	}
	// 1200 records downsampled into 600 points with a lone elevation peak in record 0
	// and two unequal heart-rate runs so bucket averaging both hides the peak and skews the average.
	for i := 0; i < 1200; i++ {
		r := fit.Record{
			Timestamp:   start.Add(time.Duration(2*i) * time.Second),
			HasAltitude: true,
			Altitude:    100,
			Speed:       5,
		}
		if i == 0 {
			r.Altitude = 250 // run 0 (records 0..2) averages to 150, but full-resolution max is 250
		}
		if i < 3 {
			r.HeartRate = 100 // 3 samples collapsed into 1 bucket (mean 100)
		} else if i == 5 {
			r.HeartRate = 190 // 1 sample in its own bucket (bucket mean would be (100+190)/2 = 145; true mean is (300+190)/4 = 122.5 -> 123)
		}
		a.Records = append(a.Records, r)
	}

	series := sports.BuildSeries(a, a.Sessions[0])
	byKey := map[string]sports.SeriesChannel{}
	for _, ch := range series.Channels {
		byKey[ch.Key] = ch
	}

	elev := byKey["elevation"]
	if got := *elev.Values[0]; got != 150 {
		t.Errorf("elevation bucket[0] = %v, want 150", got)
	}
	if elev.Max != 250 {
		t.Errorf("elevation max = %v, want 250 (un-averaged peak)", elev.Max)
	}
	if elev.Avg != 100 {
		t.Errorf("elevation avg = %v, want 100", elev.Avg)
	}

	hr := byKey["heartRate"]
	if hr.Avg != 123 {
		t.Errorf("heartRate avg = %v, want 123 (record-weighted mean, not bucket mean)", hr.Avg)
	}
	if hr.Max != 190 {
		t.Errorf("heartRate max = %v, want 190", hr.Max)
	}
}

func TestBuildSeriesUsesSessionSummaryStats(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	cycling := fit.Activity{
		Sessions: []fit.Session{{
			Sport: fit.SportCycling,
			Summary: fit.Summary{
				StartTime:    start,
				ElapsedTime:  60 * time.Second,
				AvgSpeed:     10, // 36.0 km/h
				MaxSpeed:     15, // 54.0 km/h
				AvgHeartRate: 145,
				MaxHeartRate: 182,
				AvgCadence:   88,
				MaxCadence:   104,
				AvgPower:     220,
				MaxPower:     510,
				HasAvgPower:  true,
				HasMaxPower:  true,
			},
		}},
		Records: []fit.Record{
			{Timestamp: start, Speed: 8, HeartRate: 130, Cadence: 80, Power: 200, HasPower: true, HasAltitude: true, Altitude: 100},
			{Timestamp: start.Add(10 * time.Second), Speed: 12, HeartRate: 150, Cadence: 90, Power: 300, HasPower: true, HasAltitude: true, Altitude: 140},
		},
	}

	series := sports.BuildSeries(cycling, cycling.Sessions[0])
	want := map[string][2]float64{
		"speed":     {36, 54},
		"heartRate": {145, 182},
		"elevation": {120, 140}, // no session summary; computed from records
		"cadence":   {88, 104},
		"power":     {220, 510},
	}
	for _, ch := range series.Channels {
		w, ok := want[ch.Key]
		if !ok {
			t.Fatalf("unexpected channel %q", ch.Key)
		}
		if ch.Avg != w[0] || ch.Max != w[1] {
			t.Errorf("%s stats = (avg %v, max %v), want (%v, %v)", ch.Key, ch.Avg, ch.Max, w[0], w[1])
		}
	}
}

func TestBuildSeriesPaceInvertedStats(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	records := make([]fit.Record, 0, 1200)
	for i := 0; i < 1200; i++ {
		speed := 2.5 // 400 s/km
		if i == 0 {
			speed = 5.0 // 200 s/km sprint hidden in bucket 0
		}
		records = append(records, fit.Record{
			Timestamp: start.Add(time.Duration(i) * time.Second),
			Speed:     speed,
			Cadence:   80,
		})
	}

	// Without session summary: best pace comes from full-resolution record minimum.
	noSummary := fit.Activity{
		Sessions: []fit.Session{{
			Sport:   fit.SportRunning,
			Summary: fit.Summary{StartTime: start, ElapsedTime: 1200 * time.Second},
		}},
		Records: records,
	}
	s1 := sports.BuildSeries(noSummary, noSummary.Sessions[0])
	if s1.Channels[0].Key != "pace" || !s1.Channels[0].Invert {
		t.Fatalf("channel 0 = %+v, want inverted pace", s1.Channels[0])
	}
	if s1.Channels[0].Max != 200 {
		t.Errorf("pace best without summary = %v, want 200 s/km", s1.Channels[0].Max)
	}

	// With session summary: uses session AvgSpeed/MaxSpeed and 2x spm cadence.
	withSummary := fit.Activity{
		Sessions: []fit.Session{{
			Sport: fit.SportRunning,
			Summary: fit.Summary{
				StartTime:   start,
				ElapsedTime: 1200 * time.Second,
				AvgSpeed:    3.125, // 320 s/km
				MaxSpeed:    4.0,   // 250 s/km
				AvgCadence:  85,    // 170 spm
				MaxCadence:  96,    // 192 spm
			},
		}},
		Records: records,
	}
	s2 := sports.BuildSeries(withSummary, withSummary.Sessions[0])
	if s2.Channels[0].Avg != 320 || s2.Channels[0].Max != 250 {
		t.Errorf("pace stats with summary = (%v, %v), want (320, 250)", s2.Channels[0].Avg, s2.Channels[0].Max)
	}
	if s2.Channels[1].Key != "cadence" || s2.Channels[1].Avg != 170 || s2.Channels[1].Max != 192 {
		t.Errorf("running cadence stats = (%v, %v), want (170, 192)", s2.Channels[1].Avg, s2.Channels[1].Max)
	}

	// Avoid double rounding: 1000 / 2.813 = 355.492... must round to 355 (5:55), not 355.5 -> 5:56.
	rounding := fit.Activity{
		Sessions: []fit.Session{{
			Sport: fit.SportRunning,
			Summary: fit.Summary{
				StartTime:   start,
				ElapsedTime: 10 * time.Second,
				AvgSpeed:    2.813,
				MaxSpeed:    2.813,
			},
		}},
		Records: []fit.Record{{Timestamp: start, Speed: 2.813}},
	}
	s3 := sports.BuildSeries(rounding, rounding.Sessions[0])
	if s3.Channels[0].Avg != 355 || s3.Channels[0].Max != 355 {
		t.Errorf("pace stats for 2.813 m/s = (%v, %v), want (355, 355)", s3.Channels[0].Avg, s3.Channels[0].Max)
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

func TestLapStatsUsesFullResolutionRecordsWithinLap(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	records := []fit.Record{
		{Timestamp: start, HeartRate: 190},
		{Timestamp: start.Add(10 * time.Second), HeartRate: 120},
		{Timestamp: start.Add(11 * time.Second), HeartRate: 160},
		{Timestamp: start.Add(20 * time.Second), HeartRate: 200},
	}
	lap := fit.Summary{StartTime: start.Add(10 * time.Second), ElapsedTime: 10 * time.Second}

	stats, _ := sports.LapStats(fit.SportCycling, records, lap, nil)
	if got := stats["heartRate"]; got != (sports.ChannelStats{Avg: 140, Max: 160}) {
		t.Errorf("heart rate from records = %+v, want avg 140, max 160", got)
	}
	if _, ok := stats["power"]; ok {
		t.Errorf("stats = %+v, want no power without samples", stats)
	}

	lap.AvgHeartRate, lap.MaxHeartRate = 142, 165
	stats, _ = sports.LapStats(fit.SportCycling, records, lap, nil)
	if got := stats["heartRate"]; got != (sports.ChannelStats{Avg: 142, Max: 165}) {
		t.Errorf("heart rate from lap summary = %+v, want avg 142, max 165", got)
	}
}

func TestStatsExcludePausedRecordsOnlyInMovingTime(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	at := func(seconds int) time.Time { return start.Add(time.Duration(seconds) * time.Second) }
	session := fit.Session{Sport: fit.SportCycling, Summary: fit.Summary{
		StartTime: start, ElapsedTime: 100 * time.Second, TimerTime: 70 * time.Second, Distance: 350, AvgSpeed: 5,
	}}
	a := fit.Activity{
		Records: []fit.Record{
			{Timestamp: start, HeartRate: 120, Speed: 5},
			{Timestamp: at(45), HeartRate: 60},
			{Timestamp: at(90), HeartRate: 150, Speed: 5},
		},
		TimerEvents: []fit.TimerEvent{{Timestamp: at(30)}, {Timestamp: at(60), Running: true}},
	}

	channels := map[string]sports.SeriesChannel{}
	for _, c := range sports.BuildSeries(a, session).Channels {
		channels[c.Key] = c
	}
	moving, elapsed := sports.LapStats(session.Sport, a.Records, session.Summary, a.SessionPauses(session))

	hr := channels["heartRate"]
	if hr.Avg != 135 || hr.Elapsed.Avg != 110 || moving["heartRate"].Avg != 135 || elapsed["heartRate"].Avg != 110 {
		t.Errorf("heart rate = %v / %v, laps %v / %v; want 135 moving, 110 elapsed",
			hr.Avg, hr.Elapsed.Avg, moving["heartRate"].Avg, elapsed["heartRate"].Avg)
	}
	speed := channels["speed"]
	if speed.Avg != 18 || speed.Elapsed.Avg != 12.6 {
		t.Errorf("speed = %v moving, %v elapsed; want 18 and 12.6", speed.Avg, speed.Elapsed.Avg)
	}
}
