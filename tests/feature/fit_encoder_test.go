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

func mustDecodeFIT(t *testing.T, data []byte) []fit.File {
	t.Helper()
	files, err := fit.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("fit.Decode: %v", err)
	}
	return files
}
