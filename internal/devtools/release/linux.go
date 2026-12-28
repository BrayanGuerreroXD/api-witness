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

// cliName is the command line. It is the only program of the Linux archive: the
// desktop app is not shipped for Linux.
const cliName = "apiwitness"

const linuxReadme = `ApiWitness VERSION for Linux (x86-64)

apiwitness  command line and MCP server. There is no desktop app for Linux.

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
// dist/name, under a folder of that name.
func (r *release) linuxArchive(ctx context.Context, dist, name string) error {
	stage := filepath.Join(dist, "stage-linux")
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
	text := strings.ReplaceAll(linuxReadme, "VERSION", r.opts.version)
	if err := r.documents(ctx, stage, "linux/amd64", text); err != nil {
		return err
	}
	return writeTarGz(filepath.Join(dist, name), stage, strings.TrimSuffix(name, ".tar.gz"), r.stamp)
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
