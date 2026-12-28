package agents

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
)

const (
	// maxOutput is the most output of an agent that is read.
	maxOutput = 32 << 20
	// keptErrors is the end of standard error that is kept.
	keptErrors = 4 << 10
	// drain is how long pipes may stay open after the agent ended.
	drain = 2 * time.Second
)

// Output is what an agent wrote.
type Output struct {
	Stdout []byte
	Stderr string // only its end
}

// Run starts an agent and waits for it. Every process it started ends with it,
// and when ctx ends they are all killed (IN-15). An error of line stops the
// agent and is returned.
func Run(ctx context.Context, c Command, line func([]byte) error) (Output, error) {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	read, write, err := os.Pipe()
	if err != nil {
		return Output{}, fmt.Errorf("open a pipe: %w", err)
	}
	defer func() { _ = read.Close() }()

	var errs tail
	cmd := exec.CommandContext(ctx, c.Path, c.Args...)
	cmd.Dir, cmd.Env = c.Dir, c.Env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(c.Stdin), write, &errs
	cmd.WaitDelay = drain
	var group atomic.Pointer[processGroup]
	cmd.Cancel = func() error {
		if g := group.Load(); g != nil {
			return g.kill()
		}
		return cmd.Process.Kill()
	}
	prepare(cmd)
	if err := cmd.Start(); err != nil {
		return Output{}, errors.Join(fmt.Errorf("start the agent: %w", err), write.Close())
	}
	_ = write.Close()
	g, err := enclose(cmd.Process.Pid)
	if err != nil {
		failed := errors.Join(fmt.Errorf("enclose the agent: %w", err), cmd.Process.Kill(), cmd.Wait())
		if cause := context.Cause(ctx); cause != nil {
			return Output{}, cause // it was cancelled while it started
		}
		return Output{}, failed
	}
	defer g.close()
	group.Store(g)
	if ctx.Err() != nil {
		_ = g.kill()
	}

	var out []byte
	done := make(chan struct{})
	go func() {
		defer close(done)
		lines := bufio.NewReader(io.LimitReader(read, maxOutput))
		for {
			text, err := lines.ReadBytes('\n')
			if len(text) > 0 {
				out = append(out, text...)
				if line != nil {
					if lineErr := line(text); lineErr != nil {
						stop(lineErr)
						line = nil
					}
				}
			}
			if err != nil {
				_, _ = io.Copy(io.Discard, read)
				return
			}
		}
	}()
	waited := cmd.Wait()
	_ = g.kill() // processes the agent left behind
	<-done
	result := Output{Stdout: out, Stderr: string(errs.data)}
	if cause := context.Cause(ctx); cause != nil {
		return result, cause
	}
	if waited != nil && !errors.Is(waited, exec.ErrWaitDelay) {
		return result, fmt.Errorf("the agent failed: %w", waited)
	}
	return result, nil
}

// tail keeps the end of what is written to it.
type tail struct{ data []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.data = append(t.data, p...)
	if len(t.data) > keptErrors {
		t.data = t.data[len(t.data)-keptErrors:]
	}
	return len(p), nil
}
