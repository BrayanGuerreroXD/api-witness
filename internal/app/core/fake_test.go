package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

const (
	sourceFile = "src/users.py"
	operation  = "POST /api/users"
	source     = `# users
@route("/api/users")
def create(body):
    return 201
`
)

// fakePack states the facts of the small project above.
type fakePack struct {
	cancel func() // called during extraction, when set
}

func (p *fakePack) Name() string                     { return "fake" }
func (p *fakePack) Capabilities() []packs.Capability { return nil }
func (p *fakePack) Rules() []packs.Rule              { return nil }

func (p *fakePack) Detect(context.Context, *reader.Index) ([]knowledge.Framework, error) {
	return []knowledge.Framework{{Name: "fake", Version: "1.0"}}, nil
}

func (p *fakePack) Extract(ctx context.Context, idx *reader.Index, _ []knowledge.Framework) (knowledge.Extraction, error) {
	if p.cancel != nil {
		p.cancel()
		return knowledge.Extraction{}, ctx.Err()
	}
	if _, ok := idx.File(sourceFile); !ok {
		return knowledge.Extraction{}, nil
	}
	ref := idx.RefLines(sourceFile, 2, 4, "create")
	yes := true
	fact := func(kind knowledge.FactKind, op, subject string, v knowledge.Value) knowledge.Fact {
		return knowledge.Fact{
			ID: knowledge.FactID(kind, op, subject, v), Kind: kind, Operation: op, Subject: subject, Value: v,
			Evidence: []knowledge.Evidence{{Type: knowledge.EvidenceSource, Source: &ref}},
		}
	}
	outcome := func(status int) knowledge.Value {
		return knowledge.Value{Condition: knowledge.ConditionSuccess, Status: status}
	}
	// A contract that disagrees with the code.
	contract := fact(knowledge.KindOutcome, operation, "", outcome(200))
	contract.Evidence = []knowledge.Evidence{{
		Type:     knowledge.EvidenceContract,
		Contract: &knowledge.ContractRef{Path: "api.json", Pointer: "/paths", Hash: "sha256:x"},
	}}
	guess := fact(knowledge.KindAuth, operation, "guess", knowledge.Value{Scheme: "bearer"})
	guess.Evidence, guess.ProposedBy = nil, "someone"
	return knowledge.Extraction{Facts: []knowledge.Fact{
		fact(knowledge.KindOperation, operation, "", knowledge.Value{Method: "POST", Path: "/api/users"}),
		fact(knowledge.KindParameter, operation, "body", knowledge.Value{Location: "body", Name: "body", Schema: "User", Required: &yes}),
		fact(knowledge.KindSchemaField, "", "User.name", knowledge.Value{Type: "string", Required: &yes}),
		fact(knowledge.KindSchemaField, "", "User.email", knowledge.Value{Type: "string", Required: &yes}),
		fact(knowledge.KindSchemaField, "", "User.friend", knowledge.Value{Type: "ref:User"}),
		fact(knowledge.KindConstraint, "", "User.email", knowledge.Value{Rule: "email"}),
		fact(knowledge.KindConstraint, "", "User.name", knowledge.Value{Rule: "size", Args: map[string]string{"max": "5"}}),
		fact(knowledge.KindSchemaField, "", "Created.id", knowledge.Value{Type: "uuid"}),
		fact(knowledge.KindResponseSchema, operation, "", knowledge.Value{Condition: knowledge.ConditionSuccess, Schema: "Created"}),
		fact(knowledge.KindOutcome, operation, "", outcome(201)),
		contract, guess,
	}}, nil
}

type fixture struct {
	*Service
	t       *testing.T
	pack    *fakePack
	options Options
	root    string
	env     map[string]string
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newService(t *testing.T, options Options) *Service {
	t.Helper()
	s, err := New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	t.Setenv(config.HomeEnv, t.TempDir())
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{t: t, pack: &fakePack{}, env: map[string]string{}, root: filepath.Join(t.TempDir(), "users")}
	write(t, filepath.Join(f.root, filepath.FromSlash(sourceFile)), source)
	write(t, filepath.Join(f.root, ".env"), "TOKEN=abc\n")
	registry := &packs.Registry{}
	if err := registry.Register(f.pack); err != nil {
		t.Fatal(err)
	}
	f.options = Options{
		Paths: paths, Registry: registry,
		Getenv:  func(k string) string { return f.env[k] },
		Keyring: &config.MemoryKeyring{},
		Mask:    func(text string) string { return strings.ReplaceAll(text, "201", "***") },
	}
	f.Service = newService(t, f.options)
	return f
}

func (f *fixture) analyze() app.ProjectView {
	f.t.Helper()
	view, err := f.Analyze(context.Background(), app.AnalyzeRequest{Path: f.root}, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	return view
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var known app.Error
	if !errors.As(err, &known) || known.Code != code || known.Hint == "" {
		t.Errorf("want %s with a next step, got %v (hint %q)", code, err, known.Hint)
	}
}
