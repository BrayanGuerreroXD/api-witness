package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"unicode"
	"unicode/utf8"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// jsonVersion is the version of the JSON output shapes.
const jsonVersion = 1

// unsafe reports characters that can drive a terminal, reorder its text or
// hide in it (Trojan Source).
func unsafe(r rune) bool {
	return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) ||
		(r >= 0x200B && r <= 0x200D) || (r >= 0x2028 && r <= 0x2029) || r == 0xFEFF
}

// visibly writes the unsafe characters of text, except those of keep, so that
// a person sees them instead of obeying them.
func visibly(text, keep string) string {
	var out strings.Builder
	for _, r := range text {
		if unsafe(r) && !strings.ContainsRune(keep, r) {
			fmt.Fprintf(&out, "<U+%04X>", r)
		} else {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// clean makes one line of untrusted text safe to print.
func clean(text string) string {
	return visibly(strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(text), "")
}

// cleanBlock is clean for text of several lines.
func cleanBlock(text string) string {
	return visibly(strings.ReplaceAll(text, "\r\n", "\n"), "\n\t")
}

// writeJSON writes one document, escaping the characters that encoding/json
// leaves raw and a terminal would obey.
func writeJSON(w io.Writer, document any) error {
	data, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	var out strings.Builder
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if unsafe(r) {
			fmt.Fprintf(&out, "\\u%04x", r)
		} else {
			out.Write(data[:size])
		}
		data = data[size:]
	}
	out.WriteByte('\n')
	_, err = io.WriteString(w, out.String())
	return err
}

// result prints data as JSON with --json, and as text otherwise.
func (s *session) result(data any, text func(w io.Writer)) error {
	var err error
	if s.json {
		err = writeJSON(s.opts.Out, struct {
			Version int `json:"version"`
			Data    any `json:"data"`
		}{jsonVersion, data})
	} else {
		var out strings.Builder
		text(&out)
		_, err = io.WriteString(s.opts.Out, out.String())
	}
	if err != nil {
		return fmt.Errorf("write the result: %w", err)
	}
	return nil
}

func (s *session) printError(failure app.Error, asJSON bool) {
	if asJSON {
		// Nothing is left to report to when stderr fails.
		_ = writeJSON(s.opts.Err, struct {
			Version int       `json:"version"`
			Error   app.Error `json:"error"`
		}{jsonVersion, failure})
		return
	}
	fmt.Fprintf(s.opts.Err, "error: %s (%s)\n", clean(failure.Message), clean(failure.Code))
	if failure.Hint != "" {
		fmt.Fprintf(s.opts.Err, "hint: %s\n", clean(failure.Hint))
	}
}

// progress prints progress events to stderr; with --json it stays silent.
func (s *session) progress(event app.Progress) {
	if s.json {
		return
	}
	line := clean(event.Stage)
	if event.Total > 0 {
		line += fmt.Sprintf(" %d/%d", event.Done, event.Total)
	}
	if event.Message != "" {
		line += ": " + clean(event.Message)
	}
	fmt.Fprintln(s.opts.Err, line)
}

// table writes aligned columns. Cells are cleaned.
func table(w io.Writer, rows [][]string) {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = clean(cell)
		}
		fmt.Fprintln(tw, strings.TrimRight(strings.Join(cells, "\t"), "\t"))
	}
	// The destination is an in-memory buffer, so flushing cannot fail.
	_ = tw.Flush()
}

// count writes "1 gap" or "3 gaps".
func count(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return fmt.Sprintf("%d %s", n, word)
}

// location writes a source place as path:line or path:start-end.
func location(ref app.SourceRef) string {
	if ref.Path == "" {
		return ""
	}
	if ref.StartLine <= 0 {
		return ref.Path
	}
	if ref.EndLine > ref.StartLine {
		return fmt.Sprintf("%s:%d-%d", ref.Path, ref.StartLine, ref.EndLine)
	}
	return fmt.Sprintf("%s:%d", ref.Path, ref.StartLine)
}
