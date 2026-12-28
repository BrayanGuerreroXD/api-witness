// Command fakeagent is the program of package fakeagent. It is for tests only.
package main

import (
	"context"
	"os"

	"github.com/brayanguerrero/apiwitness/internal/investigate/fakeagent"
)

func main() {
	os.Exit(fakeagent.Run(context.Background(), os.Getenv, os.Stdout, os.Stderr))
}
