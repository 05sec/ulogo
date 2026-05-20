package cli

import (
	"fmt"
	"io"
	"sort"

	"github.com/05sec/ulogo"
)

// ParamOptions controls ulog_params-compatible output.
type ParamOptions struct {
	Delimiter   string
	InitialOnly bool
	Timestamps  bool
	Format      string
	Default     string
}

// RunParams prints parameter output.
func RunParams(w io.Writer, filename string, opts ParamOptions) error {
	if opts.Delimiter == "" {
		opts.Delimiter = ","
	}
	if opts.Format == "" {
		opts.Format = "csv"
	}

	var loadOpts []ulogo.Option
	if opts.InitialOnly {
		loadOpts = append(loadOpts, ulogo.WithMessageFilter([]string{}))
	}
	log, err := ulogo.Load(filename, loadOpts...)
	if err != nil {
		return err
	}

	params := log.InitialParameters
	if opts.Default != "" {
		if !log.HasDefaultParameters() {
			return fmt.Errorf("log does not contain default parameters")
		}
		switch opts.Default {
		case "system":
			params = log.DefaultParametersByType(0)
		case "current_setup":
			params = log.DefaultParametersByType(1)
		default:
			return fmt.Errorf("invalid default parameter set %q", opts.Default)
		}
		opts.InitialOnly = true
	}

	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	switch opts.Format {
	case "csv":
		for _, key := range keys {
			fmt.Fprint(w, key)
			if opts.Timestamps {
				fmt.Fprint(w, opts.Delimiter, params[key].String())
				for _, changed := range log.ChangedParameters {
					if changed.Name == key {
						fmt.Fprint(w, opts.Delimiter, changed.Value.String())
					}
				}
				fmt.Fprint(w, "\ntimestamp", opts.Delimiter, "0")
				for _, changed := range log.ChangedParameters {
					if changed.Name == key {
						fmt.Fprint(w, opts.Delimiter, changed.Timestamp)
					}
				}
				fmt.Fprintln(w)
				continue
			}
			fmt.Fprint(w, opts.Delimiter, params[key].String())
			if !opts.InitialOnly {
				for _, changed := range log.ChangedParameters {
					if changed.Name == key {
						fmt.Fprint(w, opts.Delimiter, changed.Value.String())
					}
				}
			}
			fmt.Fprintln(w)
		}
	case "qgc":
		for _, key := range keys {
			paramType := 6
			if _, ok := params[key].Any.(float32); ok {
				paramType = 9
			}
			if _, ok := params[key].Any.(float64); ok {
				paramType = 9
			}
			fmt.Fprintf(w, "1\t1\t%s\t%s\t%d\n", key, params[key].String(), paramType)
		}
	case "octave":
		for _, key := range keys {
			fmt.Fprintf(w, "# name %s\n# type: scalar\n%s\n", key, params[key].String())
		}
	default:
		return fmt.Errorf("unsupported parameter format %q", opts.Format)
	}
	return nil
}
