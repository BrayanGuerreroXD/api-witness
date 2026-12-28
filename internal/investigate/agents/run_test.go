package agents

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/fakeagent"
)

func TestAC_IN_8_TimeoutAndCancellationEndTheWholeTree(t *testing.T) {
	program := fakeagent.Build(t)
	stop := errors.New("stopped by the reader of the output")
	tests := []struct {
		name  string
		sleep string
		limit time.Duration
		line  error
		want  error
	}{
		{"timeout", "1m", 15 * time.Second, nil, context.DeadlineExceeded},
		{"cancellation", "1m", time.Minute, nil, context.Canceled},
		{"a violation", "1m", time.Minute, stop, stop},
		{"a child left behind", "", time.Minute, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), tt.limit)
			defer cancel()
			pid := 0
			started := time.Now()
			_, err := Run(ctx, Command{
				Path: program, Dir: t.TempDir(),
				Env: append(os.Environ(), fakeagent.EnvChild+"=1m", fakeagent.EnvSleep+"="+tt.sleep),
			}, func(line []byte) error {
				if id, ok := strings.CutPrefix(strings.TrimSpace(string(line)), "child "); ok {
					pid, _ = strconv.Atoi(id)
					if tt.name == "cancellation" {
						cancel()
					}
				}
				return tt.line
			})
			if !errors.Is(err, tt.want) {
				t.Errorf("error: %v", err)
			}
			if time.Since(started) > 30*time.Second || pid == 0 || !ended(pid) {
				t.Errorf("after %v, child %d is still running", time.Since(started), pid)
			}
		})
	}
}
