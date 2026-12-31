package main

import (
	"math"
	"time"
	"unsafe"
)

type buddyCanvas struct {
	*dib
	scale   float64
	offsetX int
	opacity uint8
}

func (a *application) react(reaction companionReaction, now time.Time) {
	if a.allowBuddy() {
		a.companion.respond(reaction, now)
	}
}

func (a *application) buddyHit(p point, bounds winRect) bool {
	surface := a.buddyDIB
	if surface == nil {
		return true
	}
	x, y := int(p.X-bounds.Left), int(p.Y-bounds.Top)
	if x < 0 || x >= surface.width || y < 0 || y >= surface.height {
		return false
	}
	if !a.dock.parked() && a.inside && x*buddyWidth >= 28*surface.width && x*buddyWidth < 122*surface.width &&
		y*buddyHeight >= 14*surface.height && y*buddyHeight < 186*surface.height {
		return true
	}
	return surface.pixels[(y*surface.width+x)*4+3] >= 85
}

// updateBuddy renders the desktop companion. Theme-linked outfit/character switching
// is intentionally paused in v3.1.0 so Kay stays on her default sprite until per-theme
// character rosters (e.g., Muelsyse / Sui) and outfit gameplay are introduced.
func (a *application) updateBuddy(now time.Time) {
	if a.buddy == 0 || !a.allowBuddy() {
		return
	}
	width, height := a.buddyPixels()
	edge := a.dock.frame(now, a.prefs.ReduceMotion)
	parked, held := a.dock.parked(), a.dock.holdIdle
	hovered := a.inside && !parked && !held
	active := hovered || a.opened
	character := &a.companion
	previous := character.visual
	bounds := windowBounds(a.buddy)
	look := float64(cursorPosition().X-(bounds.Left+bounds.Right)/2) / max(1, float64(width)*.5)
	frame := character.frame(now, a.started, companionInput{
		day:     false,
		hovered: hovered, pressed: a.pressed && !parked, dragging: a.dragging,
		working: !parked && !held && ((a.memos.timer.running && !a.memos.timer.stopwatchMode) || (a.opened && !a.settings && (!a.preview || a.pickerHover && !a.inside))),
		idle:    !parked && !a.opened && !hovered, still: a.prefs.ReduceMotion, look: look,
	})
	if !a.dragging && !a.pressed && !parked {
		if now.Before(a.desk.snackUntil) {
			if a.prefs.ReduceMotion {
				frame = singlePose(poseSnackHappy)
			} else {
				frame = singlePose(poseIdle)
				animateSnack(&frame, snackDuration.Seconds()-a.desk.snackUntil.Sub(now).Seconds())
			}
		} else if now.Before(a.desk.patUntil) {
			frame = singlePose(poseSnackHappy)
			if !a.prefs.ReduceMotion {
				frame.headTilt = .07 * math.Sin(a.desk.patUntil.Sub(now).Seconds()*6)
			}
		}
	}
	hm, sec, tzTag := a.memos.buddyClockDisplay(now)
	clockKey := hm + ":" + sec + "@" + tzTag
	if a.buddyDIB == nil || a.buddyDIB.width != width || a.buddyDIB.height != height {
		character.rendered = false
		a.buddyDIB.release()
		a.buddyDIB = newDIB(width, height)
		if a.buddyDIB == nil {
			return
		}
	}
	if character.rendered && edge == a.edgeDrawn && (edge.park == 1 || previous == frame && character.active == active && a.buddyClockKey == clockKey) {
		return
	}
	character.visual = frame
	character.rendered, character.active, a.edgeDrawn, a.buddyClockKey = true, active, edge, clockKey
	canvas := buddyCanvas{dib: a.buddyDIB, scale: float64(width) / buddyWidth, opacity: 255}
	clear(canvas.pixels)
	if edge.park < .998 {
		body := canvas
		body.offsetX = int(math.Round(120 * edge.park * float64(edge.side) * body.scale))
		body.opacity = uint8(math.Round(255 * (1 - edge.park)))
		body.glow(74, 164, 53, 13, 5, 10, 19, 120)
		if active {
			body.glow(75, 96, 68, 69, 60, 160, 158, 22)
		}
		a.companionRenderer.draw(a.poses, frame, body.scale, width, height, body.over)
		renderCompanionBubble(frame, body.scale, width, height, body.over)
		renderSnackStars(frame, body.scale, width, height, body.over)
		body.clockPlate(active, hm, sec, tzTag)
	}
	renderEdge(a.edgeArt, edge, canvas.scale, width, height, canvas.over)
	size := nativeSize{int32(width), int32(height)}
	blend := uint32(0x01FF0000)
	from := point{}
	call(updateLayered, a.buddy, 0, 0, uintptr(unsafe.Pointer(&size)), canvas.dc, uintptr(unsafe.Pointer(&from)), 0, uintptr(unsafe.Pointer(&blend)), 2)
}

func (c buddyCanvas) over(x, y int, b, g, r, alpha uint8) {
	x += c.offsetX
	if x < 0 || x >= c.width || y < 0 || y >= c.height {
		return
	}
	if c.opacity != 255 {
		opacity := uint32(c.opacity)
		b = uint8((uint32(b)*opacity + 127) / 255)
		g = uint8((uint32(g)*opacity + 127) / 255)
		r = uint8((uint32(r)*opacity + 127) / 255)
		alpha = uint8((uint32(alpha)*opacity + 127) / 255)
	}
	offset := (y*c.width + x) * 4
	dst := c.pixels[offset : offset+4]
	reverse := uint32(255 - alpha)
	dst[0] = uint8(uint32(b) + (uint32(dst[0])*reverse+127)/255)
	dst[1] = uint8(uint32(g) + (uint32(dst[1])*reverse+127)/255)
	dst[2] = uint8(uint32(r) + (uint32(dst[2])*reverse+127)/255)
	dst[3] = uint8(uint32(alpha) + (uint32(dst[3])*reverse+127)/255)
}

func (c buddyCanvas) ink(x, y int, r, g, b, alpha uint8) {
	c.over(x, y, uint8(uint16(b)*uint16(alpha)/255),
		uint8(uint16(g)*uint16(alpha)/255), uint8(uint16(r)*uint16(alpha)/255), alpha)
}

func (c buddyCanvas) rect(x, y, width, height int, r, g, b, alpha uint8) {
	for py := max(0, int(float64(y)*c.scale)); py < min(c.height, int(float64(y+height)*c.scale)); py++ {
		for px := max(0, int(float64(x)*c.scale)); px < min(c.width, int(float64(x+width)*c.scale)); px++ {
			c.ink(px, py, r, g, b, alpha)
		}
	}
}

func (c buddyCanvas) glow(x, y, radiusX, radiusY float64, r, g, b, alpha uint8) {
	s := c.scale
	for py := max(0, int((y-radiusY)*s)); py < min(c.height, int((y+radiusY)*s)); py++ {
		dy := (float64(py) + 0.5 - y*s) / (radiusY * s)
		for px := max(0, int((x-radiusX)*s)); px < min(c.width, int((x+radiusX)*s)); px++ {
			dx := (float64(px) + 0.5 - x*s) / (radiusX * s)
			distance := 1 - dx*dx - dy*dy
			if distance > 0 {
				c.ink(px, py, r, g, b, uint8(float64(alpha)*distance*distance))
			}
		}
	}
}

// roundBoxAA renders an anti-aliased rounded rectangle with optional border stroke.
func (c buddyCanvas) roundBoxAA(x, y, w, h, radius, borderW float64, fillR, fillG, fillB, fillA, brR, brG, brB, brA uint8) {
	s := c.scale
	x0, y0 := max(0, int(math.Floor((x-1)*s))), max(0, int(math.Floor((y-1)*s)))
	x1, y1 := min(c.width-1, int(math.Ceil((x+w+1)*s))), min(c.height-1, int(math.Ceil((y+h+1)*s)))
	cx, cy := x+w*0.5, y+h*0.5
	hw, hh := w*0.5-radius, h*0.5-radius
	feather := 0.85 / max(1.0, s)
	for py := y0; py <= y1; py++ {
		ly := (float64(py) + 0.5) / s
		qy := math.Abs(ly-cy) - hh
		for px := x0; px <= x1; px++ {
			lx := (float64(px) + 0.5) / s
			qx := math.Abs(lx-cx) - hw
			sdf := math.Hypot(max(0, qx), max(0, qy)) + min(0, max(qx, qy)) - radius
			outerCov := clamp01((feather*0.5 - sdf) / feather)
			if outerCov <= 0 {
				continue
			}
			if borderW > 0 {
				innerCov := clamp01((feather*0.5 - (sdf + borderW)) / feather)
				ringCov := outerCov - innerCov
				if innerCov > 0 && fillA > 0 {
					c.ink(px, py, fillR, fillG, fillB, uint8(float64(fillA)*innerCov+0.5))
				}
				if ringCov > 0 && brA > 0 {
					c.ink(px, py, brR, brG, brB, uint8(float64(brA)*ringCov+0.5))
				}
			} else if fillA > 0 {
				c.ink(px, py, fillR, fillG, fillB, uint8(float64(fillA)*outerCov+0.5))
			}
		}
	}
}

func (c buddyCanvas) aaSeg(x0, y0, x1, y1, width float64, r, g, b, alpha uint8) {
	s := c.scale
	ax, ay := x0*s, y0*s
	bx, by := x1*s, y1*s
	halfW := max(0.45, width*s*0.5)
	feather := 0.9
	pad := int(math.Ceil(halfW + feather + 1))
	minX := max(0, int(math.Floor(min(ax, bx)))-pad)
	maxX := min(c.width-1, int(math.Ceil(max(ax, bx)))+pad)
	minY := max(0, int(math.Floor(min(ay, by)))-pad)
	maxY := min(c.height-1, int(math.Ceil(max(ay, by)))+pad)
	dx, dy := bx-ax, by-ay
	lenSq := dx*dx + dy*dy
	for py := minY; py <= maxY; py++ {
		fy := float64(py) + 0.5
		for px := minX; px <= maxX; px++ {
			fx := float64(px) + 0.5
			var dist float64
			if lenSq < 1e-6 {
				dist = math.Hypot(fx-ax, fy-ay)
			} else {
				t := clamp01(((fx-ax)*dx + (fy-ay)*dy) / lenSq)
				dist = math.Hypot(fx-(ax+t*dx), fy-(ay+t*dy))
			}
			cov := clamp01((halfW + feather*0.5 - dist) / feather)
			if cov > 0 {
				c.ink(px, py, r, g, b, uint8(float64(alpha)*cov+0.5))
			}
		}
	}
}

func (c buddyCanvas) aaDot(cx, cy, radius float64, r, g, b, alpha uint8) {
	c.aaSeg(cx, cy, cx, cy, radius*2, r, g, b, alpha)
}

// drawVectorDigit draws a crisp, geometric condensed sans-serif digit [0-9]
// using anti-aliased strokes inside logical box (x, y, w, h) — inspired by industrial LCD clocks.
func (c buddyCanvas) drawVectorDigit(ch byte, x, y, w, h, stroke float64, r, g, b, alpha uint8) {
	p := func(u, v float64) (float64, float64) { return x + u*w, y + v*h }
	seg := func(u0, v0, u1, v1 float64) {
		x0, y0 := p(u0, v0)
		x1, y1 := p(u1, v1)
		c.aaSeg(x0, y0, x1, y1, stroke, r, g, b, alpha)
	}
	poly := func(pts ...[2]float64) {
		for i := 1; i < len(pts); i++ {
			seg(pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1])
		}
	}
	switch ch {
	case '0':
		poly([2]float64{.2, 0}, [2]float64{.8, 0}, [2]float64{1, .16}, [2]float64{1, .84}, [2]float64{.8, 1}, [2]float64{.2, 1}, [2]float64{0, .84}, [2]float64{0, .16}, [2]float64{.2, 0})
	case '1':
		poly([2]float64{.24, .18}, [2]float64{.58, 0}, [2]float64{.58, 1})
		seg(.22, 1, .90, 1)
	case '2':
		poly([2]float64{.04, .22}, [2]float64{.22, 0}, [2]float64{.80, 0}, [2]float64{.98, .18}, [2]float64{.98, .36}, [2]float64{.04, 1}, [2]float64{1, 1})
	case '3':
		poly([2]float64{.06, .16}, [2]float64{.24, 0}, [2]float64{.80, 0}, [2]float64{.98, .16}, [2]float64{.98, .35}, [2]float64{.78, .49}, [2]float64{.34, .49})
		poly([2]float64{.78, .49}, [2]float64{.98, .63}, [2]float64{.98, .84}, [2]float64{.80, 1}, [2]float64{.22, 1}, [2]float64{.04, .84})
	case '4':
		poly([2]float64{.74, 1}, [2]float64{.74, 0}, [2]float64{0, .68}, [2]float64{1, .68})
	case '5':
		poly([2]float64{.94, 0}, [2]float64{.08, 0}, [2]float64{.06, .46}, [2]float64{.76, .46}, [2]float64{.98, .62}, [2]float64{.98, .84}, [2]float64{.78, 1}, [2]float64{.20, 1}, [2]float64{.04, .84})
	case '6':
		poly([2]float64{.86, .08}, [2]float64{.68, 0}, [2]float64{.24, 0}, [2]float64{.02, .20}, [2]float64{.02, .84}, [2]float64{.22, 1}, [2]float64{.80, 1}, [2]float64{.98, .84}, [2]float64{.98, .60}, [2]float64{.78, .46}, [2]float64{.22, .46}, [2]float64{.02, .60})
	case '7':
		poly([2]float64{0, 0}, [2]float64{1, 0}, [2]float64{.36, 1})
	case '8':
		poly([2]float64{.22, 0}, [2]float64{.78, 0}, [2]float64{.96, .16}, [2]float64{.96, .35}, [2]float64{.78, .49}, [2]float64{.22, .49}, [2]float64{.04, .35}, [2]float64{.04, .16}, [2]float64{.22, 0})
		poly([2]float64{.22, .49}, [2]float64{.02, .64}, [2]float64{.02, .84}, [2]float64{.22, 1}, [2]float64{.78, 1}, [2]float64{.98, .84}, [2]float64{.98, .64}, [2]float64{.78, .49})
	case '9':
		poly([2]float64{.14, .92}, [2]float64{.32, 1}, [2]float64{.76, 1}, [2]float64{.98, .80}, [2]float64{.98, .16}, [2]float64{.78, 0}, [2]float64{.20, 0}, [2]float64{.02, .16}, [2]float64{.02, .40}, [2]float64{.22, .54}, [2]float64{.78, .54}, [2]float64{.98, .40})
	}
}

// Micro 3x5 bitmap glyphs for optional 3-letter non-local timezone tag (e.g., TYO, NYC).
var microTagGlyphs = map[byte][5]string{
	'A': {"010", "101", "111", "101", "101"},
	'B': {"110", "101", "110", "101", "110"},
	'C': {"011", "100", "100", "100", "011"},
	'D': {"110", "101", "101", "101", "110"},
	'E': {"111", "100", "110", "100", "111"},
	'F': {"111", "100", "110", "100", "100"},
	'G': {"011", "100", "101", "101", "011"},
	'H': {"101", "101", "111", "101", "101"},
	'I': {"111", "010", "010", "010", "111"},
	'J': {"001", "001", "001", "101", "010"},
	'K': {"101", "101", "110", "101", "101"},
	'L': {"100", "100", "100", "100", "111"},
	'M': {"101", "111", "111", "101", "101"},
	'N': {"110", "101", "101", "101", "101"},
	'O': {"010", "101", "101", "101", "010"},
	'P': {"110", "101", "110", "100", "100"},
	'R': {"110", "101", "110", "101", "101"},
	'S': {"011", "100", "010", "001", "110"},
	'T': {"111", "010", "010", "010", "010"},
	'U': {"101", "101", "101", "101", "111"},
	'V': {"101", "101", "101", "101", "010"},
	'W': {"101", "101", "111", "111", "101"},
	'X': {"101", "101", "010", "101", "101"},
	'Y': {"101", "101", "010", "010", "010"},
	'Z': {"111", "001", "010", "100", "111"},
}

func (c buddyCanvas) drawMicroTag(tag string, x, y int, r, g, b, alpha uint8) {
	cx := x
	for i := 0; i < len(tag) && i < 3; i++ {
		glyph, ok := microTagGlyphs[tag[i]]
		if ok {
			for gy, row := range glyph {
				for gx, cell := range row {
					if cell == '1' {
						c.rect(cx+gx, y+gy, 1, 1, r, g, b, alpha)
					}
				}
			}
		}
		cx += 4
	}
}

// clockPlate renders the minimalist dark semi-transparent terminal live clock badge
// under Kay (inspired by industrial digital LCD clocks: crisp HH:MM | SS, zero clutter).
func (c buddyCanvas) clockPlate(active bool, hm, sec, tzTag string) {
	brR, brG, brB, brA := uint8(116), uint8(134), uint8(148), uint8(215)
	if active {
		brR, brG, brB, brA = 251, 217, 62, 245
	}
	c.roundBoxAA(28, 162, 94, 23, 4.5, 1.0, 14, 19, 26, 208, brR, brG, brB, brA)
	c.roundBoxAA(31, 165, 88, 17, 2.5, 0.7, 7, 11, 16, 176, 48, 60, 72, 160)

	if len(hm) < 5 || len(sec) < 2 {
		return
	}
	const wr, wg, wb, wa = 244, 246, 241, 255
	c.drawVectorDigit(hm[0], 37.5, 168.0, 7.6, 11.0, 1.55, wr, wg, wb, wa)
	c.drawVectorDigit(hm[1], 48.0, 168.0, 7.6, 11.0, 1.55, wr, wg, wb, wa)
	c.aaDot(59.4, 171.2, 1.05, wr, wg, wb, 245)
	c.aaDot(59.4, 175.8, 1.05, wr, wg, wb, 245)
	c.drawVectorDigit(hm[3], 63.2, 168.0, 7.6, 11.0, 1.55, wr, wg, wb, wa)
	c.drawVectorDigit(hm[4], 73.7, 168.0, 7.6, 11.0, 1.55, wr, wg, wb, wa)

	c.aaSeg(86.2, 167.8, 86.2, 179.2, 0.85, 148, 166, 180, 125)

	secY := 171.8
	if tzTag != "" {
		c.drawMicroTag(tzTag, 92, 166, 180, 214, 218, 220)
		secY = 172.6
	}
	c.drawVectorDigit(sec[0], 91.2, secY, 5.0, 6.4, 1.15, 224, 232, 236, 238)
	c.drawVectorDigit(sec[1], 98.4, secY, 5.0, 6.4, 1.15, 224, 232, 236, 238)
}
