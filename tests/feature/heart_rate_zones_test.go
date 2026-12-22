package feature_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/support/fit"
	"app/support/sports"
	"app/tests"
)

var zoneBoundaries = []uint8{99, 119, 139, 158, 178, 198}

func zoneSessionFixture(sport uint8, start uint32) []byte {
	return encodeFITFile(14,
		fitDefRecord(0, false, 18, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0},
			{7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86}, {11, 2, 0x84},
			{16, 1, 2}, {17, 1, 2},
		}, nil),
		fitDataRecord(0,
			fitU32(start+100), fitU32(start), []byte{sport},
			fitU32(100000), fitU32(100000), fitU32(5000), fitU16(400),
			[]byte{140}, []byte{170}),
		fitDefRecord(1, false, 216, [][3]byte{
			{253, 4, 0x86}, {0, 1, 0}, {1, 2, 0x84}, {2, 28, 0x86}, {6, 6, 2},
		}, nil),
		fitDataRecord(1,
			fitU32(start+100), []byte{18}, fitU16(0),
			fitU32(10000), fitU32(20000), fitU32(30000), fitU32(25000), fitU32(15000), fitU32(0), fitU32(0),
			[]byte{99}, []byte{119}, []byte{139}, []byte{158}, []byte{178}, []byte{198}),
		fitDataRecord(1,
			fitU32(start+100), []byte{19}, fitU16(0),
			fitU32(5000), fitU32(5000), fitU32(0), fitU32(0), fitU32(0), fitU32(0), fitU32(0),
			[]byte{99}, []byte{119}, []byte{139}, []byte{158}, []byte{178}, []byte{198}),
	)
}

func hrRecordsFixture(sport uint8, start uint32, hrs []byte) []byte {
	records := [][]byte{
		fitDefRecord(0, false, 18, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0},
			{7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86}, {11, 2, 0x84},
			{16, 1, 2}, {17, 1, 2},
		}, nil),
		fitDataRecord(0,
			fitU32(start+uint32(len(hrs))), fitU32(start), []byte{sport},
			fitU32(uint32(len(hrs))*1000), fitU32(uint32(len(hrs))*1000), fitU32(5000), fitU16(400),
			[]byte{140}, []byte{170}),
		fitDefRecord(1, false, 20, [][3]byte{
			{253, 4, 0x86}, {3, 1, 2},
		}, nil),
	}
	for i, hr := range hrs {
		records = append(records, fitDataRecord(1, fitU32(start+uint32(i)), []byte{hr}))
	}
	return encodeFITFile(14, records...)
}

func TestTimeInZoneMessage(t *testing.T) {
	files := mustDecodeFIT(t, zoneSessionFixture(2, 1100000000))
	a := fit.NewActivity(files[0])

	if len(a.TimeInZones) != 2 {
		t.Fatalf("got %d time_in_zone messages", len(a.TimeInZones))
	}
	tz := a.TimeInZones[0]
	if tz.ReferenceMesg != 18 || tz.ReferenceIndex != 0 {
		t.Errorf("reference = %d/%d", tz.ReferenceMesg, tz.ReferenceIndex)
	}
	if !slices.Equal(tz.HeartRateZoneHighBoundary, zoneBoundaries) {
		t.Errorf("boundaries = %v", tz.HeartRateZoneHighBoundary)
	}
	want := []time.Duration{10, 20, 30, 25, 15, 0, 0}
	if len(tz.TimeInHeartRateZone) != len(want) {
		t.Fatalf("times = %v", tz.TimeInHeartRateZone)
	}
	for i, w := range want {
		if tz.TimeInHeartRateZone[i] != w*time.Second {
			t.Errorf("time[%d] = %v, want %v", i, tz.TimeInHeartRateZone[i], w*time.Second)
		}
	}
	if a.TimeInZones[1].ReferenceMesg != 19 {
		t.Errorf("lap-level reference = %d, want 19", a.TimeInZones[1].ReferenceMesg)
	}

	got, ok := a.SessionTimeInZone(0)
	if !ok {
		t.Fatal("SessionTimeInZone(0) not found")
	}
	if got.ReferenceMesg != 18 || got.TimeInHeartRateZone[0] != 10*time.Second {
		t.Errorf("SessionTimeInZone(0) = %+v", got)
	}
	if _, ok := a.SessionTimeInZone(1); ok {
		t.Error("SessionTimeInZone(1) should not match (only index 0 recorded, lap-level ignored)")
	}
}

func TestTimeInHeartRateZones(t *testing.T) {
	base := time.Unix(1700000000, 0).UTC()
	records := []fit.Record{
		{Timestamp: base, HeartRate: 90},
		{Timestamp: base.Add(time.Second), HeartRate: 90},
		{Timestamp: base.Add(2 * time.Second), HeartRate: 110},
		{Timestamp: base.Add(3 * time.Second), HeartRate: 0},
		{Timestamp: base.Add(20 * time.Second), HeartRate: 200},
		{Timestamp: base.Add(21 * time.Second), HeartRate: 210},
	}

	times := fit.TimeInHeartRateZones(records, zoneBoundaries)
	want := []time.Duration{2 * time.Second, time.Second, 0, 0, 0, 0, time.Second}
	if !slices.Equal(times, want) {
		t.Errorf("times = %v, want %v", times, want)
	}

	gaps := []fit.Record{
		{Timestamp: base, HeartRate: 150},
		{Timestamp: base.Add(30 * time.Second), HeartRate: 150},
		{Timestamp: base.Add(31 * time.Second), HeartRate: 150},
		{Timestamp: base.Add(20 * time.Second), HeartRate: 150},
	}
	times = fit.TimeInHeartRateZones(gaps, zoneBoundaries)
	want = []time.Duration{0, 0, 0, time.Second, 0, 0, 0}
	if !slices.Equal(times, want) {
		t.Errorf("times with gaps = %v, want %v", times, want)
	}
}

func TestHeartRateZones(t *testing.T) {
	base := time.Unix(1700000000, 0).UTC()

	t.Run("recorded", func(t *testing.T) {
		a := fit.Activity{
			Sessions: []fit.Session{{}},
			TimeInZones: []fit.TimeInZone{{
				ReferenceMesg:             18,
				HeartRateZoneHighBoundary: zoneBoundaries,
				TimeInHeartRateZone: []time.Duration{
					10 * time.Second, 20 * time.Second, 30 * time.Second,
					25 * time.Second, 10 * time.Second, 0, 5 * time.Second,
				},
			}},
		}

		zones, recorded := sports.HeartRateZones(a, 0, nil)
		if !recorded {
			t.Error("expected recorded source")
		}
		if len(zones) != 6 {
			t.Fatalf("got %d zones", len(zones))
		}
		if zones[0].Low != 0 || zones[0].High != 99 {
			t.Errorf("zone 0 range = %d-%d", zones[0].Low, zones[0].High)
		}
		if zones[4].Low != 158 || zones[4].High != 178 || zones[4].Time != 10*time.Second {
			t.Errorf("zone 4 = %+v", zones[4])
		}
		if zones[5].Time != 5*time.Second || zones[5].Percent != 5 {
			t.Errorf("zone 5 = %+v, want above-max slot folded in", zones[5])
		}
		if zones[2].Percent != 30 {
			t.Errorf("zone 2 percent = %v, want 30", zones[2].Percent)
		}
	})

	t.Run("fallback", func(t *testing.T) {
		a := fit.Activity{
			Sessions: []fit.Session{{Summary: fit.Summary{StartTime: base, ElapsedTime: time.Minute}}},
			Records: []fit.Record{
				{Timestamp: base, HeartRate: 90},
				{Timestamp: base.Add(time.Second), HeartRate: 200},
				{Timestamp: base.Add(2 * time.Second), HeartRate: 200},
				{Timestamp: base.Add(90 * time.Second), HeartRate: 200},
			},
		}

		zones, recorded := sports.HeartRateZones(a, 0, zoneBoundaries)
		if recorded {
			t.Error("expected computed source")
		}
		if len(zones) != 6 {
			t.Fatalf("got %d zones", len(zones))
		}
		if zones[0].Time != time.Second || zones[5].Time != time.Second {
			t.Errorf("zone times = %v / %v, want 1s/1s", zones[0].Time, zones[5].Time)
		}
		if zones[0].Percent != 50 {
			t.Errorf("zone 0 percent = %v, want 50", zones[0].Percent)
		}
	})

	t.Run("no zones", func(t *testing.T) {
		a := fit.Activity{
			Sessions: []fit.Session{{Summary: fit.Summary{StartTime: base, ElapsedTime: time.Minute}}},
		}
		if zones, _ := sports.HeartRateZones(a, 0, nil); zones != nil {
			t.Errorf("zones = %v, want nil", zones)
		}
		b := fit.Activity{
			Sessions: []fit.Session{{Summary: fit.Summary{StartTime: base, ElapsedTime: time.Minute}}},
			Records:  []fit.Record{{Timestamp: base, HeartRate: 90}},
		}
		if zones, _ := sports.HeartRateZones(b, 0, zoneBoundaries); zones != nil {
			t.Errorf("zones = %v, want nil (no measurable time)", zones)
		}
	})
}

func TestActivityShowHeartRateZones(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string][]byte{
		"garmin.fit": zoneSessionFixture(2, 1100000000),
		"plain.fit":  hrRecordsFixture(2, 1100100000, []byte{90, 110, 130, 150, 170, 190, 190}),
		"norecs.fit": sessionFixture(11, 1100200000, 1000, 5000),
		"nogps.fit":  hrRecordsFixture(2, 1100300000, nil),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))

	client.Get("/activities/garmin").
		AssertOK().
		AssertInertia("Activities/Show").
		AssertProp("activity.sessions.0.heartRateZones.0.zone", 0).
		AssertProp("activity.sessions.0.heartRateZones.0.range", "< 99 bpm").
		AssertProp("activity.sessions.0.heartRateZones.0.time", "10s").
		AssertProp("activity.sessions.0.heartRateZones.0.percent", 10).
		AssertProp("activity.sessions.0.heartRateZones.1.range", "99–119 bpm").
		AssertProp("activity.sessions.0.heartRateZones.1.time", "20s").
		AssertProp("activity.sessions.0.heartRateZones.2.percent", 30).
		AssertProp("activity.sessions.0.heartRateZones.4.percent", 15).
		AssertProp("activity.sessions.0.heartRateZones.5.range", "178–198 bpm").
		AssertProp("activity.sessions.0.heartRateZones.5.time", "0s").
		AssertProp("activity.sessions.0.heartRateZonesSource", "Recorded by device")

	client.Get("/activities/plain").
		AssertOK().
		AssertProp("activity.sessions.0.heartRateZones.0.zone", 0).
		AssertProp("activity.sessions.0.heartRateZones.0.range", "< 99 bpm").
		AssertProp("activity.sessions.0.heartRateZones.0.time", "1s").
		AssertProp("activity.sessions.0.heartRateZones.0.percent", 16.7).
		AssertProp("activity.sessions.0.heartRateZones.5.range", "178–198 bpm").
		AssertProp("activity.sessions.0.heartRateZones.5.time", "1s").
		AssertPropMissing("activity.sessions.0.heartRateZones.6").
		AssertProp("activity.sessions.0.heartRateZonesSource", "Calculated from heart-rate samples using zones from garmin")

	client.Get("/activities/norecs").
		AssertOK().
		AssertProp("activity.sessions.0.heartRateZones", []string{}).
		AssertProp("activity.sessions.0.heartRateZonesSource", "")

	client.Get("/activities/nogps").
		AssertOK().
		AssertProp("activity.sessions.0.heartRateZones", []string{}).
		AssertProp("activity.sessions.0.heartRateZonesSource", "")
}
