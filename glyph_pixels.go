package main

import (
	"compress/zlib"
	_ "embed"
	"encoding/binary"
	"io"
	"math"
	"strings"
)

// Random-access, premultiplied BGRA glyphs. Do not decode a whole sheet
// to draw one candidate, especially when the recent list spans many groups.
//
//go:embed assets/glyphs.dat
var glyphData string

const glyphWidth = 132

type glyphDecoder struct {
	pixels      [glyphWidth * glyphWidth * 4]byte
	stream      strings.Reader
	reader      io.ReadCloser
	lastPlusOne int
}

func (g *glyphDecoder) load(index int) []byte {
	if index < 0 || len(glyphData) < 12 || glyphData[:4] != "KAY2" {
		return nil
	}
	if g.lastPlusOne == index+1 {
		return g.pixels[:]
	}
	number := func(p int) int { return int(binary.LittleEndian.Uint32([]byte(glyphData[p : p+4]))) }
	count := number(8)
	if number(4) != glyphWidth || index >= count || 16+4*count > len(glyphData) {
		return nil
	}
	start, end := number(12+4*index), number(16+4*index)
	if start >= end || end > len(glyphData) {
		return nil
	}
	g.lastPlusOne = 0
	g.stream.Reset(glyphData[start:end])
	var err error
	if g.reader == nil {
		g.reader, err = zlib.NewReader(&g.stream)
	} else {
		err = g.reader.(zlib.Resetter).Reset(&g.stream, nil)
	}
	if err != nil {
		return nil
	}
	if _, err = io.ReadFull(g.reader, g.pixels[:]); err != nil {
		return nil
	}
	var tail [1]byte
	if n, e := g.reader.Read(tail[:]); n != 0 || e != io.EOF {
		return nil
	}
	g.lastPlusOne = index + 1
	return g.pixels[:]
}

func paleSymbol(p []byte) bool {
	solid, lit := 0, 0
	for i := 0; i < len(p); i += 8 {
		a := int(p[i+3])
		if a < 128 {
			continue
		}
		solid++
		low, high := int(min(p[i], p[i+1], p[i+2])), int(max(p[i], p[i+1], p[i+2]))
		if low*255 >= 176*a && (high-low)*255 < 65*a {
			lit++
		}
	}
	return solid > 0 && 3*lit >= 2*solid
}

// Sample at pixel centers. Bilinear interpolation includes alpha, avoiding
// dark fringes on the light panel. Small keys receive an area prefilter.
func sizeGlyph(dst, src []byte, size int) {
	const stride = glyphWidth * 4
	step := float64(glyphWidth) / float64(size)
	if step > 1.3 {
		areaPixels(dst, size, size, src, glyphWidth, glyphWidth, stride)
		return
	}
	for y := range size {
		v := min(glyphWidth-1., max(0., (float64(y)+.5)*step-.5))
		iy := min(glyphWidth-2, int(v))
		for x := range size {
			u := min(glyphWidth-1., max(0., (float64(x)+.5)*step-.5))
			ix := min(glyphWidth-2, int(u))
			for k := range 4 {
				dst[(y*size+x)*4+k] = uint8(interpolate(src, iy*stride+ix*4+k, stride, u-float64(ix), v-float64(iy)) + .5)
			}
		}
	}
}

// Filter four premultiplied components with a fractional box footprint.
// This works in the native ordering of either a Go bitmap or a Windows DIB.
func areaPixels(dst []byte, w, h int, pix []byte, sw, sh, stride int) {
	fx, fy := float64(sw)/float64(w), float64(sh)/float64(h)
	for y := range h {
		y0, y1 := float64(y)*fy, float64(y+1)*fy
		for x := range w {
			x0, x1 := float64(x)*fx, float64(x+1)*fx
			var acc [4]float64
			for v := int(y0); v < min(sh, int(math.Ceil(y1))); v++ {
				sy := min(y1, float64(v+1)) - max(y0, float64(v))
				for u := int(x0); u < min(sw, int(math.Ceil(x1))); u++ {
					factor := sy * (min(x1, float64(u+1)) - max(x0, float64(u)))
					for k := range 4 {
						acc[k] += float64(pix[v*stride+u*4+k]) * factor
					}
				}
			}
			for k := range 4 {
				dst[(y*w+x)*4+k] = uint8(acc[k]/(fx*fy) + .5)
			}
		}
	}
}
