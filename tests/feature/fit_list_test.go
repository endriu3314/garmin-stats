package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"app/tests"
)

func TestFitList(t *testing.T) {
	dir := t.TempDir()
	fixture, err := os.ReadFile("testdata/activity.fit")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"activity.fit": fixture,
		"swim.fit":     sessionFixture(5, 1100000000, 1000, 150000),
		"walk.fit":     sessionFixture(11, 1101000000, 1400, 800000),
		"other.fit":    sessionFixture(0, 1102000000, 0, 5000),
		"notes.txt":    []byte("not a fit file"),
		"broken.fit":   []byte("definitely not a fit file"),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	client := tests.New(t)
	client.CommandArgs([]string{"fit:list", dir}).
		AssertSuccessful().
		AssertOutputContains("activity.fit").
		AssertOutputContains("cycling").
		AssertOutputContains("10.6 km/h").
		AssertOutputContains("1500 m").
		AssertOutputContains("1:40 /100m").
		AssertOutputContains("11:54 /km").
		AssertOutputContains(" - ").
		AssertOutputContains("4 activities: 1 cycling, 1 swimming, 1 walking, 1 other").
		AssertOutputMissing("notes.txt").
		AssertErrorOutputContains("broken.fit")
}

func TestFitListEmptyDir(t *testing.T) {
	client := tests.New(t)
	client.CommandArgs([]string{"fit:list", t.TempDir()}).
		AssertSuccessful().
		AssertErrorOutputContains("No FIT files")
}
