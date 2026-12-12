package fit

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

var (
	ErrHeader = errors.New("fit: invalid header")
	ErrCRC    = errors.New("fit: crc mismatch")
)

type File struct {
	Header   Header
	Messages []Message
}

type Header struct {
	Size            uint8
	ProtocolVersion uint8
	ProfileVersion  uint16
	DataSize        uint32
}

type Message struct {
	Num             uint16
	Fields          []Field
	DeveloperFields []DeveloperField
}

func (m Message) Field(num uint8) (Field, bool) {
	for _, f := range m.Fields {
		if f.Num == num {
			return f, true
		}
	}
	return Field{}, false
}

type Field struct {
	Num   uint8
	Type  BaseType
	Value any
}

type DeveloperField struct {
	DeveloperDataIndex uint8
	Num                uint8
	Name               string
	Units              string
	Value              any
}

func Decode(r io.Reader) ([]File, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	var files []File
	for len(data) > 0 {
		f, n, err := decodeFile(data)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
		data = data[n:]
	}

	return files, nil
}

func decodeFile(data []byte) (File, int, error) {
	if len(data) < 12 {
		return File{}, 0, fmt.Errorf("fit: header: %w", io.ErrUnexpectedEOF)
	}
	size := int(data[0])
	if size < 12 {
		return File{}, 0, ErrHeader
	}
	if len(data) < size {
		return File{}, 0, fmt.Errorf("fit: header: %w", io.ErrUnexpectedEOF)
	}
	if string(data[8:12]) != ".FIT" {
		return File{}, 0, ErrHeader
	}
	if size >= 14 {
		if crc := binary.LittleEndian.Uint16(data[12:14]); crc != 0 && crc != crc16(data[:12]) {
			return File{}, 0, ErrCRC
		}
	}

	h := Header{
		Size:            data[0],
		ProtocolVersion: data[1],
		ProfileVersion:  binary.LittleEndian.Uint16(data[2:4]),
		DataSize:        binary.LittleEndian.Uint32(data[4:8]),
	}
	total := size + int(h.DataSize) + 2
	if len(data) < total {
		return File{}, 0, fmt.Errorf("fit: data records: %w", io.ErrUnexpectedEOF)
	}
	if binary.LittleEndian.Uint16(data[total-2:total]) != crc16(data[:total-2]) {
		return File{}, 0, ErrCRC
	}

	messages, err := decodeMessages(data[size : size+int(h.DataSize)])
	if err != nil {
		return File{}, 0, err
	}

	return File{Header: h, Messages: messages}, total, nil
}

type definition struct {
	global uint16
	order  binary.ByteOrder
	fields []fieldDecl
	devs   []devFieldDecl
}

type fieldDecl struct {
	num  uint8
	size uint8
	base BaseType
}

type devFieldDecl struct {
	num   uint8
	size  uint8
	index uint8
}

type devFieldKey struct {
	index uint8
	num   uint8
}

type devFieldDesc struct {
	name  string
	units string
	base  BaseType
}

func decodeMessages(buf []byte) ([]Message, error) {
	var defs [16]*definition
	var messages []Message
	var lastTs uint32
	descs := map[devFieldKey]devFieldDesc{}

	for len(buf) > 0 {
		header := buf[0]
		buf = buf[1:]

		switch {
		case header&0x80 != 0:
			local := (header >> 5) & 0x03
			if defs[local] == nil {
				return nil, fmt.Errorf("fit: data message for undefined local type %d", local)
			}
			msg, n, err := defs[local].decode(buf, descs)
			if err != nil {
				return nil, err
			}
			buf = buf[n:]

			offset := uint32(header & 0x1F)
			ts := lastTs&0xFFFFFFE0 + offset
			if offset < lastTs&0x1F {
				ts += 0x20
			}
			if _, ok := msg.Field(253); !ok {
				msg.Fields = append(msg.Fields, Field{Num: 253, Type: BaseUint32, Value: uint64(ts)})
			}
			messages = append(messages, msg)
		case header&0x40 != 0:
			def, n, err := decodeDefinition(header&0x20 != 0, buf)
			if err != nil {
				return nil, err
			}
			defs[header&0x0F] = def
			buf = buf[n:]
			continue
		default:
			local := header & 0x0F
			if defs[local] == nil {
				return nil, fmt.Errorf("fit: data message for undefined local type %d", local)
			}
			msg, n, err := defs[local].decode(buf, descs)
			if err != nil {
				return nil, err
			}
			buf = buf[n:]
			if msg.Num == 206 {
				registerFieldDescription(msg, descs)
			}
			messages = append(messages, msg)
		}

		if f, ok := messages[len(messages)-1].Field(253); ok {
			if v, ok := f.Value.(uint64); ok {
				lastTs = uint32(v)
			}
		}
	}

	return messages, nil
}

func decodeDefinition(dev bool, buf []byte) (*definition, int, error) {
	if len(buf) < 5 {
		return nil, 0, fmt.Errorf("fit: definition message: %w", io.ErrUnexpectedEOF)
	}

	order := binary.ByteOrder(binary.LittleEndian)
	if buf[1] == 1 {
		order = binary.BigEndian
	}
	def := &definition{global: order.Uint16(buf[2:4]), order: order}

	pos := 5
	fields := int(buf[4])
	if len(buf) < pos+fields*3 {
		return nil, 0, fmt.Errorf("fit: definition message: %w", io.ErrUnexpectedEOF)
	}
	for range fields {
		def.fields = append(def.fields, fieldDecl{num: buf[pos], size: buf[pos+1], base: BaseType(buf[pos+2] & 0x1F)})
		pos += 3
	}

	if dev {
		if len(buf) < pos+1 {
			return nil, 0, fmt.Errorf("fit: definition message: %w", io.ErrUnexpectedEOF)
		}
		devs := int(buf[pos])
		pos++
		if len(buf) < pos+devs*3 {
			return nil, 0, fmt.Errorf("fit: definition message: %w", io.ErrUnexpectedEOF)
		}
		for range devs {
			def.devs = append(def.devs, devFieldDecl{num: buf[pos], size: buf[pos+1], index: buf[pos+2]})
			pos += 3
		}
	}

	return def, pos, nil
}

func (d *definition) decode(buf []byte, descs map[devFieldKey]devFieldDesc) (Message, int, error) {
	size := 0
	for _, f := range d.fields {
		size += int(f.size)
	}
	for _, f := range d.devs {
		size += int(f.size)
	}
	if len(buf) < size {
		return Message{}, 0, fmt.Errorf("fit: data message %d: %w", d.global, io.ErrUnexpectedEOF)
	}

	msg := Message{Num: d.global}
	pos := 0
	for _, f := range d.fields {
		raw := buf[pos : pos+int(f.size)]
		pos += int(f.size)
		if v, ok := decodeValue(f.base, raw, d.order); ok {
			msg.Fields = append(msg.Fields, Field{Num: f.num, Type: f.base, Value: v})
		}
	}
	for _, f := range d.devs {
		raw := buf[pos : pos+int(f.size)]
		pos += int(f.size)

		var v any
		valid := true
		desc, ok := descs[devFieldKey{f.index, f.num}]
		if ok {
			v, valid = decodeValue(desc.base, raw, d.order)
		} else {
			v = append([]byte(nil), raw...)
		}
		if valid {
			msg.DeveloperFields = append(msg.DeveloperFields, DeveloperField{
				DeveloperDataIndex: f.index,
				Num:                f.num,
				Name:               desc.name,
				Units:              desc.units,
				Value:              v,
			})
		}
	}

	return msg, pos, nil
}

func registerFieldDescription(m Message, descs map[devFieldKey]devFieldDesc) {
	index, ok := m.Field(0)
	num, ok2 := m.Field(1)
	base, ok3 := m.Field(2)
	if !ok || !ok2 || !ok3 {
		return
	}
	i, ok := index.Value.(uint64)
	n, ok2 := num.Value.(uint64)
	b, ok3 := base.Value.(uint64)
	if !ok || !ok2 || !ok3 {
		return
	}
	descs[devFieldKey{uint8(i), uint8(n)}] = devFieldDesc{name: m.str(3), units: m.str(8), base: BaseType(b & 0x1F)}
}

func decodeValue(base BaseType, raw []byte, order binary.ByteOrder) (any, bool) {
	info, ok := baseTypes[base]
	if !ok || len(raw)%info.size != 0 {
		return append([]byte(nil), raw...), true
	}
	switch info.kind {
	case kindString:
		if i := bytes.IndexByte(raw, 0); i >= 0 {
			raw = raw[:i]
		}
		if len(raw) == 0 {
			return nil, false
		}
		return string(raw), true
	case kindByte:
		for _, b := range raw {
			if b != byte(info.invalid) {
				return append([]byte(nil), raw...), true
			}
		}
		return nil, false
	}
	if n := len(raw) / info.size; n > 1 {
		return decodeArray(info, raw, n, order)
	}
	return scalar(info, raw, order)
}

func decodeArray(info baseInfo, raw []byte, n int, order binary.ByteOrder) (any, bool) {
	valid := 0
	switch info.kind {
	case kindSint:
		out := make([]int64, n)
		for i := range out {
			v := readUint(raw[i*info.size:(i+1)*info.size], order)
			if v != info.invalid {
				valid++
			}
			out[i] = signExtend(v, info.size)
		}
		if valid == 0 {
			return nil, false
		}
		return out, true
	case kindFloat:
		out := make([]float64, n)
		for i := range out {
			v := readUint(raw[i*info.size:(i+1)*info.size], order)
			if v != info.invalid {
				valid++
			}
			out[i] = toFloat(info, v)
		}
		if valid == 0 {
			return nil, false
		}
		return out, true
	default:
		out := make([]uint64, n)
		for i := range out {
			out[i] = readUint(raw[i*info.size:(i+1)*info.size], order)
			if out[i] != info.invalid {
				valid++
			}
		}
		if valid == 0 {
			return nil, false
		}
		return out, true
	}
}

func scalar(info baseInfo, raw []byte, order binary.ByteOrder) (any, bool) {
	v := readUint(raw, order)
	if v == info.invalid {
		return nil, false
	}
	switch info.kind {
	case kindSint:
		return signExtend(v, info.size), true
	case kindFloat:
		return toFloat(info, v), true
	default:
		return v, true
	}
}

func readUint(raw []byte, order binary.ByteOrder) uint64 {
	switch len(raw) {
	case 1:
		return uint64(raw[0])
	case 2:
		return uint64(order.Uint16(raw))
	case 4:
		return uint64(order.Uint32(raw))
	default:
		return order.Uint64(raw)
	}
}

func signExtend(v uint64, size int) int64 {
	shift := uint(64 - size*8)
	return int64(v<<shift) >> shift
}

func toFloat(info baseInfo, v uint64) float64 {
	if info.size == 4 {
		return float64(math.Float32frombits(uint32(v)))
	}
	return math.Float64frombits(v)
}

var crcTable = [16]uint16{
	0x0000, 0xCC01, 0xD801, 0x1400, 0xF001, 0x3C00, 0x2800, 0xE401,
	0xA001, 0x6C00, 0x7800, 0xB401, 0x5000, 0x9C01, 0x8801, 0x4400,
}

func crc16(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		tmp := crcTable[crc&0xF]
		crc = (crc >> 4) & 0x0FFF
		crc = crc ^ tmp ^ crcTable[b&0xF]
		tmp = crcTable[crc&0xF]
		crc = (crc >> 4) & 0x0FFF
		crc = crc ^ tmp ^ crcTable[b>>4]
	}
	return crc
}
