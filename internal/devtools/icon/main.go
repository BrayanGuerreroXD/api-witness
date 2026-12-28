// Command icon renders desktop/build/icon.svg to desktop/build/icon.ico. Run it
// from the repository root after changing the drawing:
//
//	go run ./internal/devtools/icon
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

// sizes are the images of the icon, for 100 % to 200 % scaling and Explorer.
func sizes() []int { return []int{16, 20, 24, 32, 40, 48, 64, largest} }

func main() {
	svg := flag.String("svg", "desktop/build/icon.svg", "drawing to read")
	ico := flag.String("ico", "desktop/build/icon.ico", "icon to write")
	previews := flag.String("png", "", "also write each size as PNG into `DIR`")
	flag.Parse()
	if err := run(*svg, *ico, *previews); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(svg, ico, previews string) error {
	data, err := os.ReadFile(svg)
	if err != nil {
		return fmt.Errorf("read drawing: %w", err)
	}
	picture, err := parseSVG(data)
	if err != nil {
		return err
	}
	var images []*image.NRGBA
	for _, side := range sizes() {
		img := render(picture, side)
		images = append(images, img)
		if previews == "" {
			continue
		}
		var out bytes.Buffer
		if err := png.Encode(&out, img); err != nil {
			return fmt.Errorf("encode preview: %w", err)
		}
		name := filepath.Join(previews, fmt.Sprintf("icon-%d.png", side))
		if err := os.WriteFile(name, out.Bytes(), 0o600); err != nil {
			return fmt.Errorf("write preview: %w", err)
		}
	}
	encoded, err := encodeICO(images)
	if err != nil {
		return err
	}
	if err := os.WriteFile(ico, encoded, 0o600); err != nil {
		return fmt.Errorf("write icon: %w", err)
	}
	return nil
}
