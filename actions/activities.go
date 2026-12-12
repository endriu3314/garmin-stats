package actions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"app/support/fit"
)

type ActivitySession struct {
	File string
	fit.Session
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
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			failures = append(failures, ActivityFailure{File: name, Err: err})
			continue
		}
		files, err := fit.Decode(f)
		f.Close()
		if err != nil {
			failures = append(failures, ActivityFailure{File: name, Err: err})
			continue
		}
		for _, file := range files {
			for _, s := range fit.NewActivity(file).Sessions {
				sessions = append(sessions, ActivitySession{File: name, Session: s})
			}
		}
	}

	slices.SortStableFunc(sessions, func(a, b ActivitySession) int {
		return a.StartTime.Compare(b.StartTime)
	})

	return sessions, failures, nil
}
