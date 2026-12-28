package scenario

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func decodeText(t *testing.T, text string) Scenario {
	t.Helper()
	doc, err := Decode("f.yaml", []byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return doc.Scenario
}

func TestAC_SC_1_SavingWithoutChangesLeavesBytes(t *testing.T) {
	for name, text := range map[string]string{
		"spec example":   specExample,
		"windows":        "\ufeff" + strings.ReplaceAll(specExample, "\n", "\r\n"),
		"odd layout":     "# mine\nid: a\nschema: apiwitness.scenario/v1\nname:   'n'\nsteps: [ {id: s, operation: GET /a, always: false} ]",
		"no final break": strings.TrimSuffix(specExample, "\n"),
	} {
		got, err := Update([]byte(text), decodeText(t, text))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != text {
			t.Errorf("%s changed:\n%s", name, got)
		}
	}
}

func TestEncodeIsStableAndReadsBack(t *testing.T) {
	s := decodeText(t, specExample)
	s.Vars = map[string]any{"zeta": "true", "alpha": "123", "mid": 1.5, "text": "a: b # c\nd"}
	s.Steps[0].Assert = append(s.Steps[0].Assert,
		Assertion{Body: "n", Equals: nil, HasEquals: true},
		Assertion{Body: "big", Equals: json.Number("9007199254740993")},
		Assertion{Body: "e", In: []any{"a", json.Number("2"), false}},
	)
	first, err := Encode(s)
	if err != nil {
		t.Fatal(err)
	}
	back := decodeText(t, string(first))
	if same, err := sameScenario(s, back); err != nil || !same {
		t.Fatalf("read back differs (%v):\n%s", err, first)
	}
	second, err := Encode(back)
	if err != nil || !bytes.Equal(first, second) {
		t.Errorf("not stable (%v):\n%s\n%s", err, first, second)
	}
	for _, want := range []string{"equals: null", "equals: 9007199254740993", `alpha: "123"`, `zeta: "true"`, "\nsteps:\n  - id: create-user\n"} {
		if !strings.Contains(string(first), want) {
			t.Errorf("missing %q in\n%s", want, first)
		}
	}
}

const commented = `# Users flow
schema: apiwitness.scenario/v1
id: a
name: Old name # shown in lists
steps:
  # creates
  - id: create
    operation: POST /api/users
    request:
      body: { name: Example, age: 3 } # inline
    assert:
      # the status
      - status: 201
  # reads
  - id: read
    operation: GET /api/users/{id}
    request:
      path: { id: "{{userId}}" }
`

func TestCommentsSurviveEdits(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Scenario)
		from []string // text replaced in the original to get the result
	}{
		{"name", func(s *Scenario) { s.Name = "New name" }, []string{"Old name", "New name"}},
		{"status", func(s *Scenario) { *s.Steps[0].Assert[0].Status = 200 }, []string{"status: 201", "status: 200"}},
		{"flow value", func(s *Scenario) {
			s.Steps[0].Request.Body.(map[string]any)["name"] = "a, b"
		}, []string{"name: Example,", `name: "a, b",`}},
		{"flow key added", func(s *Scenario) { s.Steps[1].Request.Path["x"] = true },
			[]string{`path: { id: "{{userId}}" }`, `path: {"id":"{{userId}}","x":true}`}},
		{"key added", func(s *Scenario) { s.Steps[1].Always = true },
			[]string{"{id}\n", "{id}\n    always: true\n"}},
		{"top key added", func(s *Scenario) { s.Purpose = "Why" }, []string{"# shown in lists\n", "# shown in lists\npurpose: Why\n"}},
		{"assertion added", func(s *Scenario) {
			s.Steps[0].Assert = append(s.Steps[0].Assert, Assertion{Header: "Location", Exists: new(bool)})
		}, []string{"- status: 201\n", "- status: 201\n      - header: Location\n        exists: false\n"}},
		{"step added", func(s *Scenario) { s.Steps = append(s.Steps, Step{ID: "z", Operation: "GET /z"}) },
			[]string{"{{userId}}\" }\n", "{{userId}}\" }\n  - id: z\n    operation: GET /z\n"}},
	}
	for _, tt := range tests {
		for _, eol := range []string{"\n", "\r\n"} {
			s := decodeText(t, commented)
			tt.edit(&s)
			original := strings.ReplaceAll(commented, "\n", eol)
			got, err := Update([]byte(original), s)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.ReplaceAll(strings.Replace(commented, tt.from[0], tt.from[1], 1), "\n", eol)
			if string(got) != want {
				t.Errorf("%s:\n%q\nwant\n%q", tt.name, got, want)
			}
			if !CommentsPreserved([]byte(original), got) {
				t.Errorf("%s: comments reported lost", tt.name)
			}
		}
	}
}

func TestStepsMoveWithTheirComments(t *testing.T) {
	s := decodeText(t, commented)
	s.Steps[0], s.Steps[1] = s.Steps[1], s.Steps[0]
	got, err := Update([]byte(commented), s)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "# reads\n  - id: read") || !strings.Contains(string(got), "# creates\n  - id: create") {
		t.Errorf("comments did not move:\n%s", got)
	}
	if same, _ := sameScenario(s, decodeText(t, string(got))); !same {
		t.Errorf("wrong result:\n%s", got)
	}
}

func TestCommentLossIsReported(t *testing.T) {
	s := decodeText(t, commented)
	s.Steps = s.Steps[:1]
	got, err := Update([]byte(commented), s)
	if err != nil {
		t.Fatal(err)
	}
	if CommentsPreserved([]byte(commented), got) {
		t.Errorf("the comment of the removed step is gone but not reported:\n%s", got)
	}
	if !strings.Contains(string(got), "# inline") {
		t.Errorf("other comments were lost:\n%s", got)
	}
}
