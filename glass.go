package main

import "math"

// Premultiplied BGRA shared by the full desk and the optical instruments.
func makeGlass(pixels []byte, size int, extent float64) {
	for y := range size {
		v := ((float64(y)+.5)*2/float64(size) - 1) * extent
		for x := range size {
			u := ((float64(x)+.5)*2/float64(size) - 1) * extent
			r := math.Hypot(u, v)
			if r >= extent {
				continue
			}

			light := max(0, 1-1.6*(u+.38)*(u+.38)-1.7*(v+.47)*(v+.47))
			glint := max(0, .83-.85*(u-.25)*(u-.25)-1.45*(v+.83)*(v+.83))
			speck := float64((x*127^y*197^(x*y)>>4)&7) * .5
			edge := 1 - ramp(r, extent-.044, .044)
			if r >= .938 {
				rim := ramp(r, .94, .064)
				shine := 0.0
				if r > 1.005 {
					shine = 8 + 19*glint
				}
				slope := 1 - ramp(r, 1.043, .049)
				grey := 8 + (12+25*glint)*rim*slope + shine*slope + speck
				writeGlassPixel(pixels, size, x, y, grey, grey+4, grey+9, 244*edge)
				continue
			}

			// Two ridges form an original contour field under the specimen display.
			ridge := 14*math.Hypot((u+.42)*.88, (v-.23)*1.14) +
				.45*math.Sin(8*v+3*u) + .32*math.Cos(9*u-4*v)
			contour := 1 - ramp(math.Abs(ridge-math.Round(ridge)), .037, .09)
			detail := (contour*8 + speck) * (1 - .54*light)
			grey := 49 + 11*light + detail - 17*r*r - 19*ramp(r, .86, .077)
			writeGlassPixel(pixels, size, x, y, grey, grey+3, grey+4, 227)
		}
	}
}
func writeGlassPixel(pixels []byte, size int, x, y int, r, g, b, alpha float64) {
	i := (y*size + x) * 4
	a := alpha / 255
	pixels[i] = uint8(b * a)
	pixels[i+1] = uint8(g * a)
	pixels[i+2] = uint8(r * a)
	pixels[i+3] = uint8(alpha)
}
