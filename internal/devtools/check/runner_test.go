package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRunChecks(t *testing.T) {
	pass := check{name: "good", run: func(context.Context) ([]byte, error) {
		return []byte("quiet output"), nil
	}}
	fail := check{name: "bad", run: func(context.Context) ([]byte, error) {
		return []byte("broken here\n"), errors.New("exit status 1")
	}}
	tests := []struct {
		name   string
		checks []check
		wantOK bool
		want   []string
		absent string
	}{
		{name: "success hides output", checks: []check{pass}, wantOK: true, want: []string{"ok   good ("}, absent: "quiet output"},
		{name: "failure shows output", checks: []check{fail, pass}, want: []string{"FAIL bad (", "broken here", "error: exit status 1", "ok   good ("}, absent: "quiet output"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if ok := runChecks(t.Context(), tt.checks, &out); ok != tt.wantOK {
				t.Errorf("ok = %v, want %v", ok, tt.wantOK)
			}
			for _, want := range tt.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output %q does not contain %q", out.String(), want)
				}
			}
			if strings.Contains(out.String(), tt.absent) {
				t.Errorf("output %q contains %q", out.String(), tt.absent)
			}
		})
	}
}

func TestRunChecksConcurrently(t *testing.T) {
	first, second := make(chan struct{}), make(chan struct{})
	meet := func(mine, other chan struct{}) func(context.Context) ([]byte, error) {
		return func(context.Context) ([]byte, error) {
			close(mine)
			select {
			case <-other:
				return nil, nil
			case <-time.After(5 * time.Second):
				return nil, errors.New("other check never started")
			}
		}
	}
	checks := []check{{name: "a", run: meet(first, second)}, {name: "b", run: meet(second, first)}}
	var out bytes.Buffer
	if !runChecks(t.Context(), checks, &out) {
		t.Fatalf("checks did not run at the same time:\n%s", out.String())
	}
}

func TestBuildChecks(t *testing.T) {
	goChecks := []string{"gofmt", "go vet ./...", "go build ./...", "go test ./..."}
	tests := []struct {
		name string
		dirs []string
		want []string
	}{
		{name: "no frontend", want: goChecks},
		{name: "frontend without dependencies", dirs: []string{"desktop/frontend"}, want: goChecks},
		{
			name: "frontend with dependencies",
			dirs: []string{"desktop/frontend/node_modules"},
			want: append(slices.Clone(goChecks), "pnpm run lint", "pnpm run typecheck", "pnpm run test"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			for _, dir := range tt.dirs {
				if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			var got []string
			for _, c := range buildChecks(root, nil) {
				got = append(got, c.name)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("checks = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGofmt(t *testing.T) {
	tests := []struct {
		name      string
		listed    string
		gofmtOut  string
		gofmtErr  error
		wantFiles []string
		wantErr   bool
	}{
		{name: "formatted", listed: "a.go\x00", wantFiles: []string{"a.go"}},
		{name: "unformatted", listed: "a.go\x00", gofmtOut: "a.go\n", wantFiles: []string{"a.go"}, wantErr: true},
		{name: "gofmt fails", listed: "a.go\x00", gofmtErr: errors.New("exit status 2"), wantFiles: []string{"a.go"}, wantErr: true},
		{name: "skips excluded and deleted files", listed: "node_modules/x.go\x00.worktrees/t/y.go\x00gone.go\x00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			var files []string
			command := func(_ context.Context, _, name string, args ...string) ([]byte, error) {
				if name == "git" {
					return []byte(tt.listed), nil
				}
				files = append(files, args[1:]...)
				return []byte(tt.gofmtOut), tt.gofmtErr
			}
			_, err := gofmt(t.Context(), root, command)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if !slices.Equal(files, tt.wantFiles) {
				t.Errorf("files = %q, want %q", files, tt.wantFiles)
			}
		})
	}
}
