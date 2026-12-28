package agents

import (
	"errors"
	"fmt"
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// prepare starts the process suspended, so that it cannot start another one
// before it is in the job.
func prepare(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_SUSPENDED}
}

// processGroup is a job object: its processes and theirs end with it.
type processGroup struct{ job windows.Handle }

// enclose puts a suspended process in a new job and lets it run.
func enclose(pid int) (*processGroup, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("create the job: %w", err)
	}
	g := &processGroup{job}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE,
		},
	}
	_, err = windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))) //nolint:gosec // the Windows call takes a pointer to the structure
	if err == nil {
		err = g.assign(uint32(pid)) //nolint:gosec // a Windows process id is 32 bits
	}
	if err == nil {
		err = resume(uint32(pid)) //nolint:gosec // a Windows process id is 32 bits
	}
	if err != nil {
		g.close()
		return nil, err
	}
	return g, nil
}

func (g *processGroup) assign(pid uint32) error {
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, pid)
	if err != nil {
		return fmt.Errorf("open the process: %w", err)
	}
	defer func() { _ = windows.CloseHandle(process) }()
	return windows.AssignProcessToJobObject(g.job, process)
}

// resume starts the threads of a suspended process.
func resume(pid uint32) error {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return fmt.Errorf("list the threads: %w", err)
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	entry := windows.ThreadEntry32{Size: uint32(unsafe.Sizeof(windows.ThreadEntry32{}))}
	resumed := 0
	for err = windows.Thread32First(snapshot, &entry); err == nil; err = windows.Thread32Next(snapshot, &entry) {
		if entry.OwnerProcessID != pid {
			continue
		}
		thread, err := windows.OpenThread(windows.THREAD_SUSPEND_RESUME, false, entry.ThreadID)
		if err != nil {
			return fmt.Errorf("open a thread: %w", err)
		}
		_, err = windows.ResumeThread(thread)
		if closeErr := windows.CloseHandle(thread); err == nil {
			err = closeErr
		}
		if err != nil {
			return fmt.Errorf("resume the process: %w", err)
		}
		resumed++
	}
	if resumed == 0 {
		return errors.New("resume the process: it has no thread")
	}
	return nil
}

func (g *processGroup) kill() error { return windows.TerminateJobObject(g.job, 1) }

func (g *processGroup) close() { _ = windows.CloseHandle(g.job) }
