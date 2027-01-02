package sleep

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrIgnoredVariant is returned for 1-year and daily sleep CSV exports,
// which are intentionally ignored.
var ErrIgnoredVariant = errors.New("ignored sleep CSV variant")

type Variant string

const (
	Variant4Weeks Variant = "4 weeks"
	Variant7Days  Variant = "7 days"
)

type Report struct {
	Variant Variant
	Entries []Entry
}

type Entry struct {
	Date             time.Time
	Score            *int
	RestingHeartRate *int
	BodyBattery      *int
	PulseOx          *float64
	Respiration      *float64
	HRVStatus        string
	Quality          string
	DurationMinutes  *int
	SleepNeedMinutes *int
	Bedtime          string
	WakeTime         string
}

func (e Entry) NonEmptyFields() int {
	n := 0
	if e.Score != nil {
		n++
	}
	if e.RestingHeartRate != nil {
		n++
	}
	if e.BodyBattery != nil {
		n++
	}
	if e.PulseOx != nil {
		n++
	}
	if e.Respiration != nil {
		n++
	}
	if e.HRVStatus != "" {
		n++
	}
	if e.Quality != "" {
		n++
	}
	if e.DurationMinutes != nil {
		n++
	}
	if e.SleepNeedMinutes != nil {
		n++
	}
	if e.Bedtime != "" {
		n++
	}
	if e.WakeTime != "" {
		n++
	}
	return n
}

func FormatDuration(minutes int) string {
	h := minutes / 60
	m := minutes % 60
	if h > 0 {
		return fmt.Sprintf("%dh %02dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}

var requiredColumns = []string{
	"score",
	"resting heart rate",
	"body battery",
	"pulse ox",
	"respiration",
	"hrv status",
	"quality",
	"duration",
	"sleep need",
	"bedtime",
	"wake time",
}

func Decode(r io.Reader) (Report, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1

	header, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return Report{}, errors.New("empty CSV file")
	}
	if err != nil {
		return Report{}, fmt.Errorf("read header: %w", err)
	}
	if len(header) == 0 {
		return Report{}, errors.New("empty CSV header")
	}

	first := strings.TrimSpace(strings.TrimPrefix(header[0], "\uFEFF"))
	variant, err := detectVariant(first)
	if err != nil {
		return Report{}, err
	}

	cols := make(map[string]int, len(header))
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF")))
		if _, exists := cols[key]; !exists {
			cols[key] = i
		}
	}
	for _, req := range requiredColumns {
		if _, ok := cols[req]; !ok {
			return Report{}, fmt.Errorf("missing required column %q", req)
		}
	}

	var entries []Entry
	rowNum := 1
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Report{}, fmt.Errorf("row %d: %w", rowNum+1, err)
		}
		rowNum++
		if isBlankRecord(rec) {
			continue
		}

		cell := func(name string) string {
			idx := cols[name]
			if idx >= len(rec) {
				return ""
			}
			return strings.TrimSpace(rec[idx])
		}

		date, err := parseDate(strings.TrimSpace(rec[0]))
		if err != nil {
			return Report{}, fmt.Errorf("row %d: %w", rowNum, err)
		}

		score, err := parseInt(cell("score"))
		if err != nil {
			return Report{}, fmt.Errorf("row %d score: %w", rowNum, err)
		}
		rhr, err := parseInt(cell("resting heart rate"), "bpm")
		if err != nil {
			return Report{}, fmt.Errorf("row %d resting heart rate: %w", rowNum, err)
		}
		bb, err := parseInt(cell("body battery"))
		if err != nil {
			return Report{}, fmt.Errorf("row %d body battery: %w", rowNum, err)
		}
		pulseOx, err := parseFloat(cell("pulse ox"), "%")
		if err != nil {
			return Report{}, fmt.Errorf("row %d pulse ox: %w", rowNum, err)
		}
		resp, err := parseFloat(cell("respiration"), "brpm")
		if err != nil {
			return Report{}, fmt.Errorf("row %d respiration: %w", rowNum, err)
		}
		dur, err := parseDurationMinutes(cell("duration"))
		if err != nil {
			return Report{}, fmt.Errorf("row %d duration: %w", rowNum, err)
		}
		need, err := parseDurationMinutes(cell("sleep need"))
		if err != nil {
			return Report{}, fmt.Errorf("row %d sleep need: %w", rowNum, err)
		}

		entries = append(entries, Entry{
			Date:             date,
			Score:            score,
			RestingHeartRate: rhr,
			BodyBattery:      bb,
			PulseOx:          pulseOx,
			Respiration:      resp,
			HRVStatus:        parseString(cell("hrv status")),
			Quality:          parseString(cell("quality")),
			DurationMinutes:  dur,
			SleepNeedMinutes: need,
			Bedtime:          parseString(cell("bedtime")),
			WakeTime:         parseString(cell("wake time")),
		})
	}

	slices.SortStableFunc(entries, func(a, b Entry) int {
		return a.Date.Compare(b.Date)
	})

	return Report{Variant: variant, Entries: entries}, nil
}

func detectVariant(firstHeader string) (Variant, error) {
	switch strings.ToLower(firstHeader) {
	case "sleep score 4 weeks":
		return Variant4Weeks, nil
	case "sleep score 7 days":
		return Variant7Days, nil
	}
	if isIgnoredVariant(firstHeader) {
		return "", ErrIgnoredVariant
	}
	return "", fmt.Errorf("unsupported sleep CSV header %q", firstHeader)
}

func isIgnoredVariant(firstHeader string) bool {
	lower := strings.ToLower(firstHeader)
	if lower == "sleep score 1 year" || lower == "sleep score 1 day" || lower == "sleep score" {
		return true
	}
	if strings.HasPrefix(lower, "sleep score") {
		if strings.Contains(lower, "1 year") || strings.Contains(lower, "year") ||
			strings.Contains(lower, "1 day") || strings.Contains(lower, "daily") {
			return true
		}
	}
	return false
}

func isBlankRecord(rec []string) bool {
	for _, s := range rec {
		if strings.TrimSpace(s) != "" {
			return false
		}
	}
	return true
}

func isMissing(s string) bool {
	s = strings.TrimSpace(s)
	return s == "" || s == "--" || s == "-" || strings.EqualFold(s, "n/a") || strings.EqualFold(s, "none")
}

func parseString(s string) string {
	if isMissing(s) {
		return ""
	}
	return strings.TrimSpace(s)
}

var dateLayouts = []string{
	"2006-01-02",
	"2006/01/02",
	"Jan 2, 2006",
	"Jan 02, 2006",
	"2 Jan 2006",
	"02 Jan 2006",
}

func parseDate(s string) (time.Time, error) {
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date %q", s)
}

func trimSuffixes(s string, suffixes ...string) string {
	s = strings.TrimSpace(s)
	for _, suf := range suffixes {
		if len(s) >= len(suf) && strings.EqualFold(s[len(s)-len(suf):], suf) {
			s = strings.TrimSpace(s[:len(s)-len(suf)])
		}
	}
	return s
}

func parseInt(s string, suffixes ...string) (*int, error) {
	if isMissing(s) {
		return nil, nil
	}
	s = trimSuffixes(s, suffixes...)
	v, err := strconv.Atoi(s)
	if err != nil {
		return nil, fmt.Errorf("invalid integer %q", s)
	}
	return &v, nil
}

func parseFloat(s string, suffixes ...string) (*float64, error) {
	if isMissing(s) {
		return nil, nil
	}
	s = trimSuffixes(s, suffixes...)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid number %q", s)
	}
	return &v, nil
}

func parseDurationMinutes(s string) (*int, error) {
	if isMissing(s) {
		return nil, nil
	}
	raw := strings.TrimSpace(s)

	if hStr, mStr, ok := strings.Cut(raw, ":"); ok {
		h, err1 := strconv.Atoi(strings.TrimSpace(hStr))
		m, err2 := strconv.Atoi(strings.TrimSpace(mStr))
		if err1 != nil || err2 != nil || h < 0 || m < 0 || m >= 60 {
			return nil, fmt.Errorf("invalid duration %q", raw)
		}
		total := h*60 + m
		return &total, nil
	}

	lower := strings.ToLower(raw)
	hours := 0
	mins := 0
	matched := false

	for _, part := range strings.Fields(lower) {
		switch {
		case strings.HasSuffix(part, "h"):
			n, err := strconv.Atoi(strings.TrimSuffix(part, "h"))
			if err != nil || n < 0 {
				return nil, fmt.Errorf("invalid duration %q", raw)
			}
			hours += n
			matched = true
		case strings.HasSuffix(part, "mins"):
			n, err := strconv.Atoi(strings.TrimSuffix(part, "mins"))
			if err != nil || n < 0 {
				return nil, fmt.Errorf("invalid duration %q", raw)
			}
			mins += n
			matched = true
		case strings.HasSuffix(part, "min"):
			n, err := strconv.Atoi(strings.TrimSuffix(part, "min"))
			if err != nil || n < 0 {
				return nil, fmt.Errorf("invalid duration %q", raw)
			}
			mins += n
			matched = true
		case strings.HasSuffix(part, "m"):
			n, err := strconv.Atoi(strings.TrimSuffix(part, "m"))
			if err != nil || n < 0 {
				return nil, fmt.Errorf("invalid duration %q", raw)
			}
			mins += n
			matched = true
		default:
			return nil, fmt.Errorf("invalid duration %q", raw)
		}
	}

	if !matched {
		return nil, fmt.Errorf("invalid duration %q", raw)
	}
	total := hours*60 + mins
	return &total, nil
}
