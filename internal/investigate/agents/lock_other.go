//go:build !windows

package agents

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// ErrBusy means another investigation is running (IN-15).
var ErrBusy = errors.New("another investigation is running")

// Lock holds the file at path for this process until release is called, or
// the process ends.
func Lock(path string) (release func(), err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open the lock: %w", err)
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, errors.Join(ErrBusy, file.Close())
	}
	return func() { _ = file.Close() }, nil
}
