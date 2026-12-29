package activities

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"sync"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/support/fit"
	"app/support/sports"
)

type activity struct {
	ID              string  `json:"id"`
	File            string  `json:"file"`
	Sport           string  `json:"sport"`
	Start           string  `json:"start"`
	Duration        string  `json:"duration"`
	Distance        string  `json:"distance"`
	Pace            string  `json:"pace"`
	Swolf           string  `json:"swolf"`
	AvgHeartRate    int     `json:"avgHeartRate"`
	MaxHeartRate    int     `json:"maxHeartRate"`
	Calories        int     `json:"calories"`
	StartedAt       string  `json:"startedAt"`
	DurationSeconds int     `json:"durationSeconds"`
	DistanceMeters  float64 `json:"distanceMeters"`
}

type skippedFile struct {
	File  string `json:"file"`
	Error string `json:"error"`
}

type lapColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type hrZone struct {
	Zone    int     `json:"zone"`
	Range   string  `json:"range"`
	Time    string  `json:"time"`
	Percent float64 `json:"percent"`
}

type session struct {
	Sport                string                  `json:"sport"`
	Start                string                  `json:"start"`
	Metrics              []sports.Value          `json:"metrics"`
	HeartRateZones       []hrZone                `json:"heartRateZones"`
	HeartRateZonesSource string                  `json:"heartRateZonesSource"`
	LapColumns           []lapColumn             `json:"lapColumns"`
	Laps                 [][]string              `json:"laps"`
	LengthColumns        []lapColumn             `json:"lengthColumns"`
	LapLengths           [][][]string            `json:"lapLengths"`
	Route                sports.Route            `json:"route"`
	Swim                 sports.Swim             `json:"swim"`
	Series               sports.Series           `json:"series"`
	RunningDynamics      *sports.RunningDynamics `json:"runningDynamics,omitempty"`
	CyclingPower         *sports.CyclingPower    `json:"cyclingPower,omitempty"`
	OpenWater            *openWater              `json:"openWater,omitempty"`
}

type openWater struct {
	Metrics []sports.Value `json:"metrics"`
}

type detail struct {
	ID       string    `json:"id"`
	Sessions []session `json:"sessions"`
}

func Index(r *web.Request) *web.Response {
	sessions, failures, err := actions.ListActivities(r, services.From(r).ActivitiesDir)
	if err != nil {
		return web.Fail(err)
	}
	slices.SortStableFunc(sessions, func(a, b actions.ActivitySession) int {
		return b.Session.StartTime.Compare(a.Session.StartTime)
	})

	rows := make([]activity, 0, len(sessions))
	for _, s := range sessions {
		seg := sports.SessionSegment(s.Activity, s.Session)
		d := sports.For(s.Session.Sport)
		rows = append(rows, activity{
			ID:              s.ID,
			File:            s.File,
			Sport:           s.Session.Sport.String(),
			Start:           s.Session.StartTime.UTC().Format("2006-01-02 15:04"),
			Duration:        s.Session.TimerTime.Round(time.Second).String(),
			Distance:        metricOr(d, seg, "distance", "-"),
			Pace:            metricOr(d, seg, "pace", "-"),
			Swolf:           metricOr(d, seg, "swolf", ""),
			AvgHeartRate:    int(s.Session.AvgHeartRate),
			MaxHeartRate:    int(s.Session.MaxHeartRate),
			Calories:        int(s.Session.Calories),
			StartedAt:       s.Session.StartTime.UTC().Format(time.RFC3339),
			DurationSeconds: int(s.Session.TimerTime.Round(time.Second).Seconds()),
			DistanceMeters:  math.Round(s.Session.Distance),
		})
	}
	skipped := make([]skippedFile, 0, len(failures))
	for _, f := range failures {
		skipped = append(skipped, skippedFile{File: f.File, Error: f.Err.Error()})
	}

	return inertia.Render("Activities/Index", inertia.Props{"activities": rows, "skipped": skipped})
}

func zoneRange(z sports.HeartRateZone) string {
	if z.Zone == 0 {
		return fmt.Sprintf("< %d bpm", z.High)
	}
	return fmt.Sprintf("%d–%d bpm", z.Low, z.High)
}

func columns(metrics []sports.Metric) []lapColumn {
	cols := make([]lapColumn, 0, len(metrics))
	for _, m := range metrics {
		cols = append(cols, lapColumn{Key: m.Key, Label: m.Label})
	}
	return cols
}

func rows(metrics []sports.Metric, segs []sports.Segment) [][]string {
	out := make([][]string, 0, len(segs))
	for _, seg := range segs {
		row := make([]string, len(metrics))
		for i, m := range metrics {
			if v, ok := m.Value(seg); ok {
				row[i] = v
			} else {
				row[i] = "-"
			}
		}
		out = append(out, row)
	}
	return out
}

func metricOr(d sports.Definition, seg sports.Segment, key, missing string) string {
	m, ok := d.Lookup(key)
	if !ok {
		return missing
	}
	if v, ok := m.Value(seg); ok {
		return v
	}
	return "-"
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

	dir := services.From(r).ActivitiesDir
	fallbacks := map[fit.Sport][]uint8{}
	fallbackIDs := map[fit.Sport]string{}
	fallbackFor := func(sport fit.Sport) ([]uint8, string) {
		if _, ok := fallbacks[sport]; !ok {
			b, id := actions.HeartRateZoneBoundaries(r, dir, sport)
			fallbacks[sport], fallbackIDs[sport] = b, id
		}
		return fallbacks[sport], fallbackIDs[sport]
	}
	powerFallback := sync.OnceValues(func() ([]uint16, string) {
		return actions.PowerZoneBoundaries(r, dir, id)
	})

	sessions := make([]session, 0, len(a.Sessions))
	for i, s := range a.Sessions {
		seg := sports.SessionSegment(a, s)
		d := sports.ForSession(a, s)
		sv := session{
			Sport:   s.Sport.String(),
			Start:   s.StartTime.UTC().Format("2006-01-02 15:04"),
			Metrics: sports.Values(d.Summary, seg),
		}
		var fallback []uint8
		var fallbackID string
		if _, ok := a.SessionTimeInZone(i); !ok {
			fallback, fallbackID = fallbackFor(s.Sport)
		}
		zones, recorded := sports.HeartRateZones(a, i, fallback)
		sv.HeartRateZones = make([]hrZone, 0, len(zones))
		for _, z := range zones {
			sv.HeartRateZones = append(sv.HeartRateZones, hrZone{
				Zone:    z.Zone,
				Range:   zoneRange(z),
				Time:    z.Time.Round(time.Second).String(),
				Percent: math.Round(z.Percent*10) / 10,
			})
		}
		if len(zones) > 0 {
			if recorded {
				sv.HeartRateZonesSource = "Recorded by device"
			} else {
				sv.HeartRateZonesSource = fmt.Sprintf("Calculated from heart-rate samples using zones from %s", fallbackID)
			}
		}
		sv.LapColumns = columns(d.Laps)
		sv.LengthColumns = columns(d.Lengths)
		lapSegs := sports.LapSegments(a, s)
		sv.Laps = rows(d.Laps, lapSegs)
		sv.LapLengths = make([][][]string, len(lapSegs))
		for j, ls := range lapSegs {
			sv.LapLengths[j] = rows(d.Lengths, sports.LengthSegments(ls))
		}
		sv.Route = sports.BuildRoute(a, s)
		sv.Swim = sports.BuildSwim(a, s)
		sv.Series = sports.BuildSeries(a, s)
		sv.RunningDynamics = sports.BuildRunningDynamics(a, s)
		sv.CyclingPower = sports.BuildCyclingPower(a, i, powerFallback)
		if sports.IsOpenWater(a, s) {
			metrics := sports.OpenWaterMetrics(a, s)
			if len(metrics) > 0 || len(sv.Route.Points) > 1 || len(sv.Series.Channels) > 0 {
				sv.OpenWater = &openWater{Metrics: metrics}
			}
		}
		sessions = append(sessions, sv)
	}

	return inertia.Render("Activities/Show", inertia.Props{
		"activity": detail{ID: id, Sessions: sessions},
	})
}
