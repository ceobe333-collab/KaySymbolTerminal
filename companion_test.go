package main

import (
	"bytes"
	"image"
	"math"
	"testing"
	"time"
)

func TestIdleEarFlickStaysAboveFace(t *testing.T) {
	start := time.Unix(20, 0)
	var c companionState
	idle := companionInput{idle: true}
	c.frame(start, start, idle)
	first := c.frame(start.Add(1830*time.Millisecond), start, idle)
	if first.leftEar > -.16 || math.Abs(first.rightEar) > .01 {
		t.Fatal("left ear should lead the first flick")
	}
	rebound := c.frame(start.Add(1905*time.Millisecond), start, idle)
	if rebound.leftEar <= 0 || rebound.rightEar < .10 {
		t.Fatal("left ear should rebound as the right ear follows")
	}
	second := c.frame(start.Add(7430*time.Millisecond), start, idle)
	if second.rightEar < .16 || math.Abs(second.leftEar) > .01 {
		t.Fatal("right ear should lead the next flick")
	}
	idle.still = true
	if still := c.frame(start.Add(7440*time.Millisecond), start, idle); still.leftEar != 0 || still.rightEar != 0 {
		t.Fatal("reduced motion should freeze the ears")
	}

	poses, err := loadCompanionPoses()
	if err != nil {
		t.Fatal(err)
	}
	var renderer companionRenderer
	render := func(f motionFrame) *image.RGBA {
		out := image.NewRGBA(image.Rect(0, 0, 150, 187))
		renderer.draw(poses, f, 1, 150, 187, func(x, y int, b, g, r, a uint8) {
			i := out.PixOffset(x, y)
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = r, g, b, a
		})
		return out
	}
	active := render(first)
	first.leftEar, first.rightEar = 0, 0
	resting := render(first)
	split := active.PixOffset(0, 51)
	if bytes.Equal(active.Pix[:split], resting.Pix[:split]) || !bytes.Equal(active.Pix[split:], resting.Pix[split:]) {
		t.Fatal("ear bends should move the tips while keeping the face and body pixels fixed")
	}
}

func TestIdleSnackFollowsThreeOrFourNineSecondBlinks(t *testing.T) {
	start := time.Unix(20, 0)
	for _, goal := range []int{3, 4} {
		c := companionState{idle: idleCycle{goal: goal}}
		idle := companionInput{idle: true}
		let := func(ms int) motionFrame { return c.frame(start.Add(time.Duration(ms)*time.Millisecond), start, idle) }
		let(0)
		for n := range goal {
			ms := 1000 + n*9000
			let(ms)
			if f := let(ms + 72); c.idle.blinks != n+1 || f.weights[poseBlink] < .99 || c.action != actionIdle {
				t.Fatalf("goal %d, blink %d: missed scheduled blink", goal, n+1)
			}
		}
		ms := 24000
		if goal == 4 {
			ms = 29000
		}
		let(ms - 1)
		if c.action != actionIdle {
			t.Fatal("snack began before the group of blinks settled")
		}
		let(ms)
		if c.action != actionSnack {
			t.Fatal("snack failed to start")
		}
		for _, stage := range []struct {
			age  int
			pose companionPose
		}{{340, poseSnackTake}, {880, poseSnackHold}, {1350, poseSnackOpen}, {2080, poseSnackNibble},
			{2630, poseSnackNibbleOpen}, {2810, poseSnackTwo}, {3065, poseSnackTwoOpen}, {3290, poseSnackHalf},
			{3680, poseSnackHalfOpen}, {4060, poseSnackEmpty}, {4760, poseSnackHappy}} {
			if f := let(ms + stage.age); f.weights[stage.pose] < .9 {
				t.Fatalf("missing snack phase at age %dms", stage.age)
			}
		}
		let(ms + int(snackDuration.Milliseconds()))
		if c.action != actionIdle || c.idle.blinks != 0 {
			t.Fatal("snack must return to a fresh blink cycle")
		}
	}
}

func TestHoverAndShortClickShowTheirPoses(t *testing.T) {
	start := time.Unix(20, 0)
	var c companionState
	c.frame(start, start, companionInput{idle: true})
	c.frame(start.Add(time.Millisecond), start, companionInput{hovered: true})
	f := c.frame(start.Add(325*time.Millisecond), start, companionInput{hovered: true})
	if f.weights[poseExpect] < .99 || c.idle.blinks != 0 {
		t.Fatal("hover should bow and interrupt idle")
	}
	c.press(start.Add(350 * time.Millisecond))
	c.frame(start.Add(355*time.Millisecond), start, companionInput{working: true})
	f = c.frame(start.Add(550*time.Millisecond), start, companionInput{working: true})
	if f.weights[poseFist] < .99 {
		t.Fatal("a click shorter than one frame should still show the fist")
	}
}

func TestSuspensionAndLandingFollowTheCurrentSwing(t *testing.T) {
	start := time.Unix(20, 0)
	var c companionState
	let := func(ms int, down bool) motionFrame {
		return c.frame(start.Add(time.Duration(ms)*time.Millisecond), start, companionInput{dragging: down})
	}
	let(0, true)
	for ms := 16; ms <= 352; ms += 16 {
		c.drag(14, 0, start.Add(time.Duration(ms)*time.Millisecond))
		let(ms, true)
	}
	hanging := c.visual
	if hanging.lift < 10 || hanging.tilt >= -.07 || hanging.weights[poseHang]+hanging.weights[poseHangSwing] < .99 {
		t.Fatal("expected feet off the ground and body trailing the drag")
	}
	first := let(360, false)
	if first.lift != hanging.lift || first.tilt != hanging.tilt || first.weights != hanging.weights {
		t.Fatal("release must begin from the visible suspended pose")
	}
	if landing := let(558, false); landing.weights[poseLand] < .97 || landing.lift > 1 {
		t.Fatal("landing must reach the ground and bend at the knees")
	}
	let(808, false)
	if settled := let(850, false); settled.lift != 0 || settled.weights[poseIdle] != 1 {
		t.Fatal("landing must settle back to idle")
	}
}

func TestTerminalTapAndLatestResultBubble(t *testing.T) {
	start := time.Unix(20, 0)
	var c companionState
	in := companionInput{working: true}
	let := func(ms int) motionFrame { return c.frame(start.Add(time.Duration(ms)*time.Millisecond), start, in) }
	first, later := let(0), let(140)
	if first.fingerX == later.fingerX || later.weights[poseTerminal] != 1 {
		t.Fatal("ready finger should move without tapping")
	}
	c.respond(companionCopied, start.Add(150*time.Millisecond))
	if tap := let(269); tap.weights[poseTerminalTap] < .98 || tap.reaction != companionCopied {
		t.Fatal("copy must play a terminal tap")
	}
	if smile := let(460); smile.weights[poseTerminalSmile] < .98 || smile.bubble < .99 {
		t.Fatal("copy feedback should show a smile and the bubble")
	}
	c.respond(companionInserted, start.Add(480*time.Millisecond))
	if latest := let(620); latest.reaction != companionInserted || latest.bubble < .99 {
		t.Fatal("the bubble should reflect the latest acknowledged result")
	}
	if end := let(1620); end.bubble != 0 || end.weights[poseTerminal] != 1 {
		t.Fatal("terminal feedback should finish without losing the ready pose")
	}
	in.still = true
	c.respond(companionCopied, start.Add(1700*time.Millisecond))
	if reduced := let(1710); reduced.weights[poseTerminalSmile] != 1 || reduced.bubble != 1 || reduced.fingerY != 0 {
		t.Fatal("reduced motion must show a static result")
	}
}

func TestInteractionAtlasHasAlignedAndVisibleSprites(t *testing.T) {
	poses, err := loadCompanionPoses()
	if err != nil {
		t.Fatal(err)
	}
	for i, pose := range poses {
		var silhouette image.Rectangle
		for y := range poseHeight {
			for x := range poseWidth {
				if pose.Pix[pose.PixOffset(x, y)+3] >= 40 {
					silhouette = silhouette.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if math.Abs(float64(silhouette.Max.Y-poseFloor)) > 2 || silhouette.Min.X < 8 ||
			silhouette.Max.X > poseWidth-8 || silhouette.Min.Y < 5 || silhouette.Dy() < 345 {
			t.Errorf("pose %d has incorrect bounds: %v", i, silhouette)
		}
	}
}

func TestSnackPuffsOneCheekAndEndsWithStars(t *testing.T) {
	at := func(age float64) motionFrame {
		f := singlePose(poseIdle)
		animateSnack(&f, age)
		return f
	}
	first, later := at(1.85), at(1.97)
	if first.cheek < 2 || first.cheek == later.cheek || first.jaw == later.jaw || first.stars != 0 {
		t.Fatal("first bite must have a visible chewing rhythm")
	}
	if f := at(4.08); f.cheek < 2 || f.biteLift != 0 || f.weights[poseSnackEmpty] != 1 {
		t.Fatal("last half must be gone before the second chew")
	}
	if star := at(4.93); star.stars < .9 || star.weights[poseSnackHappy] != 1 || star.headTilt < .07 {
		t.Fatal("stars must follow the hands moving to the cheeks")
	}
	if end := at(5.91); end.stars != 0 || end.weights[poseIdle] != 1 {
		t.Fatal("snack should finish settled in the original idle pose")
	}
}

func TestSnackSmileStaysClosedUntilHandsAreDown(t *testing.T) {
	for ms := 4600; ms < 5910; ms += 5 {
		f := singlePose(poseIdle)
		age := float64(ms) / 1000
		animateSnack(&f, age)
		if age < eyesOpenAt && f.weights[poseIdle] != 0 {
			t.Fatalf("the idle eyes appeared before the hands were down at %.3f seconds", age)
		}
		if age < handsDownAt && f.weights[poseSnackHappy] != 1 {
			t.Fatalf("the happy face changed during the hold at %.3f seconds", age)
		}
		closedWeight := f.weights[poseSnackHappy] + f.weights[poseBlink]
		if (age < eyesOpenAt && math.Abs(closedWeight-1) > 1e-9) || f.tilt != 0 {
			t.Fatalf("the finish changed eyes or rotated the body at %.3f seconds", age)
		}
	}
}
