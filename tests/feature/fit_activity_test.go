package feature_test

import (
	"bytes"
	"flag"
	"os"
	"testing"
	"time"

	"app/support/fit"
)

var update = flag.Bool("update", false, "rewrite golden test fixture")

func TestNewActivity(t *testing.T) {
	files := mustDecodeFIT(t, encodeFITFile(14,
		fitDefRecord(0, false, 0, [][3]byte{
			{0, 1, 0}, {1, 2, 0x84}, {2, 2, 0x84}, {3, 4, 0x8C}, {4, 4, 0x86}, {8, 11, 7},
		}, nil),
		fitDataRecord(0, []byte{4}, fitU16(1), fitU16(1036), fitU32(12345678), fitU32(1100000000), fitStr("Test Watch", 11)),
		fitDefRecord(1, false, 18, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0}, {7, 4, 0x86}, {9, 4, 0x86},
			{11, 2, 0x84}, {14, 2, 0x84}, {16, 1, 2}, {124, 4, 0x86},
		}, nil),
		fitDataRecord(1,
			fitU32(1100036000), fitU32(1100000000), []byte{2}, fitU32(3600000), fitU32(1050000),
			fitU16(650), fitU16(2900), []byte{140}, fitU32(2950)),
		fitDefRecord(2, false, 20, [][3]byte{
			{253, 4, 0x86}, {0, 4, 0x85}, {1, 4, 0x85}, {2, 2, 0x84}, {3, 1, 2},
			{5, 4, 0x86}, {6, 2, 0x84}, {7, 2, 0x84}, {13, 1, 1}, {73, 4, 0x86}, {78, 4, 0x86},
		}, nil),
		fitDataRecord(2,
			fitU32(1100000010), fitI32(500000000), fitI32(-300000000), fitU16(3100), []byte{130},
			fitU32(50000), fitU16(3000), fitU16(250), []byte{21}, fitU32(3050), fitU32(3025)),
	))

	a := fit.NewActivity(files[0])

	if a.FileID.Type != 4 || a.FileID.Manufacturer != 1 || a.FileID.Product != 1036 ||
		a.FileID.SerialNumber != 12345678 || a.FileID.ProductName != "Test Watch" {
		t.Errorf("file_id = %+v", a.FileID)
	}
	if !a.FileID.TimeCreated.Equal(time.Unix(631065600+1100000000, 0).UTC()) {
		t.Errorf("time_created = %v", a.FileID.TimeCreated)
	}

	if len(a.Sessions) != 1 {
		t.Fatalf("got %d sessions", len(a.Sessions))
	}
	s := a.Sessions[0]
	if s.Sport != fit.SportCycling {
		t.Errorf("sport = %q", s.Sport)
	}
	if s.ElapsedTime != time.Hour {
		t.Errorf("elapsed = %v", s.ElapsedTime)
	}
	if s.Distance != 10500 {
		t.Errorf("distance = %v, want 10500", s.Distance)
	}
	if s.AvgSpeed != 2.95 {
		t.Errorf("avg speed = %v, want 2.95 (enhanced preferred)", s.AvgSpeed)
	}
	if s.AvgHeartRate != 140 || s.Calories != 650 {
		t.Errorf("hr/calories = %d/%d", s.AvgHeartRate, s.Calories)
	}

	if len(a.Records) != 1 {
		t.Fatalf("got %d records", len(a.Records))
	}
	r := a.Records[0]
	if !r.HasPosition {
		t.Fatal("record has no position")
	}
	if want := 500000000.0 * 180 / (1 << 31); r.Latitude != want {
		t.Errorf("latitude = %v, want %v", r.Latitude, want)
	}
	if want := -300000000.0 * 180 / (1 << 31); r.Longitude != want {
		t.Errorf("longitude = %v, want %v", r.Longitude, want)
	}
	if r.Altitude != 105 {
		t.Errorf("altitude = %v, want 105 (enhanced 3025/5-500)", r.Altitude)
	}
	if r.Speed != 3.05 {
		t.Errorf("speed = %v, want 3.05 (enhanced preferred)", r.Speed)
	}
	if r.Distance != 500 || r.HeartRate != 130 || r.Power != 250 || r.Temperature != 21 {
		t.Errorf("record = %+v", r)
	}
}

func TestSportString(t *testing.T) {
	tests := []struct {
		sport fit.Sport
		want  string
	}{
		{fit.SportCycling, "cycling"},
		{fit.SportSwimming, "swimming"},
		{fit.SportWalking, "walking"},
		{fit.Sport(0), "sport_0"},
		{fit.Sport(200), "sport_200"},
	}
	for _, tt := range tests {
		if got := tt.sport.String(); got != tt.want {
			t.Errorf("Sport(%d).String() = %q, want %q", tt.sport, got, tt.want)
		}
	}
}

func goldenFile() []byte {
	return encodeFITFile(14,
		fitDefRecord(0, false, 0, [][3]byte{
			{0, 1, 0}, {1, 2, 0x84}, {2, 2, 0x84}, {3, 4, 0x8C}, {4, 4, 0x86}, {8, 11, 7},
		}, nil),
		fitDataRecord(0, []byte{4}, fitU16(1), fitU16(1036), fitU32(12345678), fitU32(1100000000), fitStr("Test Watch", 11)),
		fitDefRecord(1, false, 18, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0}, {6, 1, 0},
			{7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86}, {11, 2, 0x84},
			{14, 2, 0x84}, {15, 2, 0x84}, {16, 1, 2}, {17, 1, 2},
			{18, 1, 2}, {19, 1, 2}, {20, 2, 0x84}, {21, 2, 0x84},
			{22, 2, 0x84}, {23, 2, 0x84}, {124, 4, 0x86}, {125, 4, 0x86},
		}, nil),
		fitDataRecord(1,
			fitU32(1100036000), fitU32(1100000000), []byte{2}, []byte{0},
			fitU32(3600000), fitU32(3500000), fitU32(1050000), fitU16(650),
			fitU16(2900), fitU16(4500), []byte{140}, []byte{175},
			[]byte{85}, []byte{95}, fitU16(200), fitU16(380),
			fitU16(120), fitU16(118), fitU32(2950), fitU32(4600)),
		fitDefRecord(2, false, 19, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86},
			{11, 2, 0x84}, {13, 2, 0x84}, {14, 2, 0x84}, {15, 1, 2}, {16, 1, 2},
			{17, 1, 2}, {18, 1, 2}, {19, 2, 0x84}, {20, 2, 0x84}, {21, 2, 0x84}, {22, 2, 0x84},
		}, nil),
		fitDataRecord(2,
			fitU32(1100036000), fitU32(1100000000), fitU32(3600000), fitU32(3500000), fitU32(1050000),
			fitU16(650), fitU16(2900), fitU16(4500), []byte{140}, []byte{175},
			[]byte{85}, []byte{95}, fitU16(200), fitU16(380), fitU16(120), fitU16(118)),
		fitDefRecord(3, false, 20, [][3]byte{
			{253, 4, 0x86}, {0, 4, 0x85}, {1, 4, 0x85}, {2, 2, 0x84}, {3, 1, 2},
			{4, 1, 2}, {5, 4, 0x86}, {6, 2, 0x84}, {7, 2, 0x84}, {13, 1, 1},
			{73, 4, 0x86}, {78, 4, 0x86},
		}, nil),
		fitDataRecord(3,
			fitU32(1100000000), fitI32(500000000), fitI32(-300000000), fitU16(3100), []byte{130},
			[]byte{80}, fitU32(10000), fitU16(3000), fitU16(250), []byte{20}, fitU32(3000), fitU32(3100)),
		fitDataRecord(3,
			fitU32(1100000010), fitI32(500000100), fitI32(-300000100), fitU16(3110), []byte{131},
			[]byte{81}, fitU32(20000), fitU16(3100), fitU16(255), []byte{21}, fitU32(3100), fitU32(3110)),
		fitDataRecord(3,
			fitU32(1100000020), fitI32(500000200), fitI32(-300000200), fitU16(3120), []byte{132},
			[]byte{82}, fitU32(30000), fitU16(3200), fitU16(260), []byte{22}, fitU32(3200), fitU32(3120)),
	)
}

func TestGoldenActivityFile(t *testing.T) {
	path := "testdata/activity.fit"
	want := goldenFile()
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden file (run with -update to create it): %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("golden file does not match encoder output (run with -update to rewrite it)")
	}

	files := mustDecodeFIT(t, got)
	if len(files) != 1 {
		t.Fatalf("got %d files", len(files))
	}
	a := fit.NewActivity(files[0])
	if len(a.Sessions) != 1 || len(a.Laps) != 1 || len(a.Records) != 3 {
		t.Errorf("activity = %d sessions, %d laps, %d records", len(a.Sessions), len(a.Laps), len(a.Records))
	}
}
