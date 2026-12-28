package main

import (
	"archive/zip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// writeZip packs the files of dir, without folders, in name order and with one
// fixed time, so that the same files give the same archive.
func writeZip(path, dir string, stamp time.Time) (err error) {
	entries, err := os.ReadDir(dir) // sorted by name
	if err != nil {
		return fmt.Errorf("list the staged files: %w", err)
	}
	out, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create the archive: %w", err)
	}
	defer func() { err = errors.Join(err, out.Close()) }()

	archive := zip.NewWriter(out)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.Name(), Method: zip.Deflate, Modified: stamp}
		w, err := archive.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("add %s: %w", entry.Name(), err)
		}
		if err := copyFile(w, filepath.Join(dir, entry.Name())); err != nil {
			return fmt.Errorf("add %s: %w", entry.Name(), err)
		}
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("finish the archive: %w", err)
	}
	return nil
}

func copyFile(w io.Writer, path string) (err error) {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	_, err = io.Copy(w, in)
	return err
}

// writeSums writes SHA256SUMS for the named files of dir, in the format of
// sha256sum.
func writeSums(dir string, names []string) error {
	var out strings.Builder
	for _, name := range slices.Sorted(slices.Values(names)) {
		hash := sha256.New()
		if err := copyFile(hash, filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("hash %s: %w", name, err)
		}
		fmt.Fprintf(&out, "%x  %s\n", hash.Sum(nil), name)
	}
	if err := os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(out.String()), 0o600); err != nil {
		return fmt.Errorf("write SHA256SUMS: %w", err)
	}
	return nil
}
