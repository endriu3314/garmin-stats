package fit

import (
	"cmp"
	"math"
	"slices"
	"strconv"
)

type MessagePage struct {
	Header   MessageHeader      `json:"header"`
	Summary  []MessageCount     `json:"summary"`
	Total    int                `json:"total"`
	Offset   int                `json:"offset"`
	Limit    int                `json:"limit"`
	Messages []InspectedMessage `json:"messages"`
}

type MessageHeader struct {
	ProtocolVersion uint8  `json:"protocolVersion"`
	ProfileVersion  uint16 `json:"profileVersion"`
	DataSize        uint64 `json:"dataSize"`
}

type MessageCount struct {
	Num   uint16 `json:"num"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type InspectedMessage struct {
	Index           int                       `json:"index"`
	Num             uint16                    `json:"num"`
	Name            string                    `json:"name"`
	Fields          []InspectedField          `json:"fields"`
	DeveloperFields []InspectedDeveloperField `json:"developerFields"`
}

type InspectedField struct {
	Num   uint8  `json:"num"`
	Type  string `json:"type"`
	Value any    `json:"value"`
}

type InspectedDeveloperField struct {
	DeveloperDataIndex uint8  `json:"developerDataIndex"`
	Num                uint8  `json:"num"`
	Name               string `json:"name"`
	Units              string `json:"units"`
	Value              any    `json:"value"`
}

func InspectMessages(files []File, name string, offset, limit int) MessagePage {
	page := MessagePage{
		Offset: offset, Limit: limit,
		Summary: []MessageCount{}, Messages: []InspectedMessage{},
	}
	if len(files) > 0 {
		page.Header.ProtocolVersion = files[0].Header.ProtocolVersion
		page.Header.ProfileVersion = files[0].Header.ProfileVersion
	}
	counts := make(map[uint16]int)
	index := 0
	for _, f := range files {
		page.Header.DataSize += uint64(f.Header.DataSize)
		for _, m := range f.Messages {
			counts[m.Num]++
			if name == "" || m.Name() == name {
				if page.Total >= offset && len(page.Messages) < limit {
					page.Messages = append(page.Messages, inspectMessage(m, index))
				}
				page.Total++
			}
			index++
		}
	}
	for num, count := range counts {
		page.Summary = append(page.Summary, MessageCount{Num: num, Name: (Message{Num: num}).Name(), Count: count})
	}
	slices.SortFunc(page.Summary, func(a, b MessageCount) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Name, b.Name))
	})
	return page
}

func inspectMessage(m Message, index int) InspectedMessage {
	out := InspectedMessage{
		Index: index, Num: m.Num, Name: m.Name(),
		Fields:          make([]InspectedField, 0, len(m.Fields)),
		DeveloperFields: make([]InspectedDeveloperField, 0, len(m.DeveloperFields)),
	}
	for _, f := range m.Fields {
		out.Fields = append(out.Fields, InspectedField{Num: f.Num, Type: f.Type.String(), Value: inspectValue(f.Value)})
	}
	for _, f := range m.DeveloperFields {
		out.DeveloperFields = append(out.DeveloperFields, InspectedDeveloperField{
			DeveloperDataIndex: f.DeveloperDataIndex, Num: f.Num, Name: f.Name, Units: f.Units, Value: inspectValue(f.Value),
		})
	}
	return out
}

func inspectValue(value any) any {
	const maxSafeInteger = 1<<53 - 1
	switch v := value.(type) {
	case uint64:
		if v > maxSafeInteger {
			return strconv.FormatUint(v, 10)
		}
	case int64:
		if v < -maxSafeInteger || v > maxSafeInteger {
			return strconv.FormatInt(v, 10)
		}
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return strconv.FormatFloat(v, 'g', -1, 64)
		}
	case []uint64:
		return inspectArray(v)
	case []int64:
		return inspectArray(v)
	case []float64:
		return inspectArray(v)
	case []byte:
		return inspectArray(v)
	}
	return value
}

func inspectArray[T uint64 | int64 | float64 | byte](values []T) []any {
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = inspectValue(v)
	}
	return out
}
