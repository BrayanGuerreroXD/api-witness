package main

import (
	"context"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseWritesThePageAndItsAddress(t *testing.T) {
	f := newFake(t)
	if err := run(context.Background(), []string{"-version", "1.2.3"}, io.Discard, f.run); err != nil {
		t.Fatal(err)
	}
	notes, err := os.ReadFile(f.file(notesName))
	if err != nil {
		t.Fatal(err)
	}
	const from = repository + "/releases/download/v1.2.3/"
	for _, part := range []string{
		"[Desktop app (.exe)](" + from + "ApiWitness_1.2.3_windows_x64.exe)",
		"[Command line (.zip)](" + from + "apiwitness-cli_1.2.3_windows_x64.zip)",
		"[Command line (.tar.gz)](" + from + "apiwitness-cli_1.2.3_linux_x64.tar.gz)",
		"## What's new\n\n- Thing of 1.2.3.\n", "## Known limits\n\n- A limit.\n",
		"connect your agent again in Settings",
	} {
		if !strings.Contains(string(notes), part) {
			t.Errorf("the notes lack %q:\n%s", part, notes)
		}
	}
	link, err := os.ReadFile(f.file(linkName))
	if err != nil {
		t.Fatal(err)
	}
	address, err := url.Parse(strings.TrimSpace(string(link)))
	if err != nil || strings.ContainsAny(address.RawQuery, " +\n") {
		t.Fatalf("address: %v %s", err, link)
	}
	query := address.Query()
	if query.Get("tag") != "v1.2.3" || query.Get("title") != "ApiWitness 1.2.3" || query.Get("body") != string(notes) {
		t.Errorf("the address does not carry the page: %s", link)
	}
}

func TestChangelogItemsAreOneLineEach(t *testing.T) {
	const changelog = "## [1.0.0] - x\n\n### Added\n\n- one\n  more\n\n- two\n\n## [0.9.0]\n"
	if got := section(changelog, "1.0.0", "Added"); got != "- one more\n- two" {
		t.Errorf("got %q", got)
	}
}

func TestReleaseRefusesNotesItCannotWrite(t *testing.T) {
	for name, changelog := range map[string]string{
		"no section": "## [9.9.9]\n\n### Added\n\n- x\n",
		"too long": "## [1.2.3]\n\n### Added\n\n" + strings.Repeat("- word ", 600) +
			"\n\n### Known limits\n\n- x\n",
	} {
		f := newFake(t)
		if err := os.WriteFile(filepath.Join(f.root, "CHANGELOG.md"), []byte(changelog), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := run(context.Background(), []string{"-version", "1.2.3"}, io.Discard, f.run); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
