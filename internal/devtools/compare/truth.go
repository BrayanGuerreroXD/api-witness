package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// truth is what the code of one endpoint does, written by hand.
type truth struct {
	ID         string `json:"id"`
	Framework  string `json:"framework"`
	Repository string `json:"repository"`
	URL        string `json:"url"`
	Commit     string `json:"commit"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	About      string `json:"about"`
	Request    []struct {
		In    string   `json:"in"`
		Name  string   `json:"name"`
		Type  string   `json:"type"`
		Rules []string `json:"rules"`
		Cite  []string `json:"cite"`
	} `json:"request_fields"`
	Statuses []struct {
		Status     int      `json:"status"`
		Conditions []string `json:"conditions"`
		Cite       []string `json:"cite"`
	} `json:"statuses"`
	Response []struct {
		Name string   `json:"name"`
		Cite []string `json:"cite"`
	} `json:"response_fields"`
	Undecided struct {
		Statuses []struct {
			Status int    `json:"status"`
			Why    string `json:"why"`
		} `json:"statuses"`
		Request  []prefix `json:"request_fields"`
		Rules    []item   `json:"rules"`
		Response []prefix `json:"response_fields"`
	} `json:"undecided"`

	hash string
}

type prefix struct {
	Prefix string `json:"prefix"`
	Why    string `json:"why"`
}

type item struct {
	Item string `json:"item"`
	Why  string `json:"why"`
}

// loadTruths reads every truth file, sorted by id.
func loadTruths(dir string) ([]truth, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("no truth files in %s", dir)
	}
	slices.Sort(files)
	var out []truth
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("read a truth file: %w", err)
		}
		var t truth
		if err := json.Unmarshal(data, &t); err != nil {
			return nil, fmt.Errorf("read %s: %w", file, err)
		}
		// Line endings do not change what a truth says.
		sum := sha256.Sum256([]byte(strings.ReplaceAll(string(data), "\r\n", "\n")))
		t.hash = hex.EncodeToString(sum[:])
		out = append(out, t)
	}
	return out, nil
}

// citations lists every "file:line" or "file:from-to" of a truth.
func (t truth) citations() []string {
	var out []string
	for _, f := range t.Request {
		out = append(out, f.Cite...)
	}
	for _, s := range t.Statuses {
		out = append(out, s.Cite...)
	}
	for _, f := range t.Response {
		out = append(out, f.Cite...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// headCommit reads the checked out commit of a clone without running git.
func headCommit(repo string) (string, error) {
	git := filepath.Join(repo, ".git")
	head, err := os.ReadFile(filepath.Join(git, "HEAD"))
	if err != nil {
		return "", fmt.Errorf("%s is not a clone: %w", repo, err)
	}
	ref, symbolic := strings.CutPrefix(strings.TrimSpace(string(head)), "ref: ")
	if !symbolic {
		return ref, nil
	}
	if data, err := os.ReadFile(filepath.Join(git, filepath.FromSlash(ref))); err == nil {
		return strings.TrimSpace(string(data)), nil
	}
	packed, err := os.ReadFile(filepath.Join(git, "packed-refs"))
	if err != nil {
		return "", fmt.Errorf("read the commit of %s: %w", repo, err)
	}
	for line := range strings.Lines(string(packed)) {
		if fields := strings.Fields(line); len(fields) == 2 && fields[1] == ref {
			return fields[0], nil
		}
	}
	return "", fmt.Errorf("the commit of %s cannot be read", repo)
}

// checkClones refuses clones that are not at the commit the truth was read at.
func checkClones(truths []truth, repos string) error {
	for _, t := range truths {
		commit, err := headCommit(filepath.Join(repos, t.Repository))
		if err != nil {
			return err
		}
		if commit != t.Commit {
			return fmt.Errorf("%s is at %s; the truth of %s was read at %s", t.Repository, commit, t.ID, t.Commit)
		}
	}
	return nil
}

// verify checks that every citation names lines that exist.
func verify(truths []truth, repos string, out io.Writer) error {
	if err := checkClones(truths, repos); err != nil {
		return err
	}
	count := 0
	for _, t := range truths {
		for _, c := range t.citations() {
			file, lines, _ := strings.Cut(c, ":")
			data, err := os.ReadFile(filepath.Join(repos, t.Repository, filepath.FromSlash(file)))
			if err != nil {
				return fmt.Errorf("%s cites %s: %w", t.ID, c, err)
			}
			first, last, ranged := strings.Cut(lines, "-")
			if !ranged {
				last = first
			}
			from, errFrom := strconv.Atoi(first)
			to, errTo := strconv.Atoi(last)
			if errFrom != nil || errTo != nil || from < 1 || to < from || to > strings.Count(string(data), "\n")+1 {
				return fmt.Errorf("%s cites lines that do not exist: %s", t.ID, c)
			}
			count++
		}
	}
	_, err := fmt.Fprintf(out, "%d truth files, %d citations exist\n", len(truths), count)
	return err
}
