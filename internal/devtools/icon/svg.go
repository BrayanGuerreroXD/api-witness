package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// curveSteps is how many line segments replace one cubic curve.
const curveSteps = 24

type point struct{ x, y float64 }

// shape is one path, flattened to polylines in view box units.
type shape struct {
	lines  [][]point
	fill   *color.NRGBA
	stroke *color.NRGBA
	width  float64
}

type drawing struct {
	size   float64 // side of the square view box
	shapes []shape
}

// parseSVG reads the small part of SVG that the icon uses: a square view box
// at the origin and path elements. Strokes always have round caps and joins.
func parseSVG(data []byte) (drawing, error) {
	var doc struct {
		ViewBox string `xml:"viewBox,attr"`
		Paths   []struct {
			D      string  `xml:"d,attr"`
			Fill   string  `xml:"fill,attr"`
			Stroke string  `xml:"stroke,attr"`
			Width  float64 `xml:"stroke-width,attr"`
		} `xml:"path"`
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return drawing{}, fmt.Errorf("parse svg: %w", err)
	}
	box := strings.Fields(doc.ViewBox)
	if len(box) != 4 || box[0] != "0" || box[1] != "0" || box[2] != box[3] {
		return drawing{}, fmt.Errorf("view box %q is not a square at the origin", doc.ViewBox)
	}
	size, err := strconv.ParseFloat(box[2], 64)
	if err != nil || size <= 0 {
		return drawing{}, fmt.Errorf("view box %q has no size", doc.ViewBox)
	}
	out := drawing{size: size}
	for i, p := range doc.Paths {
		s := shape{width: p.Width}
		if s.lines, err = flatten(p.D); err != nil {
			return drawing{}, fmt.Errorf("path %d: %w", i, err)
		}
		if s.fill, err = parseColour(p.Fill); err != nil {
			return drawing{}, fmt.Errorf("path %d fill: %w", i, err)
		}
		if s.stroke, err = parseColour(p.Stroke); err != nil {
			return drawing{}, fmt.Errorf("path %d stroke: %w", i, err)
		}
		out.shapes = append(out.shapes, s)
	}
	if len(out.shapes) == 0 {
		return drawing{}, errors.New("svg has no path")
	}
	return out, nil
}

// parseColour reads #rrggbb; "none" and "" mean no paint.
func parseColour(text string) (*color.NRGBA, error) {
	if text == "" || text == "none" {
		return nil, nil
	}
	hex, ok := strings.CutPrefix(text, "#")
	n, err := strconv.ParseUint(hex, 16, 32)
	if !ok || len(hex) != 6 || err != nil {
		return nil, fmt.Errorf("colour %q is not #rrggbb", text)
	}
	return &color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 0xff}, nil //nolint:gosec // each channel is one byte
}

// flatten turns path data with space separated absolute M, L, H, V, C and Z
// commands into polylines.
func flatten(data string) ([][]point, error) {
	arguments := map[string]int{"M": 2, "L": 2, "H": 1, "V": 1, "C": 6, "Z": 0}
	fields := strings.Fields(data)
	var lines [][]point
	var line []point
	var at point
	for i := 0; i < len(fields); {
		command := fields[i]
		count, known := arguments[command]
		if !known || i+count >= len(fields) {
			return nil, fmt.Errorf("unsupported or incomplete command %q", command)
		}
		v := make([]float64, count)
		for j := range v {
			n, err := strconv.ParseFloat(fields[i+1+j], 64)
			if err != nil {
				return nil, fmt.Errorf("command %s: %w", command, err)
			}
			v[j] = n
		}
		i += count + 1
		if command != "M" && len(line) == 0 {
			return nil, fmt.Errorf("command %s before M", command)
		}
		switch command {
		case "M":
			if len(line) > 0 {
				lines = append(lines, line)
			}
			at = point{v[0], v[1]}
			line = []point{at}
			continue
		case "L":
			at = point{v[0], v[1]}
		case "H":
			at.x = v[0]
		case "V":
			at.y = v[0]
		case "C":
			from := at
			at = point{v[4], v[5]}
			for step := 1; step < curveSteps; step++ {
				t := float64(step) / curveSteps
				line = append(line, cubic(from, point{v[0], v[1]}, point{v[2], v[3]}, at, t))
			}
		case "Z":
			at = line[0]
		}
		line = append(line, at)
	}
	if len(line) > 0 {
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return nil, errors.New("path is empty")
	}
	return lines, nil
}

func cubic(a, b, c, d point, t float64) point {
	u := 1 - t
	w0, w1, w2, w3 := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
	return point{w0*a.x + w1*b.x + w2*c.x + w3*d.x, w0*a.y + w1*b.y + w2*c.y + w3*d.y}
}
