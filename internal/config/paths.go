// Package config locates ApiWitness data and reads and writes its
// configuration file.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

// HomeEnv names the variable that puts every ApiWitness file under one folder.
const HomeEnv = "APIWITNESS_HOME"

const (
	appFolder    = "ApiWitness"
	xdgFolder    = "apiwitness"
	windowFolder = "window"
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
	// WindowDir holds the browser data of the desktop window. It is named by
	// no program, so that a file with another name keeps what the window knows.
	WindowDir string
}

// DefaultPaths returns the locations for the current user. APIWITNESS_HOME,
// when set, replaces all of them.
func DefaultPaths() (Paths, error) {
	return defaultPaths(runtime.GOOS, os.Getenv, os.UserHomeDir)
}

// defaultPaths follows the convention of the system named by goos.
func defaultPaths(goos string, getenv func(string) string, userHome func() (string, error)) (Paths, error) {
	if home := getenv(HomeEnv); home != "" {
		abs, err := filepath.Abs(home)
		if err != nil {
			return Paths{}, fmt.Errorf("resolve %s: %w", HomeEnv, err)
		}
		return Paths{
			ConfigFile: filepath.Join(abs, configName),
			DataDir:    filepath.Join(abs, "data"),
			UserRoot:   filepath.Join(abs, "user"),
			WindowDir:  filepath.Join(abs, windowFolder),
		}, nil
	}

	home, err := userHome()
	if err != nil {
		return Paths{}, fmt.Errorf("find the home folder: %w", err)
	}
	var configDir, dataDir string
	switch goos {
	case "windows":
		roaming, local := getenv("APPDATA"), getenv("LOCALAPPDATA")
		if roaming == "" || local == "" {
			return Paths{}, errors.New("APPDATA and LOCALAPPDATA must be set, or set " + HomeEnv)
		}
		configDir, dataDir = filepath.Join(roaming, appFolder), filepath.Join(local, appFolder)
	case "darwin":
		configDir = filepath.Join(home, "Library", "Application Support", appFolder)
		dataDir = configDir
	default:
		configDir = xdgDir(getenv("XDG_CONFIG_HOME"), home, ".config")
		dataDir = xdgDir(getenv("XDG_DATA_HOME"), home, ".local", "share")
	}
	return Paths{
		ConfigFile: filepath.Join(configDir, configName),
		DataDir:    dataDir,
		UserRoot:   filepath.Join(home, appFolder),
		WindowDir:  filepath.Join(dataDir, windowFolder),
	}, nil
}

// xdgDir returns the ApiWitness folder under an XDG base directory. The XDG
// specification says to ignore a value that is not an absolute path.
func xdgDir(value, home string, fallback ...string) string {
	if !filepath.IsAbs(value) {
		value = filepath.Join(append([]string{home}, fallback...)...)
	}
	return filepath.Join(value, xdgFolder)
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
