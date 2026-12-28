package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// lockTimeout is how long Update waits for another process to finish.
const lockTimeout = 10 * time.Second

// errLocked means another process holds the lock.
var errLocked = errors.New("locked by another process")

// Update loads the configuration, applies change and saves the result while
// holding a lock shared by all processes, so that none loses another's changes.
// Nothing is written when change returns an error. change must not call Update.
func Update(path string, change func(*Config) error) (err error) {
	release, err := lockFile(path+".lock", lockTimeout)
	if err != nil {
		return fmt.Errorf("lock configuration: %w", err)
	}
	defer func() { err = errors.Join(err, release()) }()

	cfg, err := Load(path)
	if err != nil {
		return err
	}
	if err := change(cfg); err != nil {
		return fmt.Errorf("change configuration: %w", err)
	}
	return Save(path, cfg)
}

// lockFile takes an exclusive lock on path. The system drops the lock when the
// process ends, so a crash never leaves it held.
func lockFile(path string, timeout time.Duration) (release func() error, err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create lock folder: %w", err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open lock file: %w", err)
	}
	deadline := time.Now().Add(timeout)
	for {
		err := tryLock(file)
		if err == nil {
			// Closing the file releases the lock.
			return file.Close, nil
		}
		if !errors.Is(err, errLocked) || time.Now().After(deadline) {
			_ = file.Close()
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
