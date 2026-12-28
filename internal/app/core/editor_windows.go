package core

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// userChoice is where Windows keeps the program a person chose for .txt files.
const userChoice = `Software\Microsoft\Windows\CurrentVersion\Explorer\FileExts\.txt\UserChoice`

// notText are programs that would not show a file given to them.
var notText = []string{"rundll32.exe", "openwith.exe", "cmd.exe", "powershell.exe", "pwsh.exe", "wscript.exe", "cscript.exe"}

// registryText returns a string value of the registry, or "".
func registryText(root registry.Key, path, name string) string {
	key, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer func() { _ = key.Close() }() // read only
	value, kind, err := key.GetStringValue(name)
	if err != nil {
		return ""
	}
	if kind == registry.EXPAND_SZ {
		if expanded, err := registry.ExpandString(value); err == nil {
			return expanded
		}
	}
	return value
}

// associated returns the program registered for .txt files, or "". Store apps
// register no command line and give "".
func associated() string {
	kind := registryText(registry.CURRENT_USER, userChoice, "ProgId")
	if kind == "" {
		kind = registryText(registry.CLASSES_ROOT, ".txt", "")
	}
	if kind == "" {
		return ""
	}
	command := splitCommand(registryText(registry.CLASSES_ROOT, kind+`\shell\open\command`, ""))
	if len(command) == 0 {
		return ""
	}
	return command[0]
}

// textProgram returns the program that opens .txt files, or Notepad.
func textProgram(editorHost, func(string) string) ([]string, error) {
	program := associated()
	name := strings.ToLower(filepath.Base(program))
	// Store apps cannot be started by their path.
	packaged := strings.Contains(strings.ToLower(program), `\windowsapps\`)
	if filepath.IsAbs(program) && strings.HasSuffix(name, ".exe") && !slices.Contains(notText, name) &&
		!packaged && isRegularFile(program) {
		return []string{program}, nil
	}
	return []string{filepath.Join(os.Getenv("SystemRoot"), "System32", "notepad.exe")}, nil
}
