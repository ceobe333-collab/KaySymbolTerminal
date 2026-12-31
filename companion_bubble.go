package main

import "math"

func renderCompanionBubble(frame motionFrame, scale float64, width, height int,
	over func(x, y int, b, g, r, a uint8)) {
	if frame.reaction == 0 || frame.bubble <= .005 {
		return
	}
	const centerX, centerY = 120, 18
	size := .86 + frame.bubble*.14
	top := centerY - frame.bubbleRise
	for y := max(0, int((top-15)*scale)); y < min(height, int((top+20)*scale)); y++ {
		v := ((float64(y)+.5)/scale-top)/size + 11
		for x := max(0, int((centerX-19)*scale)); x < min(width, int((centerX+19)*scale)); x++ {
			u := ((float64(x)+.5)/scale-centerX)/size + 16
			body := roundBoxDistance(u, v, 16, 11, 15.5, 10.4, 5.4)
			// A short tail points back toward the companion's head.
			tail := max(17.0-v, v-25.6, math.Abs(u-(12-.52*(v-18)))-.48*(25.6-v))
			distance := min(body, tail)
			alpha := (1 - clampUnit(.5+distance*scale)) * frame.bubble
			if alpha <= 0 {
				continue
			}
			ink := (1 - clampUnit(.5+reactionIconDistance(frame.reaction, u, v)*scale))
			border := clampUnit(.5 + (distance+1.45)*scale)
			color := max(ink, border)
			over(x, y, uint8(alpha*mix(208, 68, color)+.5),
				uint8(alpha*mix(244, 57, color)+.5), uint8(alpha*mix(255, 34, color)+.5), uint8(alpha*255+.5))
		}
	}
}

func reactionIconDistance(reaction companionReaction, x, y float64) float64 {
	switch reaction {
	case companionMemoDone:
		ring := math.Abs(math.Hypot(x-16, y-11)-6.4) - .68
		chk1 := segmentDistance(x, y, 12.6, 11.2, 15.1, 13.7) - .85
		chk2 := segmentDistance(x, y, 15.1, 13.7, 19.6, 8.6) - .85
		return min(ring, chk1, chk2)
	case companionMemoSoon:
		dial := math.Abs(math.Hypot(x-16, y-11)-6.2) - .68
		hand1 := segmentDistance(x, y, 16, 11, 16, 7.2) - .68
		hand2 := segmentDistance(x, y, 16, 11, 18.8, 12.4) - .68
		return min(dial, hand1, hand2)
	case companionMemoDue:
		bar := segmentDistance(x, y, 16, 6.2, 16, 12.0) - 1.05
		dot := math.Hypot(x-16, y-15.0) - 1.15
		return min(bar, dot)
	}
	if reaction == companionCopied {
		back := max(math.Abs(roundBoxDistance(x, y, 18.7, 8.7, 5, 5.7, 1.35))-.7,
			min(18-x, y-6.9))
		front := math.Abs(roundBoxDistance(x, y, 13.6, 12.1, 4.65, 5.65, 1.3)) - .7
		lines := min(segmentDistance(x, y, 11.6, 11.7, 15.5, 11.7), segmentDistance(x, y, 11.6, 14.2, 15.5, 14.2)) - .53
		return min(back, front, lines)
	}
	keycap := math.Abs(roundBoxDistance(x, y, 16, 10.7, 9, 6.1, 1.5)) - .7
	return min(keycap,
		segmentDistance(x, y, 20.0, 8.0, 20.0, 12.0)-.72,
		segmentDistance(x, y, 20.0, 12.0, 12.5, 12.0)-.72,
		segmentDistance(x, y, 12.5, 12.0, 14.7, 9.9)-.72,
		segmentDistance(x, y, 12.5, 12.0, 14.7, 14.1)-.72)
}

func roundBoxDistance(x, y, cx, cy, halfWidth, halfHeight, radius float64) float64 {
	dx, dy := math.Abs(x-cx)-halfWidth+radius, math.Abs(y-cy)-halfHeight+radius
	return math.Hypot(max(0, dx), max(0, dy)) + min(0, max(dx, dy)) - radius
}

func segmentDistance(x, y, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := clampUnit(((x-ax)*dx + (y-ay)*dy) / (dx*dx + dy*dy))
	return math.Hypot(x-ax-t*dx, y-ay-t*dy)
}

func clampUnit(value float64) float64 { return max(0, min(1, value)) }
