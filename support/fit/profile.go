package fit

import "fmt"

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
	216: "time_in_zone",
}

func (m Message) Name() string {
	if name, ok := messageNames[m.Num]; ok {
		return name
	}
	return fmt.Sprintf("mesg_%d", m.Num)
}

type Sport uint8

const (
	SportRunning  Sport = 1
	SportCycling  Sport = 2
	SportSwimming Sport = 5
	SportWalking  Sport = 11
)

func (s Sport) String() string {
	switch s {
	case SportRunning:
		return "running"
	case SportCycling:
		return "cycling"
	case SportSwimming:
		return "swimming"
	case SportWalking:
		return "walking"
	}
	return fmt.Sprintf("sport_%d", uint8(s))
}

type SwimStroke uint8

const (
	SubSportLapSwimming = 17
	SubSportOpenWater   = 18
)

const (
	StrokeFreestyle    SwimStroke = 0
	StrokeBackstroke   SwimStroke = 1
	StrokeBreaststroke SwimStroke = 2
	StrokeButterfly    SwimStroke = 3
	StrokeDrill        SwimStroke = 4
	StrokeMixed        SwimStroke = 5
	StrokeIM           SwimStroke = 6
)

func (s SwimStroke) String() string {
	switch s {
	case StrokeFreestyle:
		return "freestyle"
	case StrokeBackstroke:
		return "backstroke"
	case StrokeBreaststroke:
		return "breaststroke"
	case StrokeButterfly:
		return "butterfly"
	case StrokeDrill:
		return "drill"
	case StrokeMixed:
		return "mixed"
	case StrokeIM:
		return "IM"
	}
	return fmt.Sprintf("stroke_%d", uint8(s))
}

type scaleOffset struct {
	scale  float64
	offset float64
}

var fieldScales = map[uint16]map[uint8]scaleOffset{
	18: {
		7: {1000, 0}, 8: {1000, 0}, 9: {100, 0},
		14: {1000, 0}, 15: {1000, 0}, 44: {100, 0}, 124: {1000, 0}, 125: {1000, 0},
		35: {10, 0}, 36: {1000, 0}, 89: {10, 0}, 91: {10, 0},
		132: {100, 0}, 133: {100, 0}, 134: {10, 0},
	},
	19: {
		7: {1000, 0}, 8: {1000, 0}, 9: {100, 0},
		13: {1000, 0}, 14: {1000, 0}, 110: {1000, 0}, 111: {1000, 0},
		77: {10, 0}, 79: {10, 0}, 118: {100, 0}, 119: {100, 0}, 120: {10, 0},
	},
	20: {
		2: {5, 500}, 5: {100, 0}, 6: {1000, 0},
		73: {1000, 0}, 78: {5, 500},
		39: {10, 0}, 41: {10, 0}, 83: {100, 0}, 84: {100, 0}, 85: {10, 0},
	},
	101: {
		3: {1000, 0}, 4: {1000, 0}, 6: {1000, 0},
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

func (m Message) optionalScaled(num uint8) *float64 {
	if v, ok := m.scaled(num); ok {
		return &v
	}
	return nil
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
