package ulogo

import (
	"path/filepath"
	"reflect"
	"testing"
)

func pyulogFixture(name string) string {
	return filepath.Join("testdata", "pyulog", name)
}

func TestULogComparisonMatchesPyulogIntent(t *testing.T) {
	left, err := Load(pyulogFixture("sample.ulg"))
	if err != nil {
		t.Fatal(err)
	}
	right, err := Load(pyulogFixture("sample.ulg"))
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(left, right) {
		t.Fatal("two parses of the same ULog should be equal")
	}
	if len(left.Data) == 0 || len(left.Data[0].Rows) == 0 {
		t.Fatal("sample.ulg did not produce any rows")
	}

	left.Data[0].Rows[0].Timestamp++
	if reflect.DeepEqual(left, right) {
		t.Fatal("mutating one parsed log should make it different")
	}
}

func TestLoadPyulogUpstreamSamples(t *testing.T) {
	tests := []struct {
		name        string
		minDatasets int
	}{
		{name: "sample.ulg", minDatasets: 15},
		{name: "sample_appended.ulg", minDatasets: 1},
		{name: "sample_appended_multiple.ulg", minDatasets: 1},
		{name: "sample_log_small.ulg", minDatasets: 1},
		{name: "sample_logging_tagged_and_default_params.ulg", minDatasets: 1},
		{name: "sample_px4_events.ulg", minDatasets: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := Load(pyulogFixture(tt.name))
			if err != nil {
				t.Fatal(err)
			}
			if len(log.Data) < tt.minDatasets {
				t.Fatalf("datasets = %d, want at least %d", len(log.Data), tt.minDatasets)
			}
			if log.StartTimestamp == 0 {
				t.Fatal("start timestamp should be populated")
			}
			if log.LastTimestamp < log.StartTimestamp {
				t.Fatalf("last timestamp %d should not be before start timestamp %d", log.LastTimestamp, log.StartTimestamp)
			}
		})
	}
}

func TestLoggingTaggedAndDefaultParametersSample(t *testing.T) {
	log, err := Load(pyulogFixture("sample_logging_tagged_and_default_params.ulg"))
	if err != nil {
		t.Fatal(err)
	}
	if len(log.LoggedMessagesTagged) == 0 {
		t.Fatal("expected tagged logging messages")
	}
	if !log.HasDefaultParameters() {
		t.Fatal("expected default parameter flag")
	}
	if len(log.DefaultParameters) == 0 {
		t.Fatal("expected default parameters")
	}
}

func TestWriteULogCompatibilityContract(t *testing.T) {
	t.Skip("pyulog write_ulog compatibility is intentionally documented before implementation")
}

func TestPX4RollPitchYawCompatibilityContract(t *testing.T) {
	t.Skip("pyulog PX4ULog.add_roll_pitch_yaw compatibility is intentionally documented before implementation")
}

func TestDatabaseULogCompatibilityContract(t *testing.T) {
	t.Skip("pyulog DatabaseULog and migration compatibility are intentionally documented before implementation")
}
