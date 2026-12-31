package main

import (
	"math"
	"time"
)

type surfaceMotion struct {
	start, hoverAt, flashAt time.Time
	before, flash           string
}

func (s surfaceMotion) moving(now time.Time, quiet bool) bool {
	return !quiet && (uiProgress(now, s.start, 0, pageDuration) < 1 || uiProgress(now, s.hoverAt, 0, tileHoverDuration) < 1 || uiProgress(now, s.flashAt, 0, tileFlashDuration) < 1)
}

func (m deskVM) lift(id string) int {
	if m.quiet || m.shell == nil || id == "" || m.press == id {
		return 0
	}
	s := m.shell.motion
	n := uiEase(uiProgress(m.now, s.hoverAt, 0, tileHoverDuration))
	if id != m.hover {
		if id != s.before {
			return 0
		}
		n = 1 - n
	}
	return int(math.Round(n * tileLiftHeight))
}

// Motion is visual only. Mouse capture, keyboard order and hit rectangles stay fixed.
func surfaceFeedback(m deskVM, scene deskScene) deskScene {
	if m.quiet {
		return scene
	}
	s := m.shell.motion
	progress := uiEase(uiProgress(m.now, s.start, 0, pageDuration))
	flash := uiProgress(m.now, s.flashAt, 0, tileFlashDuration)
	for i := range scene {
		d := &scene[i]
		if i == 0 && progress < 1 {
			width := int(float64(d.bounds.w) * progress)
			d.rect(0, d.bounds.h-2, width, 2, surfAccent)
			if width > 24 {
				d.rect(width-24, d.bounds.h-2, 24, 2, kWhite)
			}
		}
		for _, v := range d.hits {
			b := v.b
			if l := m.lift(v.id); l > 0 && v.id != "dial" {
				w := (b.w - 8) * l / tileLiftHeight
				d.rect(b.x+(b.w-w)/2, b.y+b.h-3, w, 2, kHot)
			}
			if v.id == s.flash && flash < 1 {
				w := int(float64(b.w) * (1 - flash*flash))
				d.rect(b.x+(b.w-w)/2, b.y, w, 2, kHot)
				d.rect(b.x+(b.w-w)/2, b.y+b.h-2, w, 2, kHot)
			}
		}
	}
	return scene
}

// The side rails belong to the desk and stay still while the instrument tilts.
func workMargins(m deskVM) deskScene {
	v := fitWorkViewport(m.w, m.h, 1)
	var result deskScene
	for side, b := range []box{{0, 72, v.x, m.h - 154}, {v.x + v.w, 72, m.w - v.x - v.w, m.h - 154}} {
		if b.w < 6 || b.h < 60 {
			continue
		}
		d := surface(m, b, surfBG)
		right := side == 1
		edge := b.w - 1
		if right {
			edge = 0
		}
		d.rect(edge, 0, 1, b.h, surfHair)
		if b.w > 36 {
			for i := 0; i <= 40; i++ {
				size, c := 4, surfHair
				if i%5 == 0 {
					size, c = 11, kDim
				}
				if i == 20 {
					size, c = 18, surfAccent
				}
				x := b.w - size - 10
				if right {
					x = 10
				}
				d.rect(x, 24+(b.h-49)*i/40, size, 1, c)
			}
		}
		if b.w >= 140 {
			x := b.w - 51
			if right {
				x = 50
			}
			d.cross(x, 30, surfAccent)
			d.cross(x, b.h-30, kDim)
			d.rect(x, 50, 1, b.h-100, surfHair)
			if b.w >= 175 {
				if !right {
					d.text("END-01", 8, 18, b.w-80, 25, 13, 700, 2, surfMuted)
					d.text(m.now.Format("01 / 02"), 8, b.h-43, b.w-80, 25, 13, 650, 2, kFog)
				} else {
					d.text(m.now.Format("2006"), 78, 18, b.w-86, 25, 14, 660, 0, kFog)
					if m.timing {
						d.text(m.timerText, 78, b.h-43, b.w-86, 25, 14, 670, 0, surfAccent)
					}
				}
			}
		}
		result = append(result, d)
	}
	return result
}

func (d *deskLayer) lens(x, y, r int) {
	if r < 32 {
		return
	}
	d.paint = append(d.paint, deskOp{kind: 'o', b: box{x - r, y - r, 2 * r, 2 * r}})
	d.ring(x, y, r*88/100, 1, surfHair, 1)
	for _, a := range []float64{.105, 1.675, 3.247, 4.815} {
		for i := 0; i < 16; i++ {
			ang := a + float64(i)*.020
			rad := float64(r) * .95
			dx, dy := math.Cos(ang), math.Sin(ang)
			length, c := 2, kDim
			if i%5 == 0 {
				length, c = 4, kCyan
			}
			d.line(x+int(math.Round(rad*dx)), y+int(math.Round(rad*dy)), x+int(math.Round((rad-float64(length))*dx)), y+int(math.Round((rad-float64(length))*dy)), 1, c)
		}
	}
}
