package actions

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"app/support/sleep"
)

type SleepRecord struct {
	File    string
	Variant sleep.Variant
	Entry   sleep.Entry
}

type SleepFailure struct {
	File string
	Err  error
}

func ListSleep(ctx context.Context, dir string) ([]SleepRecord, []SleepFailure, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", dir, err)
	}

	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".csv") {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)

	byDate := make(map[string]SleepRecord)
	var failures []SleepFailure

	for _, name := range names {
		report, err := decodeSleep(filepath.Join(dir, name))
		if errors.Is(err, sleep.ErrIgnoredVariant) {
			continue
		}
		if err != nil {
			failures = append(failures, SleepFailure{File: name, Err: err})
			continue
		}
		for _, entry := range report.Entries {
			key := entry.Date.Format("2006-01-02")
			rec := SleepRecord{
				File:    name,
				Variant: report.Variant,
				Entry:   entry,
			}
			if existing, ok := byDate[key]; !ok || entry.NonEmptyFields() >= existing.Entry.NonEmptyFields() {
				byDate[key] = rec
			}
		}
	}

	records := make([]SleepRecord, 0, len(byDate))
	for _, rec := range byDate {
		records = append(records, rec)
	}
	slices.SortStableFunc(records, func(a, b SleepRecord) int {
		return a.Entry.Date.Compare(b.Entry.Date)
	})

	return records, failures, nil
}

func decodeSleep(path string) (sleep.Report, error) {
	f, err := os.Open(path)
	if err != nil {
		return sleep.Report{}, err
	}
	defer f.Close()

	return sleep.Decode(f)
}
