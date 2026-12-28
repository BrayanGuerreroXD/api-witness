package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

const (
	sysoName    = "rsrc_windows_amd64.syso"
	noticesName = "THIRD_PARTY_NOTICES"
)

// versionSymbols is the package whose variables the linker stamps, under the
// path go.mod gives this module.
func versionSymbols() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	return info.Main.Path + "/internal/version"
}

// binary is one program of the release.
type binary struct {
	pkg         string // directory of the main package
	file        string
	description string
	ldflags     string
	tags        string
}

var (
	desktopApp = binary{
		pkg: "desktop", file: "ApiWitness.exe", description: "ApiWitness",
		ldflags: "-H windowsgui", tags: "production",
	}
	commandLine = binary{
		pkg: "cmd/apiwitness", file: cliName + ".exe", description: "ApiWitness command line and MCP server",
	}
)

// downloads are the names of the files people take, which carry the version.
type downloads struct{ app, windows, linux string }

func names(version string) downloads {
	return downloads{
		app:     "ApiWitness_" + version + "_windows_x64.exe",
		windows: "apiwitness-cli_" + version + "_windows_x64.zip",
		linux:   "apiwitness-cli_" + version + "_linux_x64.tar.gz",
	}
}

type release struct {
	opts options
	do   runner
	log  io.Writer

	root   string
	commit string
	stamp  time.Time // time of the commit, used for every file in the zip
}

func (r *release) build(ctx context.Context) error {
	if err := r.inspect(ctx); err != nil {
		return err
	}
	dist := filepath.Join(r.root, "dist")
	// Nothing of an earlier release stays to be taken for part of this one.
	if err := os.RemoveAll(dist); err != nil {
		return fmt.Errorf("clear the release folder: %w", err)
	}

	frontend := filepath.Join(r.root, "desktop", "frontend")
	for _, args := range [][]string{{"install", "--frozen-lockfile"}, {"run", "build"}} {
		if _, err := r.step(ctx, command{dir: frontend, name: "pnpm", args: args}); err != nil {
			return err
		}
	}
	files := names(r.opts.version)
	if err := r.app(ctx, dist, files.app); err != nil {
		return err
	}
	if err := r.windowsArchive(ctx, dist, files.windows); err != nil {
		return err
	}
	if err := r.linuxArchive(ctx, dist, files.linux); err != nil {
		return err
	}
	// The app is one bare file, so the notices of what it links lie beside it.
	const notices = noticesName + ".txt"
	if err := r.notices(ctx, "windows/amd64", filepath.Join(dist, notices)); err != nil {
		return err
	}
	if err := writeSums(dist, []string{files.app, files.windows, files.linux, notices}); err != nil {
		return err
	}
	if err := r.notes(dist, files); err != nil {
		return err
	}
	fmt.Fprintf(r.log, "release %s (%s) written to %s\n", r.opts.version, r.commit, dist)
	return nil
}

// app builds the desktop program into dist/name.
func (r *release) app(ctx context.Context, dist, name string) error {
	stage := filepath.Join(dist, "stage-app")
	if err := r.compile(ctx, desktopApp, stage); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(stage, desktopApp.file), filepath.Join(dist, name)); err != nil {
		return fmt.Errorf("name the app: %w", err)
	}
	return nil
}

// windowsArchive packs the command line with its documents into dist/name.
func (r *release) windowsArchive(ctx context.Context, dist, name string) error {
	stage := filepath.Join(dist, "stage-cli")
	if err := r.compile(ctx, commandLine, stage); err != nil {
		return err
	}
	if err := r.documents(ctx, stage, "windows/amd64", readme(cliReadme, r.opts.version)); err != nil {
		return err
	}
	return writeZip(filepath.Join(dist, name), stage, r.stamp)
}

// step runs a command and names it in the log and in its error.
func (r *release) step(ctx context.Context, c command) (string, error) {
	line := c.name + " " + strings.Join(c.args, " ")
	fmt.Fprintln(r.log, "> "+line)
	out, err := r.do(ctx, c)
	if err != nil {
		return "", fmt.Errorf("%s: %w", line, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// inspect finds the repository and the commit, and refuses a dirty tree.
func (r *release) inspect(ctx context.Context) error {
	root, err := r.step(ctx, command{name: "git", args: []string{"rev-parse", "--show-toplevel"}})
	if err != nil {
		return err
	}
	r.root = filepath.FromSlash(root)
	status, err := r.step(ctx, command{dir: r.root, name: "git", args: []string{"status", "--porcelain"}})
	if err != nil {
		return err
	}
	if status != "" && !r.opts.allowDirty {
		return errors.New("the tree has uncommitted changes; commit them or pass --allow-dirty:\n" + status)
	}
	head, err := r.step(ctx, command{dir: r.root, name: "git", args: []string{"log", "-1", "--format=%H %ct"}})
	if err != nil {
		return err
	}
	hash, seconds, _ := strings.Cut(head, " ")
	unix, err := strconv.ParseInt(seconds, 10, 64)
	if err != nil || len(hash) < 12 {
		return fmt.Errorf("unexpected git log output %q", head)
	}
	r.commit, r.stamp = hash[:12], time.Unix(unix, 0).UTC()
	if status != "" {
		r.commit += "-dirty"
	}
	return nil
}

// compile builds one binary with its Windows resources, which exist in the
// package folder only for the duration of the build.
func (r *release) compile(ctx context.Context, b binary, stage string) (err error) {
	if err := os.MkdirAll(stage, 0o750); err != nil {
		return fmt.Errorf("create the staging folder: %w", err)
	}
	work, err := os.MkdirTemp("", "apiwitness-resources-")
	if err != nil {
		return fmt.Errorf("create a temporary folder: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(work)) }()

	// go-winres resolves the icon against the folder of its description.
	data, err := os.ReadFile(filepath.Join(r.root, "desktop", "build", "icon.ico"))
	if err != nil {
		return fmt.Errorf("read the icon: %w", err)
	}
	if err := os.WriteFile(filepath.Join(work, "icon.ico"), data, 0o600); err != nil {
		return fmt.Errorf("copy the icon: %w", err)
	}
	config := filepath.Join(work, "winres.json")
	if err := writeResources(config, r.opts.version, b); err != nil {
		return err
	}
	pkg := filepath.Join(r.root, filepath.FromSlash(b.pkg))
	syso := filepath.Join(pkg, sysoName)
	defer func() {
		if removeErr := os.Remove(syso); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
	}()
	if _, err := r.step(ctx, command{dir: r.root, name: "go", args: []string{
		"tool", "-modfile=tools/go.mod", "go-winres", "make",
		"--in", config, "--arch", "amd64", "--out", filepath.Join(pkg, "rsrc"),
	}}); err != nil {
		return err
	}

	args := []string{"build", "-trimpath", "-buildvcs=false"}
	if b.tags != "" {
		args = append(args, "-tags", b.tags)
	}
	args = append(args, "-ldflags", strings.TrimSpace(r.ldflags()+" "+b.ldflags),
		"-o", filepath.Join(stage, b.file), "./"+b.pkg)
	_, err = r.step(ctx, command{
		dir: r.root, name: "go", args: args,
		env: []string{"GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0"},
	})
	return err
}

// ldflags strips a binary and stamps it with the version and the commit.
func (r *release) ldflags() string {
	return fmt.Sprintf("-s -w -X %[1]s.Version=%[2]s -X %[1]s.Commit=%[3]s", versionSymbols(), r.opts.version, r.commit)
}

// notices writes the third-party notices of what one platform links.
func (r *release) notices(ctx context.Context, platform, out string) error {
	_, err := r.step(ctx, command{dir: r.root, name: "go", args: []string{
		"run", "./internal/devtools/licenses", "-platforms", platform, "-notices", out,
	}})
	return err
}

// documents adds the licence, the third-party notices and the README.
func (r *release) documents(ctx context.Context, stage, platform, readmeFile string) error {
	if err := r.notices(ctx, platform, filepath.Join(stage, noticesName)); err != nil {
		return err
	}
	licence, err := os.ReadFile(filepath.Join(r.root, "LICENSE"))
	if err != nil {
		return fmt.Errorf("read the licence: %w", err)
	}
	for name, data := range map[string][]byte{"LICENSE": licence, "README.txt": []byte(readmeFile)} {
		if err := os.WriteFile(filepath.Join(stage, name), data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	return nil
}
