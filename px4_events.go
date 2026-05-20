package ulogo

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/ulikunitz/xz"
	"github.com/ulikunitz/xz/lzma"
)

// EventMessage is a decoded PX4 event log line.
type EventMessage struct {
	Timestamp uint64
	LogLevel  string
	Message   string
}

// LoggedPX4Events decodes PX4 events using metadata embedded in the ULog.
func LoggedPX4Events(log *ULog) ([]EventMessage, error) {
	if log == nil {
		return nil, fmt.Errorf("nil ULog")
	}
	dataset, ok := log.Dataset("event", 0)
	if !ok || len(dataset.Rows) == 0 {
		return nil, nil
	}
	defs, err := embeddedEventDefinitions(log)
	if err != nil {
		return nil, err
	}
	parser := eventParser{definitions: defs, enums: collectEventEnums(defs), profile: "dev"}

	messages := make([]EventMessage, 0, len(dataset.Rows))
	for _, row := range dataset.Rows {
		idValue, ok := dataset.ValueByName(row, "id")
		if !ok {
			continue
		}
		levelValue, ok := dataset.ValueByName(row, "log_levels")
		if !ok {
			continue
		}
		logLevel := (uint64Value(levelValue) >> 4) & 0xf
		if logLevel >= 8 {
			continue
		}
		args := eventArguments(dataset, row)
		event, ok := parser.parse(uint32(uint64Value(idValue)), args)
		if !ok || event.group != "default" {
			continue
		}
		messages = append(messages, EventMessage{
			Timestamp: row.Timestamp,
			LogLevel:  eventLogLevelString(logLevel),
			Message:   event.message,
		})
	}
	return messages, nil
}

func embeddedEventDefinitions(log *ULog) (eventDefinitions, error) {
	hash := log.Info["metadata_events_sha256"].String()
	if len(hash) == 0 || len(hash) > 64 || !isAlphaNum(hash) {
		return eventDefinitions{}, fmt.Errorf("ULog does not contain embedded PX4 event metadata")
	}
	valueSets := log.InfoMultiple["metadata_events"]
	if len(valueSets) == 0 {
		return eventDefinitions{}, fmt.Errorf("ULog does not contain metadata_events")
	}

	var compressed []byte
	for _, value := range valueSets[0] {
		compressed = append(compressed, value.Raw...)
	}
	if len(compressed) == 0 {
		return eventDefinitions{}, fmt.Errorf("metadata_events is empty")
	}

	var reader io.Reader
	xzReader, err := xz.NewReader(bytes.NewReader(compressed))
	if err != nil {
		lzmaReader, lzmaErr := lzma.NewReader(bytes.NewReader(compressed))
		if lzmaErr != nil {
			return eventDefinitions{}, err
		}
		reader = lzmaReader
	} else {
		reader = xzReader
	}
	raw, err := io.ReadAll(reader)
	if err != nil {
		return eventDefinitions{}, err
	}

	var defs eventDefinitions
	if err := json.Unmarshal(raw, &defs); err != nil {
		return eventDefinitions{}, err
	}
	if defs.Version < 1 {
		return eventDefinitions{}, fmt.Errorf("unsupported PX4 event metadata version %d", defs.Version)
	}
	return defs, nil
}

func eventArguments(dataset *Dataset, row Row) []byte {
	var args []byte
	for i := 0; ; i++ {
		value, ok := dataset.ValueByName(row, "arguments["+strconv.Itoa(i)+"]")
		if !ok {
			break
		}
		args = append(args, byte(uint64Value(value)))
	}
	return args
}

type eventDefinitions struct {
	Version    int                       `json:"version"`
	Components map[string]eventComponent `json:"components"`
}

type eventComponent struct {
	Namespace   string                `json:"namespace"`
	Enums       map[string]eventEnum  `json:"enums"`
	EventGroups map[string]eventGroup `json:"event_groups"`
}

type eventGroup struct {
	Events map[string]eventDefinition `json:"events"`
}

type eventDefinition struct {
	Name      string          `json:"name"`
	Message   string          `json:"message"`
	Type      string          `json:"type"`
	Arguments []eventArgument `json:"arguments"`
}

type eventArgument struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type eventEnum struct {
	Type       string                    `json:"type"`
	IsBitfield bool                      `json:"is_bitfield"`
	Separator  string                    `json:"separator"`
	Entries    map[string]eventEnumEntry `json:"entries"`
}

type eventEnumEntry struct {
	Description string `json:"description"`
}

type eventParser struct {
	definitions eventDefinitions
	enums       map[string]eventEnum
	profile     string
}

type parsedEvent struct {
	group   string
	message string
}

func (p eventParser) parse(id uint32, args []byte) (parsedEvent, bool) {
	componentID := int((id >> 24) & 0xff)
	eventSubID := int(id & 0x00ff_ffff)
	component, ok := p.definitions.Components[strconv.Itoa(componentID)]
	if !ok {
		return parsedEvent{}, false
	}
	for groupName, group := range component.EventGroups {
		event, ok := group.Events[strconv.Itoa(eventSubID)]
		if !ok {
			continue
		}
		values := p.decodeArguments(component.Namespace, event, args)
		return parsedEvent{
			group:   groupName,
			message: p.processMessage(event.Message, values),
		}, true
	}
	return parsedEvent{}, false
}

func (p eventParser) decodeArguments(namespace string, event eventDefinition, args []byte) []eventValue {
	values := make([]eventValue, 0, len(event.Arguments))
	offset := 0
	for _, arg := range event.Arguments {
		baseType := arg.Type
		var enum *eventEnum
		if _, ok := eventBaseTypeSizes[baseType]; !ok {
			enumName := baseType
			if !strings.Contains(enumName, "::") {
				enumName = namespace + "::" + enumName
			}
			if found, ok := p.enums[enumName]; ok {
				enum = &found
				baseType = found.Type
			}
		}
		size := eventBaseTypeSizes[baseType]
		if size == 0 || offset+size > len(args) {
			break
		}
		values = append(values, eventValue{
			value: decodeEventBaseValue(baseType, args[offset:offset+size]),
			enum:  enum,
		})
		offset += size
	}
	return values
}

func (p eventParser) processMessage(message string, values []eventValue) string {
	var builder strings.Builder
	for i := 0; i < len(message); {
		switch message[i] {
		case '\\':
			if i+1 < len(message) {
				builder.WriteByte(message[i+1])
				i += 2
				continue
			}
		case '<':
			if consumed, text, ok := p.processTag(message[i:]); ok {
				builder.WriteString(text)
				i += consumed
				continue
			}
		case '{':
			if consumed, text, ok := processEventArgument(message[i:], values); ok {
				builder.WriteString(text)
				i += consumed
				continue
			}
		}
		builder.WriteByte(message[i])
		i++
	}
	return strings.TrimSpace(builder.String())
}

func (p eventParser) processTag(input string) (int, string, bool) {
	match := eventTagPattern.FindStringSubmatchIndex(input)
	if match == nil || match[0] != 0 {
		return 0, "", false
	}
	tagName := input[match[2]:match[3]]
	attrName, attrValue := "", ""
	if match[4] >= 0 {
		attrName = input[match[4]:match[5]]
		attrValue = input[match[6]:match[7]]
	}
	contentStart := match[8]
	endTag := "</" + tagName + ">"
	end := strings.Index(input[contentStart:], endTag)
	if end < 0 {
		return 0, "", false
	}
	content := input[contentStart : contentStart+end]
	consumed := contentStart + end + len(endTag)
	switch tagName {
	case "profile":
		if attrName != "name" {
			return consumed, content, true
		}
		if strings.HasPrefix(attrValue, "!") {
			if p.profile == strings.TrimPrefix(attrValue, "!") {
				return consumed, "", true
			}
			return consumed, content, true
		}
		if p.profile != attrValue {
			return consumed, "", true
		}
		return consumed, content, true
	case "a", "param":
		return consumed, content, true
	default:
		return consumed, "", true
	}
}

func processEventArgument(input string, values []eventValue) (int, string, bool) {
	end := strings.IndexByte(input, '}')
	if end < 0 {
		return 0, "", false
	}
	match := eventArgPattern.FindStringSubmatch(input[1:end])
	if match == nil {
		return 0, "", false
	}
	index, _ := strconv.Atoi(match[1])
	index--
	if index < 0 || index >= len(values) {
		return 0, "", false
	}
	text := values[index].display(match[2])
	if match[3] != "" {
		unit := match[3]
		if unit == "m_v" {
			unit = "m"
		}
		text += " " + unit
	}
	return end + 1, text, true
}

type eventValue struct {
	value any
	enum  *eventEnum
}

func (v eventValue) display(precision string) string {
	if v.enum != nil {
		enumValue := uint64FromAny(v.value)
		if v.enum.IsBitfield {
			return v.displayBitfield(enumValue)
		}
		for entryValue, entry := range v.enum.Entries {
			parsed, err := strconv.ParseUint(entryValue, 10, 64)
			if err == nil && parsed == enumValue {
				return entry.Description
			}
		}
		return fmt.Sprintf("(unknown: %d)", enumValue)
	}
	if precision != "" {
		digits, _ := strconv.Atoi(precision)
		return fmt.Sprintf("%.*f", digits, float64FromAny(v.value))
	}
	return fmt.Sprint(v.value)
}

func (v eventValue) displayBitfield(value uint64) string {
	separator := v.enum.Separator
	if separator == "" {
		separator = "|"
	}
	var parts []string
	for i := 0; i < eventBaseTypeSizes[v.enum.Type]*8; i++ {
		bit := uint64(1 << i)
		if value&bit == 0 {
			continue
		}
		found := false
		for entryValue, entry := range v.enum.Entries {
			parsed, err := strconv.ParseUint(entryValue, 10, 64)
			if err == nil && parsed == bit {
				parts = append(parts, entry.Description)
				found = true
				break
			}
		}
		if !found {
			parts = append(parts, fmt.Sprintf("(unknown: %d)", value))
		}
	}
	return strings.Join(parts, separator)
}

func collectEventEnums(defs eventDefinitions) map[string]eventEnum {
	enums := map[string]eventEnum{}
	for _, component := range defs.Components {
		for name, enum := range component.Enums {
			enums[component.Namespace+"::"+name] = enum
		}
	}
	return enums
}

func decodeEventBaseValue(baseType string, data []byte) any {
	switch baseType {
	case "uint8_t":
		return uint8(data[0])
	case "int8_t":
		return int8(data[0])
	case "uint16_t":
		return binary.LittleEndian.Uint16(data)
	case "int16_t":
		return int16(binary.LittleEndian.Uint16(data))
	case "uint32_t":
		return binary.LittleEndian.Uint32(data)
	case "int32_t":
		return int32(binary.LittleEndian.Uint32(data))
	case "uint64_t":
		return binary.LittleEndian.Uint64(data)
	case "int64_t":
		return int64(binary.LittleEndian.Uint64(data))
	case "float":
		value, _ := decodePrimitive("float", data)
		return value.Any
	default:
		return uint8(0)
	}
}

func eventLogLevelString(level uint64) string {
	switch level {
	case 0:
		return "EMERGENCY"
	case 1:
		return "ALERT"
	case 2:
		return "CRITICAL"
	case 3:
		return "ERROR"
	case 4:
		return "WARNING"
	case 5:
		return "NOTICE"
	case 6:
		return "INFO"
	case 7:
		return "DEBUG"
	case 8:
		return "PROTOCOL"
	case 9:
		return "DISABLED"
	default:
		return "UNKNOWN"
	}
}

func uint64Value(value Value) uint64 {
	return uint64FromAny(value.Any)
}

func uint64FromAny(value any) uint64 {
	switch x := value.(type) {
	case uint8:
		return uint64(x)
	case uint16:
		return uint64(x)
	case uint32:
		return uint64(x)
	case uint64:
		return x
	case int8:
		return uint64(x)
	case int16:
		return uint64(x)
	case int32:
		return uint64(x)
	case int64:
		return uint64(x)
	case int:
		return uint64(x)
	default:
		return 0
	}
}

func float64FromAny(value any) float64 {
	switch x := value.(type) {
	case float32:
		return float64(x)
	case float64:
		return x
	case uint8:
		return float64(x)
	case uint16:
		return float64(x)
	case uint32:
		return float64(x)
	case uint64:
		return float64(x)
	case int8:
		return float64(x)
	case int16:
		return float64(x)
	case int32:
		return float64(x)
	case int64:
		return float64(x)
	case int:
		return float64(x)
	default:
		return 0
	}
}

func isAlphaNum(value string) bool {
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			continue
		}
		return false
	}
	return true
}

var eventBaseTypeSizes = map[string]int{
	"uint8_t":  1,
	"int8_t":   1,
	"uint16_t": 2,
	"int16_t":  2,
	"uint32_t": 4,
	"int32_t":  4,
	"uint64_t": 8,
	"int64_t":  8,
	"float":    4,
}

var (
	eventArgPattern = regexp.MustCompile(`^(\d+)(?::(?:\.(\d+))?)?(m|m_v|m/s|m\^2|C)?$`)
	eventTagPattern = regexp.MustCompile(`^<([a-z]+)(?: ([a-z]+)="([^"]*)")?>(.)`)
)
