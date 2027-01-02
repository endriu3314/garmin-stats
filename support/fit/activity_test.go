package fit_test

import (
	"testing"

	"app/support/fit"
)

func TestActivityRecordSpeed(t *testing.T) {
	tests := []struct {
		name     string
		fields   []fit.Field
		speed    float64
		hasSpeed bool
	}{
		{name: "absent"},
		{
			name:     "enhanced zero takes precedence",
			fields:   []fit.Field{{Num: 73, Value: uint64(0)}, {Num: 6, Value: uint64(2500)}},
			hasSpeed: true,
		},
		{
			name:     "legacy zero",
			fields:   []fit.Field{{Num: 6, Value: uint64(0)}},
			hasSpeed: true,
		},
		{
			name:     "legacy fallback",
			fields:   []fit.Field{{Num: 73, Value: nil}, {Num: 6, Value: uint64(2500)}},
			speed:    2.5,
			hasSpeed: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := fit.NewActivity(fit.File{Messages: []fit.Message{{Num: 20, Fields: tt.fields}}})
			r := a.Records[0]
			if r.Speed != tt.speed || r.HasSpeed != tt.hasSpeed {
				t.Errorf("speed = %v, %t; want %v, %t", r.Speed, r.HasSpeed, tt.speed, tt.hasSpeed)
			}
		})
	}
}
