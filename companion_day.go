package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"time"
)

// Original nine registered drawings in the casual outfit, in reading order.
// A gesture switches to its own illustration. No crossfade of hats or hands.
const (
	dayRest companionPose = iota
	dayBlink
	dayStretch
	dayBrim
	dayWave
	dayHop
	dayCamera
	daySnap
	daySmile
	dayCount
)

type dayCompanion struct {
	art   [dayCount]*image.RGBA
	small [dayCount]*image.RGBA
	edge  edgeArt
}

func loadDayCompanion() (dayCompanion, error) {
	var d dayCompanion
	f, err := os.Open("assets/kay-day.png") // v3 regression fixture only
	if err != nil {
		return d, err
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return d, err
	}
	if src.Bounds().Size() != image.Pt(1086, 1448) {
		return d, fmt.Errorf("unexpected day atlas %v", src.Bounds())
	}
	// Register the drawing to the central axis of the face and the boot soles.
	cx := [9]int{184, 545, 908, 185, 550, 908, 184, 545, 908}
	foot := [9]int{467, 467, 467, 950, 950, 949, 1433, 1433, 1433}
	for i := range d.art {
		raw := image.NewRGBA(image.Rect(0, 0, 368, 480))
		r := image.Rect(i%3*362, i/3*483, i%3*362+362, min(1448, i/3*483+483))
		target := image.Pt(cx[i]-184, foot[i]-472)
		clip := r.Sub(target).Intersect(raw.Bounds())
		draw.Draw(raw, clip, src, target.Add(clip.Min), draw.Src)
		for off := 0; off < len(raw.Pix); off += 4 {
			if raw.Pix[off+3] < 9 {
				clear(raw.Pix[off : off+4])
			}
		}
		d.art[i] = raw
		// Prefilter at the typical desktop scale, preserving premultiplied alpha.
		d.small[i] = resampleDay(raw, 138, 180)
	}
	head := resampleDay(d.art[dayBrim], 301, 393)
	// Use the short ear above the white brim. Preserve the existing edge
	// anchor coordinates so the dock remains clickable in either outfit.
	idle := resampleDay(d.art[dayRest], 301, 393)
	ear := image.NewRGBA(image.Rect(48, 6, 152, 112))
	draw.Draw(ear, ear.Bounds(), idle, image.Pt(33, -17), draw.Src)
	d.edge = edgeArt{head: head, ear: ear, mirrorBrim: true}
	return d, nil
}

func resampleDay(src *image.RGBA, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	areaPixels(dst.Pix, w, h, src.Pix, src.Rect.Dx(), src.Rect.Dy(), src.Stride)
	return dst
}

// The daylight idle loop runs independently of the honey-cake routine.
func (c *companionState) dayMotion(now time.Time, in companionInput, reacting bool) motionFrame {
	age := now.Sub(c.started).Seconds()
	p := dayRest
	var f motionFrame
	switch c.action {
	case actionIdle:
		if in.idle && !in.still {
			t := math.Mod(age, 25)
			switch {
			case t > 18.6 && t < 22.5:
				p = dayCamera
				f.tilt = -.058 * pulse(t, 18.75, 1.12)
				if t > 19.70 && t < 20.66 {
					p = daySnap
					f.lift = 1.2 * pulse(t, 19.65, .43)
					f.flash = pulse(t, 20.11, .22)
				} else if t >= 20.66 && t < 21.99 {
					p = daySmile
					f.stars = pulse(t, 20.66, .92)
					f.tilt = .055 * pulse(t, 20.66, 1.3)
				}
			case t > 7.05 && t < 9.3:
				p = dayBlink
				if t > 7.3 && t < 8.93 {
					p = dayStretch
				}
				f.lift = 3.7 * pulse(t, 7.12, 2.1)
				f.tilt = .041 * math.Sin(3.9*(t-7.12)) * pulse(t, 7.12, 2.1)
			case t > 1.3 && t < 1.46 || t > 13.3 && t < 13.45 || t > 13.6 && t < 13.74 || t > 23.75 && t < 23.90:
				p = dayBlink
			}
			f.lift += .43 * math.Sin(t*2.35)
		}
	case actionExpect:
		p = dayBrim
		f.tilt = -.048*pulse(age, .02, .72) + .026*limit(in.look)
		f.lift = 1.9 * pulse(age, 0, .4)
		if age > .67 && age < 1.21 {
			p = dayWave
			f.tilt = .04 * math.Sin((age-.67)*12)
		}
	case actionPress:
		p = dayWave
		f.lift = 4.4 * pulse(age, 0, .35)
		f.tilt = .071 * pulse(age, .01, .34)
	case actionHang:
		p = dayHop
		c.hang(&f, now, age)
		f.lift *= .79
	case actionLand:
		fall := min(1, age/.166)
		p = dayHop
		if age >= .166 {
			p = dayBlink
		}
		if age >= .31 {
			p = dayRest
		}
		f.lift = c.from.lift*(1-fall*fall) + 2.5*pulse(age, .166, .21)
		f.tilt = c.from.tilt * (1 - ramp(age, 0, .27))
	case actionTerminal:
		p = dayCamera
		f.tilt = .024 * math.Sin(age*2.05)
		if reacting {
			t := now.Sub(c.tappedAt).Seconds()
			if t < .34 {
				p = daySnap
				f.flash = pulse(t, .11, .21)
			} else if t < .9 {
				p = daySmile
			}
			f.lift = 1.8 * pulse(t, .09, .26)
			f.tilt = .039 * pulse(t, .36, .48)
			f.bubble = ramp(t, .04, .13) * (1 - ramp(t, .77, .27))
			f.bubbleRise = 5 * ramp(t, 0, .69)
			f.reaction = c.reaction
		}
	}
	if in.still {
		f = motionFrame{}
		if reacting && c.action == actionTerminal {
			p = daySmile
			f.reaction = c.reaction
			f.bubble = 1
		}
		if c.action == actionExpect {
			p = dayBrim
		}
	}
	f.weights = [poseCount]float64{}
	f.weights[p] = 1
	c.visual, c.lastFrame, c.still = f, now, in.still
	return f
}

func (d *dayCompanion) render(f motionFrame, scale float64, width, height int, over spritePixel) {
	pose := dayRest
	for i := range dayCount {
		if f.weights[i] > .5 {
			pose = i
			break
		}
	}
	pic := d.art[pose]
	if scale <= 1.35 {
		pic = d.small[pose]
	}
	unit := 147. / 472.
	step := float64(pic.Rect.Dy()) / 480 / unit / scale
	sin, cos := math.Sincos(f.tilt)
	pivot := 159.
	if pose == dayHop {
		pivot = 62
	}
	for y := 0; y < min(height, int(math.Ceil(164*scale))); y++ {
		dy := (float64(y)+.5)/scale - pivot + f.lift
		dx := .5/scale - 76
		sx := float64(pic.Rect.Dx())*.5 - .5 + (dx*cos+dy*sin)*step*scale
		sy := float64(pic.Rect.Dy())*472/480 - .5 + (pivot-159-dx*sin+dy*cos)*step*scale
		for x := range width {
			if sx >= 0 && sy >= 0 && sx < float64(pic.Rect.Dx()-1) && sy < float64(pic.Rect.Dy()-1) {
				ix, iy := int(sx), int(sy)
				ox, oy := sx-float64(ix), sy-float64(iy)
				off := iy*pic.Stride + ix*4
				a := interpolate(pic.Pix, off+3, pic.Stride, ox, oy)
				if a >= .5 {
					over(x, y, uint8(interpolate(pic.Pix, off+2, pic.Stride, ox, oy)+.5), uint8(interpolate(pic.Pix, off+1, pic.Stride, ox, oy)+.5), uint8(interpolate(pic.Pix, off, pic.Stride, ox, oy)+.5), uint8(a+.5))
				}
			}
			sx += step * cos
			sy -= step * sin
		}
	}
	if f.flash > .01 {
		for y := max(0, int(53*scale)); y < min(height, int(99*scale)); y++ {
			for x := max(0, int(41*scale)); x < min(width, int(85*scale)); x++ {
				dx := math.Abs((float64(x)+.5)/scale - 63)
				dy := math.Abs((float64(y)+.5)/scale - 76 + f.lift)
				light := f.flash * clampUnit(1.7-(math.Sqrt(dx)+math.Sqrt(dy))*.38)
				if light > 0 {
					over(x, y, uint8(220*light), uint8(253*light), uint8(255*light), uint8(255*light))
				}
			}
		}
	}
}
