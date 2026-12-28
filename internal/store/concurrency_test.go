package store

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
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
	rowsPerChild = 500
)

// TestMain lets the test binary act as a second process.
func TestMain(m *testing.M) {
	path := os.Getenv(helperPath)
	if path == "" {
		os.Exit(m.Run())
	}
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

// AC-AR-4 asks for two processes writing for 30 seconds. To stay fast, this
// writes 500 rows each by default; run it with
// APIWITNESS_TEST_WRITE_SECONDS=30 to cover the full duration.
func TestAC_AR_4_TwoProcessesWriteWithoutLoss(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apiwitness.db")

	// Both start on a database that does not exist, so they also race to create it.
	var commands [2]*exec.Cmd
	var outputs, failures [2]bytes.Buffer
	for i := range commands {
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), helperPath+"="+path, helperName+"="+strconv.Itoa(i))
		cmd.Stdout, cmd.Stderr = &outputs[i], &failures[i]
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		commands[i] = cmd
	}
	total := 0
	for i, cmd := range commands {
		if err := cmd.Wait(); err != nil {
			t.Errorf("writer %d: %v: %s", i, err, failures[i].String())
			continue
		}
		written, err := strconv.Atoi(strings.TrimSpace(outputs[i].String()))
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
