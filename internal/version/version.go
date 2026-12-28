// Package version holds the build identity of the binaries.
package version

// Version and Commit are overridden at build time with
// -ldflags "-X github.com/brayanguerrero/apiwitness/internal/version.Version=...".
var (
	// Version is the release version of the build.
	Version = "dev"
	// Commit is the source revision of the build.
	Commit = "dev"
)
