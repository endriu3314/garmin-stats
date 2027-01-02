package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestActivitiesCompare(t *testing.T) {
	dir := t.TempDir()
	ride, err := os.ReadFile("testdata/activity.fit")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"ride.fit": ride, "swim.fit": swimFixture()} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/compare").
		AssertOK().
		AssertInertia("Activities/Compare").
		AssertProp("activities.0.id", "ride").
		AssertProp("activities.1.id", "swim").
		AssertProp("left", nil).
		AssertProp("right", nil)

	client.Get("/compare?a=ride&b=swim").
		AssertOK().
		AssertInertia("Activities/Compare").
		AssertProp("left.id", "ride").
		AssertProp("left.sessions.0.sport", "cycling").
		AssertProp("left.sessions.0.metrics.2.value", "10.50 km").
		AssertProp("left.sessions.0.laps.0.4", "85 rpm").
		AssertProp("left.sessions.0.series.channels.0.key", "speed").
		AssertProp("left.sessions.0.swim.lengths", []string{}).
		AssertProp("right.id", "swim").
		AssertProp("right.sessions.0.sport", "swimming").
		AssertProp("right.sessions.0.metrics.2.value", "1250 m").
		AssertProp("right.sessions.0.laps.0.4", "51").
		AssertProp("right.sessions.0.series.channels", []string{}).
		AssertProp("right.sessions.0.swim.lengths.0.swolf", 51)

	client.Get("/compare?a=ride").
		AssertOK().
		AssertInertia("Activities/Compare").
		AssertProp("left.id", "ride").
		AssertProp("right", nil)

	client.Get("/compare?b=swim").
		AssertOK().
		AssertInertia("Activities/Compare").
		AssertProp("left", nil).
		AssertProp("right.id", "swim")

	client.Get("/compare?a=missing&b=ride").AssertNotFound()
	client.Get("/compare?a=ride&b=..%2F.env").AssertNotFound()

	if err := os.WriteFile(filepath.Join(dir, "compare.fit"), ride, 0o644); err != nil {
		t.Fatal(err)
	}
	client.Get("/activities/compare").
		AssertOK().
		AssertInertia("Activities/Show").
		AssertProp("activity.id", "compare")
	client.Get("/compare?a=compare&b=swim").
		AssertOK().
		AssertInertia("Activities/Compare").
		AssertProp("left.id", "compare")
}

func TestActivitiesCompareIncludesMultisportLegs(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "multisport.fit"), multisportFixture(), 0o644); err != nil {
		t.Fatal(err)
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.Get("/compare?b=multisport").
		AssertOK().
		AssertInertia("Activities/Compare").
		AssertProp("right.sessions.0.sport", "swimming").
		AssertProp("right.sessions.1.sport", "cycling").
		AssertProp("right.sessions.0.laps.0.2", "250 m").
		AssertProp("right.sessions.1.laps.0.2", "15.00 km").
		AssertPropMissing("right.sessions.2")
}
