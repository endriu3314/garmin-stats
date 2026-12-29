package activities

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/support/fit"
	"app/support/sports"
)

type activity struct {
	ID           string `json:"id"`
	File         string `json:"file"`
	Sport        string `json:"sport"`
	Start        string `json:"start"`
	Duration     string `json:"duration"`
	Distance     string `json:"distance"`
	Pace         string `json:"pace"`
	Swolf        string `json:"swolf"`
	AvgHeartRate int    `json:"avgHeartRate"`
	MaxHeartRate int    `json:"maxHeartRate"`
	Calories     int    `json:"calories"`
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
	Sport                string         `json:"sport"`
	Start                string         `json:"start"`
	Metrics              []sports.Value `json:"metrics"`
	HeartRateZones       []hrZone       `json:"heartRateZones"`
	HeartRateZonesSource string         `json:"heartRateZonesSource"`
	LapColumns           []lapColumn    `json:"lapColumns"`
	Laps                 [][]string     `json:"laps"`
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
			ID:           s.ID,
			File:         s.File,
			Sport:        s.Session.Sport.String(),
			Start:        s.Session.StartTime.UTC().Format("2006-01-02 15:04"),
			Duration:     s.Session.TimerTime.Round(time.Second).String(),
			Distance:     metricOr(d, seg, "distance", "-"),
			Pace:         metricOr(d, seg, "pace", "-"),
			Swolf:        metricOr(d, seg, "swolf", ""),
			AvgHeartRate: int(s.Session.AvgHeartRate),
			MaxHeartRate: int(s.Session.MaxHeartRate),
			Calories:     int(s.Session.Calories),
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

	sessions := make([]session, 0, len(a.Sessions))
	for i, s := range a.Sessions {
		seg := sports.SessionSegment(a, s)
		d := sports.For(s.Sport)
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
		sv.LapColumns = make([]lapColumn, 0, len(d.Laps))
		for _, m := range d.Laps {
			sv.LapColumns = append(sv.LapColumns, lapColumn{Key: m.Key, Label: m.Label})
		}
		lapSegs := sports.LapSegments(a, s)
		sv.Laps = make([][]string, 0, len(lapSegs))
		for _, ls := range lapSegs {
			row := make([]string, len(d.Laps))
			for i, m := range d.Laps {
				if v, ok := m.Value(ls); ok {
					row[i] = v
				} else {
					row[i] = "-"
				}
			}
			sv.Laps = append(sv.Laps, row)
		}
		sessions = append(sessions, sv)
	}

	return inertia.Render("Activities/Show", inertia.Props{
		"activity": detail{ID: id, Sessions: sessions},
	})
}
