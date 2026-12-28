package core

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// serverPath returns the apiwitness program, whose mcp command agents start:
// this program, or the one beside it.
func (s *Service) serverPath() (string, error) {
	if s.opts.ServerPath != "" {
		return s.opts.ServerPath, nil
	}
	const hint = "install apiwitness beside this program"
	self, err := os.Executable()
	if err != nil {
		return "", failure(app.CodeAgentUnavailable, "the apiwitness program cannot be found: "+err.Error(), hint)
	}
	name := "apiwitness" + filepath.Ext(self)
	if strings.EqualFold(filepath.Base(self), name) {
		return self, nil
	}
	beside := filepath.Join(filepath.Dir(self), name)
	if _, err := os.Stat(beside); err != nil {
		return "", failure(app.CodeAgentUnavailable, "there is no "+name+" beside this program", hint)
	}
	return beside, nil
}
