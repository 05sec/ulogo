package ulogo

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// HeaderBytes is the ULog file magic prefix.
var HeaderBytes = []byte{0x55, 0x4c, 0x6f, 0x67, 0x01, 0x12, 0x35}

// SyncBytes is the ULog sync marker used for corruption recovery.
var SyncBytes = []byte{0x2f, 0x73, 0x13, 0x20, 0x25, 0x0c, 0xbb, 0x12}

const (
	msgTypeFormat           = 'F'
	msgTypeData             = 'D'
	msgTypeInfo             = 'I'
	msgTypeInfoMultiple     = 'M'
	msgTypeParameter        = 'P'
	msgTypeParameterDefault = 'Q'
	msgTypeAddLogged        = 'A'
	msgTypeRemoveLogged     = 'R'
	msgTypeSync             = 'S'
	msgTypeDropout          = 'O'
	msgTypeLogging          = 'L'
	msgTypeLoggingTagged    = 'C'
	msgTypeFlagBits         = 'B'
)

// ULog is the parsed in-memory representation of a ULog file.
type ULog struct {
	Version              byte
	StartTimestamp       uint64
	LastTimestamp        uint64
	Info                 map[string]Value
	InfoTypes            map[string]string
	InfoMultiple         map[string][][]Value
	InfoMultipleTypes    map[string]string
	InitialParameters    map[string]Value
	DefaultParameters    map[int]map[string]Value
	ChangedParameters    []ChangedParameter
	MessageFormats       map[string]MessageFormat
	LoggedMessages       []LoggingMessage
	LoggedMessagesTagged map[uint16][]TaggedLoggingMessage
	Dropouts             []Dropout
	Data                 []Dataset
	FileCorruption       bool
	CompatFlags          [8]byte
	IncompatFlags        [8]byte
	AppendedOffsets      []uint64
	SyncCount            int
}

// HasDataAppended reports whether the ULog incompatible flag marks appended data.
func (u *ULog) HasDataAppended() bool {
	return u != nil && u.IncompatFlags[0]&0x1 != 0
}

// HasDefaultParameters reports whether the ULog compatibility flag marks defaults.
func (u *ULog) HasDefaultParameters() bool {
	return u != nil && u.CompatFlags[0]&0x1 != 0
}

// DefaultParametersByType returns default parameters for a pyulog-compatible type.
// Type 0 is system, type 1 is current_setup.
func (u *ULog) DefaultParametersByType(defaultType int) map[string]Value {
	if u == nil {
		return nil
	}
	return u.DefaultParameters[defaultType]
}

// Dataset returns the dataset matching name and multiID.
func (u *ULog) Dataset(name string, multiID byte) (*Dataset, bool) {
	if u == nil {
		return nil, false
	}
	for i := range u.Data {
		if u.Data[i].Name == name && u.Data[i].MultiID == multiID {
			return &u.Data[i], true
		}
	}
	return nil, false
}

// SortedInfoKeys returns stable Info map keys.
func (u *ULog) SortedInfoKeys() []string {
	keys := make([]string, 0, len(u.Info))
	for key := range u.Info {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// MessageFormat describes a ULog format message.
type MessageFormat struct {
	Name   string
	Fields []Field
}

// Field is a field as declared in the ULog format section.
type Field struct {
	Type      string
	ArraySize int
	Name      string
}

// FlatField is a primitive field after nested ULog types are flattened.
type FlatField struct {
	Name   string
	Type   string
	Size   int
	Offset int
}

// Dataset holds one logged topic and multi-instance stream.
type Dataset struct {
	Name           string
	MultiID        byte
	MsgID          uint16
	Fields         []FlatField
	TimestampIndex int
	Rows           []Row
}

// MessageSize returns the byte size of one decoded row without trailing padding.
func (d Dataset) MessageSize() int {
	size := 0
	for _, field := range d.Fields {
		size += field.Size
	}
	return size
}

// FieldIndex returns the position of a flattened field.
func (d Dataset) FieldIndex(name string) (int, bool) {
	for i, field := range d.Fields {
		if field.Name == name {
			return i, true
		}
	}
	return -1, false
}

// Row is one decoded ULog data message.
type Row struct {
	Timestamp uint64
	Values    []Value
}

// ValueByName returns a row value by flattened field name.
func (d Dataset) ValueByName(row Row, name string) (Value, bool) {
	idx, ok := d.FieldIndex(name)
	if !ok || idx < 0 || idx >= len(row.Values) {
		return Value{}, false
	}
	return row.Values[idx], true
}

// Value is a typed scalar or raw value decoded from a ULog message.
type Value struct {
	Type string
	Any  any
	Raw  []byte
}

// Int64 returns the value as a signed integer when it is an integer type.
func (v Value) Int64() (int64, bool) {
	switch x := v.Any.(type) {
	case int8:
		return int64(x), true
	case int16:
		return int64(x), true
	case int32:
		return int64(x), true
	case int64:
		return x, true
	case int:
		return int64(x), true
	case uint8:
		return int64(x), true
	case uint16:
		return int64(x), true
	case uint32:
		return int64(x), true
	case uint64:
		if x <= uint64(^uint64(0)>>1) {
			return int64(x), true
		}
	}
	return 0, false
}

// Uint64 returns the value as an unsigned integer when it is a non-negative integer type.
func (v Value) Uint64() (uint64, bool) {
	switch x := v.Any.(type) {
	case uint8:
		return uint64(x), true
	case uint16:
		return uint64(x), true
	case uint32:
		return uint64(x), true
	case uint64:
		return x, true
	case int8:
		if x >= 0 {
			return uint64(x), true
		}
	case int16:
		if x >= 0 {
			return uint64(x), true
		}
	case int32:
		if x >= 0 {
			return uint64(x), true
		}
	case int64:
		if x >= 0 {
			return uint64(x), true
		}
	case int:
		if x >= 0 {
			return uint64(x), true
		}
	}
	return 0, false
}

// Float64 returns the value as a float64 for numeric types.
func (v Value) Float64() (float64, bool) {
	switch x := v.Any.(type) {
	case float32:
		return float64(x), true
	case float64:
		return x, true
	}
	if value, ok := v.Int64(); ok {
		return float64(value), true
	}
	if value, ok := v.Uint64(); ok {
		return float64(value), true
	}
	return 0, false
}

// Bool returns the value as a bool when it is a bool type.
func (v Value) Bool() (bool, bool) {
	x, ok := v.Any.(bool)
	return x, ok
}

// StringValue returns the parsed string when the value is a ULog string.
func (v Value) StringValue() (string, bool) {
	x, ok := v.Any.(string)
	return x, ok
}

// String returns a stable text representation suitable for pyulog-like CLIs.
func (v Value) String() string {
	switch x := v.Any.(type) {
	case nil:
		if len(v.Raw) > 0 {
			return fmt.Sprintf("%x", v.Raw)
		}
		return ""
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case float32:
		return strconv.FormatFloat(float64(x), 'g', -1, 32)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case int8:
		return strconv.FormatInt(int64(x), 10)
	case int16:
		return strconv.FormatInt(int64(x), 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case int:
		return strconv.Itoa(x)
	case uint8:
		return strconv.FormatUint(uint64(x), 10)
	case uint16:
		return strconv.FormatUint(uint64(x), 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	default:
		return fmt.Sprint(x)
	}
}

// Bytes returns the raw byte slice for raw array values.
func (v Value) Bytes() []byte {
	if len(v.Raw) == 0 {
		return nil
	}
	out := make([]byte, len(v.Raw))
	copy(out, v.Raw)
	return out
}

// ChangedParameter records a runtime parameter change.
type ChangedParameter struct {
	Timestamp uint64
	Name      string
	Value     Value
}

// LoggingMessage is a ULog plain logging message.
type LoggingMessage struct {
	LogLevel  byte
	Timestamp uint64
	Message   string
}

// LogLevelString returns pyulog-compatible severity text.
func (m LoggingMessage) LogLevelString() string {
	return logLevelString(m.LogLevel)
}

// TaggedLoggingMessage is a ULog tagged logging message.
type TaggedLoggingMessage struct {
	LogLevel  byte
	Tag       uint16
	Timestamp uint64
	Message   string
}

// LogLevelString returns pyulog-compatible severity text.
func (m TaggedLoggingMessage) LogLevelString() string {
	return logLevelString(m.LogLevel)
}

// Dropout is a ULog dropout event.
type Dropout struct {
	Timestamp uint64
	Duration  uint16
}

func logLevelString(level byte) string {
	switch level {
	case '0':
		return "EMERGENCY"
	case '1':
		return "ALERT"
	case '2':
		return "CRITICAL"
	case '3':
		return "ERROR"
	case '4':
		return "WARNING"
	case '5':
		return "NOTICE"
	case '6':
		return "INFO"
	case '7':
		return "DEBUG"
	default:
		return "UNKNOWN"
	}
}

func newULog() *ULog {
	return &ULog{
		Info:                 map[string]Value{},
		InfoTypes:            map[string]string{},
		InfoMultiple:         map[string][][]Value{},
		InfoMultipleTypes:    map[string]string{},
		InitialParameters:    map[string]Value{},
		DefaultParameters:    map[int]map[string]Value{},
		MessageFormats:       map[string]MessageFormat{},
		LoggedMessagesTagged: map[uint16][]TaggedLoggingMessage{},
	}
}

func trimCString(s string) string {
	if idx := strings.IndexByte(s, 0); idx >= 0 {
		return s[:idx]
	}
	return s
}
