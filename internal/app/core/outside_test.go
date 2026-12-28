package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/config"
)

func TestNoAgentIsStartedForWhatALibraryDecides(t *testing.T) {
	t.Setenv(config.HomeEnv, t.TempDir())
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(t.TempDir(), "edge")
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "..", "testdata", "spring", "edge-cases"))); err != nil {
		t.Fatal(err)
	}
	s := newService(t, Options{Paths: paths})
	ctx := context.Background()
	view, err := s.Analyze(ctx, app.AnalyzeRequest{Path: root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	gaps, err := s.ListGaps(ctx, app.ListGapsRequest{ProjectID: view.ID, Reason: "external_type"})
	if err != nil || len(gaps.Items) == 0 {
		t.Fatalf("gaps: %+v %v", gaps, err)
	}
	gap := gaps.Items[0]
	if !gap.Outside || !strings.Contains(gap.Message, "not in the repository") {
		t.Errorf("gap: %+v", gap)
	}
	_, err = s.Investigate(ctx, app.InvestigateRequest{ProjectID: view.ID, GapID: gap.ID, Agent: "claude"}, nil)
	wantCode(t, err, app.CodeInvalidInput)
}
