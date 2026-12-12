package fit

import (
	"fmt"
	"math"
)

var messageNames = map[uint16]string{
	0:   "file_id",
	2:   "device_settings",
	3:   "user_profile",
	7:   "zones_target",
	12:  "sport",
	18:  "session",
	19:  "lap",
	20:  "record",
	21:  "event",
	23:  "device_info",
	26:  "workout",
	27:  "workout_step",
	34:  "activity",
	49:  "file_creator",
	72:  "training_file",
	78:  "hrv",
	101: "length",
	206: "field_description",
	207: "developer_data_id",
}

func (m Message) Name() string {
	if name, ok := messageNames[m.Num]; ok {
		return name
	}
	return fmt.Sprintf("mesg_%d", m.Num)
}

type Sport uint8

const (
	SportCycling  Sport = 2
	SportSwimming Sport = 5
	SportWalking  Sport = 11
)

func (s Sport) String() string {
	switch s {
	case SportCycling:
		return "cycling"
	case SportSwimming:
		return "swimming"
	case SportWalking:
		return "walking"
	}
	return fmt.Sprintf("sport_%d", uint8(s))
}

func (s Sport) Pace(mps float64) string {
	if mps <= 0 {
		return "-"
	}
	switch s {
	case SportWalking:
		return minSec(1000/mps) + " /km"
	case SportSwimming:
		return minSec(100/mps) + " /100m"
	default:
		return fmt.Sprintf("%.1f km/h", mps*3.6)
	}
}

func minSec(seconds float64) string {
	total := int(math.Round(seconds))
	return fmt.Sprintf("%d:%02d", total/60, total%60)
}

type scaleOffset struct {
	scale  float64
	offset float64
}

var fieldScales = map[uint16]map[uint8]scaleOffset{
	18: {
		7: {1000, 0}, 8: {1000, 0}, 9: {100, 0},
		14: {1000, 0}, 15: {1000, 0}, 124: {1000, 0}, 125: {1000, 0},
	},
	19: {
		7: {1000, 0}, 8: {1000, 0}, 9: {100, 0},
		13: {1000, 0}, 14: {1000, 0}, 110: {1000, 0}, 111: {1000, 0},
	},
	20: {
		2: {5, 500}, 5: {100, 0}, 6: {1000, 0},
		73: {1000, 0}, 78: {5, 500},
	},
}

func (m Message) scaled(num uint8) (float64, bool) {
	f, ok := m.Field(num)
	if !ok {
		return 0, false
	}
	v, ok := numeric(f.Value)
	if !ok {
		return 0, false
	}
	if s, ok := fieldScales[m.Num][num]; ok {
		return v/s.scale - s.offset, true
	}
	return v, true
}

func (m Message) scaledFirst(nums ...uint8) float64 {
	for _, num := range nums {
		if v, ok := m.scaled(num); ok {
			return v
		}
	}
	return 0
}

func numeric(v any) (float64, bool) {
	switch v := v.(type) {
	case int64:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float64:
		return v, true
	}
	return 0, false
}
