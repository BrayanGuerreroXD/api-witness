//go:build !windows

package agents

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// ended reports whether a process is gone. One that was killed and not yet
// collected by its new parent is gone too; Linux says so under /proc.
func ended(pid int) bool {
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return true
		}
		stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err == nil && strings.Contains(string(stat), ") Z ") {
			return true
		}
	}
	return false
}
