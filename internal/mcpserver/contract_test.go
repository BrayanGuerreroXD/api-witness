package mcpserver_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

func TestCompareContractReadsOnlyTheProject(t *testing.T) {
	f := newFixture(t)
	contract, err := os.ReadFile(filepath.Join("..", "..", "testdata", "openapi", "contradictory.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(f.root, "openapi.yaml"), string(contract))
	outside := filepath.Join(f.outside, "api.yaml")
	write(t, outside, "openapi: 3.0.0\ninfo: {title: "+canary+", version: '1'}\npaths: {/"+canary+": {get: {responses: {}}}}\n")
	session := connect(t, f.service, f.project)

	res, text := call(t, session, "compare_contract", args{})
	if failure := structured[app.Error](t, res); failure.Code != app.CodeNotFound {
		t.Errorf("without a contract: %s", text)
	}
	res, text = call(t, session, "compare_contract", args{"path": "openapi.yaml"})
	if res.IsError || !strings.Contains(text, "only in the contract") {
		t.Fatalf("compare: %s", text)
	}
	report := structured[struct {
		Different []app.ContractDifference `json:"different"`
		Total     int                      `json:"total_different"`
		Imported  bool                     `json:"imported"`
	}](t, res)
	if len(report.Different) == 0 || report.Total != len(report.Different) || report.Imported {
		t.Errorf("report: %d of %d, imported %v", len(report.Different), report.Total, report.Imported)
	}
	for _, path := range []string{outside, filepath.ToSlash(outside), "../outside/api.yaml", `..\outside\api.yaml`} {
		res, text := call(t, session, "compare_contract", args{"path": path})
		if !res.IsError || strings.Contains(text, canary) {
			t.Errorf("%q was read: %s", path, text)
		}
	}
}

func TestCompareContractOffersABasePath(t *testing.T) {
	f := newFixture(t)
	write(t, filepath.Join(f.root, "openapi.yaml"), "openapi: 3.0.3\ninfo: {title: t, version: '1'}\n"+
		"paths: {/users: {get: {responses: {}}, post: {responses: {}}}}\n")
	session := connect(t, f.service, f.project)

	_, text := call(t, session, "compare_contract", args{"path": "openapi.yaml"})
	if !strings.Contains(text, `"base_path_hint":{"add":"/api","shared":2}`) {
		t.Errorf("no hint: %s", text)
	}
	_, text = call(t, session, "compare_contract", args{"path": "openapi.yaml", "base_path": "/api"})
	if !strings.Contains(text, "Operations: 2 in both") {
		t.Errorf("with the base path: %s", text)
	}
}
