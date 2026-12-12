package fit

import "time"

type Activity struct {
	FileID   FileID
	Sessions []Session
	Laps     []Lap
	Records  []Record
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
}

type Session struct {
	Timestamp time.Time
	Sport     Sport
	SubSport  uint8
	Summary
}

type Lap struct {
	Timestamp time.Time
	Summary
}

type Record struct {
	Timestamp                 time.Time
	HasPosition               bool
	Latitude, Longitude       float64
	Altitude, Distance, Speed float64
	HeartRate, Cadence        uint8
	Power                     uint16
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
			a.Sessions = append(a.Sessions, Session{
				Timestamp: m.time(253),
				Sport:     Sport(m.uint(5)),
				SubSport:  uint8(m.uint(6)),
				Summary: newSummary(m, summaryNums{
					avgSpeed: 14, maxSpeed: 15, enhAvgSpeed: 124, enhMaxSpeed: 125,
					avgHeartRate: 16, maxHeartRate: 17, avgCadence: 18, maxCadence: 19,
					avgPower: 20, maxPower: 21, ascent: 22, descent: 23, calories: 11,
				}),
			})
		case 19:
			a.Laps = append(a.Laps, Lap{
				Timestamp: m.time(253),
				Summary: newSummary(m, summaryNums{
					avgSpeed: 13, maxSpeed: 14, enhAvgSpeed: 110, enhMaxSpeed: 111,
					avgHeartRate: 15, maxHeartRate: 16, avgCadence: 17, maxCadence: 18,
					avgPower: 19, maxPower: 20, ascent: 21, descent: 22, calories: 11,
				}),
			})
		case 20:
			a.Records = append(a.Records, newRecord(m))
		}
	}
	return a
}

type summaryNums struct {
	avgSpeed, maxSpeed, enhAvgSpeed, enhMaxSpeed       uint8
	avgHeartRate, maxHeartRate, avgCadence, maxCadence uint8
	avgPower, maxPower, ascent, descent, calories      uint8
}

func newSummary(m Message, n summaryNums) Summary {
	s := Summary{
		StartTime:    m.time(2),
		AvgSpeed:     m.scaledFirst(n.enhAvgSpeed, n.avgSpeed),
		MaxSpeed:     m.scaledFirst(n.enhMaxSpeed, n.maxSpeed),
		Distance:     m.scaledFirst(9),
		Calories:     uint16(m.uint(n.calories)),
		AvgHeartRate: uint8(m.uint(n.avgHeartRate)),
		MaxHeartRate: uint8(m.uint(n.maxHeartRate)),
		AvgCadence:   uint8(m.uint(n.avgCadence)),
		MaxCadence:   uint8(m.uint(n.maxCadence)),
		AvgPower:     uint16(m.uint(n.avgPower)),
		MaxPower:     uint16(m.uint(n.maxPower)),
		TotalAscent:  uint16(m.uint(n.ascent)),
		TotalDescent: uint16(m.uint(n.descent)),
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
	r := Record{
		Timestamp: m.time(253),
		Altitude:  m.scaledFirst(78, 2),
		Distance:  m.scaledFirst(5),
		Speed:     m.scaledFirst(73, 6),
		HeartRate: uint8(m.uint(3)),
		Cadence:   uint8(m.uint(4)),
		Power:     uint16(m.uint(7)),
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

func seconds(v float64) time.Duration {
	return time.Duration(v * float64(time.Second))
}
