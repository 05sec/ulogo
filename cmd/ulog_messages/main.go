package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/05sec/ulogo/internal/cli"
)

func main() {
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: ulog_messages file.ulg")
		os.Exit(2)
	}
	if err := cli.RunMessages(os.Stdout, flag.Arg(0)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
