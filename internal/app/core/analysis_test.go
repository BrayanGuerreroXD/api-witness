package core

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

func TestAC_RD_7_CancelledAnalysisStopsWithinOneSecond(t *testing.T) {
	f := newFixture(t)
	for i := range 2000 {
		name := fmt.Sprintf("Type%04d", i)
		write(t, filepath.Join(f.root, "src", "main", fmt.Sprintf("p%02d", i%50), name+".java"),
			"package p;\n\npublic class "+name+" {\n    private String name;\n\n    public String getName() {\n"+
				"        return name;\n    }\n}\n")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var cancelled time.Time
	_, err := f.Analyze(ctx, app.AnalyzeRequest{Path: f.root}, func(p app.Progress) {
		if p.Stage == "reading" && p.Done >= 100 && cancelled.IsZero() {
			cancelled = time.Now()
			cancel()
		}
	})
	if cancelled.IsZero() {
		t.Fatalf("the analysis was never cancelled: %v", err)
	}
	if took := time.Since(cancelled); took > time.Second {
		t.Errorf("stopping took %s", took)
	}
	wantCode(t, err, app.CodeCancelled)
}

func TestLookupRangeCoversDecoratorsOfATypeScriptMethod(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "users.ts"), `export class Users {
  @Get(':id')
  // reads one user
  @Roles('admin')
  one(id: string) {
    return id;
  }
}
`)
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	index, err := reader.Build(context.Background(), root, reader.Options{}, reader.NewMemoryCache(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := lookup{index}.Symbol("users.ts", "one")
	if len(got) != 1 || got[0].StartLine != 2 || got[0].EndLine != 7 {
		t.Errorf("range = %+v", got)
	}
}
