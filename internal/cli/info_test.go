package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRunInfoMatchesPyulogGoldenFiles(t *testing.T) {
	tests := []string{
		"sample",
		"sample_appended",
		"sample_appended_multiple",
	}

	for _, test := range tests {
		t.Run(test, func(t *testing.T) {
			var out bytes.Buffer
			if err := RunInfo(&out, "../../testdata/pyulog/"+test+".ulg", true); err != nil {
				t.Fatal(err)
			}
			expected, err := os.ReadFile("../../testdata/pyulog/" + test + "_info.txt")
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimSpace(out.String()) != strings.TrimSpace(string(expected)) {
				t.Fatalf("unexpected info output\n--- got ---\n%s\n--- want ---\n%s", out.String(), string(expected))
			}
		})
	}
}
