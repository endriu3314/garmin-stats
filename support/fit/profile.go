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

type SubSport uint8

const (
	SubSportGeneric         SubSport = 0
	SubSportTreadmill       SubSport = 1
	SubSportStreet          SubSport = 2
	SubSportTrail           SubSport = 3
	SubSportTrack           SubSport = 4
	SubSportSpin            SubSport = 5
	SubSportIndoorCycling   SubSport = 6
	SubSportRoad            SubSport = 7
	SubSportMountain        SubSport = 8
	SubSportCyclocross      SubSport = 11
	SubSportLapSwimming     SubSport = 17
	SubSportOpenWater       SubSport = 18
	SubSportIndoorWalking   SubSport = 27
	SubSportCasualWalking   SubSport = 30
	SubSportSpeedWalking    SubSport = 31
	SubSportIndoorRunning   SubSport = 45
	SubSportGravelCycling   SubSport = 46
	SubSportVirtualActivity SubSport = 58
)

func (s SubSport) String() string {
	switch s {
	case SubSportGeneric:
		return ""
	case SubSportTreadmill:
		return "treadmill"
	case SubSportStreet:
		return "street"
	case SubSportTrail:
		return "trail"
	case SubSportTrack:
		return "track"
	case SubSportSpin:
		return "spin"
	case SubSportIndoorCycling:
		return "indoor cycling"
	case SubSportRoad:
		return "road"
	case SubSportMountain:
		return "mountain"
	case SubSportCyclocross:
		return "cyclocross"
	case SubSportLapSwimming:
		return "lap swimming"
	case SubSportOpenWater:
		return "open water"
	case SubSportIndoorWalking:
		return "indoor walking"
	case SubSportCasualWalking:
		return "casual walking"
	case SubSportSpeedWalking:
		return "speed walking"
	case SubSportIndoorRunning:
		return "indoor running"
	case SubSportGravelCycling:
		return "gravel cycling"
	case SubSportVirtualActivity:
		return "virtual activity"
	}
	return fmt.Sprintf("sub_sport_%d", uint8(s))
}

var manufacturerNames = map[uint16]string{
	1:   "Garmin",
	15:  "Dynastream",
	23:  "Suunto",
	32:  "Wahoo Fitness",
	89:  "Tacx",
	255: "Development",
	260: "Zwift",
}

func ManufacturerName(id uint16) string {
	if id == 0 {
		return ""
	}
	if name, ok := manufacturerNames[id]; ok {
		return name
	}
	return fmt.Sprintf("manufacturer_%d", id)
}

var fileTypeNames = map[uint8]string{
	1:  "device",
	2:  "settings",
	3:  "sport",
	4:  "activity",
	5:  "workout",
	6:  "course",
	7:  "schedules",
	9:  "weight",
	10: "totals",
	11: "goals",
	14: "blood pressure",
	15: "monitoring A",
	20: "activity summary",
	28: "daily monitoring",
	32: "monitoring B",
	34: "segment",
	35: "segment list",
	40: "EXD configuration",
}

func FileTypeName(t uint8) string {
	if t == 0 {
		return ""
	}
	if name, ok := fileTypeNames[t]; ok {
		return name
	}
	return fmt.Sprintf("file_type_%d", t)
}

type SwimStroke uint8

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
	},
	19: {
		7: {1000, 0}, 8: {1000, 0}, 9: {100, 0},
		13: {1000, 0}, 14: {1000, 0}, 110: {1000, 0}, 111: {1000, 0},
	},
	20: {
		2: {5, 500}, 5: {100, 0}, 6: {1000, 0},
		73: {1000, 0}, 78: {5, 500},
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
