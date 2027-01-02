package activities

import (
	"context"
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

type ActivityRow struct {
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

type lapInterval struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
}

type hrZone struct {
	Zone    int     `json:"zone"`
	Range   string  `json:"range"`
	Time    string  `json:"time"`
	Percent float64 `json:"percent"`
}

type session struct {
	Sport                string                           `json:"sport"`
	SubSport             string                           `json:"subSport"`
	Start                string                           `json:"start"`
	Metrics              []sports.Value                   `json:"metrics"`
	HeartRateZones       []hrZone                         `json:"heartRateZones"`
	HeartRateZonesSource string                           `json:"heartRateZonesSource"`
	LapColumns           []lapColumn                      `json:"lapColumns"`
	Laps                 [][]string                       `json:"laps"`
	LapIntervals         []lapInterval                    `json:"lapIntervals"`
	LapStats             []map[string]sports.ChannelStats `json:"lapStats"`
	LengthColumns        []lapColumn                      `json:"lengthColumns"`
	LapLengths           [][][]string                     `json:"lapLengths"`
	Route                sports.Route                     `json:"route"`
	Swim                 sports.Swim                      `json:"swim"`
	Series               sports.Series                    `json:"series"`

	ElapsedMetrics    []sports.Value                   `json:"elapsedMetrics"`
	ElapsedLaps       [][]string                       `json:"elapsedLaps"`
	ElapsedLapLengths [][][]string                     `json:"elapsedLapLengths"`
	ElapsedLapStats   []map[string]sports.ChannelStats `json:"elapsedLapStats"`
	Pauses            []pause                          `json:"pauses"`
	PausedTime        string                           `json:"pausedTime"` // empty when elapsed and timer time match
}

type pause struct {
	Start    float64 `json:"start"` // seconds from session start
	Duration float64 `json:"duration"`
}

type fileMetadata struct {
	Manufacturer string `json:"manufacturer,omitempty"`
	ProductName  string `json:"productName,omitempty"`
	ProductID    uint16 `json:"productId,omitzero"`
	SerialNumber uint32 `json:"serialNumber,omitzero"`
	CreatedAt    string `json:"createdAt,omitempty"`
	FileType     string `json:"fileType,omitempty"`
}

type Detail struct {
	ID           string        `json:"id"`
	Sessions     []session     `json:"sessions"`
	FileMetadata *fileMetadata `json:"fileMetadata,omitempty"`
}

func Index(r *web.Request) *web.Response {
	rows, failures, err := ListRows(r, services.From(r).ActivitiesDir)
	if err != nil {
		return web.Fail(err)
	}
	skipped := make([]skippedFile, 0, len(failures))
	for _, f := range failures {
		skipped = append(skipped, skippedFile{File: f.File, Error: f.Err.Error()})
	}

	return inertia.Render("Activities/Index", inertia.Props{"activities": rows, "skipped": skipped})
}

func ListRows(ctx context.Context, dir string) ([]ActivityRow, []actions.ActivityFailure, error) {
	sessions, failures, err := actions.ListActivities(ctx, dir)
	if err != nil {
		return nil, nil, err
	}
	slices.SortStableFunc(sessions, func(a, b actions.ActivitySession) int {
		return b.Session.StartTime.Compare(a.Session.StartTime)
	})

	rows := make([]ActivityRow, 0, len(sessions))
	for _, s := range sessions {
		seg := sports.SessionSegment(s.Activity, s.Session)
		d := sports.For(s.Session.Sport)
		rows = append(rows, ActivityRow{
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
	return rows, failures, nil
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
	detail, err := FindDetail(r, services.From(r).ActivitiesDir, r.PathValue("activity"))
	if errors.Is(err, actions.ErrActivityNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Activities/Show", inertia.Props{"activity": detail})
}

func FindDetail(ctx context.Context, dir, id string) (*Detail, error) {
	a, err := actions.FindActivity(ctx, dir, id)
	if err != nil {
		return nil, err
	}

	fallbacks := map[fit.Sport][]uint8{}
	fallbackIDs := map[fit.Sport]string{}
	fallbackFor := func(sport fit.Sport) ([]uint8, string) {
		if _, ok := fallbacks[sport]; !ok {
			b, id := actions.HeartRateZoneBoundaries(ctx, dir, sport)
			fallbacks[sport], fallbackIDs[sport] = b, id
		}
		return fallbacks[sport], fallbackIDs[sport]
	}

	sessions := make([]session, 0, len(a.Sessions))
	for i, s := range a.Sessions {
		seg := sports.SessionSegment(a, s)
		d := sports.For(s.Sport)
		sv := session{
			Sport:    s.Sport.String(),
			SubSport: s.SubSport.String(),
			Start:    s.StartTime.UTC().Format("2006-01-02 15:04"),
			Metrics:  sports.Values(d.Summary, seg),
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
		lapSegs := sports.LapSegments(a, s)
		if s.Sport == fit.SportRunning && !slices.ContainsFunc(lapSegs, func(l sports.Segment) bool { return l.HasAvgPower }) {
			d.Laps = slices.DeleteFunc(slices.Clone(d.Laps), func(m sports.Metric) bool { return m.Key == "power" })
		}
		sv.LapColumns = columns(d.Laps)
		sv.LengthColumns = columns(d.Lengths)
		sv.Laps = rows(d.Laps, lapSegs)
		sv.LapIntervals = make([]lapInterval, len(lapSegs))
		sv.LapLengths = make([][][]string, len(lapSegs))
		sv.LapStats = make([]map[string]sports.ChannelStats, len(lapSegs))
		sv.ElapsedLapStats = make([]map[string]sports.ChannelStats, len(lapSegs))
		sv.ElapsedLapLengths = make([][][]string, len(lapSegs))
		elapsedLapSegs := make([]sports.Segment, len(lapSegs))
		records := a.SessionRecords(s)
		pauses := a.SessionPauses(s)
		for j, ls := range lapSegs {
			start := ls.StartTime.Sub(s.StartTime).Seconds()
			sv.LapIntervals[j] = lapInterval{Start: math.Round(start), End: math.Round(start + ls.ElapsedTime.Seconds())}
			sv.LapStats[j], sv.ElapsedLapStats[j] = sports.LapStats(s.Sport, records, ls.Summary, pauses)
			elapsedLapSegs[j] = ls.Elapsed()
			lengthSegs := sports.LengthSegments(ls)
			sv.LapLengths[j] = rows(d.Lengths, lengthSegs)
			for k := range lengthSegs {
				lengthSegs[k] = lengthSegs[k].Elapsed()
			}
			sv.ElapsedLapLengths[j] = rows(d.Lengths, lengthSegs)
		}
		sv.ElapsedMetrics = sports.Values(d.Summary, seg.Elapsed())
		sv.ElapsedLaps = rows(d.Laps, elapsedLapSegs)
		sv.Pauses = make([]pause, 0, len(pauses))
		for _, p := range pauses {
			sv.Pauses = append(sv.Pauses, pause{Start: p.Start.Sub(s.StartTime).Seconds(), Duration: p.End.Sub(p.Start).Seconds()})
		}
		if paused := (s.ElapsedTime - s.TimerTime).Round(time.Second); s.TimerTime > 0 && paused > 0 {
			sv.PausedTime = paused.String()
		}
		sv.Route = sports.BuildRoute(a, s)
		sv.Swim = sports.BuildSwim(a, s)
		sv.Series = sports.BuildSeries(a, s)
		sessions = append(sessions, sv)
	}

	return &Detail{ID: id, Sessions: sessions, FileMetadata: metadata(a.FileID)}, nil
}

func metadata(id fit.FileID) *fileMetadata {
	m := fileMetadata{
		Manufacturer: fit.ManufacturerName(id.Manufacturer),
		ProductName:  id.ProductName,
		SerialNumber: id.SerialNumber,
		FileType:     fit.FileTypeName(id.Type),
	}
	if m.ProductName == "" {
		m.ProductID = id.Product
	}
	if !id.TimeCreated.IsZero() {
		m.CreatedAt = id.TimeCreated.UTC().Format(time.RFC3339)
	}
	if m == (fileMetadata{}) {
		return nil
	}
	return &m
}
