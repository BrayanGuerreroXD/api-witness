package config

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

const (
	helperMode    = "APIWITNESS_TEST_HELPER"
	helperPath    = "APIWITNESS_TEST_PATH"
	helperPrefix  = "APIWITNESS_TEST_PREFIX"
	updatesPerRun = 40
)

// TestMain lets the test binary act as a second process.
func TestMain(m *testing.M) {
	var err error
	switch os.Getenv(helperMode) {
	case "":
		os.Exit(m.Run())
	case "update":
		err = addProjects(os.Getenv(helperPath), os.Getenv(helperPrefix))
	case "save-forever":
		err = saveForever(os.Getenv(helperPath))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func addProjects(path, prefix string) error {
	for i := range updatesPerRun {
		id := prefix + strconv.Itoa(i)
		err := Update(path, func(c *Config) error {
			if c.Projects == nil {
				c.Projects = map[string]Project{}
			}
			c.Projects[id] = Project{Name: id, Root: id}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func saveForever(path string) error {
	cfg := Default()
	cfg.Projects = map[string]Project{}
	for i := range 200 {
		id := "p" + strconv.Itoa(i)
		cfg.Projects[id] = Project{Name: id, Root: id}
	}
	for {
		if err := Save(path, cfg); err != nil {
			return err
		}
	}
}

func helper(t *testing.T, mode, path, prefix string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), helperMode+"="+mode, helperPath+"="+path, helperPrefix+"="+prefix)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	return cmd
}

func TestUpdateFromTwoProcessesLosesNothing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	first := helper(t, "update", path, "a")
	second := helper(t, "update", path, "b")
	for _, cmd := range []*exec.Cmd{first, second} {
		if err := cmd.Wait(); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if want := 2 * updatesPerRun; len(cfg.Projects) != want {
		t.Errorf("projects = %d, want %d", len(cfg.Projects), want)
	}
}

func TestSaveSurvivesKilledProcess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := Save(path, Default()); err != nil {
		t.Fatal(err)
	}
	for i := range 8 {
		cmd := helper(t, "save-forever", path, "")
		time.Sleep(time.Duration(40+7*i) * time.Millisecond)
		if err := cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		_ = cmd.Wait() // The error only says that the process was killed.

		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("after kill %d: %v", i, err)
		}
		if n := len(cfg.Projects); n != 0 && n != 200 {
			t.Fatalf("after kill %d: %d projects, want a whole file", i, n)
		}
	}
}

func TestUpdateWritesNothingWhenChangeFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	boom := errors.New("boom")
	if err := Update(path, func(*Config) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("Update error = %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("file was written: %v", err)
	}
}

func TestLockTimesOut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	release, err := lockFile(path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lockFile(path, 20*time.Millisecond); !errors.Is(err, errLocked) {
		t.Fatalf("second lock error = %v", err)
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	again, err := lockFile(path, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := again(); err != nil {
		t.Fatal(err)
	}
}
