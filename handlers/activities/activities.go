package activities

import (
	"errors"
	"math"
	"net/http"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/support/fit"
)

type activity struct {
	ID           string  `json:"id"`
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

type summary struct {
	Start        string  `json:"start"`
	Duration     string  `json:"duration"`
	Elapsed      string  `json:"elapsed"`
	Distance     float64 `json:"distance"`
	Pace         string  `json:"pace"`
	AvgHeartRate int     `json:"avgHeartRate"`
	MaxHeartRate int     `json:"maxHeartRate"`
	AvgCadence   int     `json:"avgCadence"`
	MaxCadence   int     `json:"maxCadence"`
	Ascent       int     `json:"ascent"`
	Descent      int     `json:"descent"`
	Calories     int     `json:"calories"`
}

type session struct {
	Sport string `json:"sport"`
	summary
}

type detail struct {
	ID       string    `json:"id"`
	Sessions []session `json:"sessions"`
	Laps     []summary `json:"laps"`
}

func Index(r *web.Request) *web.Response {
	sessions, failures, err := actions.ListActivities(r, services.From(r).ActivitiesDir)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]activity, 0, len(sessions))
	for _, s := range sessions {
		rows = append(rows, activity{
			ID:           s.ID,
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

func Show(r *web.Request) *web.Response {
	id := r.PathValue("activity")
	a, err := actions.FindActivity(r, services.From(r).ActivitiesDir, id)
	if errors.Is(err, actions.ErrActivityNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	var sport fit.Sport
	if len(a.Sessions) > 0 {
		sport = a.Sessions[0].Sport
	}
	sessions := make([]session, 0, len(a.Sessions))
	for _, s := range a.Sessions {
		sessions = append(sessions, session{Sport: s.Sport.String(), summary: newSummary(s.Summary, s.Sport)})
	}
	laps := make([]summary, 0, len(a.Laps))
	for _, l := range a.Laps {
		laps = append(laps, newSummary(l.Summary, sport))
	}

	return inertia.Render("Activities/Show", inertia.Props{
		"activity": detail{
			ID:       id,
			Sessions: sessions,
			Laps:     laps,
		},
	})
}

func newSummary(s fit.Summary, sport fit.Sport) summary {
	return summary{
		Start:        s.StartTime.UTC().Format("2006-01-02 15:04"),
		Duration:     s.TimerTime.Round(time.Second).String(),
		Elapsed:      s.ElapsedTime.Round(time.Second).String(),
		Distance:     math.Round(s.Distance/10) / 100,
		Pace:         sport.Pace(s.AvgSpeed),
		AvgHeartRate: int(s.AvgHeartRate),
		MaxHeartRate: int(s.MaxHeartRate),
		AvgCadence:   int(s.AvgCadence),
		MaxCadence:   int(s.MaxCadence),
		Ascent:       int(s.TotalAscent),
		Descent:      int(s.TotalDescent),
		Calories:     int(s.Calories),
	}
}
