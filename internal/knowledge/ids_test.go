package knowledge

import (
	"slices"
	"testing"
)

func TestFactIDsAreReadableAndStable(t *testing.T) {
	op := OperationID("post", "api/users")
	if op != "POST /api/users" {
		t.Fatalf("operation id %q", op)
	}
	tests := []struct {
		kind               FactKind
		operation, subject string
		value              Value
		want               string
	}{
		{KindOutcome, op, "", Value{Condition: ConditionSuccess, Status: 201}, "outcome:POST /api/users:success:201"},
		{KindOutcome, op, "success", Value{Condition: ConditionSuccess, Status: 201}, "outcome:POST /api/users:success:201"},
		{KindConstraint, "", "CreateUserRequest.name", Value{Rule: "not_blank"}, "constraint:CreateUserRequest.name:not_blank"},
		{KindResponseSchema, op, "", Value{Condition: ConditionSuccess, Schema: "User"}, "response_schema:POST /api/users:success"},
		{KindOperation, op, op, Value{}, "operation:POST /api/users"},
		{KindOperation, "", "", Value{Method: "POST", Path: "/api/users"}, "operation:POST /api/users"},
		{KindParameter, op, "", Value{Location: "path", Name: "id"}, "parameter:POST /api/users:path.id"},
		{KindSchemaField, "", "User.email", Value{Type: "string"}, "schema_field:User.email"},
		{KindCall, "", "A.create", Value{To: "B.register"}, "call:A.create:B.register"},
		{KindAuth, op, "", Value{Scheme: "bearer"}, "auth:POST /api/users:bearer"},
	}
	for _, tt := range tests {
		if got := FactID(tt.kind, tt.operation, tt.subject, tt.value); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
	if a, b := GapID(GapDynamicRoute, op, "A.b", "A.java"), GapID(GapDynamicRoute, op, "A.b", "A.java"); a != b || len(a) != 12 {
		t.Errorf("gap ids %q and %q", a, b)
	}
}

func TestHashSnippetIgnoresLineEndingsAndTrailingSpaces(t *testing.T) {
	base := HashSnippet("a\n  b\n")
	for _, same := range []string{"a\r\n  b\r\n", "a \t\n  b  ", "a\r  b"} {
		if HashSnippet(same) != base {
			t.Errorf("%q changed the hash", same)
		}
	}
	for _, different := range []string{"a\nb\n", "a\n\n  b", " a\n  b"} {
		if HashSnippet(different) == base {
			t.Errorf("%q kept the hash", different)
		}
	}
}

func TestParseType(t *testing.T) {
	valid := append(ScalarTypes(), "array<string>", "map<array<ref:User>>", "ref:Page<User>")
	for _, s := range valid {
		parsed, err := ParseType(s)
		if err != nil || parsed.String() != s {
			t.Errorf("%q: %q, %v", s, parsed, err)
		}
	}
	for _, s := range []string{"", "String", "array", "array<>", "array<string", "list<string>", "ref:", "ref:A B", "ref:A>"} {
		if ValidType(s) {
			t.Errorf("%q accepted", s)
		}
	}
}

func TestConditions(t *testing.T) {
	c := ExceptionCondition("DuplicateEmail")
	if symbol, ok := c.ExceptionSymbol(); !ok || symbol != "DuplicateEmail" || !c.Valid() {
		t.Errorf("exception condition %q", c)
	}
	for _, bad := range []Condition{"", "exception:", "other"} {
		if bad.Valid() {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestSortExtractionIsStable(t *testing.T) {
	a := Extraction{
		Facts: []Fact{{ID: "b", Conflicts: []string{"z", "a"}}, {ID: "a"}},
		Gaps:  []Gap{{ID: "g2"}, {ID: "g1", Blocks: []string{"y", "x"}}},
	}
	SortExtraction(&a)
	if a.Facts[0].ID != "a" || a.Gaps[0].ID != "g1" ||
		!slices.IsSorted(a.Facts[1].Conflicts) || !slices.IsSorted(a.Gaps[0].Blocks) {
		t.Errorf("not sorted: %+v", a)
	}
}
