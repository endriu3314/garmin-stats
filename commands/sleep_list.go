package commands

import (
	"context"
	"fmt"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/actions"
	"app/services"
	"app/support/sleep"
)

// ListSleep lists sleep entries decoded from Garmin CSV files in a folder.
type ListSleep struct{}

func (*ListSleep) Name() string { return "sleep:list" }
func (*ListSleep) Description() string {
	return "List sleep entries from CSV files in a folder in a table"
}

func (*ListSleep) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "DIR", Description: "Folder with sleep CSV files (defaults to sleep)"},
	}
}

func (*ListSleep) Run(ctx context.Context, c *console.Console) error {
	dir := services.From(ctx).SleepDir
	if len(c.Args) > 0 {
		dir = c.Args[0]
	}
	records, failures, err := actions.ListSleep(ctx, dir)
	if err != nil {
		return err
	}
	for _, f := range failures {
		c.Warnf("%s: %v", f.File, f.Err)
	}
	if len(records) == 0 && len(failures) == 0 {
		c.Warnf("No sleep CSV files in %s.", dir)
		return nil
	}

	rows := make([][]string, 0, len(records))
	for _, r := range records {
		e := r.Entry
		rows = append(rows, []string{
			e.Date.Format("2006-01-02"),
			formatOptInt(e.Score),
			orDash(e.Quality),
			formatOptDuration(e.DurationMinutes),
			formatOptDuration(e.SleepNeedMinutes),
			orDash(e.Bedtime),
			orDash(e.WakeTime),
			formatOptInt(e.RestingHeartRate),
			formatSignedInt(e.BodyBattery),
			formatOptPercent(e.PulseOx),
			formatOptFloat(e.Respiration),
			orDash(e.HRVStatus),
		})
	}

	c.Table(
		[]string{"Date", "Score", "Quality", "Duration", "Sleep Need", "Bedtime", "Wake Time", "RHR", "Body Battery", "Pulse Ox", "Respiration", "HRV Status"},
		rows,
	)
	c.Linef("%d nights", len(rows))

	return nil
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func formatOptInt(v *int) string {
	if v == nil {
		return "-"
	}
	return strconv.Itoa(*v)
}

func formatSignedInt(v *int) string {
	if v == nil {
		return "-"
	}
	if *v > 0 {
		return fmt.Sprintf("+%d", *v)
	}
	return strconv.Itoa(*v)
}

func formatOptFloat(v *float64) string {
	if v == nil {
		return "-"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

func formatOptPercent(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%s%%", strconv.FormatFloat(*v, 'f', -1, 64))
}

func formatOptDuration(v *int) string {
	if v == nil {
		return "-"
	}
	return sleep.FormatDuration(*v)
}
