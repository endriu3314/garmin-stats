package activities

import (
	"math"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

type activity struct {
	File         string  `json:"file"`
	Sport        string  `json:"sport"`
	Start        string  `json:"start"`
	Duration     string  `json:"duration"`
	Distance     float64 `json:"distance"`
	Pace         string  `json:"pace"`
	AvgHeartRate int     `json:"avgHeartRate"`
	MaxHeartRate int     `json:"maxHeartRate"`
	Calories     int     `json:"calories"`
}

type skippedFile struct {
	File  string `json:"file"`
	Error string `json:"error"`
}

func Index(r *web.Request) *web.Response {
	sessions, failures, err := actions.ListActivities(r, services.From(r).ActivitiesDir)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]activity, 0, len(sessions))
	for _, s := range sessions {
		rows = append(rows, activity{
			File:         s.File,
			Sport:        s.Sport.String(),
			Start:        s.StartTime.UTC().Format("2006-01-02 15:04"),
			Duration:     s.TimerTime.Round(time.Second).String(),
			Distance:     math.Round(s.Distance/10) / 100,
			Pace:         s.Sport.Pace(s.AvgSpeed),
			AvgHeartRate: int(s.AvgHeartRate),
			MaxHeartRate: int(s.MaxHeartRate),
			Calories:     int(s.Calories),
		})
	}
	skipped := make([]skippedFile, 0, len(failures))
	for _, f := range failures {
		skipped = append(skipped, skippedFile{File: f.File, Error: f.Err.Error()})
	}

	return inertia.Render("Activities/Index", inertia.Props{"activities": rows, "skipped": skipped})
}
