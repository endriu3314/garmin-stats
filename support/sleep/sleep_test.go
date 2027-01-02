package sleep_test

import (
	"errors"
	"strings"
	"testing"

	"app/support/sleep"
)

func TestDecode4WeeksAnd7Days(t *testing.T) {
	csv4Weeks := "\uFEFFSleep Score 4 Weeks,Score,Resting Heart Rate,Body Battery,Pulse Ox,Respiration,HRV Status,Quality,Duration,Sleep Need,Bedtime,Wake Time\n" +
		"2026-12-20,85,48,+45,96%,13.5,Balanced,Good,7h 45m,8h 0min,11:30 PM,7:15 AM\n" +
		"2026-12-19,--,--,--,--,--,--,--,--,--,--,--\n"

	report, err := sleep.Decode(strings.NewReader(csv4Weeks))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.Variant != sleep.Variant4Weeks {
		t.Fatalf("got variant %q, want %q", report.Variant, sleep.Variant4Weeks)
	}
	if len(report.Entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(report.Entries))
	}

	// Entries are sorted chronologically ascending.
	missing := report.Entries[0]
	if got := missing.Date.Format("2006-01-02"); got != "2026-12-19" {
		t.Fatalf("got date %q, want 2026-12-19", got)
	}
	if missing.Score != nil || missing.RestingHeartRate != nil || missing.BodyBattery != nil ||
		missing.PulseOx != nil || missing.Respiration != nil || missing.DurationMinutes != nil ||
		missing.SleepNeedMinutes != nil || missing.HRVStatus != "" || missing.Quality != "" ||
		missing.Bedtime != "" || missing.WakeTime != "" {
		t.Fatalf("expected all missing fields to be nil/empty, got %+v", missing)
	}
	if missing.NonEmptyFields() != 0 {
		t.Fatalf("got %d non-empty fields, want 0", missing.NonEmptyFields())
	}

	full := report.Entries[1]
	if got := full.Date.Format("2006-01-02"); got != "2026-12-20" {
		t.Fatalf("got date %q, want 2026-12-20", got)
	}
	if full.Score == nil || *full.Score != 85 {
		t.Fatalf("got score %v, want 85", full.Score)
	}
	if full.RestingHeartRate == nil || *full.RestingHeartRate != 48 {
		t.Fatalf("got rhr %v, want 48", full.RestingHeartRate)
	}
	if full.BodyBattery == nil || *full.BodyBattery != 45 {
		t.Fatalf("got body battery %v, want 45", full.BodyBattery)
	}
	if full.PulseOx == nil || *full.PulseOx != 96 {
		t.Fatalf("got pulse ox %v, want 96", full.PulseOx)
	}
	if full.Respiration == nil || *full.Respiration != 13.5 {
		t.Fatalf("got respiration %v, want 13.5", full.Respiration)
	}
	if full.HRVStatus != "Balanced" {
		t.Fatalf("got HRVStatus %q, want Balanced", full.HRVStatus)
	}
	if full.Quality != "Good" {
		t.Fatalf("got Quality %q, want Good", full.Quality)
	}
	if full.DurationMinutes == nil || *full.DurationMinutes != 465 {
		t.Fatalf("got DurationMinutes %v, want 465", full.DurationMinutes)
	}
	if full.SleepNeedMinutes == nil || *full.SleepNeedMinutes != 480 {
		t.Fatalf("got SleepNeedMinutes %v, want 480", full.SleepNeedMinutes)
	}
	if full.Bedtime != "11:30 PM" || full.WakeTime != "7:15 AM" {
		t.Fatalf("got bedtime/wake %q/%q", full.Bedtime, full.WakeTime)
	}
	if full.NonEmptyFields() != 11 {
		t.Fatalf("got %d non-empty fields, want 11", full.NonEmptyFields())
	}

	csv7Days := "Sleep Score 7 Days,Score,Resting Heart Rate,Body Battery,Pulse Ox,Respiration,HRV Status,Quality,Duration,Sleep Need,Bedtime,Wake Time\n" +
		"2026-12-21,91,46 bpm,-3,97.5%,14 brpm,Balanced,Excellent,8:15,8h,23:00,07:15\n"
	report7, err := sleep.Decode(strings.NewReader(csv7Days))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report7.Variant != sleep.Variant7Days {
		t.Fatalf("got variant %q, want %q", report7.Variant, sleep.Variant7Days)
	}
	if len(report7.Entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(report7.Entries))
	}
	e := report7.Entries[0]
	if *e.BodyBattery != -3 || *e.RestingHeartRate != 46 || *e.PulseOx != 97.5 || *e.Respiration != 14 {
		t.Fatalf("unexpected parsed values: %+v", e)
	}
	if *e.DurationMinutes != 495 || *e.SleepNeedMinutes != 480 {
		t.Fatalf("unexpected durations: %v / %v", *e.DurationMinutes, *e.SleepNeedMinutes)
	}
}

func TestDecodeIgnores1YearAndDailyVariants(t *testing.T) {
	variants := []string{
		"Sleep Score 1 Year,Score,Duration\n2026-01,80,7h 30m\n",
		"Sleep Score 1 Day,Score,Duration\n2026-12-20,82,7h 45m\n",
		"Sleep Score,Score,Duration\n2026-12-20,82,7h 45m\n",
		"Sleep Score Daily,Score,Duration\n2026-12-20,82,7h 45m\n",
	}
	for _, input := range variants {
		_, err := sleep.Decode(strings.NewReader(input))
		if !errors.Is(err, sleep.ErrIgnoredVariant) {
			t.Fatalf("for %q: got err %v, want ErrIgnoredVariant", input, err)
		}
	}
}

func TestDecodeRejectsMalformedCSV(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"unknown header", "Steps,Goal\n10000,8000\n"},
		{"missing column", "Sleep Score 7 Days,Score,Quality\n2026-12-20,80,Good\n"},
		{"bad date", "Sleep Score 7 Days,Score,Resting Heart Rate,Body Battery,Pulse Ox,Respiration,HRV Status,Quality,Duration,Sleep Need,Bedtime,Wake Time\nnot-a-date,80,50,30,96%,14,Balanced,Good,7h 30m,8h,23:00,06:30\n"},
		{"bad duration", "Sleep Score 7 Days,Score,Resting Heart Rate,Body Battery,Pulse Ox,Respiration,HRV Status,Quality,Duration,Sleep Need,Bedtime,Wake Time\n2026-12-20,80,50,30,96%,14,Balanced,Good,forever,8h,23:00,06:30\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := sleep.Decode(strings.NewReader(tc.input))
			if err == nil || errors.Is(err, sleep.ErrIgnoredVariant) {
				t.Fatalf("expected parse error, got %v", err)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	if got := sleep.FormatDuration(465); got != "7h 45m" {
		t.Fatalf("got %q, want 7h 45m", got)
	}
	if got := sleep.FormatDuration(480); got != "8h 00m" {
		t.Fatalf("got %q, want 8h 00m", got)
	}
	if got := sleep.FormatDuration(45); got != "45m" {
		t.Fatalf("got %q, want 45m", got)
	}
}
