package commands

import (
	"context"
	"fmt"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/actions"
	"app/services"
	"app/support/fit"
	"app/support/sports"
)

// ListFit lists FIT activities in a folder.
type ListFit struct{}

func (*ListFit) Name() string        { return "fit:list" }
func (*ListFit) Description() string { return "List FIT activities in a folder in a table" }

func (*ListFit) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "DIR", Description: "Folder with FIT files (defaults to activities)"},
	}
}

func (*ListFit) Run(ctx context.Context, c *console.Console) error {
	dir := services.From(ctx).ActivitiesDir
	if len(c.Args) > 0 {
		dir = c.Args[0]
	}
	sessions, failures, err := actions.ListActivities(ctx, dir)
	if err != nil {
		return err
	}
	for _, f := range failures {
		c.Warnf("%s: %v", f.File, f.Err)
	}
	if len(sessions) == 0 && len(failures) == 0 {
		c.Warnf("No FIT files in %s.", dir)
		return nil
	}

	rows := make([][]string, 0, len(sessions))
	counts := map[fit.Sport]int{}
	for _, r := range sessions {
		s := r.Session
		counts[s.Sport]++
		seg := sports.SessionSegment(r.Activity, s)
		d := sports.For(s.Sport)
		render := func(key string) string {
			if m, ok := d.Lookup(key); ok {
				if v, ok := m.Value(seg); ok {
					return v
				}
			}
			return "-"
		}
		rows = append(rows, []string{
			r.File,
			s.Sport.String(),
			s.StartTime.UTC().Format("2006-01-02 15:04"),
			s.TimerTime.Round(time.Second).String(),
			render("distance"),
			render("pace"),
			strconv.Itoa(int(s.AvgHeartRate)),
			strconv.Itoa(int(s.MaxHeartRate)),
			strconv.Itoa(int(s.Calories)),
		})
	}

	c.Table([]string{"File", "Sport", "Start", "Duration", "Distance", "Pace / Speed", "Avg HR", "Max HR", "Calories"}, rows)

	other := len(rows) - counts[fit.SportCycling] - counts[fit.SportSwimming] - counts[fit.SportWalking]
	suffix := ""
	if other > 0 {
		suffix = fmt.Sprintf(", %d other", other)
	}
	c.Linef("%d activities: %d cycling, %d swimming, %d walking%s",
		len(rows), counts[fit.SportCycling], counts[fit.SportSwimming], counts[fit.SportWalking], suffix)

	return nil
}
