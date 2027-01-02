package actions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"app/support/fit"
)

var ErrActivityNotFound = errors.New("activity not found")

type ActivitySession struct {
	ID       string
	File     string
	Activity fit.Activity
	Session  fit.Session
	Index    int
}

type ActivityFailure struct {
	File string
	Err  error
}

func ListActivities(ctx context.Context, dir string) ([]ActivitySession, []ActivityFailure, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", dir, err)
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".fit") {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)

	var sessions []ActivitySession
	var failures []ActivityFailure
	for _, name := range names {
		a, err := decodeActivity(filepath.Join(dir, name))
		if err != nil {
			failures = append(failures, ActivityFailure{File: name, Err: err})
			continue
		}
		for i, s := range a.Sessions {
			sessions = append(sessions, ActivitySession{
				ID:       strings.TrimSuffix(name, filepath.Ext(name)),
				File:     name,
				Activity: a,
				Session:  s,
				Index:    i,
			})
		}
	}

	slices.SortStableFunc(sessions, func(a, b ActivitySession) int {
		return a.Session.StartTime.Compare(b.Session.StartTime)
	})

	return sessions, failures, nil
}

func HeartRateZoneBoundaries(ctx context.Context, dir string, sport fit.Sport) ([]uint8, string) {
	sessions, _, err := ListActivities(ctx, dir)
	if err != nil {
		return nil, ""
	}
	return heartRateZoneBoundaries(sessions, sport)
}

func heartRateZoneBoundaries(sessions []ActivitySession, sport fit.Sport) ([]uint8, string) {
	var anyID string
	var anyBoundaries []uint8
	for i := len(sessions) - 1; i >= 0; i-- {
		s := sessions[i]
		t, ok := s.Activity.SessionTimeInZone(s.Index)
		if !ok {
			continue
		}
		if anyBoundaries == nil {
			anyID, anyBoundaries = s.ID, t.HeartRateZoneHighBoundary
		}
		if s.Session.Sport == sport {
			return t.HeartRateZoneHighBoundary, s.ID
		}
	}
	return anyBoundaries, anyID
}

func FindActivity(ctx context.Context, dir, id string) (fit.Activity, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fit.Activity{}, fmt.Errorf("%s: %w", dir, err)
	}
	for _, e := range entries {
		name := e.Name()
		ext := filepath.Ext(name)
		if !e.Type().IsRegular() || !strings.EqualFold(ext, ".fit") {
			continue
		}
		if strings.TrimSuffix(name, ext) == id {
			return decodeActivity(filepath.Join(dir, name))
		}
	}
	return fit.Activity{}, ErrActivityNotFound
}

func decodeActivity(path string) (fit.Activity, error) {
	f, err := os.Open(path)
	if err != nil {
		return fit.Activity{}, err
	}
	defer f.Close()

	files, err := fit.Decode(f)
	if err != nil {
		return fit.Activity{}, err
	}

	var a fit.Activity
	for i, file := range files {
		part := fit.NewActivity(file)
		if i == 0 {
			a.FileID = part.FileID
		}
		a.Sessions = append(a.Sessions, part.Sessions...)
		a.Laps = append(a.Laps, part.Laps...)
		a.Records = append(a.Records, part.Records...)
		a.Lengths = append(a.Lengths, part.Lengths...)
		a.TimeInZones = append(a.TimeInZones, part.TimeInZones...)
		a.TimerEvents = append(a.TimerEvents, part.TimerEvents...)
	}
	return a, nil
}
