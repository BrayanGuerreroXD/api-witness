package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// module is the part of go list's module record that is needed here.
type module struct {
	Path    string
	Version string
	Dir     string
	Main    bool
	Replace *module
}

// shippedPackages returns the main packages that exist in this checkout.
func shippedPackages(root string) ([]string, error) {
	var packages []string
	for _, dir := range []string{"cmd/apiwitness", "desktop"} {
		matches, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), "*.go"))
		if err != nil {
			return nil, fmt.Errorf("look for %s: %w", dir, err)
		}
		if len(matches) > 0 {
			packages = append(packages, "./"+dir)
		}
	}
	if len(packages) == 0 {
		return nil, fmt.Errorf("no shipped package found under %q", root)
	}
	return packages, nil
}

// goDependencies returns the modules linked into the shipped binaries on any
// of the platforms, preceded by the Go standard library.
func goDependencies(ctx context.Context, root string, platforms []string) ([]dependency, error) {
	packages, err := shippedPackages(root)
	if err != nil {
		return nil, err
	}
	modules := map[string]module{}
	for _, platform := range platforms {
		if err := listModules(ctx, root, platform, packages, modules); err != nil {
			return nil, err
		}
	}

	std, err := standardLibrary(ctx, root)
	if err != nil {
		return nil, err
	}
	deps := []dependency{std}
	for _, path := range slices.Sorted(maps.Keys(modules)) {
		m := modules[path]
		dep, err := readDependency(m.Path, m.Version, m.Dir)
		if err != nil {
			return nil, err
		}
		deps = append(deps, dep)
	}
	return deps, nil
}

func goCommand(ctx context.Context, root string, env []string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func listModules(ctx context.Context, root, platform string, packages []string, into map[string]module) error {
	goos, goarch, ok := strings.Cut(platform, "/")
	if !ok {
		return fmt.Errorf("platform %q is not GOOS/GOARCH", platform)
	}
	env := []string{"GOOS=" + goos, "GOARCH=" + goarch, "CGO_ENABLED=0"}
	out, err := goCommand(ctx, root, env, append([]string{"list", "-deps", "-json=Module"}, packages...)...)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(out))
	for {
		var pkg struct{ Module *module }
		if err := decoder.Decode(&pkg); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return fmt.Errorf("parse go list output: %w", err)
		}
		m := pkg.Module
		if m == nil || m.Main {
			continue
		}
		if m.Replace != nil {
			m.Dir = m.Replace.Dir
		}
		into[m.Path] = *m
	}
}

// standardLibrary describes the Go runtime and standard library, which every
// binary links.
func standardLibrary(ctx context.Context, root string) (dependency, error) {
	out, err := goCommand(ctx, root, nil, "env", "GOROOT", "GOVERSION")
	if err != nil {
		return dependency{}, err
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 2 {
		return dependency{}, fmt.Errorf("unexpected go env output %q", out)
	}
	return readDependency("Go standard library", strings.TrimSpace(lines[1]), strings.TrimSpace(lines[0]))
}

// readDependency classifies the licence files at the top of a directory.
// Notice files are kept for the notices but do not decide the licence.
func readDependency(name, version, dir string) (dependency, error) {
	dep := dependency{name: name, version: version}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return dep, fmt.Errorf("read %s %s: %w", name, version, err)
	}
	found := map[string]bool{}
	unknown := false
	for _, entry := range entries {
		licence, notice := fileKind(entry)
		if !licence && !notice {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return dep, fmt.Errorf("read licence of %s: %w", name, err)
		}
		dep.texts = append(dep.texts, string(data))
		if !licence {
			continue
		}
		ids := classify(string(data))
		unknown = unknown || len(ids) == 0
		for _, id := range ids {
			found[id] = true
		}
	}
	// One unreadable licence file makes the whole dependency unclassified,
	// unless another file already shows it is not allowed.
	if ids := slices.Sorted(maps.Keys(found)); !unknown || !acceptable(ids) {
		dep.licences = ids
	}
	return dep, nil
}

func fileKind(entry fs.DirEntry) (licence, notice bool) {
	if entry.IsDir() {
		return false, false
	}
	name := strings.ToLower(entry.Name())
	// A logo's licence does not cover anything that is linked.
	if filepath.Ext(name) == ".go" || strings.Contains(name, "logo") {
		return false, false
	}
	// Inventories of other people's code name licences of components that are
	// not linked. They go into the notices and do not decide.
	if strings.Contains(name, "3rd-party") || strings.Contains(name, "third-party") {
		return false, true
	}
	for _, prefix := range []string{"license", "licence", "copying", "unlicense"} {
		if strings.HasPrefix(name, prefix) {
			return true, false
		}
	}
	return false, strings.HasPrefix(name, "notice")
}
