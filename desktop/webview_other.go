//go:build !windows

package main

import (
	"fmt"
	"os"
)

// missingRuntime is a check of Windows only.
func missingRuntime() string { return "" }

func tell(text string) { fmt.Fprintln(os.Stderr, text) }
