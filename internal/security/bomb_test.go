package security_test

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/investigate"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// bomb returns mappings or sequences of ten levels of ten aliases each: ten
// thousand million items for a reader that expands them.
func bomb(indent string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "%sl0: &l0 [x, x, x, x, x, x, x, x, x, x]\n", indent)
	for i := 1; i <= 10; i++ {
		alias := fmt.Sprintf("*l%d", i-1)
		fmt.Fprintf(&out, "%sl%d: &l%d [%s%s]\n", indent, i, i, strings.Repeat(alias+", ", 9), alias)
	}
	return out.String()
}

// allocated returns the megabytes that do allocates.
func allocated(do func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	do()
	runtime.ReadMemStats(&after)
	return (after.TotalAlloc - before.TotalAlloc) >> 20
}

func TestAliasBombsDoNotExpand(t *testing.T) {
	ctx := context.Background()
	service, _ := newService(t)
	root := project(t, "bombs", map[string]string{
		"src/main/resources/application.yml": bomb("") + "server:\n  servlet:\n    context-path: *l10\n" +
			"spring:\n  <<: *l10\n",
		"openapi.yaml": "openapi: 3.0.3\ninfo: {title: a, version: '1'}\nx-bomb:\n" + bomb("  ") +
			"paths:\n  /a:\n    get:\n      responses: *l10\n",
	})
	if used := allocated(func() {
		id := analyze(t, service, root)
		page, err := service.ListOperations(ctx, app.ListOperationsRequest{ProjectID: id})
		if err != nil || len(page.Items) == 0 {
			t.Fatalf("operations: %d, %v", len(page.Items), err)
		}
	}); used > 400 {
		t.Errorf("the analysis allocated %d MB", used)
	} else {
		t.Logf("analysis: %d MB", used)
	}

	// Everything a scenario needs is here: only the aliases are wrong.
	valid := "schema: apiwitness.scenario/v1\nid: a\nname: a\nsteps:\n  - id: s\n    operation: POST /api/users\n" +
		"    request:\n      body:\n"
	if _, err := scenario.Decode("a.scenario.yaml", []byte(valid+"        name: Ann\n")); err != nil {
		t.Fatal(err)
	}
	var err error
	used := allocated(func() {
		_, err = scenario.Decode("a.scenario.yaml", []byte(valid+bomb("        ")))
	})
	if err == nil || !strings.Contains(err.Error(), "aliases") || used > 50 {
		t.Errorf("allocated %d MB, error %v", used, err)
	}
	if _, err := investigate.Decode([]byte(bomb(""))); err == nil || !strings.Contains(err.Error(), "aliases") {
		t.Errorf("trace: %v", err)
	}
}
