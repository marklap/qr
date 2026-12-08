package main

import (
	"fmt"
	"os"

	"github.com/marklap/qr/cmd"
)

func main() {
	streams := cmd.Streams{
		In:           os.Stdin,
		Out:          os.Stdout,
		Err:          os.Stderr,
		InIsTerminal: stdinIsTerminal(),
	}
	if err := cmd.NewRootCmd(streams).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func stdinIsTerminal() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
