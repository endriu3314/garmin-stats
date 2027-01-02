package feature_test

import (
	"slices"
	"testing"
	"time"

	"app/support/fit"
	"app/support/sports"
)

func sportSession(sport uint8, avgSpeed uint16, extraFields [][3]byte, extra [][]byte) []byte {
	fields := append([][3]byte{
		{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0}, {7, 4, 0x86}, {8, 4, 0x86},
		{9, 4, 0x86}, {11, 2, 0x84}, {14, 2, 0x84}, {16, 1, 2}, {17, 1, 2},
	}, extraFields...)
	payloads := append([][]byte{
		fitU32(1100003600), fitU32(1100000000), {sport}, fitU32(3600000), fitU32(3500000),
		fitU32(2000000), fitU16(100), fitU16(avgSpeed), {140}, {160},
	}, extra...)
	return encodeFITFile(14, fitDefRecord(0, false, 18, fields, nil), fitDataRecord(0, payloads...))
}

func metricValue(vals []sports.Value, key string) (string, bool) {
	for _, v := range vals {
		if v.Key == key {
			return v.Value, true
		}
	}
	return "", false
}

func segValues(t *testing.T, data []byte) []sports.Value {
	t.Helper()
	a := fit.NewActivity(mustDecodeFIT(t, data)[0])
	s := a.Sessions[0]
	return sports.Values(sports.For(s.Sport).Summary, sports.SessionSegment(a, s))
}

func assertMetric(t *testing.T, vals []sports.Value, key, want string) {
	t.Helper()
	if got, ok := metricValue(vals, key); !ok || got != want {
		t.Errorf("metric %s = %q (found %v), want %q", key, got, ok, want)
	}
}

func TestSwimDefinition(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, swimFixture())[0])
	s := a.Sessions[0]
	d := sports.For(s.Sport)

	vals := sports.Values(d.Summary, sports.SessionSegment(a, s))
	if len(vals) != 9 {
		t.Errorf("got %d summary metrics, want 9", len(vals))
	}
	for key, want := range map[string]string{
		"duration": "28m20s", "elapsed": "30m0s", "distance": "1250 m",
		"pace": "1:40 /100m", "swolf": "51", "poolLength": "25 m",
		"avgHeartRate": "140 bpm", "maxHeartRate": "160 bpm", "calories": "400 kcal",
	} {
		assertMetric(t, vals, key, want)
	}

	laps := sports.LapSegments(a, s)
	if len(laps) != 4 {
		t.Fatalf("got %d lap segments, want 4", len(laps))
	}
	for i, l := range laps {
		if l.Sport != fit.SportSwimming || l.PoolLength != 25 {
			t.Errorf("lap %d: sport %v, pool length %v", i, l.Sport, l.PoolLength)
		}
	}
	assertMetric(t, sports.Values(d.Laps, laps[0]), "swolf", "51")
	rest := sports.Values(d.Laps, laps[1])
	if _, ok := metricValue(rest, "swolf"); ok {
		t.Error("rest lap swolf should be unavailable")
	}
	if _, ok := metricValue(rest, "distance"); ok {
		t.Error("rest lap distance should be unavailable")
	}
}

func TestSwimLengthSegments(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, swimFixture())[0])
	s := a.Sessions[0]
	d := sports.For(s.Sport)

	laps := sports.LapSegments(a, s)
	segs := sports.LengthSegments(laps[0])
	if len(segs) != 4 {
		t.Fatalf("got %d length segments, want 4", len(segs))
	}
	for i, seg := range segs {
		if seg.Sport != fit.SportSwimming || seg.PoolLength != 25 || len(seg.Lengths) != 1 {
			t.Errorf("length %d: sport %v, pool %v, lengths %d", i, seg.Sport, seg.PoolLength, len(seg.Lengths))
		}
	}

	vals := sports.Values(d.Lengths, segs[0])
	for key, want := range map[string]string{
		"stroke": "freestyle", "duration": "40s", "pace": "1:51 /100m",
		"strokes": "11", "swolf": "51", "strokeRate": "30 spm",
	} {
		assertMetric(t, vals, key, want)
	}
	if !segs[0].StartTime.Equal(a.Lengths[0].StartTime) || segs[0].Distance != 25 {
		t.Errorf("length 0 segment = %+v", segs[0].Summary)
	}

	rest := sports.Values(d.Lengths, segs[2])
	assertMetric(t, rest, "stroke", "Rest")
	if _, ok := metricValue(rest, "pace"); ok {
		t.Error("rest length pace should be unavailable")
	}
	if segs[2].Distance != 0 {
		t.Error("rest length should have no distance")
	}

	assertMetric(t, sports.Values(d.Lengths, segs[3]), "stroke", "drill")
}

func TestCyclingDefinition(t *testing.T) {
	vals := segValues(t, sportSession(2, 2500,
		[][3]byte{{15, 2, 0x84}, {18, 1, 2}, {19, 1, 2}, {20, 2, 0x84}, {21, 2, 0x84}, {22, 2, 0x84}},
		[][]byte{fitU16(3200), {90}, {95}, fitU16(210), fitU16(400), fitU16(800)}))
	assertMetric(t, vals, "distance", "20.00 km")
	assertMetric(t, vals, "pace", "9.0 km/h")
	assertMetric(t, vals, "maxSpeed", "11.5 km/h")
	assertMetric(t, vals, "cadence", "90 rpm")
	assertMetric(t, vals, "maxCadence", "95 rpm")
	assertMetric(t, vals, "power", "210 W")
	assertMetric(t, vals, "maxPower", "400 W")
	assertMetric(t, vals, "ascent", "800 m")

	noSensors := segValues(t, sportSession(2, 2500, nil, nil))
	if _, ok := metricValue(noSensors, "cadence"); ok {
		t.Error("cadence card should be hidden without a sensor")
	}
	if _, ok := metricValue(noSensors, "power"); ok {
		t.Error("power card should be hidden without a sensor")
	}
	if _, ok := sports.For(fit.SportCycling).Lookup("swolf"); ok {
		t.Error("cycling has no swolf metric")
	}
}

func TestWalkingDefinition(t *testing.T) {
	vals := segValues(t, sportSession(11, 2500,
		[][3]byte{{18, 1, 2}, {19, 1, 2}}, [][]byte{{43}, {83}}))
	assertMetric(t, vals, "cadence", "86 spm")
	assertMetric(t, vals, "maxCadence", "166 spm")
	assertMetric(t, vals, "pace", "6:40 /km")
	if !sports.For(fit.SportWalking).HasMap() {
		t.Error("walking should show a map")
	}
}

func TestRunningDefinition(t *testing.T) {
	vals := segValues(t, sportSession(1, 3000,
		[][3]byte{{18, 1, 2}, {19, 1, 2}}, [][]byte{{80}, {90}}))
	assertMetric(t, vals, "pace", "5:33 /km")
	assertMetric(t, vals, "cadence", "160 spm")
	if !sports.For(fit.SportRunning).HasMap() {
		t.Error("running should show a map")
	}
	if sports.For(fit.SportSwimming).HasMap() {
		t.Error("swimming should not show a map")
	}
	if !sports.For(fit.SportCycling).HasMap() {
		t.Error("cycling should show a map")
	}
}

func TestGradientDefinitions(t *testing.T) {
	keys := func(d sports.Definition) []string {
		var out []string
		for _, g := range d.Gradients {
			out = append(out, g.Key)
		}
		return out
	}
	if got := keys(sports.For(fit.SportCycling)); !slices.Equal(got, []string{"speed", "heartRate", "elevation", "cadence", "power", "temperature"}) {
		t.Errorf("cycling gradients = %v", got)
	}
	if got := keys(sports.For(fit.SportWalking)); !slices.Equal(got, []string{"pace", "heartRate", "elevation", "cadence", "temperature"}) {
		t.Errorf("walking gradients = %v", got)
	}
	if got := keys(sports.For(fit.SportRunning)); !slices.Equal(got, []string{"pace", "heartRate", "elevation", "cadence", "power", "temperature"}) {
		t.Errorf("running gradients = %v", got)
	}
}

func TestTemperatureSummary(t *testing.T) {
	start := time.Unix(1700000000, 0)
	for _, sport := range []fit.Sport{fit.SportRunning, fit.SportWalking, fit.SportCycling, fit.SportSwimming, 6} {
		t.Run(sport.String(), func(t *testing.T) {
			s := fit.Session{Sport: sport, Summary: fit.Summary{StartTime: start, ElapsedTime: time.Minute}}
			d := sports.For(sport)
			a := fit.Activity{Records: []fit.Record{
				{Timestamp: start},
				{Timestamp: start.Add(-time.Second), Temperature: 100, HasTemperature: true},
				{Timestamp: start.Add(time.Minute), Temperature: 100, HasTemperature: true},
			}}
			vals := sports.Values(d.Summary, sports.SessionSegment(a, s))
			if _, ok := metricValue(vals, "avgTemperature"); ok {
				t.Error("average temperature should be omitted without in-session samples")
			}
			a.Records[0].HasTemperature = true
			assertMetric(t, sports.Values(d.Summary, sports.SessionSegment(a, s)), "avgTemperature", "0.0 °C")
		})
	}
}

func routeFixture(sport uint8, speeds []uint32) []byte {
	records := [][]byte{
		fitDefRecord(0, false, 18, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0}, {7, 4, 0x86}, {8, 4, 0x86},
		}, nil),
		fitDataRecord(0,
			fitU32(1100003600), fitU32(1100000000), []byte{sport}, fitU32(3600000), fitU32(3600000)),
		fitDefRecord(1, false, 20, [][3]byte{
			{253, 4, 0x86}, {0, 4, 0x85}, {1, 4, 0x85}, {3, 1, 2}, {4, 1, 2},
			{7, 2, 0x84}, {73, 4, 0x86}, {78, 4, 0x86},
		}, nil),
	}
	for i, speed := range speeds {
		hr := byte(130 + i)
		if i == 1 {
			hr = 0xFF
		}
		records = append(records, fitDataRecord(1,
			fitU32(1100000000+10*uint32(i)),
			fitI32(500000000+100*int32(i)), fitI32(-300000000-100*int32(i)),
			[]byte{hr}, []byte{80 + byte(i)}, fitU16(250), fitU32(speed), fitU32(3000+10*uint32(i))))
	}
	return encodeFITFile(14, records...)
}

func TestBuildRoute(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, routeFixture(2, []uint32{8350, 8450, 8550}))[0])
	route := sports.BuildRoute(a, a.Sessions[0])

	if len(route.Points) != 3 {
		t.Fatalf("route points = %d, want 3", len(route.Points))
	}
	if route.Points[0] != [2]float64{41.90952, -25.14571} {
		t.Errorf("point 0 = %v", route.Points[0])
	}
	if !slices.Equal(route.Time, []float64{0, 10, 20}) {
		t.Errorf("route time = %v, want [0 10 20]", route.Time)
	}

	var keys []string
	for _, g := range route.Gradients {
		keys = append(keys, g.Key)
		if len(g.Values) != 3 {
			t.Errorf("gradient %s values = %d, want 3", g.Key, len(g.Values))
		}
	}
	if !slices.Equal(keys, []string{"speed", "heartRate", "elevation", "cadence", "power"}) {
		t.Fatalf("gradient keys = %v", keys)
	}
	if got := *route.Gradients[0].Values[0]; got != 30.1 {
		t.Errorf("speed = %v, want 30.1", got)
	}
	if route.Gradients[1].Values[1] != nil {
		t.Error("heart rate for record 1 should be nil")
	}
	if got := *route.Gradients[1].Values[0]; got != 130 {
		t.Errorf("heart rate = %v, want 130", got)
	}
	if got := *route.Gradients[2].Values[0]; got != 100 {
		t.Errorf("elevation = %v, want 100 (3000/5-500)", got)
	}
}

func TestBuildRoutePace(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, routeFixture(11, []uint32{8000, 0}))[0])
	route := sports.BuildRoute(a, a.Sessions[0])

	if len(route.Gradients) == 0 || route.Gradients[0].Key != "pace" || !route.Gradients[0].Invert {
		t.Fatalf("first gradient = %+v", route.Gradients)
	}
	if got := *route.Gradients[0].Values[0]; got != 125 {
		t.Errorf("pace = %v, want 125 s/km", got)
	}
	if route.Gradients[0].Values[1] != nil {
		t.Error("pace should be nil when speed < 0.5 m/s")
	}
}

func TestBuildRouteTimeWithUnpositionedAndOutOfOrderRecords(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, routeFixture(2, []uint32{8350, 8450, 8550}))[0])
	a.Records[1].HasPosition = false
	a.Records[0], a.Records[2] = a.Records[2], a.Records[0]
	route := sports.BuildRoute(a, a.Sessions[0])

	if !slices.Equal(route.Time, []float64{0, 20}) {
		t.Errorf("route time = %v, want [0 20]", route.Time)
	}
	if !slices.Equal(route.Points, [][2]float64{{41.90952, -25.14571}, {41.90953, -25.14573}}) {
		t.Errorf("route points = %v, want the positioned points in timestamp order", route.Points)
	}
}

func TestBuildRouteNoMap(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, swimFixture())[0])
	route := sports.BuildRoute(a, a.Sessions[0])
	if len(route.Points) != 0 || len(route.Gradients) != 0 {
		t.Errorf("swim route = %v points, %v gradients", len(route.Points), len(route.Gradients))
	}
	if len(route.Time) != 0 {
		t.Errorf("swim route time = %v, want no timestamps", route.Time)
	}
}

func TestGenericDefinition(t *testing.T) {
	vals := segValues(t, sportSession(6, 2500, nil, nil))
	assertMetric(t, vals, "distance", "20.00 km")
	assertMetric(t, vals, "pace", "9.0 km/h")

	var keys []string
	for _, m := range sports.For(fit.Sport(6)).Summary {
		keys = append(keys, m.Key)
	}
	want := []string{"duration", "elapsed", "distance", "pace", "avgHeartRate", "maxHeartRate", "calories", "avgTemperature"}
	if !slices.Equal(keys, want) {
		t.Errorf("generic summary keys = %v, want %v", keys, want)
	}
}

func TestPaceRounding(t *testing.T) {
	vals := segValues(t, sportSession(5, 1678, nil, nil))
	assertMetric(t, vals, "pace", "1:00 /100m")
}

func TestSwolf(t *testing.T) {
	lengths := []fit.Length{
		{Active: true, Strokes: 11, TimerTime: 40 * time.Second},
		{Active: true, Strokes: 12, TimerTime: 41 * time.Second},
		{Active: false, Strokes: 9, TimerTime: 30 * time.Second},
		{Active: true, Strokes: 0, TimerTime: 10 * time.Second},
	}
	if got := fit.Swolf(lengths); got != 52 {
		t.Errorf("swolf = %d, want 52", got)
	}
	if got := fit.Swolf(nil); got != 0 {
		t.Errorf("swolf = %d, want 0", got)
	}
	if got := fit.Swolf(lengths[2:]); got != 0 {
		t.Errorf("swolf = %d, want 0 (idle and zero-stroke only)", got)
	}
}

func multisportFixture() []byte {
	sessDef := fitDefRecord(0, false, 18, [][3]byte{
		{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0}, {7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86},
		{11, 2, 0x84}, {14, 2, 0x84}, {16, 1, 2}, {17, 1, 2}, {25, 2, 0x84}, {26, 2, 0x84},
	}, nil)
	lapDef := fitDefRecord(1, false, 19, [][3]byte{
		{253, 4, 0x86}, {2, 4, 0x86}, {7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86},
		{11, 2, 0x84}, {13, 2, 0x84}, {15, 1, 2}, {16, 1, 2}, {254, 2, 0x84},
	}, nil)
	session := func(start, elapsed, dist uint32, sport uint8, first, num uint16) []byte {
		return fitDataRecord(0,
			fitU32(start+elapsed/1000), fitU32(start), []byte{sport}, fitU32(elapsed), fitU32(elapsed),
			fitU32(dist), fitU16(50), fitU16(1000), []byte{140}, []byte{150}, fitU16(first), fitU16(num))
	}
	lap := func(start, elapsed, dist uint32, idx uint16) []byte {
		return fitDataRecord(1,
			fitU32(start+elapsed/1000), fitU32(start), fitU32(elapsed), fitU32(elapsed),
			fitU32(dist), fitU16(20), fitU16(1000), []byte{140}, []byte{150}, fitU16(idx))
	}
	return encodeFITFile(14, sessDef, lapDef,
		session(1100000000, 1200000, 50000, 5, 0, 2),
		session(1100001200, 1800000, 3000000, 2, 2, 2),
		lap(1100000000, 600000, 25000, 0),
		lap(1100000600, 600000, 25000, 1),
		lap(1100001200, 900000, 1500000, 2),
		lap(1100002100, 900000, 1500000, 3))
}

func TestMultisportLapSegments(t *testing.T) {
	a := fit.NewActivity(mustDecodeFIT(t, multisportFixture())[0])
	if len(a.Sessions) != 2 || len(a.Laps) != 4 {
		t.Fatalf("got %d sessions, %d laps", len(a.Sessions), len(a.Laps))
	}

	swimLaps := sports.LapSegments(a, a.Sessions[0])
	if len(swimLaps) != 2 {
		t.Fatalf("swim session got %d laps, want 2", len(swimLaps))
	}
	if swimLaps[0].Sport != fit.SportSwimming || swimLaps[1].Sport != fit.SportSwimming {
		t.Errorf("swim lap sports = %v, %v", swimLaps[0].Sport, swimLaps[1].Sport)
	}
	bikeLaps := sports.LapSegments(a, a.Sessions[1])
	if len(bikeLaps) != 2 {
		t.Fatalf("bike session got %d laps, want 2", len(bikeLaps))
	}
	if bikeLaps[0].Sport != fit.SportCycling || bikeLaps[1].Sport != fit.SportCycling {
		t.Errorf("bike lap sports = %v, %v", bikeLaps[0].Sport, bikeLaps[1].Sport)
	}
}

func TestSessionLapsTimeFallback(t *testing.T) {
	lap := func(start uint32, idx uint16) []byte {
		return fitDataRecord(1, fitU32(start+300), fitU32(start), fitU32(300000), fitU32(300000),
			fitU32(25000), fitU16(10), fitU16(1000), []byte{140}, []byte{150}, fitU16(idx))
	}
	data := encodeFITFile(14,
		fitDefRecord(0, false, 18, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0}, {7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86},
		}, nil),
		fitDataRecord(0,
			fitU32(1100001200), fitU32(1100000000), []byte{5}, fitU32(1200000), fitU32(1200000), fitU32(50000)),
		fitDefRecord(1, false, 19, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86},
			{11, 2, 0x84}, {13, 2, 0x84}, {15, 1, 2}, {16, 1, 2}, {254, 2, 0x84},
		}, nil),
		lap(1100000000, 0), lap(1100000600, 1), lap(1100001500, 2))

	a := fit.NewActivity(mustDecodeFIT(t, data)[0])
	if a.Sessions[0].HasLapIndex {
		t.Fatal("session should not have lap index")
	}
	laps := a.SessionLaps(a.Sessions[0])
	if len(laps) != 2 {
		t.Fatalf("time-window laps = %d, want 2", len(laps))
	}
}
