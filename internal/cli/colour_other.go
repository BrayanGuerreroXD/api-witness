//go:build !windows

package cli

import "os"

// enableColour needs nothing outside Windows.
func enableColour(*os.File) bool { return true }
