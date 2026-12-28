package core

import (
	"os"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// serverPath returns the program that agents start with "mcp": this one. Both
// the command line and the Windows app serve it, so no second file is needed.
func (s *Service) serverPath() (string, error) {
	if s.opts.ServerPath != "" {
		return s.opts.ServerPath, nil
	}
	self, err := os.Executable()
	if err != nil {
		return "", failure(app.CodeAgentUnavailable, "the ApiWitness program cannot be found: "+err.Error(),
			"start ApiWitness from its own folder")
	}
	return self, nil
}
