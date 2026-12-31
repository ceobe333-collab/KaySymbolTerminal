//go:build ignore

// Run from the project directory with go run tools/dial.go. The dial is a
// procedural texture, rendered at build time to keep shading off the UI path.
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

func clamp(x float64) float64  { return min(1, max(0, x)) }
func smooth(x float64) float64 { x = clamp(x); return x * x * (3 - 2*x) }
func bell(x float64) float64   { return math.Exp(-x * x) }
func grain(x, y int) float64 {
	h := uint32(x*31627 + y*27449)
	h ^= h >> 14
	h *= 2147483647
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 17
	return float64(h&65535)/65535 - .5
}
func rgb(r, g, b, a float64) color.NRGBA {
	return color.NRGBA{uint8(255*clamp(r/255) + .5), uint8(255*clamp(g/255) + .5), uint8(255*clamp(b/255) + .5), uint8(255*clamp(a) + .5)}
}
func sample(x, y int) color.NRGBA {
	const size = 1024
	u, v := (float64(x)+.5-size/2)*324/size, (float64(y)+.5-size/2)*324/size
	r := math.Hypot(u, v)
	t := math.Atan2(v, u)
	bright := -(.49*u + .87*v) / max(1, r)
	noise := grain(x, y)
	if r > 155.4 {
		s := math.Hypot(u-1, v-3.4)
		alpha := .31*math.Exp(-max(0, s-154)*.28) + .18*bell((s-155)/2)
		return rgb(61, 56, 48, alpha*smooth((162-r)/2.5))
	}
	if r < 118 {
		// Frosted LCD, edge occlusion, a curved softbox reflection and fine grain.
		q := (r / 118)
		light := 224 + 5*bright*q + 7*bell((u+49)/77)*bell((v+46)/79) - 7*q*q
		light -= 36*math.Pow(q, 13)*(1+.44*bright) + 25*math.Pow(q, 80)
		light += 8*smooth((-v-.25*u-36+u*u/400)/5) + 4*noise
		light += 3 * math.Cos((r-5)*2.1) * q * q
		if math.Mod(u+140, 4) < .36 && math.Mod(v+140, 4) < .36 {
			light -= 13
		}
		light += 12 * bell((r-115.5)/.83) * max(0, -bright)
		return rgb(light+1, light+5, light-3, 1)
	}
	radial := 3*math.Sin(r*7.7) + grain(int(r*5), 233)*9
	shine := (math.Pow(math.Abs(math.Cos(t+.62)), 8)*47 + math.Pow(math.Abs(math.Sin(t+.52)), 28)*25)
	metal := 162 + 28*bright + shine + radial + noise*5
	grey := metal
	switch {
	case r < 119:
		grey = 58 - 38*bright
	case r < 121.5:
		grey = 117 - 70*bright + shine*.62 + radial
	case r < 122.2:
		grey = 236 + 9*bright
	case r < 124:
		grey = 63 + 18*bright + noise*7
	case r < 125.1:
		grey = 147 - 49*bright
	case r < 144.4:
		z := 235 + bright*6 - 12*bell((r-144)/2) - 14*bell((r-125)/1.9) + noise*4
		ang := (t + math.Pi*2.5) * 60 / (math.Pi * 2)
		index := int(math.Round(ang)) % 60
		distance := math.Abs(ang-math.Round(ang)) * 14.2
		major := index%5 == 0
		if index == 0 && r > 126.4 && r < 142.8 && distance < 2.6+(r-126)*.11 {
			return rgb(245, 82, 18, 1)
		}
		if r < 141.8 && ((major && distance < 1.18 && r > 129.2) || (distance < .47 && r > 135)) {
			if major {
				return rgb(35, 38, 38, 1)
			}
			return rgb(88, 92, 91, 1)
		}
		if r > 126.4 && r < 127.5 && major && distance < 1.4 {
			return rgb(97, 97, 96, 1)
		}
		return rgb(z+3, z+2, z-3, 1)
	case r < 145.2:
		grey = 105 - 43*bright
	case r < 147.5:
		grey = metal + 22
	case r < 148.3:
		grey = 76 + 26*bright
	case r < 152.8:
		band := [4][3]float64{{29, 101, 200}, {0, 135, 110}, {237, 164, 18}, {252, 84, 21}}
		a := (t + math.Pi) * 2 / math.Pi
		if math.Abs(a-math.Floor(a)-.5) < .136 {
			c := band[int(a)%4]
			z := bright*8 + noise*5 + 17*bell((r-152)/.48) - 14*bell((r-149)/.38)
			return rgb(c[0]+z, c[1]+z, c[2]+z, 1)
		}
		grey = metal + 10 + 15*math.Cos(240*t) + 10*math.Cos(480*t+.2)
	case r < 154.7:
		grey = metal + 45*bright - 15
	default:
		grey = 73 + 27*bright
	}
	return rgb(grey+2, grey+1, grey-2, 1)
}
func main() {
	im := image.NewNRGBA(image.Rect(0, 0, 1024, 1024))
	for y := range 1024 {
		for x := range 1024 {
			im.SetNRGBA(x, y, sample(x, y))
		}
	}
	f, err := os.Create("assets/dial-day.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err = png.Encode(f, im); err != nil {
		panic(err)
	}
}
