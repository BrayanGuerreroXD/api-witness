package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func truthOf(t *testing.T, id string) truth {
	t.Helper()
	truths, err := loadTruths(truthDir)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(truths, func(x truth) bool { return x.ID == id })
	return truths[i]
}

// The scorer must punish a tool that is wrong as it punishes an agent: each of
// these answers is what a wrong fact of ApiWitness would lead to.
func TestAC_PR_3_WrongClaimsAreCounted(t *testing.T) {
	tests := []struct {
		name, endpoint, answer string
		fields, statuses       tally
		rules                  tally
		invented               []string
	}{
		{
			name:     "a success read as 201 where PUT answers 200, and a 404 the code cannot give",
			endpoint: "nestjs-update",
			answer: `{"tests":[{"condition":"success","status":201,"response_fields":["article.author"]},
				{"condition":"not_found","status":404},{"condition":"unauthenticated","status":401}]}`,
			fields:   tally{Invented: 1, Missed: 14},
			statuses: tally{Correct: 1, Invented: 2, Missed: 1},
			rules:    tally{Missed: 4},
			invented: []string{"response field article.author", "status 201 success", "status 404 not_found"},
		},
		{
			name:     "a field without its wrapper, a rule of another framework and a default 422",
			endpoint: "fastapi-register",
			answer: "Here it is:\n```json\n" + `{"request_fields":[
				{"in":"body","name":"email","type":"string","rules":["required"]},
				{"in":"body","name":"user.username","type":"str","rules":["required","non-empty","min_length: 3"]}],
				"tests":[{"condition":"invalid_input","status":422},{"condition":"conflict","status":409},
				{"condition":"invalid_input","status":422},{"condition":"server_error","status":500}]}` + "\n```",
			fields:   tally{Correct: 1, Invented: 1, Missed: 7},
			statuses: tally{Correct: 1, Invented: 1, Missed: 2, Undecided: 1},
			rules:    tally{Correct: 2, Invented: 2, Missed: 7},
			invented: []string{"request field email", "rule user.username:min_length=3", "rule user.username:not_blank", "status 409 conflict"},
		},
		{
			name:     "a right status for a wrong reason, a container and undecided names",
			endpoint: "spring-update",
			answer: `{"request_fields":[{"name":"article","type":"object"},{"name":"article.title","rules":["unique","required"]},
				{"in":"path","name":"slug"}],
				"tests":[{"condition":"forbidden","status":401,"response_fields":["$.article.tagList[0]","errors.title","article.cursor.data"]}]}`,
			fields:   tally{Correct: 2, Missed: 15, Undecided: 2},
			statuses: tally{Invented: 1, Missed: 4},
			rules:    tally{Invented: 1, Missed: 3, Undecided: 1},
			invented: []string{"rule article.title:required", "status 401 forbidden"},
		},
	}
	for _, tt := range tests {
		a, err := parseAnswer(tt.answer)
		if err != nil {
			t.Fatal(err)
		}
		s := compareAnswer(truthOf(t, tt.endpoint), a)
		if s.Fields != tt.fields || s.Statuses != tt.statuses || s.Rules != tt.rules {
			t.Errorf("%s: fields %+v statuses %+v rules %+v", tt.name, s.Fields, s.Statuses, s.Rules)
		}
		slices.Sort(s.Invented)
		if !slices.Equal(s.Invented, tt.invented) {
			t.Errorf("%s: invented %q", tt.name, s.Invented)
		}
	}
	if _, err := parseAnswer("I could not tell. {}"); err == nil {
		t.Error("an empty object is not an answer")
	}
}

func TestEveryTruthIsCitedAndComplete(t *testing.T) {
	truths, err := loadTruths(truthDir)
	if err != nil {
		t.Fatal(err)
	}
	frameworks := map[string]int{}
	for _, tr := range truths {
		frameworks[tr.Framework]++
		if len(tr.Request) == 0 || len(tr.Statuses) == 0 || len(tr.Response) == 0 || len(tr.Commit) != 40 ||
			filepath.Base(tr.Repository) != tr.Repository {
			t.Errorf("%s is incomplete", tr.ID)
		}
		for _, f := range tr.Request {
			if len(f.Cite) == 0 {
				t.Errorf("%s: %s has no citation", tr.ID, f.Name)
			}
		}
		for _, s := range tr.Statuses {
			if len(s.Cite) == 0 || len(s.Conditions) == 0 {
				t.Errorf("%s: %d is incomplete", tr.ID, s.Status)
			}
		}
	}
	for name, n := range frameworks {
		if n != 2 {
			t.Errorf("%s has %d endpoints", name, n)
		}
	}
}
