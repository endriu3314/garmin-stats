package actions

import (
	"context"
	"strings"
	"time"

	"app/support/fit"
	"app/support/sports"
)

type TrendActivity struct {
	ID              string  `json:"id"`
	Sport           string  `json:"sport"`
	StartedAt       string  `json:"startedAt"`
	DurationSeconds int     `json:"durationSeconds"`
	DistanceMeters  float64 `json:"distanceMeters"`
	ElevationMeters uint16  `json:"elevationMeters"`
	HRZoneSeconds   [6]int  `json:"hrZoneSeconds"`
}

type SkippedTrendFile struct {
	File  string `json:"file"`
	Error string `json:"error"`
}

type TrainingTrends struct {
	Activities    []TrendActivity
	PersonalBests []sports.PersonalBest
	Skipped       []SkippedTrendFile
}

func LoadTrends(ctx context.Context, dir string) (TrainingTrends, error) {
	sessions, failures, err := ListActivities(ctx, dir)
	if err != nil {
		return TrainingTrends{}, err
	}

	trends := TrainingTrends{
		Activities:    make([]TrendActivity, 0, len(sessions)),
		PersonalBests: make([]sports.PersonalBest, 0),
		Skipped:       make([]SkippedTrendFile, 0, len(failures)),
	}
	fallbacks := make(map[fit.Sport][]uint8)
	type bestKey struct{ sport, metric string }
	bestIndexes := make(map[bestKey]int)
	for _, s := range sessions {
		var fallback []uint8
		if _, recorded := s.Activity.SessionTimeInZone(s.Index); !recorded {
			if _, known := fallbacks[s.Session.Sport]; !known {
				fallbacks[s.Session.Sport], _ = heartRateZoneBoundaries(sessions, s.Session.Sport)
			}
			fallback = fallbacks[s.Session.Sport]
		}
		trends.Activities = append(trends.Activities, TrendActivity{
			ID:              s.ID,
			Sport:           s.Session.Sport.String(),
			StartedAt:       s.Session.StartTime.UTC().Format(time.RFC3339),
			DurationSeconds: int(s.Session.TimerTime.Round(time.Second).Seconds()),
			DistanceMeters:  s.Session.Distance,
			ElevationMeters: s.Session.TotalAscent,
			HRZoneSeconds:   sports.HeartRateZoneSeconds(s.Activity, s.Index, fallback),
		})
		for _, best := range sports.SessionBests(s.ID, s.Activity, s.Session) {
			key := bestKey{sport: best.Sport, metric: best.Key}
			index, exists := bestIndexes[key]
			if !exists {
				bestIndexes[key] = len(trends.PersonalBests)
				trends.PersonalBests = append(trends.PersonalBests, best)
				continue
			}
			previous := trends.PersonalBests[index]
			power := strings.HasPrefix(best.Key, "power-")
			if (power && best.RawValue > previous.RawValue) || (!power && best.RawValue < previous.RawValue) {
				trends.PersonalBests[index] = best
			}
		}
	}
	for _, failure := range failures {
		trends.Skipped = append(trends.Skipped, SkippedTrendFile{File: failure.File, Error: failure.Err.Error()})
	}
	return trends, nil
}
