package security_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// threats are the rows of the threat table of the security spec. The spec is
// not part of a clone, so they are repeated here.
var threats = []string{
	"The analysed repository runs code during analysis",
	"Paths or links escape the project",
	"Repository text gives instructions to the agent",
	"Repository configuration runs hooks in the agent",
	"An agent presents an invention as fact",
	"An agent sends requests without consent",
	"Requests reach a system other than the intended one",
	"Secrets end up in history, logs, or exports",
	"Source or responses run script in the window",
}

var testReference = regexp.MustCompile("`([^`]+\\.(?:go|tsx?)): ([^`]+)`")

func TestEveryThreatHasATestThatExists(t *testing.T) {
	list, err := os.ReadFile("THREATS.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]bool{}
	for line := range strings.Lines(string(list)) {
		cells := strings.Split(line, "|")
		if len(cells) > 3 && testReference.MatchString(line) {
			rows[strings.TrimSpace(cells[1])] = true
		}
	}
	for _, threat := range threats {
		if !rows[threat] {
			t.Errorf("no test is listed for the threat %q", threat)
		}
	}
	for _, reference := range testReference.FindAllStringSubmatch(string(list), -1) {
		file, name := reference[1], reference[2]
		source, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(file)))
		if err != nil {
			t.Errorf("%s: %v", file, err)
			continue
		}
		declared := "func " + name + "("
		if !strings.HasSuffix(file, ".go") {
			declared = `describe("` + name + `"`
		}
		if !strings.Contains(string(source), declared) {
			t.Errorf("%s has no test %q", file, name)
		}
	}
}
