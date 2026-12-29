package sports_test

import (
	"testing"
	"time"

	"app/support/fit"
	"app/support/sports"
)

func TestBuildSwimHeartRateGaps(t *testing.T) {
	start := time.Unix(1700000000, 0).UTC()
	s := fit.Session{Sport: fit.SportSwimming, Summary: fit.Summary{StartTime: start, ElapsedTime: time.Minute}}
	a := fit.Activity{
		Lengths: []fit.Length{{StartTime: start, ElapsedTime: time.Minute, Active: true}},
		Records: []fit.Record{
			{Timestamp: start, HeartRate: 120},
			{Timestamp: start.Add(2 * time.Second)},
			{Timestamp: start.Add(4 * time.Second), HeartRate: 124},
			{Timestamp: start.Add(30 * time.Second), HeartRate: 130},
		},
	}
	hr := sports.BuildSwim(a, s).HeartRate
	wantTimes := []float64{0, 2, 4, 17, 30}
	wantBpm := []float64{120, 0, 124, 0, 130}
	if len(hr) != len(wantTimes) {
		t.Fatalf("got %d points, want %d", len(hr), len(wantTimes))
	}
	for i, p := range hr {
		if p.T != wantTimes[i] {
			t.Errorf("time[%d] = %v, want %v", i, p.T, wantTimes[i])
		}
		if wantBpm[i] == 0 {
			if p.Bpm != nil {
				t.Errorf("bpm[%d] = %v, want nil", i, *p.Bpm)
			}
		} else if p.Bpm == nil || *p.Bpm != wantBpm[i] {
			t.Errorf("bpm[%d] should be %v", i, wantBpm[i])
		}
	}

	a.Records = a.Records[1:2]
	if hr := sports.BuildSwim(a, s).HeartRate; len(hr) != 0 {
		t.Errorf("heart rate = %+v, want no points when all BPM samples are absent", hr)
	}
}
