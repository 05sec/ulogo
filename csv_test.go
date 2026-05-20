package ulogo

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteDatasetCSVFormatsValuesAndCharArrays(t *testing.T) {
	dataset := Dataset{
		Name:           "example",
		MultiID:        0,
		TimestampIndex: 0,
		Fields: []FlatField{
			{Name: "timestamp", Type: "uint64_t"},
			{Name: "name[0]", Type: "char"},
			{Name: "name[1]", Type: "char"},
			{Name: "temperature", Type: "float"},
		},
		Rows: []Row{
			{
				Timestamp: 500_000,
				Values: []Value{
					{Type: "uint64_t", Any: uint64(500_000)},
					{Type: "char", Any: uint8('A')},
					{Type: "char", Any: uint8('A')},
					{Type: "float", Any: float32(0.5)},
				},
			},
			{
				Timestamp: 1_000_000,
				Values: []Value{
					{Type: "uint64_t", Any: uint64(1_000_000)},
					{Type: "char", Any: uint8('P')},
					{Type: "char", Any: uint8('X')},
					{Type: "float", Any: float32(1.25)},
				},
			},
			{
				Timestamp: 3_000_000,
				Values: []Value{
					{Type: "uint64_t", Any: uint64(3_000_000)},
					{Type: "char", Any: uint8('Z')},
					{Type: "char", Any: uint8(0)},
					{Type: "float", Any: float32(3)},
				},
			},
		},
	}

	var out bytes.Buffer
	if err := WriteDatasetCSV(&out, dataset, ',', 1, 3); err != nil {
		t.Fatal(err)
	}

	want := "timestamp,name,temperature\n1000000,PX,1.25\n"
	if got := out.String(); got != want {
		t.Fatalf("csv output:\n%s\nwant:\n%s", got, want)
	}
}

func TestConvertULogToCSVWritesFilteredDataset(t *testing.T) {
	outputDir := t.TempDir()

	written, err := ConvertULogToCSV("testdata/pyulog/sample.ulg", []string{"sensor_combined"}, outputDir, ',', 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 1 {
		t.Fatalf("written files = %d, want 1: %v", len(written), written)
	}
	if filepath.Dir(written[0]) != outputDir {
		t.Fatalf("output dir = %q, want %q", filepath.Dir(written[0]), outputDir)
	}

	raw, err := os.ReadFile(written[0])
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if !strings.HasPrefix(text, "timestamp,gyro_rad[0],gyro_rad[1],gyro_rad[2]") {
		t.Fatalf("unexpected CSV header: %.120q", text)
	}
	if lineCount := strings.Count(text, "\n"); lineCount < 1000 {
		t.Fatalf("line count = %d, want at least 1000", lineCount)
	}
}
