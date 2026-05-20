package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRunMessagesMatchesPyulogGoldenFiles(t *testing.T) {
	tests := []string{
		"sample",
		"sample_appended",
		"sample_px4_events",
	}

	for _, test := range tests {
		t.Run(test, func(t *testing.T) {
			var out bytes.Buffer
			if err := RunMessages(&out, "../../testdata/pyulog/"+test+".ulg"); err != nil {
				t.Fatal(err)
			}
			expected, err := os.ReadFile("../../testdata/pyulog/" + test + "_messages.txt")
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimSpace(out.String()) != strings.TrimSpace(string(expected)) {
				t.Fatalf("unexpected messages output\n--- got ---\n%s\n--- want ---\n%s", out.String(), string(expected))
			}
		})
	}
}
