package main

import (
	"runtime"
	"sync"
)

// Divide full-width scanlines between a bounded number of workers. All
// operations on native device contexts remain on the locked UI thread.
func scanBands(w, h int, fn func(int, int)) {
	n := min(6, runtime.GOMAXPROCS(0), max(1, w*h/95000))
	if n <= 1 {
		fn(0, h)
		return
	}
	var group sync.WaitGroup
	group.Add(n - 1)
	for i := 1; i < n; i++ {
		go func() { defer group.Done(); fn(h*i/n, h*(i+1)/n) }()
	}
	fn(0, h/n)
	group.Wait()
}

const maskRB uint32 = 0xff00ff

// Resolve a two-by-two footprint using separate packed red/blue and green
// lanes. The panel is opaque. GDI's undefined fourth byte is ignored.
func resolveArtwork(out, in []uint32, w, h int) {
	scanBands(w, h, func(y0, y1 int) {
		for y := y0; y < y1; y++ {
			p := in[y*4*w:][:2*w]
			q := in[(y*4+2)*w:][:2*w]
			for x := range w {
				a, b, c, d := p[2*x], p[2*x+1], q[2*x], q[2*x+1]
				rb := ((a & maskRB) + (b & maskRB) + (c & maskRB) + (d & maskRB) + 0x20002) >> 2
				g := ((a & 0xff00) + (b & 0xff00) + (c & 0xff00) + (d & 0xff00) + 0x200) >> 2
				out[y*w+x] = rb&maskRB | g&0xff00
			}
		}
	})
}

// Eight fractional bits per axis prevent stairsteps at both low and high
// pointer speeds. Exact texel centers reproduce the original colors.
func blendRGB(a, b, t uint32) uint32 {
	rb := ((a&maskRB)*(256-t) + (b&maskRB)*t + 0x800080) >> 8
	g := ((a&0xff00)*(256-t) + (b&0xff00)*t + 0x8000) >> 8
	return rb&maskRB | g&0xff00
}

func projectArtwork(to, from []uint32, w, h int, tilt panelTilt, scale float64) {
	if tilt == (panelTilt{}) {
		copy(to, from)
		return
	}
	cx, cy := lensX*scale, lensY*scale
	kx, ky := tilt.x/scale, tilt.y/scale
	scanBands(w, h, func(y0, y1 int) {
		for y := y0; y < y1; y++ {
			row := to[y*w : (y+1)*w]
			dy := float64(y) + .5 - cy
			depth := 1 - ky*dy - kx*(.5-cx)
			for x := range row {
				factor := 1 / depth
				sx := cx - .5 + (float64(x)+.5-cx)*factor
				sy := cy - .5 + dy*factor
				depth -= kx
				if sx < 0 || sy < 0 || sx >= float64(w-1) || sy >= float64(h-1) {
					// Extend the neutral backing at the fixed window boundary. Clamping
					// at the last pixel would stretch the one-pixel outer bevel into a bar.
					row[x] = from[y*w+x]
					continue
				}
				ix, iy := int(sx), int(sy)
				fx, fy := uint32((sx-float64(ix))*256+.5), uint32((sy-float64(iy))*256+.5)
				p := iy*w + ix
				top := blendRGB(from[p], from[p+1], fx)
				bottom := blendRGB(from[p+w], from[p+w+1], fx)
				row[x] = blendRGB(top, bottom, fy)
			}
		}
	})
}
