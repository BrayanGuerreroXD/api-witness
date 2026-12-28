package agents

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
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
	err = windows.LockFileEx(windows.Handle(file.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
	if err != nil {
		return nil, errors.Join(ErrBusy, file.Close())
	}
	return func() { _ = file.Close() }, nil
}
