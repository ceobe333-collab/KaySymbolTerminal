package main

import (
	"image"
	"testing"
	"time"
)

func TestDaylightPosesAndDock(t *testing.T) {
	d, err := loadDayCompanion()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []float64{1, 1.25, 1.5, 2} {
		w, h := int(150*s), int(187*s)
		for i := range dayCount {
			bounds := image.Rectangle{}
			d.render(singlePose(i), s, w, h, func(x, y int, b, g, r, a uint8) {
				if max(b, g, r) > a {
					t.Fatal("invalid premultiplied pixel")
				}
				if a > 90 {
					bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
				}
			})
			if bounds.Dx() < int(55*s) || bounds.Dy() < int(121*s) || bounds.Min.Y < 1 || bounds.Max.Y > int(163*s) || bounds.Min.X < 1 || bounds.Max.X >= w {
				t.Errorf("pose %d at %.2f outside safe area %v", i, s, bounds)
			}
		}
		for _, side := range []int{int(leftSide), int(rightSide)} {
			for _, peek := range []float64{0, 1} {
				frame := dockFrame{park: 1, peek: peek, side: leftSide}
				if side == int(rightSide) {
					frame.side = rightSide
				}
				n := 0
				renderEdge(d.edge, frame, s, w, h, func(x, y int, b, g, r, a uint8) {
					if a > 127 {
						n++
					}
				})
				if n < 120 {
					t.Fatalf("missing day dock at %d, %.1f", side, peek)
				}
			}
		}
	}
}
func TestDaylightActions(t *testing.T) {
	start := time.Unix(100, 0)
	var c companionState
	in := companionInput{day: true, idle: true}
	at := func(ms int, p companionPose) motionFrame {
		f := c.frame(start.Add(time.Duration(ms)*time.Millisecond), start, in)
		if f.weights[p] != 1 || c.action == actionSnack {
			t.Fatalf("%dms expected %d, got %v", ms, p, f.weights)
		}
		return f
	}
	at(0, dayRest)
	at(1400, dayBlink)
	at(8000, dayStretch)
	at(19000, dayCamera)
	if at(20210, daySnap).flash <= 0 || at(21000, daySmile).stars <= 0 {
		t.Fatal("missing shutter or smile")
	}
	at(25000, dayRest)
	in.idle = false
	in.hovered = true
	at(26000, dayBrim)
	at(26800, dayWave)
	in.pressed = true
	at(27000, dayWave)
	in.dragging = true
	at(27100, dayHop)
	in = companionInput{day: true, working: true}
	at(27500, dayHop)
	at(28000, dayCamera)
	c.respond(companionCopied, start.Add(29*time.Second))
	if f := at(29200, daySnap); f.flash == 0 || f.bubble == 0 || f.reaction != companionCopied {
		t.Fatal("copy response lost")
	}
	in.still = true
	if f := at(29201, daySmile); f.flash != 0 || f.bubble != 1 || f.tilt != 0 || f.lift != 0 {
		t.Fatal("reduce motion did not suppress flash")
	}
}
