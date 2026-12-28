package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestAStoredProgramThatIsGoneIsReportedAndReplaced(t *testing.T) {
	program := filepath.Join(t.TempDir(), "ApiWitness.exe")
	write(t, program, "x")
	gone := filepath.Join(t.TempDir(), "moved", "ApiWitness.exe")

	for _, agent := range []string{"claude", "opencode"} {
		t.Run(agent, func(t *testing.T) {
			f := newShop(t, Options{ServerPath: gone})
			ctx := context.Background()
			request := app.AgentConfigRequest{ProjectID: f.id, Agent: agent}
			view, err := f.AgentConfig(ctx, request)
			if err != nil || view.Stored != "" || view.StoredMissing || view.Written {
				t.Fatalf("before: %+v %v", view, err)
			}
			if _, err := os.Stat(view.Path); err == nil {
				t.Fatal("looking wrote the file")
			}
			request.Write = true
			if view, err = f.AgentConfig(ctx, request); err != nil || view.Stored != gone || !view.StoredMissing {
				t.Fatalf("written: %+v %v", view, err)
			}
			f.opts.ServerPath = program
			if view, err = f.AgentConfig(ctx, request); err != nil || view.Stored != program || view.StoredMissing {
				t.Fatalf("fixed: %+v %v", view, err)
			}
		})
	}
}
