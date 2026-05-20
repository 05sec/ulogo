package ulogo

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestParseMatchesPyulogOracleSummary(t *testing.T) {
	oracleBytes, err := os.ReadFile(pyulogFixture("oracle_summary.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected []oracleLogSummary
	if err := json.Unmarshal(oracleBytes, &expected); err != nil {
		t.Fatal(err)
	}

	actual := make([]oracleLogSummary, 0, len(expected))
	for _, expectedLog := range expected {
		log, err := Load(pyulogFixture(expectedLog.File))
		if err != nil {
			t.Fatalf("%s: %v", expectedLog.File, err)
		}
		actual = append(actual, summarizeForOracle(expectedLog.File, log))
	}

	if diff := firstOracleDiff("summary", actual, expected); diff != "" {
		t.Fatalf("Go parser summary differs from pyulog oracle: %s", diff)
	}
}

type oracleLogSummary struct {
	File                 string                                   `json:"file"`
	Version              byte                                     `json:"version"`
	StartTimestamp       uint64                                   `json:"start_timestamp"`
	LastTimestamp        uint64                                   `json:"last_timestamp"`
	FileCorruption       bool                                     `json:"file_corruption"`
	CompatFlags          []int                                    `json:"compat_flags"`
	IncompatFlags        []int                                    `json:"incompat_flags"`
	AppendedOffsets      []uint64                                 `json:"appended_offsets"`
	SyncCount            int                                      `json:"sync_count"`
	Info                 map[string]oracleValueSummary            `json:"info"`
	InfoTypes            map[string]string                        `json:"info_types"`
	InfoMultiple         map[string]oracleMultipleInfo            `json:"info_multiple"`
	InfoMultipleTypes    map[string]string                        `json:"info_multiple_types"`
	InitialParameters    map[string]oracleValueSummary            `json:"initial_parameters"`
	DefaultParameters    map[string]map[string]oracleValueSummary `json:"default_parameters"`
	ChangedParameters    []oracleChangedParameter                 `json:"changed_parameters"`
	Formats              []oracleFormatSummary                    `json:"formats"`
	LoggedMessages       []oracleLoggingMessage                   `json:"logged_messages"`
	TaggedLoggedMessages []oracleTaggedLoggingMessage             `json:"tagged_logged_messages"`
	Dropouts             []oracleDropout                          `json:"dropouts"`
	Datasets             []oracleDatasetSummary                   `json:"datasets"`
}

type oracleValueSummary struct {
	Type   string `json:"type"`
	Text   string `json:"text,omitempty"`
	Length int    `json:"length,omitempty"`
	SHA256 string `json:"sha256,omitempty"`
}

type oracleMultipleInfo struct {
	Sets [][]oracleValueSummary `json:"sets"`
}

type oracleChangedParameter struct {
	Timestamp uint64             `json:"timestamp"`
	Name      string             `json:"name"`
	Value     oracleValueSummary `json:"value"`
}

type oracleDropout struct {
	Timestamp uint64 `json:"timestamp"`
	Duration  uint16 `json:"duration"`
}

type oracleFormatSummary struct {
	Name   string        `json:"name"`
	Fields []oracleField `json:"fields"`
}

type oracleField struct {
	Type      string `json:"type"`
	ArraySize int    `json:"array_size"`
	Name      string `json:"name"`
}

type oracleLoggingMessage struct {
	Timestamp uint64 `json:"timestamp"`
	Level     byte   `json:"level"`
	Message   string `json:"message"`
}

type oracleTaggedLoggingMessage struct {
	Timestamp uint64 `json:"timestamp"`
	Level     byte   `json:"level"`
	Tag       uint16 `json:"tag"`
	Message   string `json:"message"`
}

type oracleDatasetSummary struct {
	Name           string               `json:"name"`
	MultiID        byte                 `json:"multi_id"`
	MsgID          uint16               `json:"msg_id"`
	TimestampIndex int                  `json:"timestamp_index"`
	MessageSize    int                  `json:"message_size"`
	RowCount       int                  `json:"row_count"`
	FirstTimestamp uint64               `json:"first_timestamp"`
	LastTimestamp  uint64               `json:"last_timestamp"`
	Fields         []oracleDatasetField `json:"fields"`
}

type oracleDatasetField struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	SHA256 string `json:"sha256"`
}

func summarizeForOracle(file string, log *ULog) oracleLogSummary {
	summary := oracleLogSummary{
		File:                 file,
		Version:              log.Version,
		StartTimestamp:       log.StartTimestamp,
		LastTimestamp:        log.LastTimestamp,
		FileCorruption:       log.FileCorruption,
		CompatFlags:          summarizeByteArray(log.CompatFlags),
		IncompatFlags:        summarizeByteArray(log.IncompatFlags),
		AppendedOffsets:      append([]uint64{}, log.AppendedOffsets...),
		SyncCount:            log.SyncCount,
		Info:                 map[string]oracleValueSummary{},
		InfoTypes:            map[string]string{},
		InfoMultiple:         map[string]oracleMultipleInfo{},
		InfoMultipleTypes:    map[string]string{},
		InitialParameters:    map[string]oracleValueSummary{},
		DefaultParameters:    map[string]map[string]oracleValueSummary{},
		ChangedParameters:    summarizeChangedParameters(log.ChangedParameters),
		Formats:              summarizeFormats(log.MessageFormats),
		LoggedMessages:       summarizeLoggedMessages(log.LoggedMessages),
		TaggedLoggedMessages: summarizeTaggedMessages(log.LoggedMessagesTagged),
		Dropouts:             summarizeDropouts(log.Dropouts),
		Datasets:             summarizeDatasets(log.Data),
	}
	for key, value := range log.Info {
		summary.Info[key] = summarizeValue(value)
	}
	for key, typ := range log.InfoTypes {
		summary.InfoTypes[key] = typ
	}
	for key, valueSets := range log.InfoMultiple {
		sets := make([][]oracleValueSummary, 0, len(valueSets))
		for _, values := range valueSets {
			valueSummaries := make([]oracleValueSummary, 0, len(values))
			for _, value := range values {
				valueSummaries = append(valueSummaries, summarizeValue(value))
			}
			sets = append(sets, valueSummaries)
		}
		summary.InfoMultiple[key] = oracleMultipleInfo{Sets: sets}
	}
	for key, typ := range log.InfoMultipleTypes {
		summary.InfoMultipleTypes[key] = typ
	}
	for key, value := range log.InitialParameters {
		summary.InitialParameters[key] = summarizeValue(value)
	}
	for defaultType, values := range log.DefaultParameters {
		key := strconv.Itoa(defaultType)
		summary.DefaultParameters[key] = map[string]oracleValueSummary{}
		for name, value := range values {
			summary.DefaultParameters[key][name] = summarizeValue(value)
		}
	}
	return summary
}

func summarizeByteArray(values [8]byte) []int {
	out := make([]int, 0, len(values))
	for _, value := range values {
		out = append(out, int(value))
	}
	return out
}

func summarizeValue(value Value) oracleValueSummary {
	if len(value.Raw) > 0 {
		sum := sha256.Sum256(value.Raw)
		return oracleValueSummary{
			Type:   canonicalValueType(value.Type),
			Length: len(value.Raw),
			SHA256: hex.EncodeToString(sum[:]),
		}
	}
	if _, ok := value.Any.(string); ok {
		return oracleValueSummary{Type: canonicalValueType(value.Type), Text: value.String()}
	}
	raw := oracleValueBytes(value)
	sum := sha256.Sum256(raw)
	return oracleValueSummary{
		Type:   value.Type,
		Length: len(raw),
		SHA256: hex.EncodeToString(sum[:]),
	}
}

func canonicalValueType(typeName string) string {
	if idx := strings.IndexByte(typeName, '['); idx >= 0 {
		return typeName[:idx] + "[]"
	}
	return typeName
}

func summarizeChangedParameters(values []ChangedParameter) []oracleChangedParameter {
	out := make([]oracleChangedParameter, 0, len(values))
	for _, value := range values {
		out = append(out, oracleChangedParameter{
			Timestamp: value.Timestamp,
			Name:      value.Name,
			Value:     summarizeValue(value.Value),
		})
	}
	return out
}

func summarizeDropouts(dropouts []Dropout) []oracleDropout {
	out := make([]oracleDropout, 0, len(dropouts))
	for _, dropout := range dropouts {
		out = append(out, oracleDropout{
			Timestamp: dropout.Timestamp,
			Duration:  dropout.Duration,
		})
	}
	return out
}

func summarizeFormats(formats map[string]MessageFormat) []oracleFormatSummary {
	keys := make([]string, 0, len(formats))
	for key := range formats {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]oracleFormatSummary, 0, len(keys))
	for _, key := range keys {
		format := formats[key]
		fields := make([]oracleField, 0, len(format.Fields))
		for _, field := range format.Fields {
			fields = append(fields, oracleField{
				Type:      field.Type,
				ArraySize: field.ArraySize,
				Name:      field.Name,
			})
		}
		out = append(out, oracleFormatSummary{Name: format.Name, Fields: fields})
	}
	return out
}

func summarizeLoggedMessages(messages []LoggingMessage) []oracleLoggingMessage {
	out := make([]oracleLoggingMessage, 0, len(messages))
	for _, message := range messages {
		out = append(out, oracleLoggingMessage{
			Timestamp: message.Timestamp,
			Level:     message.LogLevel,
			Message:   message.Message,
		})
	}
	return out
}

func summarizeTaggedMessages(messages map[uint16][]TaggedLoggingMessage) []oracleTaggedLoggingMessage {
	tags := make([]int, 0, len(messages))
	for tag := range messages {
		tags = append(tags, int(tag))
	}
	sort.Ints(tags)
	out := []oracleTaggedLoggingMessage{}
	for _, tag := range tags {
		for _, message := range messages[uint16(tag)] {
			out = append(out, oracleTaggedLoggingMessage{
				Timestamp: message.Timestamp,
				Level:     message.LogLevel,
				Tag:       message.Tag,
				Message:   message.Message,
			})
		}
	}
	return out
}

func summarizeDatasets(datasets []Dataset) []oracleDatasetSummary {
	out := make([]oracleDatasetSummary, 0, len(datasets))
	for _, dataset := range datasets {
		summary := oracleDatasetSummary{
			Name:           dataset.Name,
			MultiID:        dataset.MultiID,
			MsgID:          dataset.MsgID,
			TimestampIndex: dataset.TimestampIndex,
			MessageSize:    dataset.MessageSize(),
			RowCount:       len(dataset.Rows),
			Fields:         make([]oracleDatasetField, 0, len(dataset.Fields)),
		}
		if len(dataset.Rows) > 0 {
			summary.FirstTimestamp = dataset.Rows[0].Timestamp
			summary.LastTimestamp = dataset.Rows[len(dataset.Rows)-1].Timestamp
		}
		for fieldIndex, field := range dataset.Fields {
			hasher := sha256.New()
			for _, row := range dataset.Rows {
				hasher.Write(oracleValueBytes(row.Values[fieldIndex]))
			}
			summary.Fields = append(summary.Fields, oracleDatasetField{
				Name:   field.Name,
				Type:   field.Type,
				SHA256: hex.EncodeToString(hasher.Sum(nil)),
			})
		}
		out = append(out, summary)
	}
	return out
}

func oracleValueBytes(value Value) []byte {
	switch value.Type {
	case "int8_t":
		return []byte{byte(value.Any.(int8))}
	case "uint8_t", "char":
		return []byte{value.Any.(uint8)}
	case "bool":
		if value.Any.(bool) {
			return []byte{1}
		}
		return []byte{0}
	case "int16_t":
		var buf [2]byte
		binary.LittleEndian.PutUint16(buf[:], uint16(value.Any.(int16)))
		return buf[:]
	case "uint16_t":
		var buf [2]byte
		binary.LittleEndian.PutUint16(buf[:], value.Any.(uint16))
		return buf[:]
	case "int32_t":
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], uint32(value.Any.(int32)))
		return buf[:]
	case "uint32_t":
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], value.Any.(uint32))
		return buf[:]
	case "float":
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], math.Float32bits(value.Any.(float32)))
		return buf[:]
	case "int64_t":
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], uint64(value.Any.(int64)))
		return buf[:]
	case "uint64_t":
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], value.Any.(uint64))
		return buf[:]
	case "double":
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], math.Float64bits(value.Any.(float64)))
		return buf[:]
	default:
		panic(fmt.Sprintf("unsupported oracle value type %q", value.Type))
	}
}

func firstOracleDiff(path string, actual, expected any) string {
	if reflect.DeepEqual(actual, expected) {
		return ""
	}
	return firstReflectDiff(path, reflect.ValueOf(actual), reflect.ValueOf(expected))
}

func firstReflectDiff(path string, actual, expected reflect.Value) string {
	if !actual.IsValid() || !expected.IsValid() {
		return fmt.Sprintf("%s: actual=%v expected=%v", path, actual.IsValid(), expected.IsValid())
	}
	if actual.Type() != expected.Type() {
		return fmt.Sprintf("%s: actual type=%s expected type=%s", path, actual.Type(), expected.Type())
	}
	if reflect.DeepEqual(actual.Interface(), expected.Interface()) {
		return ""
	}

	switch actual.Kind() {
	case reflect.Struct:
		for i := 0; i < actual.NumField(); i++ {
			field := actual.Type().Field(i)
			if field.PkgPath != "" {
				continue
			}
			if diff := firstReflectDiff(path+"."+field.Name, actual.Field(i), expected.Field(i)); diff != "" {
				return diff
			}
		}
	case reflect.Slice, reflect.Array:
		if actual.Len() != expected.Len() {
			return fmt.Sprintf("%s: actual len=%d expected len=%d", path, actual.Len(), expected.Len())
		}
		for i := 0; i < actual.Len(); i++ {
			if diff := firstReflectDiff(path+"["+strconv.Itoa(i)+"]", actual.Index(i), expected.Index(i)); diff != "" {
				return diff
			}
		}
	case reflect.Map:
		if actual.Len() != expected.Len() {
			return fmt.Sprintf("%s: actual len=%d expected len=%d", path, actual.Len(), expected.Len())
		}
		keys := make([]string, 0, actual.Len())
		for _, key := range actual.MapKeys() {
			keys = append(keys, fmt.Sprint(key.Interface()))
		}
		sort.Strings(keys)
		for _, keyText := range keys {
			key := reflect.ValueOf(keyText).Convert(actual.Type().Key())
			actualValue := actual.MapIndex(key)
			expectedValue := expected.MapIndex(key)
			if !expectedValue.IsValid() {
				return fmt.Sprintf("%s[%q]: missing from expected", path, keyText)
			}
			if diff := firstReflectDiff(path+"["+strconv.Quote(keyText)+"]", actualValue, expectedValue); diff != "" {
				return diff
			}
		}
	default:
		return fmt.Sprintf("%s: actual=%#v expected=%#v", path, actual.Interface(), expected.Interface())
	}
	return fmt.Sprintf("%s: actual=%#v expected=%#v", path, actual.Interface(), expected.Interface())
}
