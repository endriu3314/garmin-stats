package fit

import (
	"math"
	"time"
)

type Activity struct {
	FileID      FileID
	Sessions    []Session
	Laps        []Lap
	Records     []Record
	Lengths     []Length
	TimeInZones []TimeInZone
}

type FileID struct {
	Type         uint8
	Manufacturer uint16
	Product      uint16
	SerialNumber uint32
	TimeCreated  time.Time
	ProductName  string
}

type Summary struct {
	StartTime                           time.Time
	ElapsedTime, TimerTime              time.Duration
	Distance, AvgSpeed, MaxSpeed        float64
	AvgHeartRate, MaxHeartRate          uint8
	AvgCadence, MaxCadence              uint8
	AvgPower, MaxPower                  uint16
	TotalAscent, TotalDescent, Calories uint16
	Dynamics                            RunningDynamics
	NormalizedPower, LeftBalance        *float64
}

type RunningDynamics struct {
	VerticalOscillation, GroundContactTime, VerticalRatio, GroundContactBalance, StepLength *float64
}

type Session struct {
	Timestamp                                                    time.Time
	Sport                                                        Sport
	SubSport                                                     uint8
	PoolLength                                                   float64
	FirstLapIndex, NumLaps                                       uint16
	HasLapIndex                                                  bool
	TrainingStressScore, IntensityFactor, TotalWork, TotalCycles *float64
	Summary
}

type Lap struct {
	Timestamp                    time.Time
	Index                        uint16
	FirstLengthIndex, NumLengths uint16
	HasLengthIndex               bool
	Summary
}

type Length struct {
	Index       uint16
	StartTime   time.Time
	ElapsedTime time.Duration
	TimerTime   time.Duration
	Strokes     uint16
	AvgSpeed    float64
	Stroke      SwimStroke
	HasStroke   bool
	Cadence     uint8
	Active      bool
}

type TimeInZone struct {
	ReferenceMesg, ReferenceIndex uint16
	HeartRateZoneHighBoundary     []uint8
	TimeInHeartRateZone           []time.Duration
	PowerZoneHighBoundary         []uint16
	TimeInPowerZone               []time.Duration
	FunctionalThresholdPower      *float64
}

type Record struct {
	Timestamp                 time.Time
	HasPosition               bool
	HasAltitude               bool
	HasSpeed                  bool
	Latitude, Longitude       float64
	Altitude, Distance, Speed float64
	HeartRate, Cadence        uint8
	Power                     uint16
	HasPower                  bool
	LeftBalance               *float64
	Dynamics                  RunningDynamics
	Temperature               int8
}

func NewActivity(f File) Activity {
	var a Activity
	for _, m := range f.Messages {
		switch m.Num {
		case 0:
			a.FileID = FileID{
				Type:         uint8(m.uint(0)),
				Manufacturer: uint16(m.uint(1)),
				Product:      uint16(m.uint(2)),
				SerialNumber: uint32(m.uint(3)),
				TimeCreated:  m.time(4),
				ProductName:  m.str(8),
			}
		case 18:
			_, hasLapIndex := m.Field(26)
			a.Sessions = append(a.Sessions, Session{
				Timestamp:           m.time(253),
				Sport:               Sport(m.uint(5)),
				SubSport:            uint8(m.uint(6)),
				PoolLength:          m.scaledFirst(44),
				FirstLapIndex:       uint16(m.uint(25)),
				NumLaps:             uint16(m.uint(26)),
				HasLapIndex:         hasLapIndex,
				TrainingStressScore: m.optionalScaled(35),
				IntensityFactor:     m.optionalScaled(36),
				TotalWork:           m.optionalScaled(48),
				TotalCycles:         m.optionalScaled(10),
				Summary: newSummary(m, summaryNums{
					avgSpeed: 14, maxSpeed: 15, enhAvgSpeed: 124, enhMaxSpeed: 125,
					avgHeartRate: 16, maxHeartRate: 17, avgCadence: 18, maxCadence: 19,
					avgPower: 20, maxPower: 21, ascent: 22, descent: 23, calories: 11,
					dynamics: [5]uint8{89, 91, 132, 133, 134}, normalizedPower: 34, balance: 37,
				}),
			})
		case 19:
			_, hasLengthIndex := m.Field(32)
			a.Laps = append(a.Laps, Lap{
				Timestamp:        m.time(253),
				Index:            uint16(m.uint(254)),
				FirstLengthIndex: uint16(m.uint(35)),
				NumLengths:       uint16(m.uint(32)),
				HasLengthIndex:   hasLengthIndex,
				Summary: newSummary(m, summaryNums{
					avgSpeed: 13, maxSpeed: 14, enhAvgSpeed: 110, enhMaxSpeed: 111,
					avgHeartRate: 15, maxHeartRate: 16, avgCadence: 17, maxCadence: 18,
					avgPower: 19, maxPower: 20, ascent: 21, descent: 22, calories: 11,
					dynamics: [5]uint8{77, 79, 118, 119, 120}, normalizedPower: 33, balance: 34,
				}),
			})
		case 20:
			a.Records = append(a.Records, newRecord(m))
		case 216:
			a.TimeInZones = append(a.TimeInZones, newTimeInZone(m))
		case 101:
			_, hasStroke := m.Field(7)
			a.Lengths = append(a.Lengths, Length{
				Index:       uint16(m.uint(254)),
				StartTime:   m.time(2),
				ElapsedTime: scaledDuration(m, 3),
				TimerTime:   scaledDuration(m, 4),
				Strokes:     uint16(m.uint(5)),
				AvgSpeed:    m.scaledFirst(6),
				Stroke:      SwimStroke(m.uint(7)),
				HasStroke:   hasStroke,
				Cadence:     uint8(m.uint(9)),
				Active:      m.uint(12) == 1,
			})
		}
	}
	return a
}

func scaledDuration(m Message, num uint8) time.Duration {
	v, _ := m.scaled(num)
	return seconds(v)
}

func newTimeInZone(m Message) TimeInZone {
	t := TimeInZone{
		ReferenceMesg:            uint16(m.uint(0)),
		ReferenceIndex:           uint16(m.uint(1)),
		FunctionalThresholdPower: m.optionalScaled(15),
	}
	for _, v := range m.uints(6) {
		t.HeartRateZoneHighBoundary = append(t.HeartRateZoneHighBoundary, uint8(v))
	}
	for _, v := range m.uints(2) {
		t.TimeInHeartRateZone = append(t.TimeInHeartRateZone, time.Duration(v)*time.Millisecond)
	}
	for _, v := range m.uints(9) {
		if v == 0xffff {
			break
		}
		t.PowerZoneHighBoundary = append(t.PowerZoneHighBoundary, uint16(v))
	}
	for _, v := range m.uints(5) {
		if v == 0xffffffff {
			v = 0
		}
		t.TimeInPowerZone = append(t.TimeInPowerZone, time.Duration(v)*time.Millisecond)
	}
	return t
}

func (a Activity) SessionTimeInZone(i int) (TimeInZone, bool) {
	for _, t := range a.TimeInZones {
		if t.ReferenceMesg == 18 && int(t.ReferenceIndex) == i &&
			len(t.HeartRateZoneHighBoundary) > 0 && len(t.TimeInHeartRateZone) > 0 {
			return t, true
		}
	}
	return TimeInZone{}, false
}

func (a Activity) SessionPowerZones(i int) TimeInZone {
	var zones TimeInZone
	for _, t := range a.TimeInZones {
		if t.ReferenceMesg != 18 || int(t.ReferenceIndex) != i {
			continue
		}
		if len(t.PowerZoneHighBoundary) > 0 {
			zones.PowerZoneHighBoundary = t.PowerZoneHighBoundary
		}
		if len(t.TimeInPowerZone) > 0 {
			zones.TimeInPowerZone = t.TimeInPowerZone
		}
		if t.FunctionalThresholdPower != nil {
			zones.FunctionalThresholdPower = t.FunctionalThresholdPower
		}
	}
	return zones
}

func (a Activity) SessionRecords(s Session) []Record {
	var records []Record
	end := s.StartTime.Add(s.ElapsedTime)
	for _, r := range a.Records {
		if !r.Timestamp.Before(s.StartTime) && r.Timestamp.Before(end) {
			records = append(records, r)
		}
	}
	return records
}

func TimeInHeartRateZones(records []Record, boundaries []uint8) []time.Duration {
	times := make([]time.Duration, len(boundaries)+1)
	for i := 0; i+1 < len(records); i++ {
		cur, next := records[i], records[i+1]
		if cur.HeartRate == 0 {
			continue
		}
		dt := next.Timestamp.Sub(cur.Timestamp)
		if dt <= 0 || dt > 10*time.Second {
			continue
		}
		slot := len(boundaries)
		for k, b := range boundaries {
			if cur.HeartRate <= b {
				slot = k
				break
			}
		}
		times[slot] += dt
	}
	return times
}

func (a Activity) SessionLaps(s Session) []Lap {
	var laps []Lap
	if s.HasLapIndex {
		end := uint32(s.FirstLapIndex) + uint32(s.NumLaps)
		for _, l := range a.Laps {
			if uint32(l.Index) >= uint32(s.FirstLapIndex) && uint32(l.Index) < end {
				laps = append(laps, l)
			}
		}
		return laps
	}
	end := s.StartTime.Add(s.ElapsedTime)
	for _, l := range a.Laps {
		if !l.StartTime.Before(s.StartTime) && l.StartTime.Before(end) {
			laps = append(laps, l)
		}
	}
	return laps
}

func (a Activity) SessionLengths(s Session) []Length {
	var lengths []Length
	end := s.StartTime.Add(s.ElapsedTime)
	for _, l := range a.Lengths {
		if !l.StartTime.Before(s.StartTime) && l.StartTime.Before(end) {
			lengths = append(lengths, l)
		}
	}
	return lengths
}

func (a Activity) LapLengths(l Lap) []Length {
	if !l.HasLengthIndex {
		return a.SessionLengths(Session{Summary: l.Summary})
	}
	var lengths []Length
	end := uint32(l.FirstLengthIndex) + uint32(l.NumLengths)
	for _, le := range a.Lengths {
		if uint32(le.Index) >= uint32(l.FirstLengthIndex) && uint32(le.Index) < end {
			lengths = append(lengths, le)
		}
	}
	return lengths
}

func Swolf(lengths []Length) int {
	var sum float64
	var n int
	for _, l := range lengths {
		if !l.Active || l.Strokes == 0 {
			continue
		}
		sum += l.TimerTime.Seconds() + float64(l.Strokes)
		n++
	}
	if n == 0 {
		return 0
	}
	return int(math.Round(sum / float64(n)))
}

type summaryNums struct {
	avgSpeed, maxSpeed, enhAvgSpeed, enhMaxSpeed       uint8
	avgHeartRate, maxHeartRate, avgCadence, maxCadence uint8
	avgPower, maxPower, ascent, descent, calories      uint8
	dynamics                                           [5]uint8
	normalizedPower, balance                           uint8
}

func newSummary(m Message, n summaryNums) Summary {
	s := Summary{
		StartTime:       m.time(2),
		AvgSpeed:        m.scaledFirst(n.enhAvgSpeed, n.avgSpeed),
		MaxSpeed:        m.scaledFirst(n.enhMaxSpeed, n.maxSpeed),
		Distance:        m.scaledFirst(9),
		Calories:        uint16(m.uint(n.calories)),
		AvgHeartRate:    uint8(m.uint(n.avgHeartRate)),
		MaxHeartRate:    uint8(m.uint(n.maxHeartRate)),
		AvgCadence:      uint8(m.uint(n.avgCadence)),
		MaxCadence:      uint8(m.uint(n.maxCadence)),
		AvgPower:        uint16(m.uint(n.avgPower)),
		MaxPower:        uint16(m.uint(n.maxPower)),
		TotalAscent:     uint16(m.uint(n.ascent)),
		TotalDescent:    uint16(m.uint(n.descent)),
		Dynamics:        runningDynamics(m, n.dynamics),
		NormalizedPower: m.optionalScaled(n.normalizedPower),
		LeftBalance:     leftBalance(m, n.balance, 0x8000, 100),
	}
	if v, ok := m.scaled(7); ok {
		s.ElapsedTime = seconds(v)
	}
	if v, ok := m.scaled(8); ok {
		s.TimerTime = seconds(v)
	}
	return s
}

func newRecord(m Message) Record {
	_, hasAlt := m.scaled(78)
	if !hasAlt {
		_, hasAlt = m.scaled(2)
	}
	speed, hasSpeed := m.scaled(73)
	if !hasSpeed {
		speed, hasSpeed = m.scaled(6)
	}
	_, hasPower := m.Field(7)
	r := Record{
		Timestamp:   m.time(253),
		HasAltitude: hasAlt,
		Altitude:    m.scaledFirst(78, 2),
		Distance:    m.scaledFirst(5),
		HasSpeed:    hasSpeed,
		Speed:       speed,
		HeartRate:   uint8(m.uint(3)),
		Cadence:     uint8(m.uint(4)),
		Power:       uint16(m.uint(7)),
		HasPower:    hasPower,
		LeftBalance: leftBalance(m, 30, 0x80, 1),
		Dynamics:    runningDynamics(m, [5]uint8{39, 41, 83, 84, 85}),
	}
	if t, ok := m.sint(13); ok {
		r.Temperature = int8(t)
	}
	lat, okLat := m.sint(0)
	long, okLong := m.sint(1)
	if okLat && okLong {
		r.HasPosition = true
		r.Latitude = semicircles(lat)
		r.Longitude = semicircles(long)
	}
	return r
}

func runningDynamics(m Message, nums [5]uint8) RunningDynamics {
	return RunningDynamics{
		VerticalOscillation:  m.optionalScaled(nums[0]),
		GroundContactTime:    m.optionalScaled(nums[1]),
		VerticalRatio:        m.optionalScaled(nums[2]),
		GroundContactBalance: m.optionalScaled(nums[3]),
		StepLength:           m.optionalScaled(nums[4]),
	}
}

func leftBalance(m Message, num uint8, rightFlag uint64, scale float64) *float64 {
	f, ok := m.Field(num)
	raw, valid := f.Value.(uint64)
	pct := float64(raw&(rightFlag-1)) / scale
	if !ok || !valid || pct > 100 {
		return nil
	}
	if raw&rightFlag != 0 {
		pct = 100 - pct
	}
	return &pct
}

func seconds(v float64) time.Duration {
	return time.Duration(v * float64(time.Second))
}
