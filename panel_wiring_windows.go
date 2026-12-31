package main

import (
	"math"
	"time"
)

var (
	cardBacking = rgb(53, 60, 66)
	cardGasket  = rgb(93, 105, 108)
	wireSilver  = rgb(135, 153, 159)
)

func (d *drawing) paintStackedCard(b arcCard, face, edge color, amount, active float64) {
	if dayMode {
		// Rhine Lab Frosted Acrylic Archive Slab / Carbon Monolith Selected Card
		sh := b
		sh.y += 3
		d.arcShape(sh, tint(base, rgb(214, 213, 207), 0.85*amount))
		cardEdge := tint(line, rgb(120, 125, 130), 0.72*amount)
		if active > 0.12 {
			cardEdge = tint(cardEdge, ink, active)
		}
		d.arcShape(b, cardEdge)
		inner := insetCard(b, 1)
		d.arcShape(inner, tint(base, face, amount))
		upper, lower := inner.y+1, inner.y+inner.h-2
		xTop := inner.leftAt(2)
		if active <= 0.45 {
			// Top frosted specular hairline & micro corner pin on acrylic slab
			d.segment(xTop+4, upper, xTop+inner.w-4, upper, tint(base, faceplate, amount))
			d.fill(box{xTop + 5, upper + 3, 2, 2}, tint(base, rgb(168, 172, 168), amount))
		} else {
			// Surgical Rhine Orange focal bar & Acid Lime pip on Carbon Monolith active slab
			xBot := inner.leftAt(inner.h - 3)
			d.fill(box{xBot + 6, lower - 2, max(8, inner.w-14), 3}, tint(face, amber, active))
			d.fill(box{xTop + 6, upper + 3, 4, 4}, tint(face, rhineLimeBright, active))
		}
		return
	}
	back := b
	back.y += 4
	d.arcShape(back, tint(base, matteDark, amount))
	back.y -= 2
	d.arcShape(back, tint(line, cardBacking, amount))
	d.arcShape(b, tint(line, edge, amount))

	rim := insetCard(b, 1)
	d.arcShape(rim, tint(base, cardGasket, amount))
	front := insetCard(b, 3)
	d.arcShape(front, tint(base, face, amount))

	upper, lower := front.y+1, front.y+front.h-2
	x := front.leftAt(2)
	d.segment(x+5, upper, x+front.w-5, upper, tint(base, tint(face, faceplate, .65), amount))
	x = front.leftAt(front.h - 3)
	d.segment(x+5, lower, x+front.w-5, lower, tint(base, tint(face, cardGasket, .52), amount))
	if active > .12 {
		d.segment(x+7, lower, x+front.w-7, lower, tint(face, amber, active))
		d.segment(x+11, lower-1, x+front.w-11, lower-1, tint(face, hotAmber, active*.72))
	}
}

func insetCard(b arcCard, edge int) arcCard {
	b.x, b.y, b.w = b.x+edge, b.y+edge, b.w-2*edge
	b.lean = int(math.Round(float64(b.lean) * float64(b.h-2*edge) / float64(b.h)))
	b.h -= 2 * edge
	return b
}

func (d *drawing) paintCardContact(b arcCard, side int, amount, active float64) {
	x, y := b.x+b.w/2, b.y+b.h-5
	if side < 0 {
		x, y = b.x+b.w-7, b.y+b.h/2
	}
	if dayMode {
		col := tint(base, tint(brightLine, amber, active), amount)
		d.fill(box{x - 2, y - 2, 4, 4}, col)
		return
	}
	d.fill(box{x - 4, y - 2, 8, 4}, tint(base, cardBacking, amount))
	d.fill(box{x - 2, y - 1, 4, 2}, tint(base, tint(wireSilver, hotAmber, active), amount))
}

func (a *application) paintCategoryWiring(m pickerMotion, now time.Time, focus float64) {
	d := a.draw
	level := m.projection(now).sockets
	for index := range a.railCount() {
		b, arrival := m.railItem(index, now)
		y := b.y + b.h/2
		amount := min(level, arrival, viewportSignal(y, categoryFrame))
		activity := max(0, 1-math.Abs(float64(index)-focus))
		d.paintLensLead(b, -1, amount, activity, m.linkProgress(now))
	}
}

func (a *application) paintCandidateWiring(m pickerMotion, now time.Time, first, last int) {
	d := a.draw
	level, flow := m.projection(now).sockets, m.linkProgress(now)
	current := a.selected
	if m.hoveredTile >= 0 {
		current = m.hoveredTile
	}
	clip := d.pushClip(box{lensX, gridFrame.y, panelWidth - lensX, gridFrame.h + 5})
	defer d.popClip(clip)
	for start := first; start < last; start += columns {
		card, arrival := m.tile(start, now)
		center := card.y + card.h/2
		amount := min(level, arrival, viewportSignal(center, gridFrame))
		if amount < .06 {
			continue
		}
		end := min(last, start+columns)
		active := 0.0
		if current >= start && current < end {
			active = 1
		}
		d.paintLensLead(card, 1, amount, active, flow)

		y := card.y + card.h + 5
		neck := card.leftAt(card.h) - 6
		tail, _ := m.tile(end-1, now)
		endX := tail.leftAt(tail.h) + tail.w/2
		stroke := tint(base, tint(wireSilver, probeGlow, .66*active), .71*amount)
		d.strokePath([]point{{int32(card.x - 2), int32(center)}, {int32(neck), int32(y - 6)},
			{int32(neck + 6), int32(y)}, {int32(endX), int32(y)}}, stroke)
		for index := start; index < end; index++ {
			tile, opacity := m.tile(index, now)
			x := tile.x + tile.w/2
			contact := tint(base, wireSilver, .63*min(amount, opacity))
			if index == current {
				contact = tint(base, probeGlow, min(amount, opacity))
			}
			d.strokePath([]point{{int32(x), int32(y)}, {int32(x), int32(tile.y + tile.h - 4)}}, contact)
			d.fill(box{x - 1, y - 1, 3, 2}, contact)
		}
	}
}

func viewportSignal(y int, viewport box) float64 {
	distance := min(y-viewport.y, viewport.y+viewport.h-1-y)
	return min(1, max(0, float64(distance)/21))
}

func (d *drawing) paintLensLead(card arcCard, side int, amount, active, progress float64) {
	if amount < .06 {
		return
	}
	y := card.y + card.h/2
	edge := card.x
	if side < 0 {
		edge += card.w
	}
	portY := y - (y-lensY)/18
	port := rimPortX(portY, side)
	span := (edge - port) * side
	if span < 6 {
		return
	}
	left := port + side*min(8, span/4)
	right := edge - side*min(9, span/4)
	if dayMode {
		// Clean 1px Swiss architectural leader hairline + crisp square ■ terminal anchor
		lineCol := tint(base, tint(rgb(154, 158, 162), ink, active), amount)
		d.strokePath([]point{{int32(port), int32(portY)}, {int32(left), int32(portY)},
			{int32(right), int32(y)}, {int32(edge), int32(y)}}, lineCol)
		pinCol := tint(base, tint(brightLine, amber, active), amount)
		d.fill(box{port - 2, portY - 2, 4, 4}, pinCol)
		if active > .5 && progress > .06 && progress < .98 {
			x := int(mix(float64(port), float64(edge), progress))
			py := int(mix(float64(portY), float64(y), progress))
			d.fill(box{x - 2, py - 2, 4, 4}, tint(base, amber, amount))
		}
		return
	}
	value := tint(wireSilver, probeGlow, active)
	for offset := -2; offset <= 2; offset += 2 {
		strength := .69
		if offset == 0 {
			strength = .91
		}
		stroke := tint(base, value, strength*amount)
		d.strokePath([]point{{int32(port), int32(portY + offset)}, {int32(left), int32(portY + offset)},
			{int32(right), int32(y + offset)}, {int32(edge), int32(y + offset)}}, stroke)
	}
	d.fill(box{port - 2, portY - 2, 4, 5}, tint(base, value, amount))
	if active > .5 && progress > .06 && progress < .98 {
		x := int(mix(float64(port), float64(edge), progress))
		y := int(mix(float64(portY), float64(y), progress))
		d.fill(box{x - 2, y - 1, 4, 2}, tint(base, hotAmber, amount))
	}
}
