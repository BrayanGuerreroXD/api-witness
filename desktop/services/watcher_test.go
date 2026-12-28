package services

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/app/core"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

func newCore(t *testing.T, paths config.Paths) *core.Service {
	t.Helper()
	service, err := core.New(core.Options{Paths: paths})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = service.Close() })
	return service
}

// TestAC_AR_5_AChangeByAnotherProcessIsSeenInTime writes with a second service
// instance, as the command line does, and polls like the window: every second.
func TestAC_AR_5_AChangeByAnotherProcessIsSeenInTime(t *testing.T) {
	ctx := context.Background()
	t.Setenv(config.HomeEnv, t.TempDir())
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(t.TempDir(), "users")
	source := filepath.Join(folder, "Users.java")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("class Users {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	window, other := newCore(t, paths), newCore(t, paths)
	view, err := other.Analyze(ctx, app.AnalyzeRequest{Path: folder}, nil)
	if err != nil {
		t.Fatal(err)
	}
	watcher := NewWatcher(window)
	seen, err := watcher.Changes(ctx, app.ChangesRequest{ProjectID: view.ID})
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(source, []byte("class Users { int id; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := other.Analyze(ctx, app.AnalyzeRequest{Path: folder}, nil); err != nil {
		t.Fatal(err)
	}
	written := time.Now()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for range ticker.C {
		set, err := watcher.Changes(ctx, app.ChangesRequest{ProjectID: view.ID, SinceID: seen.LastID})
		if err != nil {
			t.Fatal(err)
		}
		late := time.Since(written) > 2*time.Second
		if len(set.Changes) > 0 && !late {
			return
		}
		if late {
			t.Fatalf("not seen within two seconds: %+v", set)
		}
	}
}
