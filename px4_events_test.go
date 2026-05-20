package ulogo

import (
	"encoding/binary"
	"reflect"
	"testing"
)

func TestPX4EventsMatchesPyulogExpectedMessages(t *testing.T) {
	log, err := Load(pyulogFixture("sample_px4_events.ulg"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := LoggedPX4Events(log)
	if err != nil {
		t.Fatal(err)
	}
	want := []EventMessage{
		{Timestamp: 1710773350346000, LogLevel: "INFO", Message: "logging: opening log file 2024-3-18/14_49_10.ulg"},
		{Timestamp: 1710773365282000, LogLevel: "INFO", Message: "Armed by internal command"},
		{Timestamp: 1710773365282000, LogLevel: "INFO", Message: "Using default takeoff altitude: 2.50 m"},
		{Timestamp: 1710773367094000, LogLevel: "INFO", Message: "Takeoff detected"},
		{Timestamp: 1710773372482000, LogLevel: "INFO", Message: "RTL: start return at 491 m (3 m above destination)"},
		{Timestamp: 1710773372694000, LogLevel: "INFO", Message: "RTL: land at destination"},
		{Timestamp: 1710773378482000, LogLevel: "INFO", Message: "Landing detected"},
		{Timestamp: 1710773380486000, LogLevel: "INFO", Message: "Disarmed by landing"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("PX4 events mismatch\n--- got ---\n%#v\n--- want ---\n%#v", got, want)
	}
}

func TestEventParserProcessesTags(t *testing.T) {
	parser := eventParser{profile: "dev"}

	got := parser.processMessage(`<profile name="dev">visible</profile> <profile name="release">hidden</profile> <profile name="!dev">also hidden</profile> <a>link</a> <param>COM_ARM</param> <unknown>drop</unknown>`, nil)
	want := "visible   link COM_ARM"
	if got != want {
		t.Fatalf("message = %q, want %q", got, want)
	}

	consumed, text, ok := parser.processTag(`<profile name="release">hidden</profile>`)
	if !ok || consumed == 0 || text != "" {
		t.Fatalf("processTag non-profile = %d, %q, %v; want consumed, empty, true", consumed, text, ok)
	}
	if _, _, ok := parser.processTag(`<profile name="dev">unterminated`); ok {
		t.Fatal("unterminated tag ok = true, want false")
	}
}

func TestEventValueDisplayEnumsAndBitfields(t *testing.T) {
	enum := eventEnum{
		Type: "uint8_t",
		Entries: map[string]eventEnumEntry{
			"1": {Description: "one"},
		},
	}
	if got := (eventValue{value: uint8(1), enum: &enum}).display(""); got != "one" {
		t.Fatalf("enum display = %q, want one", got)
	}
	if got := (eventValue{value: uint8(2), enum: &enum}).display(""); got != "(unknown: 2)" {
		t.Fatalf("unknown enum display = %q, want unknown", got)
	}

	bitfield := eventEnum{
		Type:       "uint8_t",
		IsBitfield: true,
		Separator:  ", ",
		Entries: map[string]eventEnumEntry{
			"1": {Description: "first"},
			"4": {Description: "third"},
		},
	}
	if got := (eventValue{value: uint8(5), enum: &bitfield}).display(""); got != "first, third" {
		t.Fatalf("bitfield display = %q, want first, third", got)
	}
	if got := (eventValue{value: uint8(2), enum: &bitfield}).display(""); got != "(unknown: 2)" {
		t.Fatalf("unknown bitfield display = %q, want unknown", got)
	}
}

func TestEventHelpersCoverScalarTypes(t *testing.T) {
	if got := eventLogLevelString(0); got != "EMERGENCY" {
		t.Fatalf("level 0 = %q", got)
	}
	if got := eventLogLevelString(8); got != "PROTOCOL" {
		t.Fatalf("level 8 = %q", got)
	}
	if got := eventLogLevelString(9); got != "DISABLED" {
		t.Fatalf("level 9 = %q", got)
	}
	if got := eventLogLevelString(99); got != "UNKNOWN" {
		t.Fatalf("level 99 = %q", got)
	}

	if got := uint64FromAny(int8(-1)); got != ^uint64(0) {
		t.Fatalf("uint64FromAny(int8(-1)) = %d", got)
	}
	for _, value := range []any{uint16(2), uint32(3), uint64(4), int16(5), int32(6), int64(7), int(8)} {
		if got := uint64FromAny(value); got == 0 {
			t.Fatalf("uint64FromAny(%T) = 0, want non-zero", value)
		}
	}
	if got := uint64FromAny("bad"); got != 0 {
		t.Fatalf("uint64FromAny(string) = %d, want 0", got)
	}

	for _, value := range []any{float32(1), float64(2), uint8(3), uint16(4), uint32(5), uint64(6), int8(7), int16(8), int32(9), int64(10), int(11)} {
		if got := float64FromAny(value); got == 0 {
			t.Fatalf("float64FromAny(%T) = 0, want non-zero", value)
		}
	}
	if got := float64FromAny("bad"); got != 0 {
		t.Fatalf("float64FromAny(string) = %v, want 0", got)
	}
}

func TestDecodeEventBaseValueCoversTypes(t *testing.T) {
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], 0x0102030405060708)
	if got := decodeEventBaseValue("uint64_t", buf[:]).(uint64); got != 0x0102030405060708 {
		t.Fatalf("uint64 decode = %#x", got)
	}
	if got := decodeEventBaseValue("int64_t", buf[:]).(int64); got != 0x0102030405060708 {
		t.Fatalf("int64 decode = %#x", got)
	}
	binary.LittleEndian.PutUint32(buf[:], 0x01020304)
	if got := decodeEventBaseValue("uint32_t", buf[:]).(uint32); got != 0x01020304 {
		t.Fatalf("uint32 decode = %#x", got)
	}
	if got := decodeEventBaseValue("int32_t", buf[:]).(int32); got != 0x01020304 {
		t.Fatalf("int32 decode = %#x", got)
	}
	binary.LittleEndian.PutUint16(buf[:], 0x0102)
	if got := decodeEventBaseValue("uint16_t", buf[:]).(uint16); got != 0x0102 {
		t.Fatalf("uint16 decode = %#x", got)
	}
	if got := decodeEventBaseValue("int16_t", buf[:]).(int16); got != 0x0102 {
		t.Fatalf("int16 decode = %#x", got)
	}
	if got := decodeEventBaseValue("int8_t", []byte{0xfe}).(int8); got != -2 {
		t.Fatalf("int8 decode = %d", got)
	}
	if got := decodeEventBaseValue("unknown", []byte{9}).(uint8); got != 0 {
		t.Fatalf("unknown decode = %d", got)
	}
}
