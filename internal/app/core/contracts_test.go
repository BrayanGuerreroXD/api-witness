package core

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

// springService is the real service over a home of its own and a copy of a
// Spring fixture with files added.
func springService(t *testing.T, fixture string, files map[string]string) (*Service, app.ProjectView) {
	t.Helper()
	t.Setenv(config.HomeEnv, t.TempDir())
	paths, err := config.DefaultPaths()
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(Options{Paths: paths, Keyring: &config.MemoryKeyring{}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	root := filepath.Join(t.TempDir(), fixture)
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "..", "testdata", "spring", fixture))); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		write(t, path, content)
	}
	view, err := s.Analyze(context.Background(), app.AnalyzeRequest{Path: root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return s, view
}

func openapi(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "openapi", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// everythingKnown is every result a contract must not change.
func everythingKnown(t *testing.T, s *Service, id string) string {
	t.Helper()
	ctx := context.Background()
	view, err := s.GetProject(ctx, app.ProjectRequest{ProjectID: id})
	if err != nil {
		t.Fatal(err)
	}
	ops, err := s.ListOperations(ctx, app.ListOperationsRequest{ProjectID: id})
	if err != nil {
		t.Fatal(err)
	}
	gaps, err := s.ListGaps(ctx, app.ListGapsRequest{ProjectID: id})
	if err != nil {
		t.Fatal(err)
	}
	all := []any{view, ops, gaps}
	for _, row := range ops.Items {
		op, err := s.GetOperation(ctx, app.OperationRequest{ProjectID: id, Operation: row.ID})
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, op)
	}
	data, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestAC_OA_1_2_3_TheServiceComparesAndRemoves(t *testing.T) {
	ctx := context.Background()
	s, view := springService(t, "users-mvc", map[string]string{"api/openapi.yaml": openapi(t, "contradictory.yaml")})
	req := app.ContractRequest{ProjectID: view.ID}
	before := everythingKnown(t, s, view.ID)

	if _, err := s.CompareContract(ctx, req); !errors.Is(err, app.Error{Code: app.CodeNotFound}) {
		t.Fatalf("compare without a contract: %v", err)
	}
	info, err := s.ImportContract(ctx, app.ContractRequest{ProjectID: view.ID, Path: "api/openapi.yaml"})
	if err != nil || info.Path != "api/openapi.yaml" || info.Operations != 6 {
		t.Fatalf("import: %+v %v", info, err)
	}
	report, err := s.CompareContract(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	var want struct {
		Different []struct {
			Code string `json:"code"`
		} `json:"different"`
		OnlyInContract []string `json:"only_in_contract"`
	}
	if err := json.Unmarshal([]byte(openapi(t, "contradictory.expected.json")), &want); err != nil {
		t.Fatal(err)
	}
	if !report.Imported || len(report.Different) != len(want.Different) || len(report.OnlyInCode) != 0 ||
		len(report.OnlyInContract) != len(want.OnlyInContract) || report.Matched == 0 {
		t.Fatalf("report: imported %v, %d different, %d only in code, %d only in contract",
			report.Imported, len(report.Different), len(report.OnlyInCode), len(report.OnlyInContract))
	}
	for i, d := range report.Different {
		if d.Code.ID != want.Different[i].Code {
			t.Errorf("difference %d: %s, want %s", i, d.Code.ID, want.Different[i].Code)
		}
		if d.Code.ID == "schema_field:CreateUserRequest.email" &&
			(!slices.Contains(d.Code.Conflicts, d.Contract.ID) || !slices.Contains(d.Contract.Conflicts, d.Code.ID)) {
			t.Error("the conflict is not on both facts")
		}
	}

	if err := s.RemoveContract(ctx, app.ProjectRequest{ProjectID: view.ID}); err != nil {
		t.Fatal(err)
	}
	if after := everythingKnown(t, s, view.ID); after != before {
		t.Error("removing the contract did not restore the previous results")
	}
	if _, err := s.CompareContract(ctx, req); !errors.Is(err, app.Error{Code: app.CodeNotFound}) {
		t.Errorf("compare after removing: %v", err)
	}
}

func TestAC_OA_4_AnInvalidContractChangesNothing(t *testing.T) {
	ctx := context.Background()
	outside := filepath.Join(t.TempDir(), "swagger.yaml")
	write(t, outside, "swagger: '2.0'\n")
	s, view := springService(t, "users-mvc", map[string]string{
		"openapi.yaml": openapi(t, "matching.yaml"), "broken.yaml": "openapi: [", ".env.yaml": openapi(t, "matching.yaml"),
	})
	if _, err := s.ImportContract(ctx, app.ContractRequest{ProjectID: view.ID, Path: "openapi.yaml"}); err != nil {
		t.Fatal(err)
	}
	before := everythingKnown(t, s, view.ID)
	tests := []struct{ path, code, says string }{
		{"", app.CodeInvalidInput, "no contract"},
		{"broken.yaml", app.CodeInvalidInput, "not valid"},
		{outside, app.CodeInvalidInput, "Swagger 2.0"},
		{".env.yaml", app.CodeInvalidInput, "secrets"},
		{"missing.yaml", app.CodeNotFound, "no such contract"},
		{"../up.yaml", app.CodeOutsideProject, ""},
	}
	for _, tt := range tests {
		_, err := s.ImportContract(ctx, app.ContractRequest{ProjectID: view.ID, Path: tt.path})
		if !errors.Is(err, app.Error{Code: tt.code}) || !strings.Contains(err.Error(), tt.says) {
			t.Errorf("%q: %v", tt.path, err)
		}
	}
	if after := everythingKnown(t, s, view.ID); after != before {
		t.Error("a refused contract changed the results")
	}
	report, err := s.CompareContract(ctx, app.ContractRequest{ProjectID: view.ID})
	if err != nil || report.Path != "openapi.yaml" || len(report.Different) != 0 {
		t.Errorf("the imported contract was lost: %+v %v", report.ContractInfo, err)
	}
}

const petsContract = `openapi: 3.0.3
info: {title: Pets, version: "1"}
paths:
  /api/pets/{petId}:
    get:
      parameters:
        - {name: petId, in: path, required: true, schema: {type: integer}}
      responses:
        "200":
          description: A pet
          content: {application/json: {schema: {$ref: "#/components/schemas/Pet"}}}
  /featured:
    get:
      responses:
        "200": {description: The code already has this one}
components:
  schemas:
    Pet:
      type: object
      properties:
        kind: {type: string, enum: [cat, dog]}
`

func TestContractFirstOperationsAreDeclaredByTheContract(t *testing.T) {
	ctx := context.Background()
	s, view := springService(t, "generated-api", map[string]string{"src/main/resources/openapi.yml": petsContract})
	if view.Operations != 2 || len(view.Notes) != 1 || !strings.Contains(view.Notes[0], "1 operations are declared") ||
		!strings.Contains(view.Notes[0], "src/main/resources/openapi.yml") {
		t.Fatalf("operations %d, notes %q", view.Operations, view.Notes)
	}
	op, err := s.GetOperation(ctx, app.OperationRequest{ProjectID: view.ID, Operation: "GET /api/pets/{petId}"})
	if err != nil {
		t.Fatal(err)
	}
	if len(op.Declaration) != 1 || op.Declaration[0].Evidence[0].Contract == nil || len(op.Parameters) != 1 ||
		len(op.SchemaFields) != 1 {
		t.Errorf("operation: %+v", op)
	}
	gaps, err := s.ListGaps(ctx, app.ListGapsRequest{ProjectID: view.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, gap := range gaps.Items {
		if gap.Operation == "" && len(gap.Blocks) == 0 && gap.Reason == "generated_code" {
			t.Errorf("the contract explains this gap: %+v", gap.Gap)
		}
	}

	// A change of the contract alone is noticed, and so is its loss.
	root := filepath.Join(view.Root, "src", "main", "resources", "openapi.yml")
	write(t, root, "openapi: 9\n")
	view2, err := s.Analyze(ctx, app.AnalyzeRequest{Path: view.Root}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if view2.Operations != 1 || view2.Gaps <= view.Gaps || len(view2.Notes) != 1 ||
		!strings.Contains(view2.Notes[0], "could not be read") {
		t.Errorf("operations %d, gaps %d, notes %q", view2.Operations, view2.Gaps, view2.Notes)
	}
}

// The digest of the sources leaves out files over a megabyte.
func TestALargeContractThatChangesIsReadAgain(t *testing.T) {
	ctx := context.Background()
	padding := "x-padding: " + strings.Repeat("a", 2<<20) + "\n"
	const file = "src/main/resources/openapi.yml"
	s, view := springService(t, "generated-api", map[string]string{file: petsContract + padding})
	if view.Operations != 2 {
		t.Fatalf("operations %d, notes %q", view.Operations, view.Notes)
	}
	path := filepath.Join(view.Root, filepath.FromSlash(file))
	write(t, path, strings.Replace(petsContract, "/api/pets/{petId}:", "/api/cats/{petId}:", 1)+padding)
	if _, err := s.Analyze(ctx, app.AnalyzeRequest{Path: view.Root}, nil); err != nil {
		t.Fatal(err)
	}
	ops, err := s.ListOperations(ctx, app.ListOperationsRequest{ProjectID: view.ID, Filter: "cats"})
	if err != nil || ops.Total != 1 {
		t.Fatalf("the change was not read: %+v %v", ops, err)
	}
}

func TestABasePathIsOfferedAndAppliedOnlyWhenAsked(t *testing.T) {
	ctx := context.Background()
	// The fixture serves under /api, which this contract does not say.
	contract := strings.Replace(openapi(t, "matching.yaml"), "servers:\n  - url: http://localhost:8080/api\n", "", 1)
	s, view := springService(t, "users-mvc", map[string]string{"openapi.yaml": contract})
	req := app.ContractRequest{ProjectID: view.ID, Path: "openapi.yaml"}
	report, err := s.CompareContract(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if report.Compared != (app.OperationCounts{OnlyInCode: 5, OnlyInContract: 5}) || report.Matched != 0 ||
		report.Hint == nil || *report.Hint != (app.BasePathHint{Add: "/api", Shared: 5}) {
		t.Fatalf("without the base path: %+v, %d matched, hint %+v", report.Compared, report.Matched, report.Hint)
	}
	req.BasePath = report.Hint.Add
	report, err = s.CompareContract(ctx, req)
	if err != nil || report.Compared != (app.OperationCounts{Both: 5}) || report.Hint != nil ||
		len(report.Different) != 0 || report.BasePath != "/api" {
		t.Errorf("with the base path: %+v %v", report.Compared, err)
	}
	req.BasePath = "C:/Program Files/Git/api"
	if _, err := s.CompareContract(ctx, req); !errors.Is(err, app.Error{Code: app.CodeInvalidInput}) {
		t.Errorf("a rewritten path: %v", err)
	}
}
