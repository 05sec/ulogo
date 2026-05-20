package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/05sec/ulogo/internal/cli"
)

func main() {
	opts := cli.ParamOptions{}
	flag.StringVar(&opts.Delimiter, "l", ",", "CSV delimiter")
	flag.StringVar(&opts.Delimiter, "delimiter", ",", "CSV delimiter")
	flag.BoolVar(&opts.InitialOnly, "initial", false, "Only extract initial parameters")
	flag.BoolVar(&opts.InitialOnly, "i", false, "Only extract initial parameters")
	flag.BoolVar(&opts.Timestamps, "timestamps", false, "Extract changed parameters with timestamps")
	flag.BoolVar(&opts.Timestamps, "t", false, "Extract changed parameters with timestamps")
	flag.StringVar(&opts.Format, "format", "csv", "csv|octave|qgc")
	flag.StringVar(&opts.Format, "f", "csv", "csv|octave|qgc")
	flag.StringVar(&opts.Default, "default", "", "system|current_setup")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: ulog_params [options] file.ulg")
		os.Exit(2)
	}
	if err := cli.RunParams(os.Stdout, flag.Arg(0), opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
