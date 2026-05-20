package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/05sec/ulogo"
)

// CSVOptions controls ulog2csv-compatible conversion.
type CSVOptions struct {
	Messages  string
	OutputDir string
	Delimiter string
	StartSec  int
	EndSec    int
}

// RunCSV converts a ULog file into per-topic CSV files.
func RunCSV(w io.Writer, filename string, opts CSVOptions) error {
	delimiter := ','
	if opts.Delimiter != "" {
		runes := []rune(opts.Delimiter)
		if len(runes) != 1 {
			return fmt.Errorf("delimiter must be one rune")
		}
		delimiter = runes[0]
	}

	var messages []string
	if opts.Messages != "" {
		messages = strings.Split(opts.Messages, ",")
	}
	if opts.OutputDir != "" {
		if err := os.MkdirAll(opts.OutputDir, 0o755); err != nil {
			return err
		}
	}

	written, err := ulogo.ConvertULogToCSV(filename, messages, opts.OutputDir, delimiter, opts.StartSec, opts.EndSec)
	if err != nil {
		return err
	}
	for _, outputName := range written {
		fmt.Fprintf(w, "Writing %s\n", outputName)
	}
	return nil
}
