package feature_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"app/support/fit"
)

func fitU16(v uint16) []byte {
	b := make([]byte, 2)
	binary.LittleEndian.PutUint16(b, v)
	return b
}

func fitU16be(v uint16) []byte {
	b := make([]byte, 2)
	binary.BigEndian.PutUint16(b, v)
	return b
}

func fitU32(v uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, v)
	return b
}

func fitI32(v int32) []byte {
	return fitU32(uint32(v))
}

func fitStr(s string, size int) []byte {
	b := make([]byte, size)
	copy(b, s)
	return b
}

func fitDefRecord(local uint8, bigEndian bool, global uint16, fields [][3]byte, devFields [][3]byte) []byte {
	header := byte(0x40 | local)
	if devFields != nil {
		header |= 0x20
	}
	order := binary.ByteOrder(binary.LittleEndian)
	arch := byte(0)
	if bigEndian {
		order = binary.BigEndian
		arch = 1
	}
	b := []byte{header, 0, arch, 0, 0, byte(len(fields))}
	order.PutUint16(b[3:], global)
	for _, f := range fields {
		b = append(b, f[0], f[1], f[2])
	}
	if devFields != nil {
		b = append(b, byte(len(devFields)))
		for _, f := range devFields {
			b = append(b, f[0], f[1], f[2])
		}
	}
	return b
}

func fitDataRecord(local uint8, payloads ...[]byte) []byte {
	return append([]byte{local}, bytes.Join(payloads, nil)...)
}

func fitCompressedRecord(local uint8, offset uint8, payloads ...[]byte) []byte {
	return append([]byte{0x80 | (local << 5) | (offset & 0x1F)}, bytes.Join(payloads, nil)...)
}

var fitCRCTable = [16]uint16{
	0x0000, 0xCC01, 0xD801, 0x1400, 0xF001, 0x3C00, 0x2800, 0xE401,
	0xA001, 0x6C00, 0x7800, 0xB401, 0x5000, 0x9C01, 0x8801, 0x4400,
}

func fitCRC16(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		tmp := fitCRCTable[crc&0xF]
		crc = (crc >> 4) & 0x0FFF
		crc = crc ^ tmp ^ fitCRCTable[b&0xF]
		tmp = fitCRCTable[crc&0xF]
		crc = (crc >> 4) & 0x0FFF
		crc = crc ^ tmp ^ fitCRCTable[b>>4]
	}
	return crc
}

func encodeFITFile(headerSize int, records ...[]byte) []byte {
	var data []byte
	for _, r := range records {
		data = append(data, r...)
	}

	h := make([]byte, headerSize)
	h[0] = byte(headerSize)
	h[1] = 0x10
	binary.LittleEndian.PutUint16(h[2:], 21184)
	binary.LittleEndian.PutUint32(h[4:], uint32(len(data)))
	copy(h[8:], ".FIT")
	if headerSize >= 14 {
		binary.LittleEndian.PutUint16(h[12:], fitCRC16(h[:12]))
	}

	out := append(h, data...)
	crc := fitCRC16(out)
	return append(out, byte(crc), byte(crc>>8))
}

func fileIDRecords() [][]byte {
	return [][]byte{
		fitDefRecord(0, false, 0, [][3]byte{
			{0, 1, 0}, {1, 2, 0x84}, {2, 2, 0x84}, {3, 4, 0x8C}, {4, 4, 0x86},
		}, nil),
		fitDataRecord(0, []byte{4}, fitU16(1), fitU16(1036), fitU32(12345678), fitU32(1100000000)),
	}
}

func sessionFixture(sport uint8, start uint32, avgSpeed uint16, distance uint32) []byte {
	fields := [][3]byte{
		{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0},
		{7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86}, {11, 2, 0x84},
		{16, 1, 2}, {17, 1, 2},
	}
	payloads := [][]byte{
		fitU32(start + 3600), fitU32(start), {sport},
		fitU32(3600000), fitU32(3500000), fitU32(distance), fitU16(500),
		{120}, {150},
	}
	if avgSpeed > 0 {
		fields = append(fields, [3]byte{14, 2, 0x84})
		payloads = append(payloads, fitU16(avgSpeed))
	}
	return encodeFITFile(14,
		fitDefRecord(0, false, 18, fields, nil),
		fitDataRecord(0, payloads...))
}

func swimFixture() []byte {
	length := func(idx uint16, start uint32, elapsed, timer uint32, strokes uint16, stroke, cadence byte, active bool) []byte {
		typ := byte(0)
		speed := fitU16(900)
		if active {
			typ = 1
		} else {
			speed = fitU16(0xFFFF)
		}
		return fitDataRecord(3, fitU32(start), fitU32(elapsed), fitU32(timer), fitU16(strokes), speed, fitU16(idx), []byte{typ, stroke, cadence})
	}
	records := append(fileIDRecords(),
		fitDefRecord(1, false, 18, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {5, 1, 0},
			{7, 4, 0x86}, {8, 4, 0x86}, {9, 4, 0x86}, {11, 2, 0x84},
			{14, 2, 0x84}, {16, 1, 2}, {17, 1, 2}, {44, 2, 0x84},
			{25, 2, 0x84}, {26, 2, 0x84},
		}, nil),
		fitDataRecord(1,
			fitU32(1100001800), fitU32(1100000000), []byte{5},
			fitU32(1800000), fitU32(1700000), fitU32(125000), fitU16(400),
			fitU16(1000), []byte{140}, []byte{160}, fitU16(2500),
			fitU16(0), fitU16(4)),
		fitDefRecord(2, false, 19, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {7, 4, 0x86}, {8, 4, 0x86},
			{9, 4, 0x86}, {11, 2, 0x84}, {13, 2, 0x84}, {15, 1, 2}, {16, 1, 2},
			{32, 2, 0x84}, {35, 2, 0x84}, {254, 2, 0x84},
		}, nil),
		fitDataRecord(2,
			fitU32(1100000600), fitU32(1100000000), fitU32(600000), fitU32(580000),
			fitU32(60000), fitU16(200), fitU16(950), []byte{138}, []byte{150},
			fitU16(4), fitU16(0), fitU16(0)),
		fitDataRecord(2,
			fitU32(1100000660), fitU32(1100000600), fitU32(60000), fitU32(55000),
			fitU32(0), fitU16(10), fitU16(0), []byte{0}, []byte{0},
			fitU16(0), fitU16(4), fitU16(1)),
		fitDataRecord(2,
			fitU32(1100000900), fitU32(1100000660), fitU32(240000), fitU32(230000),
			fitU32(40000), fitU16(210), fitU16(1050), []byte{142}, []byte{155},
			fitU16(3), fitU16(4), fitU16(2)),
		fitDefRecord(4, false, 19, [][3]byte{
			{253, 4, 0x86}, {2, 4, 0x86}, {7, 4, 0x86}, {8, 4, 0x86},
			{9, 4, 0x86}, {11, 2, 0x84}, {13, 2, 0x84}, {15, 1, 2}, {16, 1, 2},
			{254, 2, 0x84},
		}, nil),
		fitDataRecord(4,
			fitU32(1100001800), fitU32(1100001200), fitU32(600000), fitU32(590000),
			fitU32(25000), fitU16(100), fitU16(1000), []byte{130}, []byte{140},
			fitU16(3)),
		fitDefRecord(3, false, 101, [][3]byte{
			{2, 4, 0x86}, {3, 4, 0x86}, {4, 4, 0x86}, {5, 2, 0x84}, {6, 2, 0x84}, {254, 2, 0x84}, {12, 1, 0},
			{7, 1, 0}, {9, 1, 2},
		}, nil),
		length(0, 1100000000, 45000, 40000, 11, 0, 30, true),
		length(1, 1100000040, 42000, 41000, 12, 0, 30, true),
		length(2, 1100000080, 30000, 0, 0, 0xFF, 0xFF, false),
		length(3, 1100000120, 40000, 40000, 10, 4, 30, true),
		length(4, 1100000600, 38000, 38000, 12, 0, 30, true),
		length(5, 1100000630, 35000, 35000, 0, 0, 30, true),
		length(6, 1100001300, 40000, 36000, 14, 0, 30, true),
		length(7, 1100002000, 30000, 30000, 10, 0, 30, true),
	)
	return encodeFITFile(14, records...)
}

func mustDecodeFIT(t *testing.T, data []byte) []fit.File {
	t.Helper()
	files, err := fit.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("fit.Decode: %v", err)
	}
	return files
}
