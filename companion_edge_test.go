package main

import (
	"image"
	"math"
	"testing"
	"time"
)

func TestDockingWaitsNearAnEdgeAndCanBeRevealed(t *testing.T) {
	start := time.Unix(65, 0)
	if edge := nearbySide(-1915, -1765, -1920, 0, 24); edge != leftSide {
		t.Fatal("left docking failed on a monitor with negative coordinates")
	}
	if edge := nearbySide(1055, 1205, 40, 1216, 24); edge != rightSide {
		t.Fatal("right docking failed with reserved work area")
	}
	if edge := nearbySide(511, 661, 0, 1216, 24); edge != noSide {
		t.Fatal("interior position should not park")
	}
	var dock companionDock
	if dock.wait(start, leftSide) || dock.wait(start.Add(dockDelay), rightSide) {
		t.Fatal("changing edges must restart the delay")
	}
	if !dock.wait(start.Add(2*dockDelay), rightSide) {
		t.Fatal("edge dwell failed")
	}
	at := start.Add(2 * dockDelay)
	dock.park(at, rightSide)
	dock.updatePeek(at.Add(time.Second), true)
	peek := dock.frame(at.Add(1300*time.Millisecond), false)
	if peek.park != 1 || peek.peek != 1 || !dock.parked() {
		t.Fatal("hover should stop at a partial peek")
	}
	dock.updatePeek(at.Add(2*time.Second), false)
	dock.updatePeek(at.Add(2*time.Second+peekDelay), false)
	if ear := dock.frame(at.Add(3*time.Second), false); ear.park != 1 || ear.peek != 0 {
		t.Fatal("leaving a peek should return to the ear")
	}
	dock.reveal(at.Add(4*time.Second), false)
	if dock.parked() || !dock.blocked || !dock.holdIdle {
		t.Fatal("click should show the whole companion and prevent immediate redocking")
	}
	dock.reveal(at.Add(5*time.Second), true)
	if dock.blocked || dock.holdIdle || dock.frame(at.Add(6*time.Second), false).park != 0 {
		t.Fatal("moving should show the body and allow docking again")
	}
}

func TestDockArtOnlyOccupiesTheEdgeStrip(t *testing.T) {
	art, err := loadEdgeArt()
	if err != nil {
		t.Fatal(err)
	}
	for _, scale := range []float64{1, 1.25, 2} {
		px := func(value int) int { return int(math.Round(float64(value) * scale)) }
		width, height := px(150), px(187)
		for _, side := range []screenSide{leftSide, rightSide} {
			measure := func(peek float64) image.Rectangle {
				var bounds image.Rectangle
				renderEdge(art, dockFrame{side: side, park: 1, peek: peek}, scale, width, height, func(x, y int, b, g, r, a uint8) {
					if a >= 85 {
						bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
					}
				})
				return bounds
			}
			ear, face := measure(0), measure(1)
			if ear.Dx() < px(17) || ear.Dx() > px(25) || ear.Dy() < px(36) || ear.Max.Y > px(62) ||
				face.Dx() < px(37) || face.Dx() > px(66) || face.Max.Y < px(100) || face.Max.Y > px(129) {
				t.Errorf("side %v, scale %.2f: expected one ear and a cropped head with glove, got %v and %v", side, scale, ear, face)
			}
			if side == leftSide && (ear.Min.X != 0 || face.Min.X != 0) ||
				side == rightSide && (ear.Max.X != width || face.Max.X != width) {
				t.Errorf("side %v, scale %.2f: ear and face should both be attached to the screen edge", side, scale)
			}
		}
	}
}

func TestDockFlickStaysAttachedDuringTheSlide(t *testing.T) {
	start := time.Unix(65, 0)
	art, err := loadEdgeArt()
	if err != nil {
		t.Fatal(err)
	}
	for _, side := range []screenSide{leftSide, rightSide} {
		var d companionDock
		d.park(start, side)
		first := d.frame(start.Add(1332*time.Millisecond), false)
		rebound := d.frame(start.Add(1405*time.Millisecond), false)
		second := d.frame(start.Add(1567*time.Millisecond), false)
		if first.ear < .15 || rebound.ear >= 0 || second.ear < .09 {
			t.Fatal("expected two diminishing flicks with a rebound between them")
		}
		if still := d.frame(start.Add(1332*time.Millisecond), true); still.ear != 0 || still.park != 1 {
			t.Fatal("reduced motion should keep parked art static")
		}
		for _, scale := range []float64{1, 1.25, 2} {
			width, height := int(150*scale), int(187*scale)
			edge := 0
			if side == rightSide {
				edge = width - 1
			}
			for _, frame := range []dockFrame{first, rebound, second} {
				var bounds image.Rectangle
				rootPixels := 0
				renderEdge(art, frame, scale, width, height, func(x, y int, b, g, r, a uint8) {
					if a >= 85 {
						bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
						if x == edge && y > int(31*scale) {
							rootPixels++
						}
					}
				})
				if rootPixels < int(6*scale) || bounds.Dx() < int(14*scale) || bounds.Dx() > int(30*scale) || bounds.Dy() < int(32*scale) {
					t.Errorf("side %v, scale %.2f, angle %.3f: ear lost its silhouette or root: %v (%d edge pixels)", side, scale, frame.ear, bounds, rootPixels)
				}
			}
		}
		peak := start.Add(1332 * time.Millisecond)
		d.showForPanel(peak)
		if opening := d.frame(peak, false); opening.ear != first.ear || opening.park != first.park {
			t.Fatal("revealing during a flick should start from the displayed frame")
		}
	}
}

func TestShortcutShowsWholeCompanionUntilPickerCloses(t *testing.T) {
	start := time.Unix(65, 0)
	for _, side := range []screenSide{leftSide, rightSide} {
		var d companionDock
		d.park(start, side)
		d.showForPanel(start.Add(time.Second))
		if d.parked() || d.frame(start.Add(2*time.Second), false).park != 0 || !d.returnAfterPanel {
			t.Fatal("shortcut must temporarily reveal the full companion")
		}
		d.closePanel(start.Add(10 * time.Second))
		if !d.parked() || d.side != side || d.returnAfterPanel {
			t.Fatal("closing must restore the same dock when no drag occurred")
		}
		d.showForPanel(start.Add(11 * time.Second))
		d.reveal(start.Add(12*time.Second), true)
		d.closePanel(start.Add(13 * time.Second))
		if d.parked() || d.returnAfterPanel {
			t.Fatal("dragging during the session must cancel the automatic return")
		}
	}
}

func TestShortcutCloseReversesAnUnfinishedSlide(t *testing.T) {
	start := time.Unix(65, 0)
	var d companionDock
	d.park(start, rightSide)
	d.showForPanel(start.Add(time.Second))
	closeAt := start.Add(1100 * time.Millisecond)
	before := d.frame(closeAt, false)
	d.closePanel(closeAt)
	if after := d.frame(closeAt, false); before.park != after.park {
		t.Fatal("quick close must begin the return from the current body position")
	}
}
