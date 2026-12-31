package main

import "math"

// pointF represents a sub-pixel coordinate in logical panel units.
type pointF struct{ x, y float64 }

// flushAA synchronizes pending GDI commands before direct pixel blending on d.target.
func (d *drawing) flushAA() {
	if d.target != nil {
		call(gdiFlush)
	}
}

// clipBoundsPx returns the active intersection clip rectangle in target pixel coordinates.
func (d *drawing) clipBoundsPx() (int, int, int, int) {
	if d.target == nil {
		return 0, 0, 0, 0
	}
	minX, minY, maxX, maxY := 0, 0, d.target.width, d.target.height
	for _, c := range d.clips {
		r := d.rect(c)
		if int(r.Left) > minX {
			minX = int(r.Left)
		}
		if int(r.Top) > minY {
			minY = int(r.Top)
		}
		if int(r.Right) < maxX {
			maxX = int(r.Right)
		}
		if int(r.Bottom) < maxY {
			maxY = int(r.Bottom)
		}
	}
	return minX, minY, maxX, maxY
}

// blendPixel mixes RGB color col into the 32-bit BGRA target buffer with coverage alpha in [0,1].
func blendPixelBGRA(pixels []byte, idx int, col color, alpha float64) {
	if alpha <= 0 {
		return
	}
	if alpha > 1 {
		alpha = 1
	}
	sr := float64(col & 255)
	sg := float64((col >> 8) & 255)
	sb := float64((col >> 16) & 255)
	inv := 1 - alpha
	pixels[idx] = uint8(float64(pixels[idx])*inv + sb*alpha + 0.5)
	pixels[idx+1] = uint8(float64(pixels[idx+1])*inv + sg*alpha + 0.5)
	pixels[idx+2] = uint8(float64(pixels[idx+2])*inv + sr*alpha + 0.5)
	if pixels[idx+3] < 255 {
		a := float64(pixels[idx+3])/255*inv + alpha
		if a > 1 {
			a = 1
		}
		pixels[idx+3] = uint8(a*255 + 0.5)
	}
}

// aaSegment draws an anti-aliased line segment in logical coordinates using
// a signed distance field. Falls back to GDI if no software DIB is active.
func (d *drawing) aaSegment(x0, y0, x1, y1, width float64, col color, opacity float64) {
	if opacity <= 0.01 {
		return
	}
	if d.target == nil {
		d.segment(int(math.Round(x0)), int(math.Round(y0)), int(math.Round(x1)), int(math.Round(y1)), col)
		return
	}
	s := d.scale
	ax, ay := x0*s, y0*s
	bx, by := x1*s, y1*s
	halfW := max(0.55, width*s*0.5)
	feather := 0.95
	pad := int(math.Ceil(halfW + feather + 1))

	minX, minY, maxX, maxY := d.clipBoundsPx()
	xMin := max(minX, int(math.Floor(min(ax, bx)))-pad)
	xMax := min(maxX-1, int(math.Ceil(max(ax, bx)))+pad)
	yMin := max(minY, int(math.Floor(min(ay, by)))-pad)
	yMax := min(maxY-1, int(math.Ceil(max(ay, by)))+pad)
	if xMin > xMax || yMin > yMax {
		return
	}

	dx, dy := bx-ax, by-ay
	lenSq := dx*dx + dy*dy
	pixels := d.target.pixels
	stride := d.target.width * 4

	for y := yMin; y <= yMax; y++ {
		py := float64(y) + 0.5
		rowOff := y * stride
		for x := xMin; x <= xMax; x++ {
			px := float64(x) + 0.5
			var dist float64
			if lenSq < 1e-6 {
				dist = math.Hypot(px-ax, py-ay)
			} else {
				t := ((px-ax)*dx + (py-ay)*dy) / lenSq
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
				cx, cy := ax+t*dx, ay+t*dy
				dist = math.Hypot(px-cx, py-cy)
			}
			cov := (halfW + feather*0.5 - dist) / feather
			if cov > 0 {
				if cov > 1 {
					cov = 1
				}
				blendPixelBGRA(pixels, rowOff+x*4, col, cov*opacity)
			}
		}
	}
}

// aaPolyline draws a connected sequence of sub-pixel anti-aliased segments.
func (d *drawing) aaPolyline(pts []pointF, width float64, col color, opacity float64, closed bool) {
	if len(pts) < 2 || opacity <= 0.01 {
		return
	}
	d.flushAA()
	for i := 1; i < len(pts); i++ {
		d.aaSegment(pts[i-1].x, pts[i-1].y, pts[i].x, pts[i].y, width, col, opacity)
	}
	if closed {
		last := pts[len(pts)-1]
		d.aaSegment(last.x, last.y, pts[0].x, pts[0].y, width, col, opacity)
	}
}

// aaEllipseArc draws a smooth floating-point elliptical arc with zero staircase stepping.
func (d *drawing) aaEllipseArc(cx, cy, rx, ry, fromDeg, toDeg, width float64, col color, opacity float64) {
	if opacity <= 0.01 || rx <= 0 || ry <= 0 {
		return
	}
	span := math.Abs(toDeg - fromDeg)
	if span < 0.05 {
		return
	}
	d.flushAA()
	steps := max(8, min(144, int(math.Ceil(span/2.2))))
	prev := pointF{}
	for i := 0; i <= steps; i++ {
		ang := (fromDeg + (toDeg-fromDeg)*float64(i)/float64(steps)) * math.Pi / 180
		sn, cs := math.Sincos(ang)
		cur := pointF{cx + rx*cs, cy + ry*sn}
		if i > 0 {
			d.aaSegment(prev.x, prev.y, cur.x, cur.y, width, col, opacity)
		}
		prev = cur
	}
}

// aaDot draws a smooth circular sub-pixel dot.
func (d *drawing) aaDot(cx, cy, radius float64, col color, opacity float64) {
	if opacity <= 0.01 || radius <= 0 {
		return
	}
	if d.target == nil {
		r := max(1, int(math.Round(radius)))
		d.fill(box{int(math.Round(cx)) - r, int(math.Round(cy)) - r, r * 2, r * 2}, col)
		return
	}
	d.flushAA()
	s := d.scale
	px0, py0 := cx*s, cy*s
	rad := max(0.6, radius*s)
	feather := 0.95
	pad := int(math.Ceil(rad + feather + 1))

	minX, minY, maxX, maxY := d.clipBoundsPx()
	xMin := max(minX, int(math.Floor(px0))-pad)
	xMax := min(maxX-1, int(math.Ceil(px0))+pad)
	yMin := max(minY, int(math.Floor(py0))-pad)
	yMax := min(maxY-1, int(math.Ceil(py0))+pad)
	pixels := d.target.pixels
	stride := d.target.width * 4

	for y := yMin; y <= yMax; y++ {
		py := float64(y) + 0.5
		rowOff := y * stride
		for x := xMin; x <= xMax; x++ {
			dist := math.Hypot(float64(x)+0.5-px0, py-py0)
			cov := (rad + feather*0.5 - dist) / feather
			if cov > 0 {
				if cov > 1 {
					cov = 1
				}
				blendPixelBGRA(pixels, rowOff+x*4, col, cov*opacity)
			}
		}
	}
}

// aaFillCircle draws a crisp solid anti-aliased circle in logical coordinates.
func (d *drawing) aaFillCircle(cx, cy, radius float64, col color, opacity float64) {
	d.aaDot(cx, cy, radius, col, opacity)
}

// aaFillRing draws a crisp anti-aliased solid annulus (negative-space hole inside).
func (d *drawing) aaFillRing(cx, cy, outerR, innerR float64, col color, opacity float64) {
	if opacity <= 0.01 || outerR <= 0 {
		return
	}
	if d.target == nil {
		d.oval(box{int(cx - outerR), int(cy - outerR), int(outerR * 2), int(outerR * 2)}, col, true)
		return
	}
	d.flushAA()
	s := d.scale
	px0, py0 := cx*s, cy*s
	ro, ri := max(0.6, outerR*s), max(0.0, innerR*s)
	feather := 0.95
	pad := int(math.Ceil(ro + feather + 1))

	minX, minY, maxX, maxY := d.clipBoundsPx()
	xMin := max(minX, int(math.Floor(px0))-pad)
	xMax := min(maxX-1, int(math.Ceil(px0))+pad)
	yMin := max(minY, int(math.Floor(py0))-pad)
	yMax := min(maxY-1, int(math.Ceil(py0))+pad)
	pixels := d.target.pixels
	stride := d.target.width * 4

	for y := yMin; y <= yMax; y++ {
		py := float64(y) + 0.5
		rowOff := y * stride
		for x := xMin; x <= xMax; x++ {
			dist := math.Hypot(float64(x)+0.5-px0, py-py0)
			covO := (ro + feather*0.5 - dist) / feather
			covI := (dist - ri + feather*0.5) / feather
			cov := min(covO, covI)
			if cov > 0 {
				if cov > 1 {
					cov = 1
				}
				blendPixelBGRA(pixels, rowOff+x*4, col, cov*opacity)
			}
		}
	}
}

// aaFillRoundedRect draws a crisp SDF anti-aliased solid rounded rectangle.
func (d *drawing) aaFillRoundedRect(x, y, w, h, r float64, col color, opacity float64) {
	if opacity <= 0.01 || w <= 0 || h <= 0 {
		return
	}
	if d.target == nil {
		d.fill(box{int(math.Round(x)), int(math.Round(y)), max(1, int(math.Round(w))), max(1, int(math.Round(h)))}, col)
		return
	}
	d.flushAA()
	s := d.scale
	cx, cy := (x+w*0.5)*s, (y+h*0.5)*s
	hw, hh := w*s*0.5, h*s*0.5
	rad := min(r*s, min(hw, hh))
	feather := 0.95
	pad := int(math.Ceil(feather + 1))

	minX, minY, maxX, maxY := d.clipBoundsPx()
	xMin := max(minX, int(math.Floor(x*s))-pad)
	xMax := min(maxX-1, int(math.Ceil((x+w)*s))+pad)
	yMin := max(minY, int(math.Floor(y*s))-pad)
	yMax := min(maxY-1, int(math.Ceil((y+h)*s))+pad)
	pixels := d.target.pixels
	stride := d.target.width * 4

	for pyI := yMin; pyI <= yMax; pyI++ {
		dy := math.Abs(float64(pyI)+0.5-cy) - (hh - rad)
		rowOff := pyI * stride
		for pxI := xMin; pxI <= xMax; pxI++ {
			dx := math.Abs(float64(pxI)+0.5-cx) - (hw - rad)
			ox, oy := max(dx, 0), max(dy, 0)
			dist := math.Hypot(ox, oy) + min(max(dx, dy), 0) - rad
			cov := (feather*0.5 - dist) / feather
			if cov > 0 {
				if cov > 1 {
					cov = 1
				}
				blendPixelBGRA(pixels, rowOff+pxI*4, col, cov*opacity)
			}
		}
	}
}

// pointInPoly checks whether (px, py) lies inside polygon pts via even-odd ray casting.
func pointInPoly(px, py float64, pts []pointF) bool {
	inside := false
	j := len(pts) - 1
	for i := range pts {
		yi, yj := pts[i].y, pts[j].y
		if (yi > py) != (yj > py) {
			xi, xj := pts[i].x, pts[j].x
			if px < (xj-xi)*(py-yi)/(yj-yi)+xi {
				inside = !inside
			}
		}
		j = i
	}
	return inside
}

// aaFillPolygon fills a polygon with 2x2 sub-pixel anti-aliasing for sharp,
// clean solid silhouettes (stars, arrows, beveled diamonds, gear bodies).
func (d *drawing) aaFillPolygon(pts []pointF, col color, opacity float64) {
	if len(pts) < 3 || opacity <= 0.01 {
		return
	}
	if d.target == nil {
		gpts := make([]point, len(pts))
		for i, p := range pts {
			gpts[i] = point{int32(math.Round(p.x)), int32(math.Round(p.y))}
		}
		d.shape(gpts, col)
		return
	}
	d.flushAA()
	s := d.scale
	spts := make([]pointF, len(pts))
	fxMin, fyMin := pts[0].x*s, pts[0].y*s
	fxMax, fyMax := fxMin, fyMin
	for i, p := range pts {
		sx, sy := p.x*s, p.y*s
		spts[i] = pointF{sx, sy}
		if sx < fxMin {
			fxMin = sx
		}
		if sx > fxMax {
			fxMax = sx
		}
		if sy < fyMin {
			fyMin = sy
		}
		if sy > fyMax {
			fyMax = sy
		}
	}
	minX, minY, maxX, maxY := d.clipBoundsPx()
	xMin := max(minX, int(math.Floor(fxMin))-1)
	xMax := min(maxX-1, int(math.Ceil(fxMax))+1)
	yMin := max(minY, int(math.Floor(fyMin))-1)
	yMax := min(maxY-1, int(math.Ceil(fyMax))+1)
	pixels := d.target.pixels
	stride := d.target.width * 4

	for y := yMin; y <= yMax; y++ {
		fy := float64(y)
		rowOff := y * stride
		for x := xMin; x <= xMax; x++ {
			fx := float64(x)
			hits := 0
			if pointInPoly(fx+0.25, fy+0.25, spts) {
				hits++
			}
			if pointInPoly(fx+0.75, fy+0.25, spts) {
				hits++
			}
			if pointInPoly(fx+0.25, fy+0.75, spts) {
				hits++
			}
			if pointInPoly(fx+0.75, fy+0.75, spts) {
				hits++
			}
			if hits > 0 {
				blendPixelBGRA(pixels, rowOff+x*4, col, float64(hits)*0.25*opacity)
			}
		}
	}
}

// aaInnerVignetteGlow draws a smooth radial inner-edge vignette glow strictly
// inside the circle of radius outerR, fading smoothly to zero at innerR.
// Designed for subtle periodic urgency warnings along the inner dial bezel.
func (d *drawing) aaInnerVignetteGlow(cx, cy, outerR, innerR float64, col color, opacity float64) {
	if opacity <= 0.008 || outerR <= innerR || innerR < 0 {
		return
	}
	if d.target == nil {
		d.oval(box{int(cx - outerR), int(cy - outerR), int(outerR * 2), int(outerR * 2)}, col, true)
		return
	}
	d.flushAA()
	s := d.scale
	px0, py0 := cx*s, cy*s
	ro, ri := outerR*s, innerR*s
	roPad := ro + 1.5
	roPadSq := roPad * roPad
	riSq := ri * ri
	invSpan := 1.0 / (ro - ri)

	minX, minY, maxX, maxY := d.clipBoundsPx()
	pad := int(math.Ceil(roPad + 1))
	xMin := max(minX, int(math.Floor(px0))-pad)
	xMax := min(maxX-1, int(math.Ceil(px0))+pad)
	yMin := max(minY, int(math.Floor(py0))-pad)
	yMax := min(maxY-1, int(math.Ceil(py0))+pad)
	if xMin > xMax || yMin > yMax {
		return
	}

	pixels := d.target.pixels
	stride := d.target.width * 4
	for y := yMin; y <= yMax; y++ {
		dy := float64(y) + 0.5 - py0
		dySq := dy * dy
		rowOff := y * stride
		for x := xMin; x <= xMax; x++ {
			dx := float64(x) + 0.5 - px0
			distSq := dx*dx + dySq
			if distSq > roPadSq || distSq <= riSq {
				continue
			}
			dist := math.Sqrt(distSq)
			u := (dist - ri) * invSpan
			if u <= 0 {
				continue
			}
			if u > 1 {
				u = 1
			}
			// Soft concave falloff (peaks gently right along inner bezel edge)
			falloff := u * u * math.Sqrt(u)
			edgeCov := 1.0
			if dist > ro-1.0 {
				edgeCov = (ro + 0.6 - dist) / 1.6
				if edgeCov < 0 {
					continue
				}
				if edgeCov > 1 {
					edgeCov = 1
				}
			}
			alpha := falloff * edgeCov * opacity
			if alpha > 0.004 {
				blendPixelBGRA(pixels, rowOff+x*4, col, alpha)
			}
		}
	}
	// Subtle crisp inner rim accent line for clean bezel framing
	d.aaEllipseArc(cx, cy, outerR-1.0, outerR-1.0, 0, 360, 1.35, col, min(0.85, opacity*1.45))
}
