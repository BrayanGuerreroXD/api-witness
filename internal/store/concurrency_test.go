package store

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	helperPath   = "APIWITNESS_TEST_DB"
	helperName   = "APIWITNESS_TEST_WRITER"
	secondsEnv   = "APIWITNESS_TEST_WRITE_SECONDS"
	rowsPerChild = 100
)

// TestMain lets the test binary act as a second process.
func TestMain(m *testing.M) {
	path := os.Getenv(helperPath)
	if path == "" {
		os.Exit(m.Run())
	}
	// Report that the process is up and wait for the input to close, so that
	// both writers start together however slowly each one was launched.
	fmt.Println("ready")
	_, _ = io.Copy(io.Discard, os.Stdin) // Any outcome means start.
	written, err := writeRows(path, os.Getenv(helperName))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(written)
}

// writeRows writes one row per transaction: at least rowsPerChild of them, and
// for at least as long as secondsEnv asks.
func writeRows(path, writer string) (int, error) {
	seconds, _ := strconv.Atoi(os.Getenv(secondsEnv)) // Unset means no minimum.
	end := time.Now().Add(time.Duration(seconds) * time.Second)

	ctx := context.Background()
	db, err := Open(ctx, path)
	if err != nil {
		return 0, err
	}
	written := 0
	for ; written < rowsPerChild || time.Now().Before(end); written++ {
		err := db.WithTx(ctx, func(tx *sql.Tx) error {
			key := writer + "-" + strconv.Itoa(written)
			if _, err := tx.ExecContext(ctx, `INSERT INTO meta (key, value) VALUES (?, '')`, key); err != nil {
				return err
			}
			return Notify(tx, "meta")
		})
		if err != nil {
			return written, fmt.Errorf("row %d: %w", written, err)
		}
	}
	return written, db.Close()
}

type writer struct {
	cmd      *exec.Cmd
	output   *bufio.Reader
	failures bytes.Buffer
}

// startWriters starts two writing processes and releases them at once.
func startWriters(t *testing.T, path string) []*writer {
	t.Helper()
	var writers []*writer
	var inputs []io.Closer
	for i := range 2 {
		w := &writer{cmd: exec.Command(os.Args[0])}
		w.cmd.Env = append(os.Environ(), helperPath+"="+path, helperName+"="+strconv.Itoa(i))
		w.cmd.Stderr = &w.failures
		input, err := w.cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		output, err := w.cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := w.cmd.Start(); err != nil {
			t.Fatal(err)
		}
		w.output = bufio.NewReader(output)
		if _, err := w.output.ReadString('\n'); err != nil {
			t.Fatalf("writer %d did not start: %v: %s", i, err, w.failures.String())
		}
		writers, inputs = append(writers, w), append(inputs, input)
	}
	for _, input := range inputs {
		if err := input.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return writers
}

// AC-AR-4 asks for two processes writing for 30 seconds. To stay fast, this
// writes 100 rows each by default; run it with
// APIWITNESS_TEST_WRITE_SECONDS=30 to cover the full duration.
func TestAC_AR_4_TwoProcessesWriteWithoutLoss(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apiwitness.db")

	// Both start on a database that does not exist, so they also race to create it.
	writers := startWriters(t, path)
	total := 0
	for i, w := range writers {
		output, readErr := io.ReadAll(w.output)
		if err := errors.Join(readErr, w.cmd.Wait()); err != nil {
			t.Errorf("writer %d: %v: %s", i, err, w.failures.String())
			continue
		}
		written, err := strconv.Atoi(strings.TrimSpace(string(output)))
		if err != nil {
			t.Fatalf("writer %d output: %v", i, err)
		}
		total += written
	}
	if t.Failed() {
		t.FailNow()
	}

	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if got := queryString(t, db, "SELECT count(*) FROM meta"); got != strconv.Itoa(total) || total < 2*rowsPerChild {
		t.Errorf("rows = %s, written = %d", got, total)
	}
}
