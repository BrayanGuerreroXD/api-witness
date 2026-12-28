package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	// The harness starts itself as the fake agent; so does its test.
	if os.Getenv(fakeVariable) != "" {
		if err := runFake(context.Background(), os.Args[1:], os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

var truthDir = filepath.Join("..", "..", "..", "comparison", "truth")

func TestAC_PR_3_TheHarnessRunsBothArmsAndResumes(t *testing.T) {
	if testing.Short() {
		t.Skip("builds apiwitness")
	}
	dir := t.TempDir()
	args := []string{"-agent", "fake", "-truth", truthDir, "-out", dir}
	var out bytes.Buffer
	if err := run(context.Background(), append(args, "-limit", "1"), &out); err != nil {
		t.Fatal(err, out.String())
	}
	records, err := loadRecords(dir)
	if err != nil || len(records) != 2 {
		t.Fatalf("one pair: %d records, %v", len(records), err)
	}
	if err := run(context.Background(), args, io.Discard); err != nil {
		t.Fatal(err)
	}
	records, err = loadRecords(dir)
	if err != nil || len(records) != 16 {
		t.Fatalf("one repetition: %d records, %v", len(records), err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	for name, r := range records {
		if r.Status != "ok" {
			t.Errorf("%s: %s %s", name, r.Status, r.Problem)
		}
		if (r.Arm == armWith) != usedServer(r) {
			t.Errorf("%s: tools %v", name, r.Tools)
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, private := range []string{"SOURCE-NOT-TO-KEEP", filepath.Base(home), filepath.Base(os.TempDir()) + `\\`} {
			if strings.Contains(strings.ToLower(string(data)), strings.ToLower(private)) {
				t.Errorf("%s keeps %q", name, private)
			}
		}
	}
	report, err := os.ReadFile(filepath.Join(dir, "results.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"fake agent", "Complete pairs (both arms answered): 8 of 8", "Every claim counted as invented"} {
		if !strings.Contains(string(report), want) {
			t.Errorf("the report has no %q", want)
		}
	}
}

func TestPlanAlternatesAndCoversEveryEndpointFirst(t *testing.T) {
	truths, err := loadTruths(truthDir)
	if err != nil || len(truths) != 8 {
		t.Fatalf("%d truths, %v", len(truths), err)
	}
	pairs := plan(truths, 2)
	first := map[string]int{}
	for i, p := range pairs {
		if want := i/len(truths) + 1; p.rep != want {
			t.Errorf("pair %d is repetition %d", i, p.rep)
		}
		if p.arms[0] == armAlone {
			first[p.truth.ID]++
		}
	}
	for id, n := range first {
		if n != 1 {
			t.Errorf("%s: alone ran first %d times of 2", id, n)
		}
	}
	for i := range truths {
		if task(truths[i]) != task(pairs[i].truth) {
			t.Error("tasks differ")
		}
		lower := strings.ToLower(task(truths[i]))
		for _, hint := range []string{"apiwitness", "compar", "mcp", "evidence"} {
			if strings.Contains(lower, hint) {
				t.Errorf("the task mentions %q", hint)
			}
		}
	}
}
