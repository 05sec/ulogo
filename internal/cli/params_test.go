package cli

import (
	"bytes"
	"testing"
)

func TestRunParamsMatchesPyulogSmokeCases(t *testing.T) {
	tests := []string{
		"sample",
		"sample_appended",
	}

	for _, test := range tests {
		t.Run(test, func(t *testing.T) {
			var out bytes.Buffer
			if err := RunParams(&out, "../../testdata/pyulog/"+test+".ulg", ParamOptions{}); err != nil {
				t.Fatal(err)
			}
			if out.Len() == 0 {
				t.Fatal("expected parameter output")
			}
		})
	}
}
