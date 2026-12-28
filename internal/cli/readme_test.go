package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var shellBlock = regexp.MustCompile("(?ms)^```(?:sh|powershell)\n(.*?)^```")

// Every apiwitness command and flag shown in a document exists.
func TestDocumentedCommandsExist(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "guides", "*.md"))
	if err != nil || len(files) < 5 {
		t.Fatalf("guides: %v %v", files, err)
	}
	found := 0
	for _, file := range append(files, filepath.Join("..", "..", "README.md")) {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, block := range shellBlock.FindAllStringSubmatch(strings.ReplaceAll(string(data), "\r\n", "\n"), -1) {
			for line := range strings.Lines(block[1]) {
				words := strings.Fields(line)
				if len(words) < 2 || words[0] != "apiwitness" {
					continue
				}
				found++
				checkCommand(t, file, words[1:])
			}
		}
	}
	if found < 30 {
		t.Errorf("only %d commands were read", found)
	}
}

func checkCommand(t *testing.T, file string, words []string) {
	t.Helper()
	command, rest, err := NewRoot(Options{}).Find(words)
	// A group, or the root, that is given a word it does not know.
	if err != nil || (command.HasSubCommands() && len(rest) > 0 && !strings.HasPrefix(rest[0], "-") &&
		command.Name() != "mcp") {
		t.Errorf("%s: no command %q", file, strings.Join(words, " "))
		return
	}
	command.InitDefaultHelpFlag()
	for _, word := range words {
		name, isFlag := strings.CutPrefix(word, "--")
		if strings.HasPrefix(word, "#") {
			return
		}
		name, _, _ = strings.Cut(name, "=")
		if isFlag && command.Flags().Lookup(name) == nil && command.InheritedFlags().Lookup(name) == nil {
			t.Errorf("%s: %q has no flag --%s", file, command.CommandPath(), name)
		}
	}
}
