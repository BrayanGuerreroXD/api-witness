package main

import (
	"image"
	"image/color"
	"math"
)

// samples is the number of samples per pixel side.
const samples = 8

// render draws the picture as a square image of side pixels, smoothing edges
// by sampling each pixel several times.
func render(d drawing, side int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	scale := d.size / float64(side*samples)
	for y := range side {
		for x := range side {
			var r, g, b, covered int
			for sy := range samples {
				for sx := range samples {
					p := point{(float64(x*samples+sx) + 0.5) * scale, (float64(y*samples+sy) + 0.5) * scale}
					if c, ok := paintAt(d.shapes, p); ok {
						r, g, b = r+int(c.R), g+int(c.G), b+int(c.B)
						covered++
					}
				}
			}
			if covered == 0 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(r / covered),                          //nolint:gosec // a mean of bytes
				G: uint8(g / covered),                          //nolint:gosec // a mean of bytes
				B: uint8(b / covered),                          //nolint:gosec // a mean of bytes
				A: uint8(covered * 0xff / (samples * samples)), //nolint:gosec // at most 0xff
			})
		}
	}
	return img
}

// paintAt returns the colour of the topmost shape that covers the point.
func paintAt(shapes []shape, p point) (color.NRGBA, bool) {
	for i := len(shapes) - 1; i >= 0; i-- {
		s := shapes[i]
		if s.stroke != nil && near(s.lines, p, s.width/2) {
			return *s.stroke, true
		}
		if s.fill != nil && inside(s.lines, p) {
			return *s.fill, true
		}
	}
	return color.NRGBA{}, false
}

// inside applies the non-zero winding rule.
func inside(lines [][]point, p point) bool {
	winding := 0
	for _, line := range lines {
		for i, a := range line {
			b := line[(i+1)%len(line)]
			side := (b.x-a.x)*(p.y-a.y) - (p.x-a.x)*(b.y-a.y)
			switch {
			case a.y <= p.y && b.y > p.y && side > 0:
				winding++
			case a.y > p.y && b.y <= p.y && side < 0:
				winding--
			}
		}
	}
	return winding != 0
}

// near reports whether the point is within radius of any segment, which gives
// round caps and joins.
func near(lines [][]point, p point, radius float64) bool {
	for _, line := range lines {
		for i := 1; i < len(line); i++ {
			a, b := line[i-1], line[i]
			dx, dy := b.x-a.x, b.y-a.y
			t := 0.0
			if length := dx*dx + dy*dy; length > 0 {
				t = math.Max(0, math.Min(1, ((p.x-a.x)*dx+(p.y-a.y)*dy)/length))
			}
			if math.Hypot(p.x-a.x-t*dx, p.y-a.y-t*dy) <= radius {
				return true
			}
		}
	}
	return false
}
