package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	repository = "https://github.com/BrayanGuerreroXD/api-witness"
	notesName  = "RELEASE_NOTES.md"
	linkName   = "release-link.txt"
	// The notes stay short enough to read, and the address short enough to open.
	maxNotes = 3000
	maxLink  = 7500
)

const notesText = `ApiWitness reads the source code of a backend and shows what it proves about its API, with the file and lines behind every statement, and turns that into scenarios you can run and export.

## Download

| System | Desktop app | Command line |
|---|---|---|
| Windows | [Desktop app (.exe)](DOWNLOAD/APP) | [Command line (.zip)](DOWNLOAD/WINDOWS) |
| Linux (WSL 2) | — | [Command line (.tar.gz)](DOWNLOAD/LINUX) |

**Start:** on Windows run the ` + "`.exe`" + `, nothing is installed, and open a folder.
After changing to a new file, connect your agent again in Settings.

**Unsigned:** Windows may warn. Compare the file with ` + "`SHA256SUMS`" + `,
then choose "More info" and "Run anyway".

## What's new

NEW

## Known limits

LIMITS
`

// section returns the text under a "### title" of one version of a changelog.
func section(changelog, version, title string) string {
	_, rest, found := strings.Cut("\n"+changelog, "\n## ["+version+"]")
	if !found {
		return ""
	}
	rest, _, _ = strings.Cut(rest, "\n## [")
	if _, rest, found = strings.Cut(rest, "\n### "+title+"\n"); !found {
		return ""
	}
	rest, _, _ = strings.Cut(rest, "\n### ")
	// A release page shows every line break, so each item becomes one line.
	return strings.NewReplacer("\n  ", " ", "\n\n- ", "\n- ").Replace(strings.TrimSpace(rest))
}

// notes writes the page of the release: the text to paste into GitHub and, when
// it is short enough, the address that opens that page with the text filled in.
func (r *release) notes(dist string, files downloads) error {
	data, err := os.ReadFile(filepath.Join(r.root, "CHANGELOG.md"))
	if err != nil {
		return fmt.Errorf("read the changelog: %w", err)
	}
	changelog := strings.ReplaceAll(string(data), "\r\n", "\n")
	added := section(changelog, r.opts.version, "Added")
	limits := section(changelog, r.opts.version, "Known limits")
	if added == "" || limits == "" {
		return errors.New("CHANGELOG.md has no \"Added\" and \"Known limits\" for " + r.opts.version)
	}
	text := strings.NewReplacer(
		"DOWNLOAD", repository+"/releases/download/v"+r.opts.version,
		"APP", files.app, "WINDOWS", files.windows, "LINUX", files.linux,
	).Replace(notesText)
	// The changelog is put in last, so that its words are never replaced.
	text = strings.NewReplacer("NEW", added, "LIMITS", limits).Replace(text)
	if n := len([]rune(text)); n >= maxNotes {
		return fmt.Errorf("the release notes have %d characters; keep them under %d", n, maxNotes)
	}
	if err := os.WriteFile(filepath.Join(dist, notesName), []byte(text), 0o600); err != nil {
		return fmt.Errorf("write the release notes: %w", err)
	}
	// Spaces as %20: a "+" would stay a plus sign on some pages.
	escape := func(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
	link := repository + "/releases/new?tag=" + escape("v"+r.opts.version) +
		"&title=" + escape("ApiWitness "+r.opts.version) + "&body=" + escape(text)
	if len(link) >= maxLink {
		fmt.Fprintf(r.log, "no %s: the address would have %d characters\n", linkName, len(link))
		return nil
	}
	if err := os.WriteFile(filepath.Join(dist, linkName), []byte(link+"\n"), 0o600); err != nil {
		return fmt.Errorf("write the address of the release page: %w", err)
	}
	return nil
}
