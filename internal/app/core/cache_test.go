package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// The cached facts and freshness must follow what another process writes and
// what changes in the sources.
func TestCachedFactsStayCorrect(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	file := filepath.Join(f.root, filepath.FromSlash(sourceFile))
	settled := time.Now().Add(-time.Hour)
	if err := os.Chtimes(file, settled, settled); err != nil {
		t.Fatal(err)
	}
	id := f.analyze().ID
	read := func() app.OperationView {
		t.Helper()
		view, err := f.GetOperation(ctx, app.OperationRequest{ProjectID: id, Operation: operation})
		if err != nil {
			t.Fatal(err)
		}
		return view
	}
	if view := read(); view.StaleFacts != 0 {
		t.Fatalf("stale before any change: %d", view.StaleFacts)
	}
	read() // answered from what is kept

	other := newService(t, f.options)
	accepted := read().Auth[0]
	if _, err := other.AcceptHypothesis(ctx, app.FactRequest{ProjectID: id, FactID: accepted.ID}); err != nil {
		t.Fatal(err)
	}
	if !read().Auth[0].Accepted {
		t.Error("the change of another process was not seen")
	}

	write(t, file, source+"\n# more\n")
	write(t, file, "# users\n@route(\"/api/users\")\ndef create(body):\n    return 202\n")
	if view := read(); view.StaleFacts == 0 {
		t.Error("a changed source left the facts fresh")
	}
}
