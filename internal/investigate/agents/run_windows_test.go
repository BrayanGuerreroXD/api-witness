package agents

import "golang.org/x/sys/windows"

// ended reports whether a process is gone.
func ended(pid int) bool {
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return true
	}
	defer func() { _ = windows.CloseHandle(process) }()
	state, err := windows.WaitForSingleObject(process, 5000)
	return err == nil && state == windows.WAIT_OBJECT_0
}
