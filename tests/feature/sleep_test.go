package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

const sleep4WeeksFixture = "Sleep Score 4 Weeks,Score,Resting Heart Rate,Body Battery,Pulse Ox,Respiration,HRV Status,Quality,Duration,Sleep Need,Bedtime,Wake Time\n" +
	"2026-12-20,82,49,+40,96%,13.5,Balanced,Good,7h 45m,8h 0m,11:30 PM,7:15 AM\n" +
	"2026-12-21,--,--,--,--,--,--,--,--,--,--,--\n"

const sleep7DaysFixture = "Sleep Score 7 Days,Score,Resting Heart Rate,Body Battery,Pulse Ox,Respiration,HRV Status,Quality,Duration,Sleep Need,Bedtime,Wake Time\n" +
	"2026-12-21,91,47,+55,97%,13,Balanced,Excellent,8h 15m,8h 0m,11:00 PM,7:15 AM\n" +
	"2026-12-22,68,52,-2,--,14.5,Unbalanced,Fair,6h 10m,8h 10m,12:30 AM,6:40 AM\n"

const sleep1YearFixture = "Sleep Score 1 Year,Score,Duration\n2026-01,80,7h 30m\n"
const sleepDailyFixture = "Sleep Score 1 Day,Score,Duration\n2026-12-22,68,6h 10m\n"

func TestSleepIndex(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"sleep-4-weeks.csv": sleep4WeeksFixture,
		"sleep-7-days.csv":  sleep7DaysFixture,
		"sleep-1-year.csv":  sleep1YearFixture,
		"sleep-daily.csv":   sleepDailyFixture,
		"broken.csv":        "Not,A,Sleep,File\n1,2,3,4\n",
		"notes.txt":         "ignore me",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	client := tests.New(t, laraveltest.Env(map[string]string{"SLEEP_DIR": dir}))
	client.Get("/sleep").
		AssertOK().
		AssertInertia("Sleep/Index").
		AssertProp("nights.0.date", "2026-12-22").
		AssertProp("nights.0.file", "sleep-7-days.csv").
		AssertProp("nights.0.variant", "7 days").
		AssertProp("nights.0.score", 68).
		AssertProp("nights.0.restingHeartRate", 52).
		AssertProp("nights.0.bodyBattery", -2).
		AssertProp("nights.0.pulseOx", nil).
		AssertProp("nights.0.respiration", 14.5).
		AssertProp("nights.0.hrvStatus", "Unbalanced").
		AssertProp("nights.0.quality", "Fair").
		AssertProp("nights.0.duration", "6h 10m").
		AssertProp("nights.0.durationMinutes", 370).
		AssertProp("nights.0.sleepNeed", "8h 10m").
		AssertProp("nights.0.bedtime", "12:30 AM").
		AssertProp("nights.0.wakeTime", "6:40 AM").
		// 2026-12-21 appeared in both files; the fuller 7-day record wins over the -- row.
		AssertProp("nights.1.date", "2026-12-21").
		AssertProp("nights.1.file", "sleep-7-days.csv").
		AssertProp("nights.1.score", 91).
		AssertProp("nights.1.quality", "Excellent").
		AssertProp("nights.2.date", "2026-12-20").
		AssertProp("nights.2.file", "sleep-4-weeks.csv").
		AssertProp("nights.2.variant", "4 weeks").
		AssertProp("nights.2.score", 82).
		AssertPropMissing("nights.3").
		// 1-year and daily variants are silently ignored; only broken.csv is skipped.
		AssertProp("skipped.0.file", "broken.csv").
		AssertPropMissing("skipped.1")
}

func TestSleepIndexEmptyDir(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SLEEP_DIR": t.TempDir()}))
	client.Get("/sleep").
		AssertOK().
		AssertInertia("Sleep/Index").
		AssertProp("nights", []string{}).
		AssertProp("skipped", []string{})
}

func TestSleepIndexMissingDir(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	client := tests.New(t, laraveltest.Env(map[string]string{"SLEEP_DIR": missing}))
	client.Get("/sleep").
		AssertOK().
		AssertInertia("Sleep/Index").
		AssertProp("nights", []string{}).
		AssertProp("skipped", []string{})
}

func TestSleepList(t *testing.T) {
	dir := t.TempDir()
	for name, data := range map[string]string{
		"sleep-4-weeks.csv": sleep4WeeksFixture,
		"sleep-7-days.csv":  sleep7DaysFixture,
		"sleep-1-year.csv":  sleep1YearFixture,
		"sleep-daily.csv":   sleepDailyFixture,
		"broken.csv":        "Not,A,Sleep,File\n1,2,3,4\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	client := tests.New(t)
	client.CommandArgs([]string{"sleep:list", dir}).
		AssertSuccessful().
		AssertOutputContains("2026-12-20").
		AssertOutputContains("2026-12-21").
		AssertOutputContains("2026-12-22").
		AssertOutputContains("Excellent").
		AssertOutputContains("7h 45m").
		AssertOutputContains("3 nights").
		AssertErrorOutputContains("broken.csv").
		AssertErrorOutputMissing("sleep-1-year.csv").
		AssertErrorOutputMissing("sleep-daily.csv")
}

func TestSleepListEmptyDir(t *testing.T) {
	client := tests.New(t)
	client.CommandArgs([]string{"sleep:list", t.TempDir()}).
		AssertSuccessful().
		AssertErrorOutputContains("No sleep CSV files")
}
