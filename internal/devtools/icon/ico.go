package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
)

// largest is the icon size stored as PNG; smaller ones are bitmaps, which
// every tool that reads icons understands.
const largest = 256

// encodeICO writes the images, each square and at most 256 pixels, as one
// Windows icon file.
func encodeICO(images []*image.NRGBA) ([]byte, error) {
	var header, data bytes.Buffer
	put := func(w *bytes.Buffer, values ...any) {
		for _, v := range values {
			// Writing fixed size values to a buffer cannot fail.
			_ = binary.Write(w, binary.LittleEndian, v)
		}
	}
	put(&header, uint16(0), uint16(1), uint16(len(images))) //nolint:gosec // a handful of sizes
	offset := 6 + 16*len(images)
	for _, img := range images {
		side := img.Bounds().Dx()
		if side < 1 || side > largest || side != img.Bounds().Dy() {
			return nil, fmt.Errorf("image %v is not a square icon size", img.Bounds())
		}
		start := data.Len()
		if side == largest {
			if err := png.Encode(&data, img); err != nil {
				return nil, fmt.Errorf("encode png: %w", err)
			}
		} else {
			writeBitmap(&data, img, put)
		}
		size := data.Len() - start
		// A side of 256 is written as 0.
		put(&header, uint8(side%largest), uint8(side%largest), uint8(0), uint8(0), //nolint:gosec // below 256
			uint16(1), uint16(32), uint32(size), uint32(offset+start)) //nolint:gosec // a small file
	}
	return append(header.Bytes(), data.Bytes()...), nil
}

// writeBitmap writes a 32 bit device independent bitmap: header, rows from the
// bottom up in BGRA, and the unused transparency mask.
func writeBitmap(w *bytes.Buffer, img *image.NRGBA, put func(*bytes.Buffer, ...any)) {
	side := img.Bounds().Dx()
	// The height counts the colour rows and the mask rows.
	put(w, uint32(40), int32(side), int32(2*side), uint16(1), uint16(32), //nolint:gosec // below 256
		uint32(0), uint32(0), int32(0), int32(0), uint32(0), uint32(0))
	for y := side - 1; y >= 0; y-- {
		for x := range side {
			c := img.NRGBAAt(x, y)
			w.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	// Mask rows are padded to four bytes.
	w.Write(make([]byte, (side+31)/32*4*side))
}
