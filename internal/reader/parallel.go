package reader

import (
	"context"
	"runtime"
	"sync"
)

// readers is how many files are read at once. Reading waits on the disk and on
// whatever inspects each opened file, so it goes well beyond the processors.
func readers() int { return max(32, 4*runtime.GOMAXPROCS(0)) }

// forEach calls do for every index below n, several at a time. It returns when
// all calls ended, or as soon as ctx is cancelled: a file already being opened
// cannot be interrupted, so those calls end on their own afterwards. After a
// cancellation the caller must not use what do writes without its own lock.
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
	case <-ctx.Done():
	}
}
