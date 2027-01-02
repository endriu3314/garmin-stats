package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestActivitiesIndex(t *testing.T) {
	dir := t.TempDir()
	fixture, err := os.ReadFile("testdata/activity.fit")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"activity.fit": fixture,
		"swim.fit":     swimFixture(),
		"broken.fit":   []byte("definitely not a fit file"),
		"notes.txt":    []byte("not a fit file"),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/activities").
		AssertOK().
		AssertInertia("Activities/Index").
		AssertProp("activities.0.id", "activity").
		AssertProp("activities.0.file", "activity.fit").
		AssertProp("activities.0.sport", "cycling").
		AssertProp("activities.0.distance", "10.50 km").
		AssertProp("activities.0.pace", "10.6 km/h").
		AssertProp("activities.0.swolf", "").
		AssertProp("activities.0.startedAt", "2024-11-08T11:33:20Z").
		AssertProp("activities.0.durationSeconds", 3500).
		AssertProp("activities.0.distanceMeters", 10500.0).
		AssertProp("activities.1.id", "swim").
		AssertProp("activities.1.sport", "swimming").
		AssertProp("activities.1.distance", "1250 m").
		AssertProp("activities.1.pace", "1:40 /100m").
		AssertProp("activities.1.swolf", "51").
		AssertProp("activities.1.startedAt", "2024-11-08T11:33:20Z").
		AssertProp("activities.1.durationSeconds", 1700).
		AssertProp("activities.1.distanceMeters", 1250.0).
		AssertPropMissing("activities.2").
		AssertProp("skipped.0.file", "broken.fit")
}

func TestActivityShow(t *testing.T) {
	dir := t.TempDir()
	fixture, err := os.ReadFile("testdata/activity.fit")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"ride.fit":   fixture,
		"swim.fit":   swimFixture(),
		"no-lap.fit": routeFixture(2, []uint32{8350, 8450}),
		"walk.fit":   sportSession(11, 2500, nil, nil),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/activities/ride").
		AssertOK().
		AssertInertia("Activities/Show").
		AssertProp("activity.id", "ride").
		AssertProp("activity.fileMetadata", map[string]any{
			"manufacturer": "Garmin", "productName": "Test Watch", "serialNumber": 12345678,
			"createdAt": "2024-11-08T11:33:20Z", "fileType": "activity",
		}).
		AssertProp("activity.sessions.0.sport", "cycling").
		AssertProp("activity.sessions.0.subSport", "").
		AssertProp("activity.sessions.0.metrics.2.key", "distance").
		AssertProp("activity.sessions.0.metrics.2.value", "10.50 km").
		AssertProp("activity.sessions.0.metrics.3.key", "pace").
		AssertProp("activity.sessions.0.metrics.3.value", "10.6 km/h").
		AssertProp("activity.sessions.0.metrics.4.value", "16.6 km/h").
		AssertProp("activity.sessions.0.metrics.14.value", "21.0 °C").
		AssertProp("activity.sessions.0.lapColumns.4.key", "cadence").
		AssertProp("activity.sessions.0.laps.0.2", "10.50 km").
		AssertProp("activity.sessions.0.laps.0.4", "85 rpm").
		AssertProp("activity.sessions.0.lapIntervals", []map[string]float64{{"start": 0, "end": 3600}}).
		AssertProp("activity.sessions.0.lapStats.0.elevation.max", 124.0).
		AssertProp("activity.sessions.0.lengthColumns", []string{}).
		AssertProp("activity.sessions.0.lapLengths.0", []string{}).
		AssertProp("activity.sessions.0.route.points.0", []float64{41.90952, -25.14571}).
		AssertProp("activity.sessions.0.route.points.2", []float64{41.90953, -25.14573}).
		AssertPropMissing("activity.sessions.0.route.points.3").
		AssertProp("activity.sessions.0.route.time", []float64{0, 10, 20}).
		AssertProp("activity.sessions.0.route.gradients.0.key", "speed").
		AssertProp("activity.sessions.0.route.gradients.1.key", "heartRate").
		AssertProp("activity.sessions.0.route.gradients.2.key", "elevation").
		AssertProp("activity.sessions.0.route.gradients.3.key", "cadence").
		AssertProp("activity.sessions.0.route.gradients.4.key", "power").
		AssertProp("activity.sessions.0.route.gradients.5.key", "temperature").
		AssertPropMissing("activity.sessions.0.route.gradients.6").
		AssertProp("activity.sessions.0.route.gradients.0.values.0", 10.8).
		AssertProp("activity.sessions.0.series.time.0", 0.0).
		AssertProp("activity.sessions.0.series.distance.0", 0.1).
		AssertProp("activity.sessions.0.series.channels.0.key", "speed").
		AssertProp("activity.sessions.0.series.channels.1.key", "heartRate").
		AssertProp("activity.sessions.0.series.channels.2.key", "elevation").
		AssertProp("activity.sessions.0.series.channels.3.key", "cadence").
		AssertProp("activity.sessions.0.series.channels.4.key", "power").
		AssertProp("activity.sessions.0.series.channels.5.key", "temperature").
		AssertProp("activity.sessions.0.series.channels.5.values", []float64{20, 21, 22}).
		AssertPropMissing("activity.sessions.0.series.channels.6").
		AssertProp("activity.sessions.0.series.channels.0.values.0", 10.8).
		AssertProp("activity.sessions.0.series.channels.0.avg", 10.6).
		AssertProp("activity.sessions.0.series.channels.0.max", 16.6).
		AssertProp("activity.sessions.0.series.channels.1.avg", 140.0).
		AssertProp("activity.sessions.0.series.channels.1.max", 175.0).
		AssertProp("activity.sessions.0.series.channels.2.avg", 122.0).
		AssertProp("activity.sessions.0.series.channels.2.max", 124.0).
		AssertProp("activity.sessions.0.series.channels.3.avg", 85.0).
		AssertProp("activity.sessions.0.series.channels.3.max", 95.0).
		AssertProp("activity.sessions.0.series.channels.4.avg", 200.0).
		AssertProp("activity.sessions.0.series.channels.4.max", 380.0).
		AssertProp("activity.sessions.0.swim.lengths", []string{}).
		AssertProp("activity.sessions.0.swim.intervals", []string{}).
		AssertProp("activity.sessions.0.swim.strokes", []string{}).
		AssertPropMissing("activity.sessions.0.laps.1")

	client.Get("/activities/swim").
		AssertOK().
		AssertInertia("Activities/Show").
		AssertProp("activity.sessions.0.sport", "swimming").
		AssertProp("activity.sessions.0.metrics.2.value", "1250 m").
		AssertProp("activity.sessions.0.metrics.3.value", "1:40 /100m").
		AssertProp("activity.sessions.0.metrics.4.value", "51").
		AssertProp("activity.sessions.0.metrics.5.value", "25 m").
		AssertProp("activity.sessions.0.lapColumns.4.key", "swolf").
		AssertProp("activity.sessions.0.laps.0.2", "600 m").
		AssertProp("activity.sessions.0.laps.0.4", "51").
		AssertProp("activity.sessions.0.laps.1.4", "-").
		AssertProp("activity.sessions.0.laps.2.4", "50").
		AssertProp("activity.sessions.0.laps.3.4", "50").
		AssertPropMissing("activity.sessions.0.laps.4").
		AssertProp("activity.sessions.0.lapIntervals", []map[string]float64{
			{"start": 0, "end": 600},
			{"start": 600, "end": 660},
			{"start": 660, "end": 900},
			{"start": 1200, "end": 1800},
		}).
		AssertProp("activity.sessions.0.lengthColumns.0.key", "stroke").
		AssertProp("activity.sessions.0.lapLengths.0.0.0", "freestyle").
		AssertProp("activity.sessions.0.lapLengths.0.2.0", "Rest").
		AssertProp("activity.sessions.0.lapLengths.0.3.0", "drill").
		AssertProp("activity.sessions.0.lapLengths.1", []string{}).
		AssertPropMissing("activity.sessions.0.lapLengths.0.4").
		AssertProp("activity.sessions.0.route.points", []string{}).
		AssertProp("activity.sessions.0.route.time", []float64{}).
		AssertProp("activity.sessions.0.route.gradients", []string{}).
		AssertProp("activity.sessions.0.series.time", []string{}).
		AssertProp("activity.sessions.0.series.distance", []string{}).
		AssertProp("activity.sessions.0.series.channels", []string{}).
		AssertProp("activity.sessions.0.swim.lengths.0.index", 1).
		AssertProp("activity.sessions.0.swim.lengths.0.lap", 1).
		AssertProp("activity.sessions.0.swim.lengths.0.start", 0.0).
		AssertProp("activity.sessions.0.swim.lengths.0.duration", 40.0).
		AssertProp("activity.sessions.0.swim.lengths.0.pace", 111.1).
		AssertProp("activity.sessions.0.swim.lengths.0.strokes", 11).
		AssertProp("activity.sessions.0.swim.lengths.0.swolf", 51).
		AssertProp("activity.sessions.0.swim.lengths.0.stroke", "freestyle").
		AssertProp("activity.sessions.0.swim.lengths.2.stroke", "drill").
		AssertProp("activity.sessions.0.swim.lengths.4.swolf", 0).
		AssertProp("activity.sessions.0.swim.lengths.5.index", 6).
		AssertPropMissing("activity.sessions.0.swim.lengths.6").
		AssertProp("activity.sessions.0.swim.intervals.0.rest", false).
		AssertProp("activity.sessions.0.swim.intervals.0.stroke", "freestyle").
		AssertProp("activity.sessions.0.swim.intervals.0.duration", 87.0).
		AssertProp("activity.sessions.0.swim.intervals.1.rest", true).
		AssertProp("activity.sessions.0.swim.intervals.1.duration", 40.0).
		AssertProp("activity.sessions.0.swim.intervals.2.stroke", "drill").
		AssertProp("activity.sessions.0.swim.intervals.3.rest", true).
		AssertProp("activity.sessions.0.swim.intervals.3.duration", 440.0).
		AssertProp("activity.sessions.0.swim.intervals.4.stroke", "freestyle").
		AssertProp("activity.sessions.0.swim.intervals.5.rest", true).
		AssertProp("activity.sessions.0.swim.intervals.5.stroke", "").
		AssertProp("activity.sessions.0.swim.intervals.6.stroke", "freestyle").
		AssertPropMissing("activity.sessions.0.swim.intervals.7").
		AssertProp("activity.sessions.0.swim.heartRate", []string{}).
		AssertProp("activity.sessions.0.swim.strokes.0.stroke", "freestyle").
		AssertProp("activity.sessions.0.swim.strokes.0.lengths", 5).
		AssertProp("activity.sessions.0.swim.strokes.0.distance", 125.0).
		AssertProp("activity.sessions.0.swim.strokes.1.stroke", "drill").
		AssertProp("activity.sessions.0.swim.strokes.1.distance", 25.0).
		AssertPropMissing("activity.sessions.0.swim.strokes.2")

	client.Get("/activities/walk").
		AssertOK().
		AssertInertia("Activities/Show").
		AssertPropMissing("activity.fileMetadata")

	client.Get("/activities/no-lap").
		AssertOK().
		AssertInertia("Activities/Show").
		AssertProp("activity.sessions.0.lapIntervals", []any{})

	client.Get("/activities/missing").AssertNotFound()
	client.Get("/activities/..%2F.env").AssertNotFound()
	client.Get("/activities/%2E%2E").AssertNotFound()
}

func TestActivityShowRunningFITFields(t *testing.T) {
	const start = 1100000000
	dir := t.TempDir()
	data := encodeFITFile(14,
		fitDefRecord(0, false, 0, [][3]byte{{1, 2, 0x84}, {2, 2, 0x84}}, nil),
		fitDataRecord(0, fitU16(999), fitU16(42)),
		fitDefRecord(1, false, 18, [][3]byte{
			{2, 4, 0x86}, {5, 1, 0}, {6, 1, 0}, {7, 4, 0x86}, {20, 2, 0x84}, {21, 2, 0x84},
		}, nil),
		fitDataRecord(1, fitU32(start), []byte{1}, []byte{3}, fitU32(60000), fitU16(200), fitU16(300)),
		fitDataRecord(1, fitU32(start+60), []byte{1}, []byte{0xFF}, fitU32(60000), fitU16(0xFFFF), fitU16(0xFFFF)),
		fitDefRecord(2, false, 19, [][3]byte{{2, 4, 0x86}, {19, 2, 0x84}}, nil),
		fitDataRecord(2, fitU32(start), fitU16(0)),
		fitDataRecord(2, fitU32(start+60), fitU16(0xFFFF)),
		fitDefRecord(3, false, 20, [][3]byte{{253, 4, 0x86}, {7, 2, 0x84}, {13, 1, 1}}, nil),
		fitDataRecord(3, fitU32(start), fitU16(0), []byte{0}),
		fitDataRecord(3, fitU32(start+10), fitU16(0xFFFF), []byte{0x7F}),
		fitDataRecord(3, fitU32(start+20), fitU16(300), []byte{0xFA}),
		fitDataRecord(3, fitU32(start+60), fitU16(0xFFFF), []byte{0x7F}),
	)
	if err := os.WriteFile(filepath.Join(dir, "run.fit"), data, 0o644); err != nil {
		t.Fatal(err)
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/activities/run").
		AssertOK().
		AssertInertia("Activities/Show").
		AssertProp("activity.fileMetadata", map[string]any{"manufacturer": "manufacturer_999", "productId": 42}).
		AssertProp("activity.sessions.0.sport", "running").
		AssertProp("activity.sessions.0.subSport", "trail").
		AssertProp("activity.sessions.0.metrics.1.value", "200 W").
		AssertProp("activity.sessions.0.metrics.2.value", "300 W").
		AssertProp("activity.sessions.0.metrics.3.value", "-3.0 °C").
		AssertProp("activity.sessions.0.lapColumns.5.key", "power").
		AssertProp("activity.sessions.0.laps.0.5", "0 W").
		AssertProp("activity.sessions.0.series.channels.0.key", "power").
		AssertProp("activity.sessions.0.series.channels.0.values", []any{0, nil, 300}).
		AssertProp("activity.sessions.0.series.channels.1.key", "temperature").
		AssertProp("activity.sessions.0.series.channels.1.values", []any{0, nil, -6}).
		AssertProp("activity.sessions.0.route.points", []string{}).
		AssertProp("activity.sessions.1.subSport", "").
		AssertPropMissing("activity.sessions.1.metrics.1").
		AssertProp("activity.sessions.1.lapColumns.5.key", "avgHeartRate").
		AssertPropMissing("activity.sessions.1.lapColumns.7").
		AssertProp("activity.sessions.1.series.channels", []string{})
}

func TestActivitiesIndexEmptyDir(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": t.TempDir()}))
	client.Get("/activities").
		AssertOK().
		AssertInertia("Activities/Index").
		AssertProp("activities", []string{}).
		AssertProp("skipped", []string{})
}
