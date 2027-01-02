package fit

import (
	"slices"
	"time"
)

const (
	eventTimer = 0

	eventTypeStart          = 0
	eventTypeStop           = 1
	eventTypeStopAll        = 4
	eventTypeStopDisable    = 8
	eventTypeStopDisableAll = 9
)

type TimerEvent struct {
	Timestamp time.Time
	Running   bool
}

type Pause struct {
	Start, End time.Time
}

// Pauses are chronological and do not overlap.
type Pauses []Pause

func (p Pauses) Contains(t time.Time) bool {
	return slices.ContainsFunc(p, func(p Pause) bool { return t.After(p.Start) && t.Before(p.End) })
}

func (p Pauses) Before(t time.Time) time.Duration {
	var total time.Duration
	for _, pause := range p {
		end := pause.End
		if t.Before(end) {
			end = t
		}
		total += max(0, end.Sub(pause.Start))
	}
	return total
}

func newTimerEvent(m Message) (TimerEvent, bool) {
	event, hasEvent := m.Field(0)
	eventType, hasType := m.Field(1)
	timestamp := m.time(253)
	if !hasEvent || !hasType || event.Value != uint64(eventTimer) || timestamp.IsZero() {
		return TimerEvent{}, false
	}
	switch eventType.Value {
	case uint64(eventTypeStart):
		return TimerEvent{Timestamp: timestamp, Running: true}, true
	case uint64(eventTypeStop), uint64(eventTypeStopAll), uint64(eventTypeStopDisable), uint64(eventTypeStopDisableAll):
		return TimerEvent{Timestamp: timestamp}, true
	}
	return TimerEvent{}, false
}

func (a Activity) SessionPauses(s Session) Pauses {
	events := slices.Clone(a.TimerEvents)
	slices.SortStableFunc(events, func(a, b TimerEvent) int { return a.Timestamp.Compare(b.Timestamp) })

	end := s.StartTime.Add(s.ElapsedTime)
	var pauses Pauses
	var stopped time.Time
	add := func(from, to time.Time) {
		if from.Before(s.StartTime) {
			from = s.StartTime
		}
		if to.After(end) {
			to = end
		}
		// Event timestamps are whole seconds, so the final stop can precede the session end by a fraction.
		if to.Sub(from) >= time.Second {
			pauses = append(pauses, Pause{Start: from, End: to})
		}
	}
	for _, e := range events {
		switch {
		case !e.Running && stopped.IsZero():
			stopped = e.Timestamp
		case e.Running && !stopped.IsZero():
			add(stopped, e.Timestamp)
			stopped = time.Time{}
		}
	}
	if !stopped.IsZero() {
		add(stopped, end)
	}
	return pauses
}
