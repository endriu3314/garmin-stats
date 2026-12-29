package sports_test

import (
	"testing"
	"time"

	"app/support/fit"
	"app/support/sports"
)

func TestPowerCurveUsesElapsedTimeWithoutBridgingGaps(t *testing.T) {
	start := time.Unix(100, 0)
	s := fit.Session{Sport: fit.SportCycling, Summary: fit.Summary{StartTime: start, ElapsedTime: time.Minute}}
	a := fit.Activity{Sessions: []fit.Session{s}}
	for _, sample := range []struct {
		sec     time.Duration
		watts   uint16
		present bool
	}{
		{0, 100, true}, {2, 350, true}, {6, 0, true}, {7, 100, true},
		{25, 0, false}, {30, 150, true}, {34, 300, true}, {35, 0, false},
		{61, 600, true}, {67, 600, true},
	} {
		a.Records = append(a.Records, fit.Record{Timestamp: start.Add(sample.sec * time.Second), Power: sample.watts, HasPower: sample.present})
	}

	power := sports.BuildCyclingPower(a, 0, nil)
	if power == nil || len(power.Curve) != 1 || power.Curve[0] != (sports.PowerPoint{Seconds: 5, Watts: 300}) {
		t.Fatalf("power curve = %+v; want one 300 W point at 5s", power)
	}
}

func TestCyclingPowerWithoutDataDoesNotLoadZoneFallback(t *testing.T) {
	a := fit.Activity{Sessions: []fit.Session{{Sport: fit.SportCycling}}}
	fallback := func() ([]uint16, string) {
		t.Fatal("zone fallback loaded without power samples")
		return nil, ""
	}
	if got := sports.BuildCyclingPower(a, 0, fallback); got != nil {
		t.Fatalf("missing power metrics returned %+v", got)
	}
}
