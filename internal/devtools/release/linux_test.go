package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestReleaseBuildsTheLinuxArchive(t *testing.T) {
	f := newFake(t)
	build := func() []byte {
		t.Helper()
		if err := run(context.Background(), []string{"-version", "1.2.3"}, io.Discard, f.run); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(f.file("apiwitness-cli-1.2.3-linux-amd64.tar.gz"))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	data := build()

	compressed, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	archive := tar.NewReader(compressed)
	var names []string
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		name := strings.TrimPrefix(header.Name, "apiwitness-cli-1.2.3-linux-amd64/")
		names = append(names, name)
		if want := map[bool]int64{true: 0o755, false: 0o644}[name == cliName]; header.Mode != want {
			t.Errorf("%s has mode %o, want %o", name, header.Mode, want)
		}
		if header.ModTime.Unix() != 1700000000 {
			t.Errorf("%s has time %v, want the commit time", name, header.ModTime)
		}
	}
	if want := []string{"LICENSE", "README.txt", noticesName, cliName}; !slices.Equal(names, want) {
		t.Errorf("archive holds %v, want %v", names, want)
	}

	sums, err := os.ReadFile(f.file("SHA256SUMS"))
	if err != nil || !strings.Contains(string(sums), "linux-amd64.tar.gz\n") {
		t.Errorf("SHA256SUMS lacks the archive: %v\n%s", err, sums)
	}
	if !bytes.Equal(data, build()) {
		t.Error("the same files gave two different archives")
	}
}
