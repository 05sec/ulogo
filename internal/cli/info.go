package cli

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/05sec/ulogo"
)

// RunInfo prints pyulog-compatible log information.
func RunInfo(w io.Writer, filename string, verbose bool) error {
	log, err := ulogo.Load(filename)
	if err != nil {
		return err
	}
	PrintInfo(w, log, verbose)
	return nil
}

// PrintInfo prints pyulog-compatible log information for a parsed ULog.
func PrintInfo(w io.Writer, log *ulogo.ULog, verbose bool) {
	if log.FileCorruption {
		fmt.Fprintln(w, "Warning: file has data corruption(s)")
	}

	startH, startM, startS := hms(int(log.StartTimestamp / 1_000_000))
	durationH, durationM, durationS := hms(int((log.LastTimestamp - log.StartTimestamp) / 1_000_000))
	fmt.Fprintf(w, "Logging start time: %d:%02d:%02d, duration: %d:%02d:%02d\n",
		startH, startM, startS, durationH, durationM, durationS)

	if len(log.Dropouts) == 0 {
		fmt.Fprintln(w, "No Dropouts")
	} else {
		total := 0
		maxDuration := 0
		for _, dropout := range log.Dropouts {
			duration := int(dropout.Duration)
			total += duration
			if duration > maxDuration {
				maxDuration = duration
			}
		}
		mean := total / len(log.Dropouts)
		fmt.Fprintf(w, "Dropouts: count: %d, total duration: %.1f s, max: %d ms, mean: %d ms\n",
			len(log.Dropouts), float64(total)/1000, maxDuration, mean)
	}

	fmt.Fprintln(w, "Info Messages:")
	for _, key := range log.SortedInfoKeys() {
		if strings.HasPrefix(key, "perf_") && !verbose {
			continue
		}
		fmt.Fprintf(w, " %s: %s\n", key, log.Info[key].String())
	}

	if len(log.InfoMultiple) > 0 {
		keys := make([]string, 0, len(log.InfoMultiple))
		for key := range log.InfoMultiple {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		if verbose {
			fmt.Fprintln(w, "Info Multiple Messages:")
			for _, key := range keys {
				fmt.Fprintf(w, " %s: %s\n", key, pythonListRepr(log.InfoMultiple[key]))
			}
		} else {
			parts := make([]string, 0, len(keys))
			for _, key := range keys {
				parts = append(parts, fmt.Sprintf("[%s: %d]", key, len(log.InfoMultiple[key])))
			}
			fmt.Fprintf(w, "Info Multiple Messages: %s\n", strings.Join(parts, ", "))
		}
	}

	fmt.Fprintln(w)
	fmt.Fprintf(w, "%-41s %7s, %10s\n", "Name (multi id, message size in bytes)", "number of data points", "total bytes")

	data := append([]ulogo.Dataset(nil), log.Data...)
	sort.Slice(data, func(i, j int) bool {
		return data[i].Name+fmt.Sprint(data[i].MultiID) < data[j].Name+fmt.Sprint(data[j].MultiID)
	})
	for _, dataset := range data {
		size := dataset.MessageSize()
		count := len(dataset.Rows)
		nameID := fmt.Sprintf("%s (%d, %d)", dataset.Name, dataset.MultiID, size)
		fmt.Fprintf(w, " %-40s %7d %10d\n", nameID, count, size*count)
	}
}

func hms(totalSeconds int) (int, int, int) {
	minutes, seconds := totalSeconds/60, totalSeconds%60
	hours, minutes := minutes/60, minutes%60
	return hours, minutes, seconds
}

func pythonListRepr(valueSets [][]ulogo.Value) string {
	sets := make([]string, 0, len(valueSets))
	for _, values := range valueSets {
		items := make([]string, 0, len(values))
		for _, value := range values {
			items = append(items, pythonValueRepr(value))
		}
		sets = append(sets, "["+strings.Join(items, ", ")+"]")
	}
	return "[" + strings.Join(sets, ", ") + "]"
}

func pythonValueRepr(value ulogo.Value) string {
	if s, ok := value.Any.(string); ok {
		return pythonStringRepr(s)
	}
	if len(value.Raw) > 0 {
		return "b" + pythonStringRepr(string(value.Raw))
	}
	return value.String()
}

func pythonStringRepr(value string) string {
	var builder strings.Builder
	builder.WriteByte('\'')
	for _, r := range value {
		switch r {
		case '\\':
			builder.WriteString(`\\`)
		case '\'':
			builder.WriteString(`\'`)
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				builder.WriteString(`\x`)
				builder.WriteString(strconv.FormatInt(int64(r), 16))
			} else {
				builder.WriteRune(r)
			}
		}
	}
	builder.WriteByte('\'')
	return builder.String()
}
