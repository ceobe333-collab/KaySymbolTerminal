package main

import (
	"math"
	"time"
)

var appStart = time.Now()

type optic struct{ x, y, rx, ry int }

func (o optic) at(angle, scale float64) point {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	return point{int32(o.x + int(math.Round(float64(o.rx)*scale*cos))), int32(o.y + int(math.Round(float64(o.ry)*scale*sin)))}
}

func (o optic) bounds(scale float64) box {
	w, h := int(float64(o.rx)*scale), int(float64(o.ry)*scale)
	return box{o.x - w, o.y - h, 2 * w, 2 * h}
}

func (o optic) atF(angle, scale float64) pointF {
	sin, cos := math.Sincos(angle * math.Pi / 180)
	return pointF{float64(o.x) + float64(o.rx)*scale*cos, float64(o.y) + float64(o.ry)*scale*sin}
}

func (o optic) arc(d *drawing, from, to, radius float64, stroke color) {
	if d.target != nil {
		d.aaEllipseArc(float64(o.x), float64(o.y), float64(o.rx)*radius, float64(o.ry)*radius, from, to, 1.15, stroke, 1)
		return
	}
	var path [80]point
	count := min(len(path), max(3, int(math.Abs(to-from)/3)+2))
	for i := range count {
		path[i] = o.at(mix(from, to, float64(i)/float64(count-1)), radius)
	}
	d.strokePath(path[:count], stroke)
}

func (o optic) ribbon(d *drawing, from, to, inner, outer float64, fill color) {
	var edge [56]point
	const samples = 28
	for i := range samples {
		angle := mix(from, to, float64(i)/float64(samples-1))
		edge[i] = o.at(angle, outer)
		edge[2*samples-1-i] = o.at(angle, inner)
	}
	d.shape(edge[:], fill)
}

func (a *application) paintInspector(m pickerMotion, now time.Time) {
	d, f := a.draw, m.projection(now)
	v := lensOpening(f.rim)
	o := optic{v.x + v.w/2, v.y + v.h/2, v.w / 2, v.h / 2}
	if f.pilot > .01 && f.glass < .99 {
		d.paintPilot(o, f.pilot, f.glass)
	}
	dialGrayMix := a.doneDetailGrayMix(now)
	sw := 1.0
	if !a.prefs.ReduceMotion {
		sw = m.dialSwitch.at(now)
	}
	if f.rim > .02 {
		d.paintOpticAnimated(o, f, now, a.prefs.ReduceMotion, sw, dialGrayMix)
	}
	effDetail := f.detail * sw
	if effDetail > 0.01 {
		if a.converting {
			a.paintRoute(m, now, effDetail)
		} else if a.memoMode {
			a.paintMemoDial(m, now, effDetail, sw)
		} else {
			a.paintInspectionReadout(m, now, effDetail)
		}
	}

	ready := m.actions(now)
	if ready > .26 {
		guideCol := tint(base, opticRim, ready)
		if dialGrayMix > 0.005 {
			guideCol = tint(guideCol, toGrayscale(guideCol), dialGrayMix)
		}
		d.strokePath([]point{{214, footerLineY}, {302, footerLineY}, {314, 439}, {354, 439}, {366, footerLineY}, {455, footerLineY}},
			guideCol)
		if a.converting {
			a.panelButton(exchangeKey, "swap", a.ui("交换原文与结果", "Swap input and output"), !a.convert.busy && !a.convert.failure && !a.convert.limited, false)
			return
		}
		if a.memoMode {
			if a.memos.subTab == memoTabTimer {
				a.paintTimerPushers(ready, now)
			} else {
				a.paintDialAddButton(ready, dialGrayMix)
			}
			return
		}
		copyLabel := a.ui("复制", "Copy")
		if len(a.recovery) != 0 {
			copyLabel = a.ui("复制待发", "Copy batch")
		}
		a.panelButton(copyKey, "copy", copyLabel, a.selected >= 0 || len(a.recovery) != 0, len(a.recovery) != 0)
		a.panelButton(insertKey, "enter", a.ui("插入", "Insert"), a.selected >= 0, a.selected >= 0)
	}
}

var (
	glassEdge = rgb(94, 109, 118)
	rimLight  = rgb(224, 233, 229)
	probeGlow = rgb(240, 217, 116)
	plateInk  = rgb(49, 51, 44)
)

func (d *drawing) paintPilot(o optic, amount, glass float64) {
	pilot := optic{o.x, o.y + int(16*(1-glass)), max(8, int(float64(o.rx)*.61)), max(4, int(float64(o.ry)*.49))}
	t := amount * (1 - glass)
	pilot.arc(d, 16, 331, 1.06, tint(base, glassEdge, t))
	pilot.arc(d, -61, 22, 1, tint(base, rimLight, .72*t))
	pilot.arc(d, 105, 188, .77, tint(base, amber, .66*t))
	pilot.arc(d, -32, 269, 1.43, tint(base, glassEdge, .62*t))
}

func (d *drawing) paintOptic(o optic, f projectionMotion) {
	if dayMode {
		d.daylightOptic(o, f)
		return
	}
	const textureExtent = 1.112
	if d.projection == nil {
		d.projection = buildProjectionSurface(textureExtent)
	}
	d.scaledSurface(d.projection, o.bounds(textureExtent), uint8(f.glass*255))

	turn := 79 * (1 - f.rim)
	shadow := tint(base, matteDark, .85*f.rim)
	o.arc(d, -175+turn, 180+turn, .986, shadow)
	o.arc(d, -172-turn, 189-turn, 1.103, tint(base, glassEdge, .51*f.rim))
	o.arc(d, -123+turn, -24+turn, 1.021, tint(base, rimLight, .36*f.rim))
	o.arc(d, 44-turn, 166-turn, .948, tint(base, glassEdge, .79*f.glass))

	// Thin highlights sit above the shaded surround. The breaks keep the
	// white readout strips visually detached from the body below them.
	o.ribbon(d, -162+turn, -162+turn+53*f.rim, 1.033, 1.054, tint(base, rimLight, f.rim))
	o.ribbon(d, -26-turn, -26-turn+54*f.rim, 1.033, 1.054, tint(base, rimLight, f.rim))
	o.ribbon(d, 64+turn, 64+turn+28*f.rim, 1.031, 1.045, tint(base, rimLight, .72*f.rim))
	o.ribbon(d, 129-turn, 129-turn+26*f.rim, 1.035, 1.054, tint(base, rimLight, .77*f.rim))
	o.arc(d, 39-turn, 83-turn, 1.079, tint(base, probeGlow, .83*f.glass))
	o.arc(d, -91+turn, -53+turn, 1.076, tint(base, probeGlow, f.rim))
	o.arc(d, 148+turn, 169+turn, .964, tint(base, amber, .74*f.rim))

	for _, angle := range []float64{-144, -113, -72, -44, -18, 19, 46, 75, 105, 132, 160, 179} {
		p, q := o.at(angle+turn, 1.068), o.at(angle+turn, 1.097)
		d.segment(int(p.X), int(p.Y), int(q.X), int(q.Y), tint(base, glassEdge, f.rim))
	}
	for _, angle := range []float64{-122 + turn, -52 + turn, 56 + turn} {
		triangle := []point{o.at(angle, 1.026), o.at(angle-2.8, 1.085), o.at(angle+2.8, 1.085), o.at(angle, 1.026)}
		d.strokePath(triangle, tint(base, probeGlow, .83*f.rim))
	}
}

// paintOpticAnimated drives the SINGLE original set of dial elements with
// anti-aliased strokes and subtle cohesive motion—zero duplicate arcs or triangles.
func (d *drawing) paintOpticAnimated(o optic, f projectionMotion, now time.Time, reduced bool, sw float64, grayMix float64) {
	grayMix = clamp01(grayMix)
	const textureExtent = 1.112
	if d.projection == nil {
		if dayMode {
			d.prepareDial()
			d.projection = d.dayDial
			d.dayDial = nil
		} else {
			d.projection = buildProjectionSurface(textureExtent)
		}
	}
	gc := func(c color) color {
		if grayMix <= 0.005 {
			return c
		}
		if grayMix >= 0.995 {
			return toGrayscale(c)
		}
		return tint(c, toGrayscale(c), grayMix)
	}
	var t, breath, patrol, counter float64
	if !reduced {
		t = time.Since(appStart).Seconds()
		breath = 0.5 + 0.5*math.Sin(t*(2*math.Pi/5.8))
		patrol = math.Mod(t*6.8, 360.0) * f.rim
		counter = math.Mod(-t*3.8, 360.0) * f.rim
	}
	glassAlpha := 214.0 + 36.0*breath
	if reduced {
		glassAlpha = 235.0
	}
	if dayMode {
		glassAlpha = 236.0 + 18.0*breath
		if reduced {
			glassAlpha = 248.0
		}
	}
	if grayMix > 0.005 {
		glassAlpha = mix(glassAlpha, 198.0, grayMix)
	}
	baseAlpha := f.glass * glassAlpha
	if grayMix <= 0.005 {
		d.scaledSurface(d.projection, o.bounds(textureExtent), uint8(min(255, baseAlpha)))
	} else {
		if d.projectionGray == nil {
			d.projectionGray = buildGrayscaleCopy(d.projection)
		}
		if grayMix >= 0.995 || d.projectionGray == nil {
			surf := d.projectionGray
			if surf == nil {
				surf = d.projection
			}
			d.scaledSurface(surf, o.bounds(textureExtent), uint8(min(255, baseAlpha)))
		} else {
			d.scaledSurface(d.projection, o.bounds(textureExtent), uint8(min(255, baseAlpha)))
			d.scaledSurface(d.projectionGray, o.bounds(textureExtent), uint8(min(255, baseAlpha*grayMix)))
		}
	}

	kick := 26.0 * (1 - sw) * f.rim
	turn := 79*(1-f.rim) + patrol + kick
	invTurn := -79*(1-f.rim) + counter - kick*0.7
	if dayMode {
		// RHINE LAB: ACCESS ("PERMISSION AUTHORIZED" & "THERMAL RESOURCES") precision optical reticle:
		// Razor-sharp outer open Carbon Black arc + luminous white inner ring + dual graphite brackets
		// + two surgical Rhine Orange orbital satellite dots.
		d.flushAA()
		cx, cy := float64(o.x), float64(o.y)
		rx, ry := float64(o.rx), float64(o.ry)
		blackCol := gc(tint(base, ink, .94*f.rim))
		whiteCol := gc(tint(base, faceplate, .96*f.glass))
		graphCol := gc(tint(base, brightLine, .75*f.rim))
		orangeCol := gc(tint(base, amber, (.90+.10*breath)*f.rim))
		limeCol := gc(tint(base, rhineLimeBright, .85*f.rim))

		// 1) Outer crisp 1.45px Carbon Black open ring with intentional ~26deg Access gap
		d.aaEllipseArc(cx, cy, rx*1.045, ry*1.045, -52+turn, 282+turn, 1.45, blackCol, 0.96)
		// 2) Nested luminous Pure White inner hairline ring
		d.aaEllipseArc(cx, cy, rx*0.972, ry*0.972, 0, 360, 1.9, whiteCol, 0.94)
		// 3) Outer whisper-thin graphite framing arc + surgical Rhine Orange arc accent
		d.aaEllipseArc(cx, cy, rx*1.095, ry*1.095, -165+invTurn, 145+invTurn, 0.95, graphCol, 0.55)
		d.aaEllipseArc(cx, cy, rx*1.095, ry*1.095, -86+turn, -56+turn, 1.85, orangeCol, 0.92)
		d.aaEllipseArc(cx, cy, rx*1.095, ry*1.095, 112+invTurn, 136+invTurn, 1.5, limeCol, 0.85)

		// 4) Inner thin symmetric dual-arc brackets (PERMISSION AUTHORIZED signature)
		d.aaEllipseArc(cx, cy, rx*0.865, ry*0.865, -142+invTurn*0.5, -38+invTurn*0.5, 1.1, graphCol, 0.72*f.glass)
		d.aaEllipseArc(cx, cy, rx*0.865, ry*0.865, 38+invTurn*0.5, 142+invTurn*0.5, 1.1, graphCol, 0.72*f.glass)

		// 5) Crisp Swiss hairline radial ticks (12 precision marks) + cardinal hairlines
		for _, angle := range []float64{-150, -120, -90, -60, -30, 0, 30, 60, 90, 120, 150, 180} {
			r0, r1, w := 1.056, 1.084, 1.0
			cTick := graphCol
			if int(math.Abs(angle))%90 == 0 {
				r0, r1, w = 1.048, 1.106, 1.35
				cTick = blackCol
			}
			p, q := o.atF(angle+turn*0.35, r0), o.atF(angle+turn*0.35, r1)
			d.aaSegment(p.x, p.y, q.x, q.y, w, cTick, 0.88)
		}

		// 6) Two iconic high-saturation Rhine Orange orbital satellite dots + 1 carbon pin dot
		dot1 := o.atF(-76+turn*1.15, 0.805)
		dot2 := o.atF(108+turn*1.15, 0.805)
		dot3 := o.atF(26+invTurn, 0.915)
		d.aaDot(dot1.x, dot1.y, 3.2, orangeCol, 0.96*f.glass)
		d.aaDot(dot2.x, dot2.y, 3.2, orangeCol, 0.96*f.glass)
		d.aaDot(dot3.x, dot3.y, 2.0, blackCol, 0.80*f.glass)

		// 7) Mode/subview switch expanding optical lock reticle
		if !reduced && sw < 0.99 && f.glass > 0.5 {
			pulseAlpha := (1.0 - sw) * 0.72 * f.glass
			pulseR := 0.82 + 0.14*sw
			d.aaEllipseArc(cx, cy, rx*pulseR, ry*pulseR, -165+kick*3, 35+kick*3, 1.8, orangeCol, pulseAlpha)
			d.aaEllipseArc(cx, cy, rx*pulseR, ry*pulseR, 25-kick*2, 165-kick*2, 1.3, blackCol, pulseAlpha*0.85)
		}

		// 8) Whisper-subtle laboratory vernier sweep & precision optical crosshair blip
		if !reduced && f.glass > .55 {
			s := f.glass * f.rim
			sweep := math.Mod(t*26.0, 360.0)
			p0, p1 := o.atF(sweep, 0.22), o.atF(sweep, 0.86)
			d.aaSegment(p0.x, p0.y, p1.x, p1.y, 0.9, gc(tint(opticGlass, ink, 0.16*s)), 0.65)
			d.aaEllipseArc(cx, cy, rx*0.86, ry*0.86, sweep-14, sweep, 1.2, orangeCol, 0.45*s)
		}
		return
	}
	shadow := gc(tint(base, matteDark, .85*f.rim))
	o.arc(d, -175+turn, 180+turn, .986, shadow)
	o.arc(d, -172+invTurn, 189+invTurn, 1.103, gc(tint(base, glassEdge, .52*f.rim)))
	o.arc(d, -123+turn, -24+turn, 1.021, gc(tint(base, rimLight, .38*f.rim)))
	o.arc(d, 44+invTurn, 166+invTurn, .948, gc(tint(base, glassEdge, .80*f.glass)))

	o.ribbon(d, -162+turn, -162+turn+53*f.rim, 1.033, 1.054, gc(tint(base, rimLight, f.rim)))
	o.ribbon(d, -26+invTurn, -26+invTurn+54*f.rim, 1.033, 1.054, gc(tint(base, rimLight, f.rim)))
	o.ribbon(d, 64+turn, 64+turn+28*f.rim, 1.031, 1.045, gc(tint(base, rimLight, .72*f.rim)))
	o.ribbon(d, 129+invTurn, 129+invTurn+26*f.rim, 1.035, 1.054, gc(tint(base, rimLight, .77*f.rim)))
	o.arc(d, 39+invTurn, 83+invTurn, 1.079, gc(tint(base, probeGlow, (.72+.20*breath)*f.glass)))
	o.arc(d, -91+turn, -53+turn, 1.076, gc(tint(base, probeGlow, (.78+.22*breath)*f.rim)))
	o.arc(d, 148+turn, 169+turn, .964, gc(tint(base, amber, .76*f.rim)))

	d.flushAA()
	tickColor := gc(tint(base, glassEdge, f.rim))
	for _, angle := range []float64{-144, -113, -72, -44, -18, 19, 46, 75, 105, 132, 160, 179} {
		p, q := o.atF(angle+turn, 1.068), o.atF(angle+turn, 1.097)
		d.aaSegment(p.x, p.y, q.x, q.y, 1.15, tickColor, 1)
	}
	triColor := gc(tint(base, probeGlow, (.76+.22*breath)*f.rim))
	for _, angle := range []float64{-122 + turn, -52 + turn, 56 + turn} {
		tri := []pointF{o.atF(angle, 1.026), o.atF(angle-2.8, 1.085), o.atF(angle+2.8, 1.085)}
		d.aaPolyline(tri, 1.2, triColor, 1, true)
	}

	if !reduced && sw < 0.99 && f.glass > 0.5 {
		pulseAlpha := (1.0 - sw) * 0.62 * f.glass
		pulseR := 0.84 + 0.11*sw
		d.aaEllipseArc(float64(o.x), float64(o.y), float64(o.rx)*pulseR, float64(o.ry)*pulseR, -160+kick*3, 40+kick*3, 1.8, gc(tint(opticGlass, amber, 0.9)), pulseAlpha)
		d.aaEllipseArc(float64(o.x), float64(o.y), float64(o.rx)*pulseR, float64(o.ry)*pulseR, 20-kick*2, 160-kick*2, 1.4, gc(tint(opticGlass, aqua, 0.9)), pulseAlpha)
	}

	if !reduced && f.glass > .55 {
		s := f.glass * f.rim
		sweep := math.Mod(t*30.0, 360.0)
		p0, p1 := o.atF(sweep, 0.16), o.atF(sweep, 0.89)
		d.aaSegment(p0.x, p0.y, p1.x, p1.y, 1.0, gc(tint(opticGlass, aqua, 0.24*s)), 0.72)
		d.aaEllipseArc(float64(o.x), float64(o.y), float64(o.rx)*0.89, float64(o.ry)*0.89, sweep-16, sweep, 1.1, gc(tint(opticGlass, aqua, 0.28*s)), 0.65)
		blips := [2]struct{ period, phase, rBase, angBase, drift float64; cross bool }{
			{5.8, 0.0, 0.54, -40, 30, false},
			{7.9, 2.7, 0.71, 122, -26, true},
		}
		for _, b := range blips {
			u := math.Mod((t+b.phase)/b.period, 1.0)
			a := math.Sin(u * math.Pi)
			a = a * a * 0.52 * s
			if a < 0.05 {
				continue
			}
			pt := o.atF(b.angBase+b.drift*u, b.rBase+0.05*(u-0.5))
			if b.cross {
				c := gc(tint(opticGlass, aqua, a))
				d.aaSegment(pt.x-3.5, pt.y, pt.x+3.5, pt.y, 1.0, c, 0.85)
				d.aaSegment(pt.x, pt.y-3.5, pt.x, pt.y+3.5, 1.0, c, 0.85)
			} else {
				d.aaDot(pt.x, pt.y, 2.0, gc(tint(opticGlass, probeGlow, a)), 0.85)
			}
		}
	}
}

func buildProjectionSurface(extent float64) *dib {
	const size = 768
	surface := newDIB(size, size)
	if surface == nil {
		return nil
	}
	for y := range size {
		v := ((float64(y)+.5)*2/size - 1) * extent
		for x := range size {
			u := ((float64(x)+.5)*2/size - 1) * extent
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
				putGlassPixel(surface, x, y, grey, grey+4, grey+9, 244*edge)
				continue
			}

			// Two ridges form an original contour field under the specimen display.
			ridge := 14*math.Hypot((u+.42)*.88, (v-.23)*1.14) +
				.45*math.Sin(8*v+3*u) + .32*math.Cos(9*u-4*v)
			contour := 1 - ramp(math.Abs(ridge-math.Round(ridge)), .037, .09)
			detail := (contour*8 + speck) * (1 - .54*light)
			grey := 49 + 11*light + detail - 17*r*r - 19*ramp(r, .86, .077)
			putGlassPixel(surface, x, y, grey, grey+3, grey+4, 227)
		}
	}
	return surface
}

func putGlassPixel(surface *dib, x, y int, r, g, b, alpha float64) {
	i := (y*surface.width + x) * 4
	a := alpha / 255
	surface.pixels[i] = uint8(b * a)
	surface.pixels[i+1] = uint8(g * a)
	surface.pixels[i+2] = uint8(r * a)
	surface.pixels[i+3] = uint8(alpha)
}

func (d *drawing) paintProbePlate(x, y int, strength float64, pale bool) {
	if dayMode {
		plate := &d.dayPlate
		if pale {
			plate = &d.dayContrast
		}
		if *plate == nil {
			*plate = buildPlate(pale)
		}
		d.scaledSurface(*plate, box{x - 59, y - 91, 118, 118}, uint8(255*strength))
		portX, portY := x+73, y-97
		d.strokePath([]point{{int32(x + 45), int32(y - 69)}, {int32(portX - 12), int32(portY)},
			{int32(portX), int32(portY)}}, tint(base, probeGlow, .72*strength))
		d.oval(box{portX + 2, portY - 2, 5, 5}, tint(base, probeGlow, strength), true)
		return
	}
	if d.probePlate == nil {
		const size = 144
		d.probePlate = newDIB(size, size)
		if d.probePlate != nil {
			for py := range size {
				v := (float64(py)+.5)*2/size - 1
				for px := range size {
					u := (float64(px)+.5)*2/size - 1
					border := min(.96-math.Abs(u), .91-math.Abs(v), .96-math.Abs(.72*u-v))
					if border <= 0 {
						continue
					}
					hatch := float64((px+py*2)%9) / 9
					alpha := 63 + 29*hatch
					if border < .017 {
						alpha = 178 + 22*hatch
					}
					putGlassPixel(d.probePlate, px, py, 235, 207, 110, alpha)
				}
			}
		}
	}
	rise := int(8 * (1 - strength))
	d.scaledSurface(d.probePlate, box{x - 63, y - 96 + rise, 126, 122}, uint8(strength*255))
	portX, portY := x+73, y-97+rise
	d.strokePath([]point{{int32(x + 45), int32(y - 69 + rise)}, {int32(portX - 12), int32(portY)},
		{int32(portX), int32(portY)}}, tint(base, probeGlow, .78*strength))
	d.oval(box{portX + 2, portY - 2, 5, 5}, tint(base, probeGlow, strength), true)
}

func (a *application) paintInspectionReadout(m pickerMotion, now time.Time, detail float64) {
	d := a.draw
	x, y := lensX, lensY
	p := uiEase(uiProgress(now, m.inspected, 0, inspectDuration))
	if m.symbol >= 0 || m.previous >= 0 && p < .98 {
		id := m.symbol
		if id < 0 {
			id = m.previous
		}
		d.paintProbePlate(x, y, detail*(.66+.34*p), dayMode && d.glyphIsPale(&a.catalog.items[id]))
	}
	if m.previous >= 0 && p < .98 {
		d.glyphOpacity(&a.catalog.items[m.previous], x-49-int(12*p), y-80, 98, uint8(255*(1-p)*detail))
	}
	if m.symbol < 0 {
		d.text(a.ui("选择符号以查看编码", "Select a symbol to inspect it"), box{x - 105, y + 25, 210, 28},
			12, 500, false, tint(plateInk, muted, detail), dtCenter)
		return
	}

	item := &a.catalog.items[m.symbol]
	d.glyphOpacity(item, x-49+int(15*(1-p)), y-80+int(10*(1-detail)), 98, uint8(255*p*detail))
	lock := optic{x, y - 31, 66, 59}
	turn := 42 * (1 - p)
	lock.arc(d, -156+turn, -123+turn, .98, tint(plateInk, rimLight, p*detail))
	lock.arc(d, 25+turn, 55+turn, .98, tint(plateInk, goldTile, p*detail))
	d.strokePath([]point{{int32(x - 88), int32(y + 24)}, {int32(x - 73), int32(y + 29)},
		{int32(x + 73), int32(y + 29)}, {int32(x + 88), int32(y + 24)}},
		tint(plateInk, glassEdge, detail))

	offset := int(9 * (1 - p))
	d.text(a.ui(item.Name, item.English), box{x - 100, y + 34 + offset, 200, 25}, 18, 750, false,
		tint(plateInk, ink, detail), dtCenter)
	codeY := y + 64 + offset
	if a.prefs.Language != "en" && item.Name != item.English {
		d.text(item.English, box{x - 93, y + 59 + offset, 186, 17}, 12, 500, false,
			tint(plateInk, muted, detail), dtCenter)
		codeY += 19
	}
	d.drawLabel(item.Code, box{x - 77, codeY, 154, 40}, 12, 550, true,
		tint(plateInk, probeGlow, detail), dtCenter|dtWordBreak)
}

// An inset satin disk behind the enlarged symbol, with a darker insert
// for high-value strokes. Lighting matches the upper-left dial reflection.
func buildPlate(contrast bool) *dib {
	const n = 360
	b := newDIB(n, n)
	if b == nil {
		return nil
	}
	for y := range n {
		v := (float64(y)+.5)*2/n - 1
		for x := range n {
			u := (float64(x)+.5)*2/n - 1
			r := math.Hypot(u, v)
			if r > 1 {
				continue
			}
			tilt := .45*u + .53*v
			gray := 239 - 9*tilt - 19*math.Pow(r, 11)
			if contrast {
				gray = 64 - 10*tilt - 21*math.Pow(r, 11)
			}
			if v < -.29-.2*u {
				gray += 6
			}
			if r > .947 {
				gray = 138 + 67*tilt
			}
			if r > .965 {
				gray = 206 - 37*tilt
			}
			putGlassPixel(b, x, y, gray, gray+2, gray-2, min(255, 255*(1-r)*100))
		}
	}
	return b
}
