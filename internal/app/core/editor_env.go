package core

import (
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// editorVariables name the editor of a person, the graphical one first.
var editorVariables = []string{"VISUAL", "EDITOR"}

// graphicalEditors are programs that open their own window. Any other may need
// a terminal, which the desktop app does not have to give.
var graphicalEditors = []string{
	"atom", "bbedit", "code", "code-insiders", "codium", "cursor", "emacs", "gedit",
	"gnome-text-editor", "goland", "gvim", "idea", "kate", "kwrite", "mate",
	"mousepad", "mvim", "nova", "pluma", "pycharm", "subl", "vscodium",
	"webstorm", "windsurf", "xed", "zed", "zeditor",
}

// terminalFlags keep emacs inside the terminal.
var terminalFlags = []string{"-nw", "-t", "--tty", "--no-window-system"}

func isGraphical(args []string) bool {
	name := strings.ToLower(filepath.Base(args[0]))
	if !slices.Contains(graphicalEditors, name) {
		return false
	}
	inTerminal := func(a string) bool { return slices.Contains(terminalFlags, a) }
	return name != "emacs" || !slices.ContainsFunc(args[1:], inTerminal)
}

// environmentEditor returns the command of the first of $VISUAL and $EDITOR
// that names a graphical editor.
func environmentEditor(h editorHost, getenv func(string) string) ([]string, error) {
	var refused string
	for _, variable := range editorVariables {
		args := splitCommand(getenv(variable))
		if len(args) == 0 {
			continue
		}
		if !isGraphical(args) {
			if refused == "" {
				refused = "$" + variable + " names " + strconv.Quote(args[0]) +
					", which is not a known graphical editor: a terminal editor cannot open from a window"
			}
			continue
		}
		program, err := h.program(args[0])
		if err != nil {
			return nil, err
		}
		args[0] = program
		return args, nil
	}
	if refused != "" {
		return nil, errors.New(refused)
	}
	return nil, errors.New("no editor is configured: VS Code was not found and $VISUAL and $EDITOR are not set")
}
