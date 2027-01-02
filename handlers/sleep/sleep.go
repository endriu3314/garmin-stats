package sleep

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/support/sleep"
)

type night struct {
	Date             string   `json:"date"`
	File             string   `json:"file"`
	Variant          string   `json:"variant"`
	Score            *int     `json:"score"`
	RestingHeartRate *int     `json:"restingHeartRate"`
	BodyBattery      *int     `json:"bodyBattery"`
	PulseOx          *float64 `json:"pulseOx"`
	Respiration      *float64 `json:"respiration"`
	HRVStatus        string   `json:"hrvStatus"`
	Quality          string   `json:"quality"`
	Duration         string   `json:"duration"`
	DurationMinutes  *int     `json:"durationMinutes"`
	SleepNeed        string   `json:"sleepNeed"`
	SleepNeedMinutes *int     `json:"sleepNeedMinutes"`
	Bedtime          string   `json:"bedtime"`
	WakeTime         string   `json:"wakeTime"`
}

type skippedFile struct {
	File  string `json:"file"`
	Error string `json:"error"`
}

func Index(r *web.Request) *web.Response {
	records, failures, err := actions.ListSleep(r, services.From(r).SleepDir)
	if err != nil {
		return web.Fail(err)
	}
	slices.SortStableFunc(records, func(a, b actions.SleepRecord) int {
		return b.Entry.Date.Compare(a.Entry.Date)
	})

	rows := make([]night, 0, len(records))
	for _, rec := range records {
		e := rec.Entry
		dur := ""
		if e.DurationMinutes != nil {
			dur = sleep.FormatDuration(*e.DurationMinutes)
		}
		need := ""
		if e.SleepNeedMinutes != nil {
			need = sleep.FormatDuration(*e.SleepNeedMinutes)
		}
		rows = append(rows, night{
			Date:             e.Date.Format("2006-01-02"),
			File:             rec.File,
			Variant:          string(rec.Variant),
			Score:            e.Score,
			RestingHeartRate: e.RestingHeartRate,
			BodyBattery:      e.BodyBattery,
			PulseOx:          e.PulseOx,
			Respiration:      e.Respiration,
			HRVStatus:        e.HRVStatus,
			Quality:          e.Quality,
			Duration:         dur,
			DurationMinutes:  e.DurationMinutes,
			SleepNeed:        need,
			SleepNeedMinutes: e.SleepNeedMinutes,
			Bedtime:          e.Bedtime,
			WakeTime:         e.WakeTime,
		})
	}

	skipped := make([]skippedFile, 0, len(failures))
	for _, f := range failures {
		skipped = append(skipped, skippedFile{File: f.File, Error: f.Err.Error()})
	}

	return inertia.Render("Sleep/Index", inertia.Props{"nights": rows, "skipped": skipped})
}
