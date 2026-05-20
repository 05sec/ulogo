package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/05sec/ulogo/internal/cli"
)

func main() {
	verbose := flag.Bool("v", false, "Verbose output")
	flag.BoolVar(verbose, "verbose", false, "Verbose output")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: ulog_info [-v] file.ulg")
		os.Exit(2)
	}
	if err := cli.RunInfo(os.Stdout, flag.Arg(0), *verbose); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
