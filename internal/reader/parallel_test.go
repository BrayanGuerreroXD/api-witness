package reader

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestAC_RD_7_CancelWaitsForTheFilesBeingRead(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var open atomic.Int32
	forEach(ctx, 100, func(int) {
		open.Add(1)
		defer open.Add(-1)
		cancel()
		time.Sleep(50 * time.Millisecond)
	})
	if n := open.Load(); n != 0 {
		t.Errorf("%d calls still running", n)
	}
}

func TestAC_RD_7_CancelDoesNotWaitForAStuckFile(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	release := make(chan struct{})
	defer close(release)
	start := time.Now()
	forEach(ctx, 1, func(int) {
		cancel()
		<-release
	})
	if took := time.Since(start); took > time.Second {
		t.Errorf("returned after %s", took)
	}
}
