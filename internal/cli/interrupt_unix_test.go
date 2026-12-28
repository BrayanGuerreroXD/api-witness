//go:build !windows

package cli

import (
	"context"
	"os"
	"syscall"
	"testing"
	"time"
)

// An agent runs in a process group of its own, so only this context ends it.
func TestAC_IN_8_TerminationAndHangupCancelTheInvestigation(t *testing.T) {
	for _, sent := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		t.Run(sent.String(), func(t *testing.T) {
			ctx, stop := (&session{}).interruptible(context.Background())
			defer stop()
			if err := syscall.Kill(os.Getpid(), sent); err != nil {
				t.Fatal(err)
			}
			select {
			case <-ctx.Done():
			case <-time.After(5 * time.Second):
				t.Error("the context was not cancelled")
			}
		})
	}
}
