package fit

import (
	"fmt"
	"time"
)

const fitEpoch = 631065600

type BaseType uint8

const (
	BaseEnum    BaseType = 0
	BaseSint8   BaseType = 1
	BaseUint8   BaseType = 2
	BaseSint16  BaseType = 3
	BaseUint16  BaseType = 4
	BaseSint32  BaseType = 5
	BaseUint32  BaseType = 6
	BaseString  BaseType = 7
	BaseFloat32 BaseType = 8
	BaseFloat64 BaseType = 9
	BaseUint8z  BaseType = 10
	BaseUint16z BaseType = 11
	BaseUint32z BaseType = 12
	BaseByte    BaseType = 13
	BaseSint64  BaseType = 14
	BaseUint64  BaseType = 15
	BaseUint64z BaseType = 16
)

func (b BaseType) String() string {
	if info, ok := baseTypes[b]; ok {
		return info.name
	}
	return fmt.Sprintf("base_%d", uint8(b))
}

type baseKind uint8

const (
	kindUint baseKind = iota
	kindSint
	kindFloat
	kindString
	kindByte
)

type baseInfo struct {
	name    string
	size    int
	kind    baseKind
	invalid uint64
}

var baseTypes = map[BaseType]baseInfo{
	BaseEnum:    {"enum", 1, kindUint, 0xFF},
	BaseSint8:   {"sint8", 1, kindSint, 0x7F},
	BaseUint8:   {"uint8", 1, kindUint, 0xFF},
	BaseSint16:  {"sint16", 2, kindSint, 0x7FFF},
	BaseUint16:  {"uint16", 2, kindUint, 0xFFFF},
	BaseSint32:  {"sint32", 4, kindSint, 0x7FFFFFFF},
	BaseUint32:  {"uint32", 4, kindUint, 0xFFFFFFFF},
	BaseString:  {"string", 1, kindString, 0},
	BaseFloat32: {"float32", 4, kindFloat, 0xFFFFFFFF},
	BaseFloat64: {"float64", 8, kindFloat, 0xFFFFFFFFFFFFFFFF},
	BaseUint8z:  {"uint8z", 1, kindUint, 0},
	BaseUint16z: {"uint16z", 2, kindUint, 0},
	BaseUint32z: {"uint32z", 4, kindUint, 0},
	BaseByte:    {"byte", 1, kindByte, 0xFF},
	BaseSint64:  {"sint64", 8, kindSint, 0x7FFFFFFFFFFFFFFF},
	BaseUint64:  {"uint64", 8, kindUint, 0xFFFFFFFFFFFFFFFF},
	BaseUint64z: {"uint64z", 8, kindUint, 0},
}

func dateTime(v uint64) time.Time {
	return time.Unix(fitEpoch+int64(v), 0).UTC()
}

func semicircles(v int64) float64 {
	return float64(v) * 180 / (1 << 31)
}

func (m Message) uint(num uint8) uint64 {
	if f, ok := m.Field(num); ok {
		v, _ := f.Value.(uint64)
		return v
	}
	return 0
}

func (m Message) sint(num uint8) (int64, bool) {
	f, ok := m.Field(num)
	if !ok {
		return 0, false
	}
	v, ok := f.Value.(int64)
	return v, ok
}

func (m Message) uints(num uint8) []uint64 {
	f, ok := m.Field(num)
	if !ok {
		return nil
	}
	switch v := f.Value.(type) {
	case []uint64:
		return v
	case uint64:
		return []uint64{v}
	}
	return nil
}

func (m Message) str(num uint8) string {
	if f, ok := m.Field(num); ok {
		s, _ := f.Value.(string)
		return s
	}
	return ""
}

func (m Message) time(num uint8) time.Time {
	if f, ok := m.Field(num); ok {
		if v, ok := f.Value.(uint64); ok {
			return dateTime(v)
		}
	}
	return time.Time{}
}
