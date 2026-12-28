package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

// maxLine bounds one answer or secret read from standard input.
const maxLine = 64 << 10

// readLine reads one line without consuming what follows it.
func readLine(r io.Reader) (string, error) {
	var line []byte
	buffer := make([]byte, 1)
	for len(line) <= maxLine {
		n, err := r.Read(buffer)
		if n == 1 {
			if buffer[0] == '\n' {
				return strings.TrimSuffix(string(line), "\r"), nil
			}
			line = append(line, buffer[0])
		}
		if errors.Is(err, io.EOF) {
			return strings.TrimSuffix(string(line), "\r"), nil
		}
		if err != nil {
			return "", fmt.Errorf("read input: %w", err)
		}
	}
	return "", errors.New("read input: the line is too long")
}

// ask prints a question on stderr and returns the answer.
func (s *session) ask(question string) (string, error) {
	fmt.Fprint(s.opts.Err, question)
	answer, err := readLine(s.opts.In)
	return strings.ToLower(strings.TrimSpace(answer)), err
}

// readSecret reads a secret without echo from a terminal, or one line from
// standard input.
func (s *session) readSecret(prompt string) (string, error) {
	file, isFile := s.opts.In.(*os.File)
	if !s.opts.Interactive || !isFile || !term.IsTerminal(int(file.Fd())) {
		return readLine(s.opts.In)
	}
	fmt.Fprint(s.opts.Err, prompt)
	value, err := term.ReadPassword(int(file.Fd()))
	fmt.Fprintln(s.opts.Err)
	if err != nil {
		return "", fmt.Errorf("read the secret: %w", err)
	}
	return string(value), nil
}

// useColour says whether colour may be written (CL-5).
func useColour(terminal bool, getenv func(string) string) bool {
	return terminal && getenv("NO_COLOR") == ""
}

// The ANSI colours. Colour only repeats what a word already says.
const (
	green  = "32"
	red    = "31"
	yellow = "33"
)

// painter colours words when the results go to a terminal.
func (s *session) painter() func(colour, word string) string {
	file, isFile := s.opts.Out.(*os.File)
	on := isFile && useColour(term.IsTerminal(int(file.Fd())), s.opts.Getenv) && enableColour(file)
	return func(colour, word string) string {
		if !on {
			return word
		}
		return "\x1b[" + colour + "m" + word + "\x1b[0m"
	}
}
