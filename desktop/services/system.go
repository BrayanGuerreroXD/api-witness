// Package services holds the thin bindings the desktop frontend calls. It does
// not import Wails, so every service can be tested as plain Go.
package services

import (
	"runtime"

	"github.com/BrayanGuerreroXD/api-witness/internal/version"
)

// SystemInfo identifies the running build.
type SystemInfo struct {
	// Version is the release version of the build.
	Version string `json:"version"`
	// Commit is the source revision of the build.
	Commit string `json:"commit"`
	// OS is the operating system the app runs on.
	OS string `json:"os"`
}

// System reports facts about the application itself.
type System struct{}

// Info returns the build identity and operating system.
func (System) Info() SystemInfo {
	return SystemInfo{Version: version.Version, Commit: version.Commit, OS: runtime.GOOS}
}
