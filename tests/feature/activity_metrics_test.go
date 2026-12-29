package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/support/fit"
	"app/tests"
)

const metricStart = 1100000000

func metricSession(sport, subSport byte, fields [][3]byte, values ...[]byte) [][]byte {
	return [][]byte{
		fitDefRecord(0, false, 18, append([][3]byte{{2, 4, 0x86}, {5, 1, 0}, {6, 1, 0}, {7, 4, 0x86}, {8, 4, 0x86}}, fields...), nil),
		fitDataRecord(0, append([][]byte{fitU32(metricStart), {sport}, {subSport}, fitU32(30000), fitU32(30000)}, values...)...),
	}
}

func TestActivityRunningDynamics(t *testing.T) {
	data := encodeFITFile(14, append(metricSession(byte(fit.SportRunning), 0,
		[][3]byte{{89, 2, 0x84}, {91, 2, 0x84}, {132, 2, 0x84}, {133, 2, 0x84}},
		fitU16(850), fitU16(2470), fitU16(775), fitU16(4985)),
		fitDefRecord(1, false, 19, [][3]byte{{2, 4, 0x86}, {8, 4, 0x86}, {120, 2, 0x84}}, nil),
		fitDataRecord(1, fitU32(metricStart), fitU32(30000), fitU16(10500)),
		fitDefRecord(2, false, 20, [][3]byte{{253, 4, 0x86}, {39, 2, 0x84}, {41, 2, 0x84}, {85, 2, 0x84}}, nil),
		fitDataRecord(2, fitU32(metricStart), fitU16(850), fitU16(2475), fitU16(10490)),
		fitDataRecord(2, fitU32(metricStart+1), fitU16(0xffff), fitU16(2500), fitU16(0xffff)),
	)...)
	dir := writeMetricFixtures(t, map[string][]byte{
		"run.fit": data, "basic.fit": sessionFixture(byte(fit.SportRunning), metricStart, 3000, 100000),
	})
	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/activities/run").AssertOK().AssertInertia("Activities/Show").
		AssertProp("activity.sessions.0.runningDynamics.metrics.0.value", "247.0 ms").
		AssertProp("activity.sessions.0.runningDynamics.metrics.1.value", "85.0 mm").
		AssertProp("activity.sessions.0.runningDynamics.metrics.2.value", "1050.0 mm").
		AssertProp("activity.sessions.0.runningDynamics.metrics.3.key", "verticalRatio").
		AssertProp("activity.sessions.0.runningDynamics.metrics.3.value", "7.8 %").
		AssertProp("activity.sessions.0.runningDynamics.metrics.4.key", "groundContactBalance").
		AssertProp("activity.sessions.0.runningDynamics.series.channels.0.values.0", 247.5).
		AssertProp("activity.sessions.0.runningDynamics.series.channels.1.values.1", nil).
		AssertProp("activity.sessions.0.runningDynamics.series.channels.2.values.0", 1049.0).
		AssertPropMissing("activity.sessions.0.cyclingPower")
	client.Get("/activities/basic").AssertOK().AssertInertia("Activities/Show").
		AssertPropMissing("activity.sessions.0.runningDynamics")
}

func TestActivityCyclingPower(t *testing.T) {
	records := append(metricSession(byte(fit.SportCycling), 0,
		[][3]byte{{34, 2, 0x84}, {35, 2, 0x84}, {36, 2, 0x84}, {37, 2, 0x84}, {48, 4, 0x86}},
		fitU16(240), fitU16(725), fitU16(865), fitU16(0x8000|5200), fitU32(5500)),
		fitDefRecord(1, false, 216, [][3]byte{{0, 2, 0x84}, {1, 2, 0x84}, {5, 8, 0x86}, {9, 4, 0x84}, {15, 2, 0x84}}, nil),
		fitDataRecord(1, fitU16(18), fitU16(0), fitU32(5000), fitU32(15000), fitU16(150), fitU16(250), fitU16(275)),
		fitDefRecord(3, false, 19, [][3]byte{{2, 4, 0x86}, {33, 2, 0x84}, {34, 2, 0x84}}, nil),
		fitDataRecord(3, fitU32(metricStart), fitU16(230), fitU16(5000)),
	)
	samples := [][]byte{
		fitDefRecord(2, false, 20, [][3]byte{{253, 4, 0x86}, {7, 2, 0x84}, {30, 1, 2}}, nil),
		fitDataRecord(2, fitU32(metricStart), fitU16(0), []byte{0x7f}),
		fitDataRecord(2, fitU32(metricStart+5), fitU16(200), []byte{0x80 | 55}),
		fitDataRecord(2, fitU32(metricStart+10), fitU16(300), []byte{0x80 | 49}),
		fitDataRecord(2, fitU32(metricStart+15), fitU16(200), []byte{101}),
		fitDataRecord(2, fitU32(metricStart+20), fitU16(200), []byte{0xff}),
	}
	ride := encodeFITFile(14, append(records, samples...)...)
	a := fit.NewActivity(mustDecodeFIT(t, ride)[0])
	s := a.Sessions[0]
	if s.TrainingStressScore == nil || *s.TrainingStressScore != 72.5 ||
		s.IntensityFactor == nil || *s.IntensityFactor != 0.865 || s.TotalWork == nil || *s.TotalWork != 5500 {
		t.Fatalf("cycling summary fields not decoded: %+v", s)
	}
	if !a.Records[0].HasPower || a.Records[0].LeftBalance != nil || a.Records[3].LeftBalance != nil || a.Records[4].LeftBalance != nil {
		t.Fatalf("zero power must be present and invalid balance values absent: %+v", a.Records)
	}
	dir := writeMetricFixtures(t, map[string][]byte{
		"ride.fit":     ride,
		"fallback.fit": encodeFITFile(14, append(metricSession(byte(fit.SportCycling), 0, nil), samples...)...),
		"no-power.fit": sessionFixture(byte(fit.SportCycling), metricStart, 3000, 100000),
	})
	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/activities/ride").AssertOK().AssertInertia("Activities/Show").
		AssertProp("activity.sessions.0.cyclingPower.normalizedPower", 240).
		AssertProp("activity.sessions.0.cyclingPower.leftBalance", 48).
		AssertProp("activity.sessions.0.cyclingPower.laps.0.normalizedPower", 230).
		AssertProp("activity.sessions.0.cyclingPower.laps.0.leftBalance", 50).
		AssertProp("activity.sessions.0.cyclingPower.curve.0.seconds", 5).
		AssertProp("activity.sessions.0.cyclingPower.curve.0.watts", 300).
		AssertProp("activity.sessions.0.cyclingPower.curve.1.seconds", 15).
		AssertPropMissing("activity.sessions.0.cyclingPower.curve.2").
		AssertProp("activity.sessions.0.cyclingPower.zones.0.percent", 25).
		AssertProp("activity.sessions.0.cyclingPower.zones.1.range", "151–250 W").
		AssertProp("activity.sessions.0.cyclingPower.functionalThresholdPower", 275).
		AssertProp("activity.sessions.0.cyclingPower.zonesSource", "Recorded by device")
	client.Get("/activities/fallback").AssertOK().AssertInertia("Activities/Show").
		AssertProp("activity.sessions.0.cyclingPower.leftBalance", 48).
		AssertProp("activity.sessions.0.cyclingPower.zones.0.time", "5s").
		AssertProp("activity.sessions.0.cyclingPower.zones.1.time", "10s").
		AssertProp("activity.sessions.0.cyclingPower.zones.2.time", "5s").
		AssertProp("activity.sessions.0.cyclingPower.zonesSource", "Calculated from power samples using zones from ride").
		AssertPropMissing("activity.sessions.0.cyclingPower.normalizedPower")
	client.Get("/activities/no-power").AssertOK().AssertInertia("Activities/Show").
		AssertPropMissing("activity.sessions.0.cyclingPower")
}

func TestActivityOpenWaterSwimming(t *testing.T) {
	swim := func(subSport byte) []byte {
		return encodeFITFile(14, append(metricSession(byte(fit.SportSwimming), subSport,
			[][3]byte{{9, 4, 0x86}, {10, 4, 0x86}, {14, 2, 0x84}, {18, 1, 2}},
			fitU32(2500), fitU32(15), fitU16(1000), []byte{30}),
			fitDefRecord(1, false, 20, [][3]byte{{253, 4, 0x86}, {0, 4, 0x85}, {1, 4, 0x85}, {3, 1, 2}, {4, 1, 2}, {6, 2, 0x84}}, nil),
			fitDataRecord(1, fitU32(metricStart), fitI32(100000), fitI32(100000), []byte{125, 30}, fitU16(1000)),
			fitDataRecord(1, fitU32(metricStart+10), fitI32(101000), fitI32(101000), []byte{130, 32}, fitU16(1000)),
		)...)
	}
	dir := writeMetricFixtures(t, map[string][]byte{
		"open.fit":     swim(fit.SubSportOpenWater),
		"inferred.fit": swim(0),
		"pool.fit":     swimFixture(),
		"empty.fit":    encodeFITFile(14, metricSession(byte(fit.SportSwimming), fit.SubSportOpenWater, nil)...),
	})
	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	for _, id := range []string{"open", "inferred"} {
		client.Get("/activities/"+id).AssertOK().AssertInertia("Activities/Show").
			AssertProp("activity.sessions.0.openWater.metrics.0.value", "25 m").
			AssertProp("activity.sessions.0.openWater.metrics.1.value", "1:40 /100m").
			AssertProp("activity.sessions.0.openWater.metrics.2.value", "30 spm").
			AssertProp("activity.sessions.0.openWater.metrics.3.value", "15").
			AssertProp("activity.sessions.0.route.points.1", []float64{0.00847, 0.00847}).
			AssertProp("activity.sessions.0.route.gradients.0.unit", "/100m").
			AssertProp("activity.sessions.0.series.channels.0.values.0", 100).
			AssertProp("activity.sessions.0.series.channels.1.key", "heartRate").
			AssertProp("activity.sessions.0.series.channels.2.label", "Stroke rate").
			AssertProp("activity.sessions.0.swim.lengths", []string{})
	}
	client.Get("/activities/pool").AssertOK().AssertInertia("Activities/Show").
		AssertPropMissing("activity.sessions.0.openWater").
		AssertProp("activity.sessions.0.swim.lengths.0.stroke", "freestyle")
	client.Get("/activities/empty").AssertOK().AssertInertia("Activities/Show").
		AssertPropMissing("activity.sessions.0.openWater")
}

func writeMetricFixtures(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
