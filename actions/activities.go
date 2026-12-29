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

func PowerZoneBoundaries(ctx context.Context, dir, excludeID string) ([]uint16, string) {
	sessions, _, err := ListActivities(ctx, dir)
	if err != nil {
		return nil, ""
	}
	for _, s := range slices.Backward(sessions) {
		if s.ID == excludeID || s.Session.Sport != fit.SportCycling {
			continue
		}
		if bounds := s.Activity.SessionPowerZones(s.Index).PowerZoneHighBoundary; len(bounds) > 0 {
			return bounds, s.ID
		}
	}
	return nil, ""
}

func FindActivity(ctx context.Context, dir, id string) (fit.Activity, error) {
	path, err := activityPath(dir, id)
	if err != nil {
		return fit.Activity{}, err
	}
	return decodeActivity(path)
}

func FindActivityFiles(dir, id string) ([]fit.File, error) {
	path, err := activityPath(dir, id)
	if err != nil {
		return nil, err
	}
	return decodeActivityFiles(path)
}

func activityPath(dir, id string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("%s: %w", dir, err)
	}
	for _, e := range entries {
		name := e.Name()
		ext := filepath.Ext(name)
		if !e.Type().IsRegular() || !strings.EqualFold(ext, ".fit") {
			continue
		}
		if strings.TrimSuffix(name, ext) == id {
			return filepath.Join(dir, name), nil
		}
	}
	return "", ErrActivityNotFound
}

func decodeActivityFiles(path string) ([]fit.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return fit.Decode(f)
}

func decodeActivity(path string) (fit.Activity, error) {
	files, err := decodeActivityFiles(path)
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
		for j := range part.TimeInZones {
			if part.TimeInZones[j].ReferenceMesg == 18 {
				part.TimeInZones[j].ReferenceIndex += uint16(len(a.Sessions) - len(part.Sessions))
			}
		}
		a.TimeInZones = append(a.TimeInZones, part.TimeInZones...)
	}
	return a, nil
}
