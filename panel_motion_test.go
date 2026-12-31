package main

import (
	"math"
	"testing"
	"time"
)

func TestPointerTiltFixesLensAndMatchesHitTesting(t *testing.T) {
	now := time.Unix(500, 0)
	var m pickerMotion
	m.followPointer(now, 0, 0, false)
	if got := m.pointerTilt(now); got != (panelTilt{}) {
		t.Fatalf("tilt must start from the last frame: %+v", got)
	}
	edge := now.Add(pointerDuration)
	tilt := m.pointerTilt(edge)
	x, y := tilt.project(lensX, lensY)
	if x != lensX || y != lensY {
		t.Fatalf("the center moved to (%v, %v)", x, y)
	}
	leftX, _ := tilt.project(35, lensY)
	rightX, _ := tilt.project(865, lensY)
	if leftX >= 35 || rightX >= 865 || math.Abs(leftX-35)+math.Abs(rightX-865) < 4 {
		t.Fatalf("the left side should approach and the right side should recede: %v, %v", leftX, rightX)
	}
	const scale = 1.25
	b := gridItem(0, 0)
	x, y = tilt.project(float64(b.x+b.w/2), float64(b.y+b.h/2))
	lx, ly := tilt.logical(int(x*scale), int(y*scale), scale)
	if hit := m.tileAt(lx, ly, perPage, edge, false); hit != 0 {
		t.Fatalf("the projected tile hit %d at %.0f%% DPI", hit, scale*100)
	}
	m.followPointer(edge, panelWidth-1, panelHeight-1, false)
	m.holdPointer(tilt)
	if got := m.pointerTilt(edge.Add(pointerDuration)); got != tilt {
		t.Fatalf("the panel moved during a press: %+v", got)
	}
	m.followPointer(edge.Add(pointerDuration), -1, -1, false)
	if got := m.pointerTilt(edge.Add(2 * pointerDuration)); got != (panelTilt{}) {
		t.Fatalf("the panel did not settle flat after exit: %+v", got)
	}
}

func TestRaisedTileKeepsItsHitAreaAndQuickInputsFlashIndependently(t *testing.T) {
	now := time.Unix(600, 0)
	var m pickerMotion
	m.begin(now.Add(-openDuration))
	m.hoverTile(now, 0)
	at := now.Add(tileHoverDuration)
	b, _ := m.tile(0, at)

	x := b.x + b.w/2
	for _, y := range []int{b.y - 2, b.y + b.h - 1} {
		if hit := m.tileAt(x, y, perPage, at, false); hit != 0 {
			t.Fatalf("hover should cover the raised face and the resting bounds, got %d at y=%d", hit, y)
		}
	}
	if hit := m.tileAt(x, b.y-2, perPage, at, true); hit >= 0 {
		t.Fatalf("with reduced motion the card has no raised hit area, got %d", hit)
	}

	m.flashTile(at, 0)
	m.visibleTileFeedback(at, 0)
	later := at.Add(35 * time.Millisecond)
	m.hoverTile(later, 1)
	m.flashTile(later, 1)
	m.flashTile(later.Add(time.Millisecond), 1)
	m.visibleTileFeedback(later.Add(time.Millisecond), 1)
	if !m.tilesAnimating(at.Add(tileFlashDuration), false) || !m.feedback[0].inputAt.IsZero() ||
		m.feedback[1].inputAt != later.Add(time.Millisecond) {
		t.Fatal("quick inputs should keep separate flashes and restart the flash for a repeated tile")
	}
	if m.tilesAnimating(later.Add(tileFlashDuration+time.Millisecond), false) {
		t.Fatal("tile feedback should stop after the last input flash")
	}
}

func TestReducedMotionTracksPointerAndDelaysFlashUntilPaint(t *testing.T) {
	now := time.Unix(700, 0)
	var m pickerMotion
	m.begin(now)
	m.followPointer(now, 0, 0, true)
	if got := m.pointerTilt(now); got.x <= 0 || got.y <= 0 {
		t.Fatalf("reduced motion must track without easing: %+v", got)
	}
	m.hoverTile(now, 0)
	m.flashTile(now, 0)
	paint := now.Add(400 * time.Millisecond)
	if !m.tilesAnimating(paint, true) {
		t.Fatal("feedback expired before the first paint")
	}
	feedback := m.visibleTileFeedback(paint, 0)
	if feedback.inputAt != paint || !feedback.suppressTint || feedback.awaitingPaint {
		t.Fatal("the visible flash must start at paint and return to white")
	}
	m.hoverTile(paint, -1)
	m.hoverTile(paint, 0)
	if m.feedback[0].suppressTint {
		t.Fatal("hover tint must return on a new hover")
	}
}

func TestModeAndEditorLayout(t *testing.T) {
	now := time.Unix(700, 0)
	var m pickerMotion
	m.begin(now)
	for _, mechanical := range []bool{false, true} {
		m.mechanical = mechanical
		if m.editorOffsets(now) != [2]int{12, 12} || m.editorOffsets(now.Add(openDuration)) != [2]int{} || m.settled().editorOffsets(now) != [2]int{} {
			t.Fatal("editor animation failed to settle")
		}
		for _, scale := range []float64{1, 1.25, 1.5, 1.75, 2} {
			for _, pos := range [][2]float64{{0, 0}, {899, 5}, {899, 546}, {450, 270}, {10, 549}} {
				m.followPointer(now, pos[0], pos[1], true)
				tilt := m.pointerTilt(now)
				for _, b := range []box{symbolTab, convertTab, standbyKey, settingsKey, closeKey, sourceKey(0), sourceKey(1), sourceKey(2), sourceKey(3), exchangeKey, highlightKey, copyTextKey, inputEditor, outputEditor, clearTextKey, pasteTextKey} {
					x, y := tilt.project(float64(b.x+b.w/2), float64(b.y+b.h/2))
					u, v := tilt.logical(int(x*scale), int(y*scale), scale)
					if !b.inside(u, v) {
						t.Fatalf("scale %.2f on %+v: %d,%d", scale, b, u, v)
					}
				}
			}
		}
	}
}
