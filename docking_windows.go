package main

import "time"

func (a *application) updateDock(now time.Time, cursor point, bounds winRect, hit bool) {
	dock := &a.dock
	if dock.parked() {
		if a.edgeDrawn.park < 1 {
			return
		}
		// A small hover corridor keeps the peek open while its artwork slides
		// away from the original ear. Transparent pixels remain click-through.
		if !hit && dock.head.to == 1 && bounds.contains(cursor) {
			scale := max(a.buddyDPI, 96)
			along := cursor.X - bounds.Left
			if dock.side == rightSide {
				along = bounds.Right - 1 - cursor.X
			}
			vertical := int(cursor.Y - bounds.Top)
			hit = int(along) < 57*scale/96 && vertical >= 7*scale/96 && vertical < 129*scale/96
		}
		dock.updatePeek(now, hit || a.pressed)
		return
	}
	if !hit {
		dock.holdIdle = false
	}
	if !a.prefs.EdgeHide || dock.blocked || a.opened || a.pending != nil || a.pressed || a.dragging || hit {
		dock.wait(now, noSide)
		return
	}
	area := workArea(windowMonitor(a.buddy))
	side := nearbySide(int(bounds.Left), int(bounds.Right), int(area.Left), int(area.Right), edgeDistance*max(a.buddyDPI, 96)/96)
	if !dock.wait(now, side) {
		return
	}
	width, height := a.buddyPixels()
	x := int(area.Left)
	if side == rightSide {
		x = int(area.Right) - width
	}
	y := clamp(int(bounds.Top), int(area.Top), int(area.Bottom)-height)
	dock.park(now, side)
	a.inside = false
	call(setWindowPos, a.buddy, a.zOrder(), signed(x), signed(y), uintptr(width), uintptr(height), swpNoActivate)
	a.enforceTopmost(false)
	a.prefs.Positioned, a.prefs.X, a.prefs.Y = true, x, y
	a.prefs.save()
}

func (a *application) toggleEdgeHide() {
	a.prefs.EdgeHide = !a.prefs.EdgeHide
	a.dock.blocked = false
	if !a.prefs.EdgeHide {
		a.dock.reveal(time.Now(), true)
	}
	a.prefs.save()
}
