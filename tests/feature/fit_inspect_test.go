package feature_test

import (
	"testing"

	"app/tests"
)

func TestFitInspect(t *testing.T) {
	client := tests.New(t)

	client.Command("fit:inspect testdata/activity.fit").
		AssertSuccessful().
		AssertOutputContains("cycling").
		AssertOutputContains("10.50")

	client.Command("fit:inspect testdata/missing.fit").AssertFailed()
}
