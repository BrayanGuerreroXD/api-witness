//go:build !windows

package core

import "errors"

// textProgram has no safe default outside Windows: the desktop openers may run
// a script instead of showing it.
func textProgram() (string, error) {
	return "", errors.New("no editor is configured")
}
