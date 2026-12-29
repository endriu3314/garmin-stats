package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestActivityMessages(t *testing.T) {
	data := encodeFITFile(14,
		fitDefRecord(0, false, 206, [][3]byte{{0, 1, 2}, {1, 1, 2}, {2, 1, 2}, {3, 20, 7}, {8, 8, 7}}, nil),
		fitDataRecord(0, []byte{1, 2, 2}, fitStr("skin_temperature", 20), fitStr("C", 8)),
		fitDefRecord(1, false, 20, [][3]byte{{3, 1, 2}, {7, 8, 0x88}, {222, 8, 0x8f}}, [][3]byte{{2, 1, 1}, {9, 2, 4}}),
		fitDataRecord(1, []byte{115}, fitU32(0x3f800000), fitU32(0xffffffff), fitU32(1), fitU32(0x200000), []byte{34, 7, 8}),
		fitDefRecord(2, false, 1234, nil, nil),
		fitDataRecord(2),
		fitDataRecord(1, []byte{120}, fitU32(0x3f800000), fitU32(0x40000000), fitU32(9), fitU32(0), []byte{36, 9, 10}),
	)
	dir := writeMetricFixtures(t, map[string][]byte{
		"ride.FIT": data, "empty.fit": encodeFITFile(14), "invalid.fit": []byte("not FIT"),
	})
	client := tests.New(t, laraveltest.Env(map[string]string{"ACTIVITIES_DIR": dir}))
	client.GetJSON("/activities/ride/messages").AssertOK().
		AssertJSONPath("header.protocolVersion", 16).
		AssertJSONPath("header.profileVersion", 21184).
		AssertJSONPath("header.dataSize", len(data)-16).
		AssertJSONPath("limit", 100).
		AssertJSONPath("total", 4).
		AssertJSONCount("messages", 4).
		AssertJSONPath("summary.0.name", "record").
		AssertJSONPath("summary.0.count", 2).
		AssertJSONPath("summary.1.name", "field_description").
		AssertJSONPath("summary.2.name", "mesg_1234").
		AssertJSONPath("messages.1.fields.0.type", "uint8").
		AssertJSONPath("messages.1.fields.0.value", 115).
		AssertJSONPath("messages.1.fields.1.value.1", "NaN").
		AssertJSONPath("messages.1.fields.2.value", "9007199254740993").
		AssertJSONPath("messages.1.developerFields.0.developerDataIndex", 1).
		AssertJSONPath("messages.1.developerFields.0.num", 2).
		AssertJSONPath("messages.1.developerFields.0.name", "skin_temperature").
		AssertJSONPath("messages.1.developerFields.0.units", "C").
		AssertJSONPath("messages.1.developerFields.0.value", 34).
		AssertJSONPath("messages.1.developerFields.1.value.0", 7)

	client.GetJSON("/activities/ride/messages?type=record&offset=1&limit=1").AssertOK().
		AssertJSONPath("offset", 1).AssertJSONPath("limit", 1).AssertJSONPath("total", 2).
		AssertJSONCount("summary", 3).AssertJSONCount("messages", 1).
		AssertJSONPath("messages.0.index", 3).AssertJSONPath("messages.0.developerFields.0.value", 36)
	client.GetJSON("/activities/ride/messages?type=mesg_1234&offset=-1&limit=900").AssertOK().
		AssertJSONPath("offset", 0).AssertJSONPath("limit", 500).AssertJSONPath("total", 1).
		AssertJSONCount("messages.0.fields", 0).AssertJSONCount("messages.0.developerFields", 0)
	client.GetJSON("/activities/ride/messages?type=record&offset=999").AssertOK().
		AssertJSONPath("total", 2).AssertJSONCount("messages", 0)
	client.GetJSON("/activities/ride/messages?type=length").AssertOK().
		AssertJSONPath("total", 0).AssertJSONCount("messages", 0)
	client.GetJSON("/activities/empty/messages").AssertOK().
		AssertJSONPath("total", 0).AssertJSONCount("summary", 0).AssertJSONCount("messages", 0)
	client.GetJSON("/activities/missing/messages").AssertNotFound()
	client.GetJSON("/activities/..%2F.env/messages").AssertNotFound()
	client.GetJSON("/activities/invalid/messages").AssertStatus(500)
}
