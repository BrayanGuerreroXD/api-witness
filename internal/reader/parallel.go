package reader

import (
	"context"
	"runtime"
	"sync"
	"time"
)

// readers is how many files are read at once. Reading waits on the disk and on
// whatever inspects each opened file, so it goes well beyond the processors.
func readers() int { return max(32, 4*runtime.GOMAXPROCS(0)) }

// cancelGrace is how long a cancelled reading waits for the files being read,
// so that none is still open when it returns: Windows does not let an open file
// be removed.
const cancelGrace = 500 * time.Millisecond

// forEach calls do for every index below n, several at a time. It returns when
// all calls ended. A cancellation starts no more calls and waits for the ones
// running, but not beyond cancelGrace: a file that is slow to open cannot be
// interrupted, so that call ends on its own afterwards. After a cancellation the
// caller must not use what do writes without its own lock.
func forEach(ctx context.Context, n int, do func(int)) {
	var wg sync.WaitGroup
	jobs := make(chan int)
	for range min(n, readers()) {
		wg.Go(func() {
			for i := range jobs {
				if ctx.Err() == nil {
					do(i)
				}
			}
		})
	}
feed:
	for i := range n {
		select {
		case jobs <- i:
		case <-ctx.Done():
			break feed
		}
	}
	close(jobs)
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return
	case <-ctx.Done():
	}
	select {
	case <-done:
	case <-time.After(cancelGrace):
	}
}
