//go:build !windows

package agents

import (
	"os/exec"
	"syscall"
)

// prepare gives the process its own group.
func prepare(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// processGroup is a process group. A child that leaves it is not reached.
type processGroup struct{ id int }

func enclose(pid int) (*processGroup, error) { return &processGroup{pid}, nil }

func (g *processGroup) kill() error { return syscall.Kill(-g.id, syscall.SIGKILL) }

func (g *processGroup) close() {}
