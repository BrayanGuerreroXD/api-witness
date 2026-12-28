package main

import (
	"encoding/binary"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

const buildDir = "../../../desktop/build"

func TestRenderPaintsFillAndStroke(t *testing.T) {
	picture, err := parseSVG([]byte(`<svg viewBox="0 0 10 10">` +
		`<path fill="#ff0000" d="M 0 0 H 10 V 10 H 0 Z"/>` +
		`<path fill="none" stroke="#0000ff" stroke-width="2" d="M 5 0 L 5 10"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}
	img := render(picture, 10)
	for x, want := range map[int]color.NRGBA{0: {R: 0xff, A: 0xff}, 4: {B: 0xff, A: 0xff}} {
		if got := img.NRGBAAt(x, 5); got != want {
			t.Errorf("pixel %d = %v, want %v", x, got, want)
		}
	}
}

func TestParseRefusesWhatItCannotDraw(t *testing.T) {
	for name, svg := range map[string]string{
		"view box": `<svg viewBox="0 0 10 20"><path d="M 0 0"/></svg>`,
		"command":  `<svg viewBox="0 0 10 10"><path d="M 0 0 A 1 1"/></svg>`,
		"colour":   `<svg viewBox="0 0 10 10"><path fill="red" d="M 0 0"/></svg>`,
		"no start": `<svg viewBox="0 0 10 10"><path d="L 1 1"/></svg>`,
		"no path":  `<svg viewBox="0 0 10 10"/>`,
	} {
		if _, err := parseSVG([]byte(svg)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// The committed icon must be the rendering of the committed drawing.
func TestCommittedIconMatchesDrawing(t *testing.T) {
	out := filepath.Join(t.TempDir(), "icon.ico")
	if err := run(filepath.Join(buildDir, "icon.svg"), out, ""); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(buildDir, "icon.ico"))
	if err != nil {
		t.Fatal(err)
	}
	if count := binary.LittleEndian.Uint16(want[4:6]); int(count) != len(sizes()) {
		t.Fatalf("icon has %d images, want %d", count, len(sizes()))
	}
	if string(got) != string(want) {
		t.Error("icon.ico is stale: run go run ./internal/devtools/icon")
	}
}
