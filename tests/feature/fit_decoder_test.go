package feature_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"app/support/fit"
)

func TestDecode(t *testing.T) {
	for _, headerSize := range []int{14, 12} {
		files := mustDecodeFIT(t, encodeFITFile(headerSize, fileIDRecords()...))
		if len(files) != 1 {
			t.Fatalf("header size %d: got %d files", headerSize, len(files))
		}
		f := files[0]
		if f.Header.Size != uint8(headerSize) || f.Header.ProtocolVersion != 0x10 || f.Header.ProfileVersion != 21184 {
			t.Errorf("header size %d: unexpected header %+v", headerSize, f.Header)
		}
		if len(f.Messages) != 1 || f.Messages[0].Num != 0 || f.Messages[0].Name() != "file_id" {
			t.Fatalf("header size %d: unexpected messages %+v", headerSize, f.Messages)
		}
		if v, ok := f.Messages[0].Field(3); !ok || v.Value != uint64(12345678) {
			t.Errorf("serial number = %v, %v", v.Value, ok)
		}
	}
}

func TestDecodeBadSignature(t *testing.T) {
	data := encodeFITFile(14, fileIDRecords()...)
	data[8] = 'X'
	if _, err := fit.Decode(bytes.NewReader(data)); !errors.Is(err, fit.ErrHeader) {
		t.Fatalf("got %v, want fit.ErrHeader", err)
	}
}

func TestDecodeBadCRC(t *testing.T) {
	data := encodeFITFile(14, fileIDRecords()...)
	data[20] ^= 0xFF
	if _, err := fit.Decode(bytes.NewReader(data)); !errors.Is(err, fit.ErrCRC) {
		t.Fatalf("got %v, want fit.ErrCRC", err)
	}
}

func TestDecodeTruncated(t *testing.T) {
	data := encodeFITFile(14, fileIDRecords()...)
	if _, err := fit.Decode(bytes.NewReader(data[:len(data)-5])); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestDecodeBigEndian(t *testing.T) {
	files := mustDecodeFIT(t, encodeFITFile(14,
		fitDefRecord(0, true, 18, [][3]byte{{22, 2, 0x84}, {16, 1, 2}}, nil),
		fitDataRecord(0, fitU16be(320), []byte{141}),
	))
	m := files[0].Messages[0]
	if v, ok := m.Field(22); !ok || v.Value != uint64(320) {
		t.Errorf("total_ascent = %v, %v, want 320", v.Value, ok)
	}
	if v, ok := m.Field(16); !ok || v.Value != uint64(141) {
		t.Errorf("avg_heart_rate = %v, %v, want 141", v.Value, ok)
	}
}

func TestDecodeCompressedTimestamps(t *testing.T) {
	files := mustDecodeFIT(t, encodeFITFile(14,
		fitDefRecord(0, false, 20, [][3]byte{{253, 4, 0x86}, {3, 1, 2}}, nil),
		fitDefRecord(1, false, 20, [][3]byte{{3, 1, 2}}, nil),
		fitDataRecord(0, fitU32(0x1ABCDE3B), []byte{140}),
		fitCompressedRecord(1, 0x1B, []byte{141}),
		fitCompressedRecord(1, 0x1D, []byte{142}),
		fitCompressedRecord(1, 0x02, []byte{143}),
		fitCompressedRecord(1, 0x05, []byte{144}),
		fitCompressedRecord(1, 0x01, []byte{145}),
	))

	want := []uint32{0x1ABCDE3B, 0x1ABCDE3D, 0x1ABCDE42, 0x1ABCDE45, 0x1ABCDE61}
	msgs := files[0].Messages
	if len(msgs) != 6 {
		t.Fatalf("got %d messages", len(msgs))
	}
	for i, ts := range want {
		f, ok := msgs[i+1].Field(253)
		if !ok {
			t.Fatalf("message %d: no injected timestamp", i+1)
		}
		if f.Type != fit.BaseUint32 || f.Value != uint64(ts) {
			t.Errorf("message %d: timestamp = %#v (type %s), want %#x", i+1, f.Value, f.Type, ts)
		}
	}
}

func TestDecodeInvalidValuesOmitted(t *testing.T) {
	files := mustDecodeFIT(t, encodeFITFile(14,
		fitDefRecord(0, false, 20, [][3]byte{
			{3, 1, 2}, {5, 4, 0x86}, {60, 2, 0x8B}, {61, 1, 1}, {62, 4, 7},
		}, nil),
		fitDataRecord(0,
			[]byte{0xFF},
			fitU32(0xFFFFFFFF),
			fitU16(0),
			[]byte{0x7F},
			[]byte{0, 0, 0, 0},
		),
	))
	if len(files[0].Messages[0].Fields) != 0 {
		t.Errorf("invalid fields not omitted: %+v", files[0].Messages[0].Fields)
	}
}

func TestDecodeStringCutAtNUL(t *testing.T) {
	files := mustDecodeFIT(t, encodeFITFile(14,
		fitDefRecord(0, false, 0, [][3]byte{{8, 16, 7}}, nil),
		fitDataRecord(0, append([]byte("Edge 1040\x00"), make([]byte, 6)...)),
	))
	v, ok := files[0].Messages[0].Field(8)
	if !ok || v.Value != "Edge 1040" {
		t.Errorf("product_name = %v, %v", v.Value, ok)
	}
}

func TestDecodeArrayField(t *testing.T) {
	files := mustDecodeFIT(t, encodeFITFile(14,
		fitDefRecord(0, false, 78, [][3]byte{{0, 8, 0x84}, {1, 8, 0x84}}, nil),
		fitDataRecord(0,
			fitU16(60), fitU16(0xFFFF), fitU16(61), fitU16(0xFFFF),
			fitU16(0xFFFF), fitU16(0xFFFF), fitU16(0xFFFF), fitU16(0xFFFF)),
	))
	m := files[0].Messages[0]
	v, ok := m.Field(0)
	if !ok {
		t.Fatal("array field missing")
	}
	arr, ok := v.Value.([]uint64)
	if !ok || len(arr) != 4 || arr[0] != 60 || arr[1] != 0xFFFF || arr[2] != 61 {
		t.Errorf("array = %v", v.Value)
	}
	if _, ok := m.Field(1); ok {
		t.Error("all-invalid array should be omitted")
	}
}

func TestDecodeUndefinedLocalType(t *testing.T) {
	_, err := fit.Decode(bytes.NewReader(encodeFITFile(14, fitDataRecord(5, []byte{1, 2, 3}))))
	if err == nil {
		t.Fatal("expected error for undefined local type")
	}
}

func TestDecodeChained(t *testing.T) {
	first := encodeFITFile(14, fileIDRecords()...)
	second := encodeFITFile(14, fileIDRecords()...)
	files := mustDecodeFIT(t, append(first, second...))
	if len(files) != 2 {
		t.Fatalf("got %d files, want 2", len(files))
	}
}

func TestDecodeDeveloperFields(t *testing.T) {
	files := mustDecodeFIT(t, encodeFITFile(14,
		fitDefRecord(0, false, 207, [][3]byte{{1, 16, 0x0D}, {3, 1, 2}}, nil),
		fitDataRecord(0, bytes.Repeat([]byte{7}, 16), []byte{0}),
		fitDefRecord(1, false, 206, [][3]byte{{0, 1, 2}, {1, 1, 2}, {2, 1, 2}, {3, 64, 7}, {8, 16, 7}}, nil),
		fitDataRecord(1, []byte{0}, []byte{0}, []byte{1}, fitStr("doughnuts_earned", 64), fitStr("doughnuts", 16)),
		fitDefRecord(2, false, 20, [][3]byte{{3, 1, 2}}, [][3]byte{{0, 1, 0}}),
		fitDataRecord(2, []byte{140}, []byte{3}),
	))

	last := files[0].Messages[len(files[0].Messages)-1]
	if len(last.DeveloperFields) != 1 {
		t.Fatalf("got %d developer fields", len(last.DeveloperFields))
	}
	d := last.DeveloperFields[0]
	if d.Name != "doughnuts_earned" || d.Units != "doughnuts" || d.Value != int64(3) {
		t.Errorf("developer field = %+v", d)
	}
}

func TestRealActivityFiles(t *testing.T) {
	paths, err := filepath.Glob("../../activities/*.fit")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Skip("no activities/*.fit files")
	}

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			files := mustDecodeFIT(t, data)

			var sessions, records int
			var last time.Time
			for _, f := range files {
				a := fit.NewActivity(f)
				sessions += len(a.Sessions)
				for _, r := range a.Records {
					records++
					if records > 1 && r.Timestamp.Before(last) {
						t.Errorf("record %d timestamp %v before %v", records, r.Timestamp, last)
					}
					last = r.Timestamp
				}
			}
			if sessions == 0 {
				t.Error("no sessions found")
			}
		})
	}
}
