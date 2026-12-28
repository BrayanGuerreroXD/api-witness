package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"sync"
	"time"
)

// check is one independent verification step.
type check struct {
	name string
	run  func(ctx context.Context) ([]byte, error)
}

type result struct {
	output  []byte
	err     error
	elapsed time.Duration
}

// runChecks runs all checks at the same time, then writes one line per check
// in the given order, followed by the output of the failed ones. It reports
// whether every check passed.
func runChecks(ctx context.Context, checks []check, w io.Writer) bool {
	results := make([]result, len(checks))
	var wg sync.WaitGroup
	for i, c := range checks {
		wg.Go(func() {
			start := time.Now()
			output, err := c.run(ctx)
			results[i] = result{output: output, err: err, elapsed: time.Since(start)}
		})
	}
	wg.Wait()

	ok := true
	for i, r := range results {
		status := "ok  "
		if r.err != nil {
			status, ok = "FAIL", false
		}
		fmt.Fprintf(w, "%s %s (%s)\n", status, checks[i].name, r.elapsed.Round(time.Millisecond))
		if r.err == nil {
			continue
		}
		if output := bytes.TrimRight(r.output, "\r\n"); len(output) > 0 {
			fmt.Fprintf(w, "%s\n", output)
		}
		fmt.Fprintf(w, "error: %v\n", r.err)
	}
	return ok
}
