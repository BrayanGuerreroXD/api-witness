package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// contractFake answers the contract use cases with one difference.
type contractFake struct {
	*fake
	extra int // more entries only in the contract
}

func (f contractFake) ImportContract(_ context.Context, req app.ContractRequest) (app.ContractInfo, error) {
	f.calls = append(f.calls, "import "+req.ProjectID)
	return app.ContractInfo{Path: req.Path}, nil
}

func (f contractFake) CompareContract(_ context.Context, req app.ContractRequest) (app.ContractReport, error) {
	yes, no := true, false
	source := app.NewFactView(knowledge.Fact{ID: "schema_field:U.email", Kind: knowledge.KindSchemaField,
		Value: knowledge.Value{Required: &yes}, Evidence: []knowledge.Evidence{{Type: knowledge.EvidenceSource,
			Source: &knowledge.SourceRef{Path: "src/U.java", StartLine: 3, EndLine: 3}}}})
	declared := app.NewFactView(knowledge.Fact{ID: "schema_field:U.email@contract", Kind: knowledge.KindSchemaField,
		Value: knowledge.Value{Required: &no}, Evidence: []knowledge.Evidence{{Type: knowledge.EvidenceContract,
			Contract: &knowledge.ContractRef{Path: "api.yaml", Pointer: "/components"}}}})
	report := app.ContractReport{
		ContractInfo: app.ContractInfo{Path: "api.yaml", Version: "3.0.3", Operations: 1},
		Imported:     true, Matched: 2,
		Compared:       app.OperationCounts{Both: 1, OnlyInContract: 1},
		Hint:           &app.BasePathHint{Add: "/api/v1", Shared: 9},
		BasePath:       req.BasePath,
		OnlyInCode:     []app.ContractEntry{},
		OnlyInContract: []app.ContractEntry{{Fact: declared}},
		Different:      []app.ContractDifference{{Code: source, Contract: declared, Fields: []string{"required"}}},
		Gaps:           []app.Gap{{Reason: knowledge.GapDynamicRoute, Message: "route built at run time"}},
	}
	for range f.extra {
		report.OnlyInContract = append(report.OnlyInContract, app.ContractEntry{Fact: declared})
	}
	return report, nil
}

func (f contractFake) RemoveContract(context.Context, app.ProjectRequest) error { return nil }

func runContract(t *testing.T, args ...string) (string, int) {
	t.Helper()
	return runContractWith(t, 0, args...)
}

func runContractWith(t *testing.T, extra int, args ...string) (string, int) {
	t.Helper()
	service := contractFake{fake: newFake(), extra: extra}
	var out, errOut bytes.Buffer
	options := service.options(invocation{}, &out, &errOut)
	options.Open = func(OpenOptions) (app.Service, func() error, error) {
		return service, func() error { return nil }, nil
	}
	code := Run(t.Context(), options, args)
	return out.String() + errOut.String(), code
}

func TestContractCommands(t *testing.T) {
	text, code := runContract(t, "contract", "compare", "api.yaml")
	for _, want := range []string{"Operations: 1 in both, 0 only in code, 1 only in the contract",
		"1 different, 2 matching", "1 operations match; 9 would with --base-path /api/v1. Nothing was changed.",
		"required=true", "at: src/U.java:3", "required=false", "at: api.yaml /components", "route built at run time"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
	if code != ExitOK {
		t.Errorf("exit %d", code)
	}
	if text, code := runContract(t, "contract", "remove"); code != ExitOK || !strings.Contains(text, "removed") {
		t.Errorf("remove: %d %s", code, text)
	}

	text, code = runContract(t, "contract", "compare", "--json")
	var document struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(text), &document); err != nil || code != ExitOK {
		t.Fatalf("%d %s: %v", code, text, err)
	}
	value, err := jsonschema.UnmarshalJSON(bytes.NewReader(document.Data))
	if err != nil {
		t.Fatal(err)
	}
	if err := compileSchema(t, "contract-compare").Validate(value); err != nil {
		t.Errorf("%v\n%s", err, document.Data)
	}
}

func TestLongGroupsAreCutInTheText(t *testing.T) {
	text, code := runContractWith(t, 30, "contract", "compare")
	if code != ExitOK || !strings.Contains(text, "Only in the contract (31)") ||
		!strings.Contains(text, "and 11 more, use --all or --json") {
		t.Errorf("%d\n%s", code, text)
	}
	all, _ := runContractWith(t, 30, "contract", "compare", "--all")
	if strings.Contains(all, "more, use") || strings.Count(all, "schema_field:U.email@contract:") != 31 {
		t.Errorf("--all did not list everything:\n%s", all)
	}
}
