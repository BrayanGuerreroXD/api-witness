// Command apiwitness is the command line and MCP entry point.
package main

import (
	"fmt"
	"os"

	"github.com/brayanguerrero/apiwitness/internal/cli"
)

func main() {
	if err := cli.NewRoot(os.Stdout, os.Stderr).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
