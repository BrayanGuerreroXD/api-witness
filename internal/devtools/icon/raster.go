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
	areas := areasOf(d.shapes)
	for y := range side {
		for x := range side {
			var r, g, b, covered int
			for sy := range samples {
				for sx := range samples {
					p := point{(float64(x*samples+sx) + 0.5) * scale, (float64(y*samples+sy) + 0.5) * scale}
					if c, ok := paintAt(d.shapes, areas, p); ok {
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

// area is the rectangle outside which a shape paints nothing. It only saves
// time: most samples are far from most shapes.
type area struct{ low, high point }

func (a area) holds(p point) bool {
	return p.x >= a.low.x && p.x <= a.high.x && p.y >= a.low.y && p.y <= a.high.y
}

func areasOf(shapes []shape) []area {
	out := make([]area, len(shapes))
	for i, s := range shapes {
		a := area{point{math.Inf(1), math.Inf(1)}, point{math.Inf(-1), math.Inf(-1)}}
		for _, line := range s.lines {
			for _, p := range line {
				a.low = point{min(a.low.x, p.x), min(a.low.y, p.y)}
				a.high = point{max(a.high.x, p.x), max(a.high.y, p.y)}
			}
		}
		// A stroke reaches half its width beyond its line.
		a.low = point{a.low.x - s.width/2, a.low.y - s.width/2}
		a.high = point{a.high.x + s.width/2, a.high.y + s.width/2}
		out[i] = a
	}
	return out
}

// paintAt returns the colour of the topmost shape that covers the point.
func paintAt(shapes []shape, areas []area, p point) (color.NRGBA, bool) {
	for i := len(shapes) - 1; i >= 0; i-- {
		if !areas[i].holds(p) {
			continue
		}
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
			up, down := a.y <= p.y && b.y > p.y, a.y > p.y && b.y <= p.y
			if !up && !down {
				continue
			}
			side := (b.x-a.x)*(p.y-a.y) - (p.x-a.x)*(b.y-a.y)
			switch {
			case up && side > 0:
				winding++
			case down && side < 0:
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
			// A segment whose rectangle is farther than the radius is farther too.
			if p.x < min(a.x, b.x)-radius || p.x > max(a.x, b.x)+radius ||
				p.y < min(a.y, b.y)-radius || p.y > max(a.y, b.y)+radius {
				continue
			}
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
