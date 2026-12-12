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
		AssertProp("activities.0.file", "activity.fit").
		AssertProp("activities.0.sport", "cycling").
		AssertProp("activities.0.pace", "10.6 km/h").
		AssertPropMissing("activities.1").
		AssertProp("skipped.0.file", "broken.fit")
}

func TestActivitiesIndexEmptyDir(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": t.TempDir()}))
	client.Get("/activities").
		AssertOK().
		AssertInertia("Activities/Index").
		AssertProp("activities", []string{}).
		AssertProp("skipped", []string{})
}
