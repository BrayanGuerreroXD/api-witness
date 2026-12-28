package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// cliName is the program of the Linux archive. The desktop app is not part of
// it: it needs GTK 4 and WebKitGTK 6.0 and has not been tried on Linux.
const cliName = "apiwitness"

const linuxReadme = `ApiWitness VERSION for Linux (x86-64)

apiwitness  command line and MCP server. There is no desktop app for Linux yet.

Tried on WSL 2 with Ubuntu 24.04. Check the download with
"sha256sum -c SHA256SUMS --ignore-missing", unpack it and put apiwitness on
your PATH, for example in ~/.local/bin.

Secrets given as keyring:name need a Secret Service (for example GNOME
Keyring), which WSL does not start by itself. Without one, use env:NAME.

Remove: delete the program. Your files stay where they are:
  ~/ApiWitness                 scenarios and exports (default folders)
  ~/.config/apiwitness         settings
  ~/.local/share/apiwitness    analysis data and run history

Licence: LICENSE. Third-party software: THIRD_PARTY_NOTICES.
`

// linuxArchive builds the Linux CLI and packs it with its documents into
// dist/name.tar.gz.
func (r *release) linuxArchive(ctx context.Context, dist, name string) error {
	stage := filepath.Join(dist, "stage-linux")
	if err := os.RemoveAll(stage); err != nil {
		return fmt.Errorf("clear the staging folder: %w", err)
	}
	if err := os.MkdirAll(stage, 0o750); err != nil {
		return fmt.Errorf("create the staging folder: %w", err)
	}
	if _, err := r.step(ctx, command{
		dir: r.root, name: "go",
		env: []string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0"},
		args: []string{
			"build", "-trimpath", "-buildvcs=false", "-ldflags", r.ldflags(),
			"-o", filepath.Join(stage, cliName), "./cmd/apiwitness",
		},
	}); err != nil {
		return err
	}
	if _, err := r.step(ctx, command{dir: r.root, name: "go", args: []string{
		"run", "./internal/devtools/licenses", "-platforms", "linux/amd64",
		"-notices", filepath.Join(stage, noticesName),
	}}); err != nil {
		return err
	}
	licence, err := os.ReadFile(filepath.Join(r.root, "LICENSE"))
	if err != nil {
		return fmt.Errorf("read the licence: %w", err)
	}
	readme := strings.ReplaceAll(linuxReadme, "VERSION", r.opts.version)
	for file, data := range map[string][]byte{"LICENSE": licence, "README.txt": []byte(readme)} {
		if err := os.WriteFile(filepath.Join(stage, file), data, 0o600); err != nil {
			return fmt.Errorf("write %s: %w", file, err)
		}
	}
	return writeTarGz(filepath.Join(dist, name+".tar.gz"), stage, name, r.stamp)
}

// writeTarGz packs the files of dir under the folder root, in name order, with
// one fixed time and owner, so that the same files give the same archive. The
// modes are set here because Windows does not keep them.
func writeTarGz(out, dir, root string, stamp time.Time) (err error) {
	entries, err := os.ReadDir(dir) // sorted by name
	if err != nil {
		return fmt.Errorf("list the staged files: %w", err)
	}
	file, err := os.Create(out)
	if err != nil {
		return fmt.Errorf("create the archive: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	compressed := gzip.NewWriter(file)
	archive := tar.NewWriter(compressed)
	for _, entry := range entries {
		if err := addToTar(archive, filepath.Join(dir, entry.Name()), path.Join(root, entry.Name()), stamp); err != nil {
			return fmt.Errorf("add %s: %w", entry.Name(), err)
		}
	}
	if err := errors.Join(archive.Close(), compressed.Close()); err != nil {
		return fmt.Errorf("finish the archive: %w", err)
	}
	return nil
}

func addToTar(archive *tar.Writer, from, name string, stamp time.Time) (err error) {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	mode := int64(0o644)
	if path.Base(name) == cliName {
		mode = 0o755
	}
	header := &tar.Header{Name: name, Mode: mode, Size: info.Size(), ModTime: stamp, Format: tar.FormatPAX}
	if err := archive.WriteHeader(header); err != nil {
		return err
	}
	_, err = io.Copy(archive, in)
	return err
}
