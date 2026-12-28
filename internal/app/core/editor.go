package core

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/project"
)

// The placeholders a configured editor command may hold.
const (
	filePlaceholder = "{file}"
	linePlaceholder = "{line}"
)

// editorHost is what the choice of an editor needs from the machine.
type editorHost struct {
	lookPath func(string) (string, error)
	isFile   func(string) bool
	// vsCode is where VS Code installs when it is not on PATH.
	vsCode string
	// textProgram returns the command that opens a text file when VS Code is
	// not there. The file is added to it.
	textProgram func(editorHost) ([]string, error)
}

func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func localHost(getenv func(string) string) editorHost {
	return editorHost{
		lookPath: exec.LookPath,
		isFile:   isRegularFile,
		vsCode:   vsCodeInstall(runtime.GOOS, getenv),
		textProgram: func(h editorHost) ([]string, error) {
			return textProgram(h, getenv)
		},
	}
}

// vsCodeInstall returns where VS Code installs on the system, or "". An
// application started from the desktop of macOS has a short PATH.
func vsCodeInstall(goos string, getenv func(string) string) string {
	switch goos {
	case "windows":
		if local := getenv("LOCALAPPDATA"); local != "" {
			return filepath.Join(local, "Programs", "Microsoft VS Code", "Code.exe")
		}
	case "darwin":
		return "/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code"
	}
	return ""
}

// splitCommand cuts a command line into arguments at spaces outside double
// quotes. Nothing else is interpreted: the result never reaches a shell.
func splitCommand(command string) []string {
	var args []string
	var current strings.Builder
	quoted, started := false, false
	for _, c := range command {
		switch {
		case c == '"':
			quoted, started = !quoted, true
		case (c == ' ' || c == '\t') && !quoted:
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
		default:
			current.WriteRune(c)
			started = true
		}
	}
	if started {
		args = append(args, current.String())
	}
	return args
}

func isVSCode(program string) bool {
	name := strings.ToLower(filepath.Base(program))
	name = strings.TrimSuffix(name, filepath.Ext(name))
	return name == "code" || name == "code-insiders" || name == "code - insiders"
}

// program returns the executable behind a name. Batch files run through
// cmd.exe, which would read a file name as commands, so they are refused; the
// launcher script of VS Code is replaced by the program beside it.
func (h editorHost) program(name string) (string, error) {
	path, err := h.lookPath(name)
	if err != nil {
		return "", failure(app.CodeInvalidInput, "the editor "+strconv.Quote(name)+" was not found",
			"set the editor to the full path of its program")
	}
	ext := strings.ToLower(filepath.Ext(path))
	launcher := ext == ".cmd" || ext == ".bat" || ext == ""
	if isVSCode(path) && launcher {
		for _, exe := range []string{"Code.exe", "Code - Insiders.exe"} {
			beside := filepath.Join(filepath.Dir(filepath.Dir(path)), exe)
			if h.isFile(beside) {
				return beside, nil
			}
		}
	}
	if ext == ".cmd" || ext == ".bat" {
		return "", failure(app.CodeBlockedByPolicy, "a batch file cannot be used as the editor: "+path,
			"set the editor to an executable")
	}
	return path, nil
}

// editorCommand returns the argument list that opens file at line. file is an
// absolute path; it is only ever an argument, never the program.
func editorCommand(h editorHost, setting, file string, line int) ([]string, error) {
	line = max(line, 1)
	args := []string{strings.TrimSpace(setting)}
	if !h.isFile(args[0]) { // an unquoted path may hold spaces
		args = splitCommand(setting)
	}
	if len(args) == 0 {
		return h.defaultCommand(file, line)
	}
	name := args[0]
	program, err := h.program(name)
	if err != nil {
		return nil, err
	}
	args[0] = program
	named := false
	fill := strings.NewReplacer(filePlaceholder, file, linePlaceholder, strconv.Itoa(line))
	for i := 1; i < len(args); i++ {
		named = named || strings.Contains(args[i], filePlaceholder)
		args[i] = fill.Replace(args[i])
	}
	switch {
	case named:
		return args, nil
	case isVSCode(program):
		if !slices.Contains(args[1:], "-g") && !slices.Contains(args[1:], "--goto") {
			args = append(args, "-g")
		}
		return append(args, file+":"+strconv.Itoa(line)), nil
	}
	return append(args, file), nil
}

// defaultCommand uses VS Code when it is found, and otherwise what the system
// gives for text files. The file is never opened by its own file type, which would
// run a script.
func (h editorHost) defaultCommand(file string, line int) ([]string, error) {
	code, err := h.program("code")
	if err != nil && h.vsCode != "" && h.isFile(h.vsCode) {
		code, err = h.vsCode, nil
	}
	if err == nil {
		return []string{code, "-g", file + ":" + strconv.Itoa(line)}, nil
	}
	text, err := h.textProgram(h)
	if err != nil {
		return nil, failure(app.CodeInvalidInput, err.Error(), "set an editor in the settings")
	}
	return append(text, file), nil
}

// start runs the editor without a shell and does not wait for it.
func start(args []string) error {
	cmd := exec.Command(args[0], args[1:]...)
	// A variable set by Electron-based terminals would start VS Code as Node.
	cmd.Env = slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "ELECTRON_RUN_AS_NODE=")
	})
	if err := cmd.Start(); err != nil {
		return failure(app.CodeInternal, "the editor did not start: "+err.Error(), "check the editor setting")
	}
	go func() { _ = cmd.Wait() }() // the exit status of an editor says nothing
	return nil
}

// editorTarget returns the real path of a project file.
func editorTarget(p registered, file string) (string, error) {
	root, err := project.NewRoot(p.cfg.Root)
	if err != nil {
		return "", wrap(err)
	}
	path, err := root.Resolve(file)
	if err != nil {
		return "", wrap(err)
	}
	if !isRegularFile(path) {
		return "", invalid(file+" is not a file", "choose a source file of the project")
	}
	return path, nil
}

// OpenInEditor opens a project file in the configured editor.
func (s *Service) OpenInEditor(ctx context.Context, req app.OpenInEditorRequest) error {
	p, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return err
	}
	file, err := editorTarget(p, req.Path)
	if err != nil {
		return err
	}
	setting, err := meta(ctx, db.DB, editorKey)
	if err != nil {
		return wrap(err)
	}
	args, err := editorCommand(localHost(s.opts.Getenv), setting, file, req.Line)
	if err != nil {
		return err
	}
	return start(args)
}
