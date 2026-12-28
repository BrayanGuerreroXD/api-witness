package core

import (
	"os"
	"path/filepath"

	"github.com/BrayanGuerreroXD/api-witness/internal/investigate/agents"
)

// sweepInvestigations removes the control files that investigations left
// behind, such as those of a process that was killed: they name the project,
// its gaps and what the agent submitted (SE-6). One that is running now holds
// the lock and removes its own folder when it ends.
func (s *Service) sweepInvestigations() error {
	base := filepath.Join(s.opts.Paths.DataDir, "investigations")
	if _, err := os.Stat(base); err != nil {
		return nil // nothing was ever investigated
	}
	release, err := agents.Lock(filepath.Join(s.opts.Paths.DataDir, investigationLock))
	if err != nil {
		return nil
	}
	defer release()
	return os.RemoveAll(base)
}

// removeLeftovers deletes copies of the configuration that a killed process
// left half written. The caller holds the configuration lock.
func (s *Service) removeLeftovers() {
	pattern := s.opts.Paths.ConfigFile + ".*.tmp"
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return
	}
	for _, leftover := range matches {
		_ = os.Remove(leftover) // the next deletion tries again
	}
}
