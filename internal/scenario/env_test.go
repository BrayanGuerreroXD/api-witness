package scenario

import (
	"slices"
	"strings"
	"testing"
)

func TestEnvironmentNamesAreCheckedAgainstTheEnvironment(t *testing.T) {
	doc, err := Decode("s", []byte(`schema: apiwitness.scenario/v1
id: s
name: s
vars:
  who: "{{env.tenant}}"
steps:
  - id: a
    operation: GET /a
    request:
      headers: {X-Key: "{{env.key}}"}
    assert:
      - body: name
        equals: "{{env.tenant}}"
`))
	if err != nil {
		t.Fatal(err)
	}
	if got := EnvNames(doc.Scenario); !slices.Equal(got, []string{"key", "tenant"}) {
		t.Errorf("names = %v", got)
	}
	issues := doc.CheckEnvironment("local", []string{"tenant"})
	if len(issues) != 1 || issues[0].StepID != "a" || issues[0].Line == 0 || !strings.Contains(issues[0].Message, "key") {
		t.Errorf("issues = %+v", issues)
	}
	if got := doc.CheckEnvironment("local", []string{"tenant", "key"}); got != nil {
		t.Errorf("declared names are reported: %+v", got)
	}
}
