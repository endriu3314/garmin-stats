package feature_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestTrendsIndex(t *testing.T) {
	dir := t.TempDir()
	const start = 1100000000
	for name, data := range map[string][]byte{
		"zones.fit":  zoneSessionFixture(2, start),
		"ride.fit":   trendsRecordsFixture(2, start+120, 10, 240),
		"sprint.fit": trendsRecordsFixture(2, start+1400, 11, 210),
		"run.fit":    trendsRecordsFixture(1, start+2700, 3, 0),
		"broken.fit": []byte("not a FIT file"),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/trends").
		AssertOK().
		AssertInertia("Trends/Index").
		AssertProp("activities.0.hrZoneSeconds", []int{10, 20, 30, 25, 15, 0}).
		AssertProp("activities.1.id", "ride").
		AssertProp("activities.1.sport", "cycling").
		AssertProp("activities.1.startedAt", "2024-11-08T11:35:20Z").
		AssertProp("activities.1.durationSeconds", 1201).
		AssertProp("activities.1.distanceMeters", 12000).
		AssertProp("activities.1.elevationMeters", 125).
		AssertProp("activities.1.hrZoneSeconds", []int{0, 0, 0, 1200, 0, 0}).
		AssertProp("activities.3.hrZoneSeconds.3", 1200).
		AssertPropMissing("activities.4").
		AssertProp("personalBests.0.key", "distance-1k").
		AssertProp("personalBests.0.activityId", "sprint").
		AssertProp("personalBests.2.key", "distance-10k").
		AssertProp("personalBests.3.key", "power-20m").
		AssertProp("personalBests.3.activityId", "ride").
		AssertProp("personalBests.3.value", "240 W").
		AssertProp("personalBests.3.rawValue", 240).
		AssertProp("personalBests.5.key", "distance-1k").
		AssertProp("personalBests.5.sport", "running").
		AssertPropMissing("personalBests.6").
		AssertProp("skipped.0.file", "broken.fit").
		AssertPropMissing("skipped.1")
}

func TestTrendsIndexSwimmingBests(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "swim.fit"), swimFixture(), 0o644); err != nil {
		t.Fatal(err)
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/trends").
		AssertOK().
		AssertProp("personalBests.0.key", "swim-50m").
		AssertProp("personalBests.0.sport", "swimming").
		AssertProp("personalBests.0.value", "1:13.0").
		AssertPropMissing("personalBests.1")
}

func TestTrendsIndexEmptyDir(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": t.TempDir()}))
	client.Get("/trends").
		AssertOK().
		AssertInertia("Trends/Index").
		AssertProp("activities", []string{}).
		AssertProp("personalBests", []string{}).
		AssertProp("skipped", []string{})
}

func TestTrendsIndexMissingDir(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": filepath.Join(t.TempDir(), "missing")}))
	client.Get("/trends").AssertStatus(http.StatusInternalServerError)
}

func trendsRecordsFixture(sport byte, start, metersPerSecond uint32, power uint16) []byte {
	const duration = 1201
	records := [][]byte{
		fitDefRecord(0, false, 18, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0},
			{7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86}, {22, 2, 0x84},
		}, nil),
		fitDataRecord(0,
			fitU32(start+duration), fitU32(start), []byte{sport}, fitU32(duration*1000), fitU32(duration*1000),
			fitU32((duration-1)*metersPerSecond*100), fitU16(125)),
		fitDefRecord(1, false, 20, [][3]byte{
			{253, 4, 0x86}, {5, 4, 0x86}, {3, 1, 2}, {7, 2, 0x84},
		}, nil),
	}
	for second := uint32(0); second < duration; second += 5 {
		records = append(records, fitDataRecord(1, fitU32(start+second), fitU32(second*metersPerSecond*100), []byte{150}, fitU16(power)))
	}
	return encodeFITFile(14, records...)
}
