package reader

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// outputDirs are folder names that hold build output only in some places: they
// are also ordinary package names.
var outputDirs = []string{"target", "build", "dist", "out", "bin"}

// buildFiles mark the folder of a module that is built. Any "settings.gradle*"
// marks one too.
var buildFiles = []string{
	"pom.xml", "build.gradle", "build.gradle.kts", "package.json",
	"pyproject.toml", "setup.py", "requirements.txt", "tsconfig.json",
}

// sourceTrees hold packages only, whatever their folders are called.
var sourceTrees = []string{"src/main/java", "src/test/java", "src/main/kotlin"}

// isBuildOutput reports whether the folder rel, found at abs, holds build
// output: it has an output name, it is not below a source tree, and it is at
// the project root or directly beside a build or package file.
func isBuildOutput(rel, abs string) bool {
	if !slices.Contains(outputDirs, strings.ToLower(path.Base(rel))) {
		return false
	}
	parent := path.Dir(rel)
	for _, tree := range sourceTrees {
		if strings.Contains("/"+parent+"/", "/"+tree+"/") {
			return false
		}
	}
	if parent == "." {
		return true
	}
	// An unreadable folder shows no build file, so its content is kept.
	siblings, err := os.ReadDir(filepath.Dir(abs))
	if err != nil {
		return false
	}
	return slices.ContainsFunc(siblings, func(e os.DirEntry) bool {
		name := strings.ToLower(e.Name())
		return !e.IsDir() && (slices.Contains(buildFiles, name) || strings.HasPrefix(name, "settings.gradle"))
	})
}
