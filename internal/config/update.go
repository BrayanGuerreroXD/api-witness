package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	// lockTimeout is how long Update waits for other processes to finish.
	lockTimeout = 10 * time.Second
	// lockPoll is the pause between two attempts to take a lock.
	lockPoll = 2 * time.Millisecond
	// gateSuffix names the lock that orders the processes waiting for another.
	gateSuffix = ".gate"
)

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

// lockFile takes an exclusive lock on path, waiting at most timeout. The system
// drops the lock when the process ends, so a crash never leaves it held.
//
// A second lock, the gate, is held only while waiting for the first one. A
// process that releases path and asks for it again must pass the gate, so it
// cannot overtake the one already waiting, however unlucky that one's timing.
func lockFile(path string, timeout time.Duration) (release func() error, err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create lock folder: %w", err)
	}
	deadline := time.Now().Add(timeout)

	gate, err := lockBy(path+gateSuffix, deadline)
	if err != nil {
		return nil, waitError(err, timeout)
	}
	// Closing a file releases its lock. Nothing was written to the gate, so a
	// failure to close it loses nothing.
	defer func() { _ = gate.Close() }()

	file, err := lockBy(path, deadline)
	if err != nil {
		return nil, waitError(err, timeout)
	}
	return file.Close, nil
}

// lockBy opens path and locks it, trying until the deadline.
func lockBy(path string, deadline time.Time) (*os.File, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open lock file: %w", err)
	}
	for {
		err := tryLock(file)
		if err == nil {
			return file, nil
		}
		if !errors.Is(err, errLocked) || time.Now().After(deadline) {
			_ = file.Close()
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		time.Sleep(lockPoll)
	}
}

// waitError tells the user what to do when the wait for a lock ran out.
func waitError(err error, timeout time.Duration) error {
	if !errors.Is(err, errLocked) {
		return err
	}
	return fmt.Errorf("gave up after %s, close other ApiWitness processes and try again: %w", timeout, err)
}
