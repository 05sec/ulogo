package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunCSVMatchesPyulogSmokeCase(t *testing.T) {
	outputDir := t.TempDir()
	if err := RunCSV(os.Stdout, "../../testdata/pyulog/sample.ulg", CSVOptions{
		Messages:  "sensor_combined",
		OutputDir: outputDir,
	}); err != nil {
		t.Fatal(err)
	}
	outputFile := filepath.Join(outputDir, "sample_sensor_combined_0.csv")
	info, err := os.Stat(outputFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Fatal("expected non-empty CSV output")
	}
}
