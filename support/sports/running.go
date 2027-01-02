package sports

import (
	"fmt"

	"app/support/fit"
)

type RunningDynamics struct {
	Metrics []Value `json:"metrics"`
	Series  Series  `json:"series"`
}

var runningDynamicsMetrics = []struct {
	key, label, unit string
	value            func(fit.RunningDynamics) *float64
}{
	{"groundContactTime", "Ground contact time", "ms", func(d fit.RunningDynamics) *float64 { return d.GroundContactTime }},
	{"verticalOscillation", "Vertical oscillation", "mm", func(d fit.RunningDynamics) *float64 { return d.VerticalOscillation }},
	{"stepLength", "Step length", "mm", func(d fit.RunningDynamics) *float64 { return d.StepLength }},
	{"verticalRatio", "Vertical ratio", "%", func(d fit.RunningDynamics) *float64 { return d.VerticalRatio }},
	{"groundContactBalance", "Ground contact balance", "%", func(d fit.RunningDynamics) *float64 { return d.GroundContactBalance }},
}

func BuildRunningDynamics(a fit.Activity, s fit.Session) *RunningDynamics {
	if s.Sport != fit.SportRunning {
		return nil
	}
	metrics := make([]Value, 0, len(runningDynamicsMetrics))
	gradients := make([]Gradient, 0, len(runningDynamicsMetrics))
	laps := a.SessionLaps(s)
	for _, m := range runningDynamicsMetrics {
		value := m.value(s.Dynamics)
		if value == nil {
			var sum, weight float64
			for _, l := range laps {
				if v := m.value(l.Dynamics); v != nil {
					w := l.TimerTime.Seconds()
					if w <= 0 {
						w = 1
					}
					sum += *v * w
					weight += w
				}
			}
			if weight > 0 {
				avg := sum / weight
				value = &avg
			}
		}
		if value != nil {
			metrics = append(metrics, Value{m.key, "Average " + m.label, fmt.Sprintf("%.1f %s", *value, m.unit)})
		}
		gradients = append(gradients, gradient(m.key, m.label, m.unit, false, func(r fit.Record) (float64, bool) {
			if v := m.value(r.Dynamics); v != nil {
				return *v, true
			}
			return 0, false
		}))
	}
	series := buildSeries(a.SessionRecords(s), s.StartTime, gradients)
	if len(metrics) == 0 && len(series.Channels) == 0 {
		return nil
	}
	return &RunningDynamics{Metrics: metrics, Series: series}
}
