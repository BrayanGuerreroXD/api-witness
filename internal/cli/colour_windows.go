package cli

import (
	"os"

	"golang.org/x/sys/windows"
)

// enableColour turns on ANSI sequences in the Windows console.
func enableColour(file *os.File) bool {
	handle := windows.Handle(file.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(handle, &mode); err != nil {
		return false
	}
	return windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
}
