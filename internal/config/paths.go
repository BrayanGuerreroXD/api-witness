// Package config locates ApiWitness data and reads and writes its
// configuration file.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// HomeEnv names the variable that puts every ApiWitness file under one folder.
const HomeEnv = "APIWITNESS_HOME"

const (
	appFolder    = "ApiWitness"
	configName   = "config.yaml"
	databaseName = "apiwitness.db"
	maxNameRunes = 100
)

// Paths are the places ApiWitness keeps its files.
type Paths struct {
	// ConfigFile is the YAML configuration file.
	ConfigFile string
	// DataDir holds one database folder per project.
	DataDir string
	// UserRoot holds the default scenario and export folders.
	UserRoot string
}

// DefaultPaths returns the locations for the current user. APIWITNESS_HOME,
// when set, replaces all of them.
func DefaultPaths() (Paths, error) {
	if home := os.Getenv(HomeEnv); home != "" {
		abs, err := filepath.Abs(home)
		if err != nil {
			return Paths{}, fmt.Errorf("resolve %s: %w", HomeEnv, err)
		}
		return Paths{
			ConfigFile: filepath.Join(abs, configName),
			DataDir:    filepath.Join(abs, "data"),
			UserRoot:   filepath.Join(abs, "user"),
		}, nil
	}

	roaming, local := os.Getenv("APPDATA"), os.Getenv("LOCALAPPDATA")
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, fmt.Errorf("find the home folder: %w", err)
	}
	if roaming == "" || local == "" {
		return Paths{}, errors.New("APPDATA and LOCALAPPDATA must be set, or set " + HomeEnv)
	}
	return Paths{
		ConfigFile: filepath.Join(roaming, appFolder, configName),
		DataDir:    filepath.Join(local, appFolder),
		UserRoot:   filepath.Join(home, appFolder),
	}, nil
}

// ProjectDatabase returns the database file of a project. The id must already
// be a safe folder name, so that two ids never share a database.
func (p Paths) ProjectDatabase(projectID string) (string, error) {
	if projectID != SanitizeName(projectID) {
		return "", fmt.Errorf("project id %q is not a valid folder name", projectID)
	}
	return filepath.Join(p.DataDir, "projects", projectID, databaseName), nil
}

// DefaultScenariosDir returns the scenario folder used when none is chosen.
func (p Paths) DefaultScenariosDir(projectName string) string {
	return filepath.Join(p.UserRoot, SanitizeName(projectName), "scenarios")
}

// DefaultExportsDir returns the export folder used when none is chosen.
func (p Paths) DefaultExportsDir(projectName string) string {
	return filepath.Join(p.UserRoot, SanitizeName(projectName), "exports")
}

// SanitizeName turns a project name into one that Windows accepts as a single
// folder name. It never returns an empty string.
func SanitizeName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '-'
		}
		return r
	}, strings.ToValidUTF8(name, "-"))

	if utf8.RuneCountInString(name) > maxNameRunes {
		name = string([]rune(name)[:maxNameRunes])
	}
	name = strings.TrimRight(strings.TrimLeft(name, " "), " .")
	if name == "" {
		return "project"
	}
	if reservedName(name) {
		return "_" + name
	}
	return name
}

// reservedName reports whether Windows treats the name as a device, which it
// does with or without an extension.
func reservedName(name string) bool {
	base, _, _ := strings.Cut(name, ".")
	base = strings.ToUpper(strings.TrimRight(base, " "))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	for _, prefix := range []string{"COM", "LPT"} {
		if digit, ok := strings.CutPrefix(base, prefix); ok {
			return utf8.RuneCountInString(digit) == 1 && strings.ContainsAny(digit, "0123456789¹²³")
		}
	}
	return false
}
