package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/05sec/ulogo/internal/cli"
)

func main() {
	opts := cli.CSVOptions{}
	flag.StringVar(&opts.Messages, "messages", "", "Comma-separated message names")
	flag.StringVar(&opts.Messages, "m", "", "Comma-separated message names")
	flag.StringVar(&opts.Delimiter, "delimiter", ",", "CSV delimiter")
	flag.StringVar(&opts.Delimiter, "d", ",", "CSV delimiter")
	flag.StringVar(&opts.OutputDir, "output", "", "Output directory")
	flag.StringVar(&opts.OutputDir, "o", "", "Output directory")
	flag.IntVar(&opts.StartSec, "time_s", 0, "Start timestamp offset in seconds")
	flag.IntVar(&opts.StartSec, "ts", 0, "Start timestamp offset in seconds")
	flag.IntVar(&opts.EndSec, "time_e", 0, "End timestamp offset in seconds")
	flag.IntVar(&opts.EndSec, "te", 0, "End timestamp offset in seconds")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: ulog2csv [options] file.ulg")
		os.Exit(2)
	}
	if err := cli.RunCSV(os.Stdout, flag.Arg(0), opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
