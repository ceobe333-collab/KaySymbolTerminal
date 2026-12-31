package main

import (
	"math"
	"math/rand/v2"
	"time"
)

const (
	poseColumns = 3
	poseWidth   = 336
	poseHeight  = 400
	poseFloor   = 391
)

type companionPose int

// Order follows the interaction atlas from left to right, then top to bottom.
const (
	poseIdle companionPose = iota
	poseBlink
	poseFistReady
	poseExpectStart
	poseExpect
	poseFist
	poseHang
	poseHangSwing
	poseLand
	poseTerminal
	poseTerminalTap
	poseTerminalSmile
	poseSnackTake
	poseSnackHold
	poseSnackOpen
	poseSnackNibble
	poseSnackTwo
	poseSnackHalf
	poseSnackEmpty
	poseSnackHappy
	_ // The atlas still includes the alternate open-eye illustration.
	poseSnackNibbleOpen
	poseSnackTwoOpen
	poseSnackHalfOpen
	poseCount
)

type companionReaction int

const (
	companionInserted companionReaction = iota + 1
	companionCopied
	companionMemoSoon
	companionMemoDue
	companionMemoDone
)

type companionAction int

const (
	actionIdle companionAction = iota
	actionExpect
	actionPress
	actionHang
	actionLand
	actionTerminal
	actionSnack
)

const (
	feedbackDuration = 1080 * time.Millisecond
	pressDuration    = 355 * time.Millisecond
	snackDuration    = 5950 * time.Millisecond
	landingDuration  = 450 * time.Millisecond
)

type companionInput struct {
	day                                              bool
	hovered, pressed, dragging, working, idle, still bool
	look                                             float64
}

type motionFrame struct {
	flash                         float64
	weights                       [poseCount]float64
	fingerX, fingerY, boots, tail float64
	lift, tilt, squash, breath    float64
	headTilt                      float64
	leftEar, rightEar             float64
	reaction                      companionReaction
	bubble, bubbleRise            float64
	tap, biteLift, jaw, cheek     float64
	stars                         float64
}

type idleCycle struct {
	started, nextBlink, blinked, snackAt time.Time
	goal, blinks                         int
}

func (i *idleCycle) advance(now time.Time) float64 {
	if i.started.IsZero() {
		i.started = now
		i.nextBlink = now.Add(time.Second)
		if i.goal == 0 {
			i.goal = 3 + rand.IntN(2)
		}
	}
	if i.blinks < i.goal && !now.Before(i.nextBlink) {
		i.blinked = now
		i.blinks++
		i.nextBlink = now.Add(9 * time.Second)
		if i.blinks == i.goal {
			i.snackAt = i.started.Add(24 * time.Second)
			if afterBlink := i.blinked.Add(time.Second); afterBlink.After(i.snackAt) {
				i.snackAt = afterBlink
			}
		}
	}
	return pulse(now.Sub(i.blinked).Seconds(), 0, .18)
}

type companionState struct {
	idle                          idleCycle
	started, lastFrame, lastDrag  time.Time
	pressedAt                     time.Time
	reacted, feedbackAt, tappedAt time.Time
	reaction                      companionReaction
	tapFrom                       float64
	action                        companionAction
	from, visual                  motionFrame
	velocityX, velocityY          float64
	swing, swingVelocity          float64
	active, rendered, still       bool
	transitioning                 bool
}

func (c *companionState) drag(dx, dy float64, now time.Time) {
	if c.lastDrag.IsZero() || now.Sub(c.lastDrag) > 140*time.Millisecond {
		c.velocityX, c.velocityY = 0, 0
	}
	dt := max(.012, min(.06, now.Sub(c.lastDrag).Seconds()))
	blend := 1 - math.Exp(-dt/.045)
	c.velocityX = mix(c.velocityX, limit(dx/(dt*650)), blend)
	c.velocityY = mix(c.velocityY, limit(dy/(dt*650)), blend)
	c.lastDrag = now
}

func (c *companionState) press(now time.Time) {
	c.pressedAt, c.tappedAt, c.reaction = now, time.Time{}, 0
}

func (c *companionState) respond(reaction companionReaction, now time.Time) {
	if c.reaction == 0 || now.Sub(c.reacted) >= feedbackDuration {
		c.feedbackAt = now
	}
	// Rapid repeated results share a tap already on its way to the screen.
	if c.tappedAt.IsZero() || now.Sub(c.tappedAt) >= 135*time.Millisecond {
		c.tapFrom, c.tappedAt = c.visual.tap, now
	}
	c.reacted, c.reaction = now, reaction
	c.pressedAt = time.Time{}
}

func (c *companionState) frame(now, appStarted time.Time, input companionInput) motionFrame {
	age := now.Sub(c.started)
	blink := 0.0
	reactDuration := feedbackDuration
	if c.reaction == companionMemoDue {
		reactDuration = 2800 * time.Millisecond
	} else if c.reaction == companionMemoSoon || c.reaction == companionMemoDone {
		reactDuration = 2100 * time.Millisecond
	}
	reacting := c.reaction != 0 && now.Sub(c.reacted) < reactDuration
	action := actionIdle
	switch {
	case input.dragging:
		action = actionHang
	case !input.still && !input.pressed && (c.action == actionHang || c.action == actionLand && age < landingDuration):
		action = actionLand
	case reacting:
		action = actionTerminal
	case input.pressed || !c.pressedAt.IsZero() && now.Sub(c.pressedAt) < pressDuration:
		action = actionPress
	case input.working:
		action = actionTerminal
	case input.hovered:
		action = actionExpect
	case input.idle && !input.still && !input.day:
		if c.action == actionSnack && age < snackDuration {
			action = actionSnack
		} else {
			if c.action == actionSnack {
				c.idle = idleCycle{}
			}
			blink = c.idle.advance(now)
			if !c.idle.snackAt.IsZero() && !now.Before(c.idle.snackAt) {
				action = actionSnack
			}
		}
	}
	if !input.idle || input.still || action != actionIdle && action != actionSnack {
		c.idle = idleCycle{}
	}
	if c.started.IsZero() || action != c.action || c.still != input.still {
		c.started, c.action, c.from = now, action, c.visual
		c.transitioning = !c.lastFrame.IsZero() && !c.still && !input.still
		age = 0
		if action == actionHang {
			c.swing, c.swingVelocity = c.visual.tilt, 0
		}
	}

	if input.day {
		return c.dayMotion(now, input, reacting)
	}
	seconds := age.Seconds()
	elapsed := now.Sub(appStarted).Seconds()
	f := singlePose(poseIdle)
	f.breath = 1.5 * math.Sin(elapsed*2.4)
	transition := .155
	switch action {
	case actionIdle:
		f.pose(poseIdle, poseBlink, blink)
		if !c.idle.started.IsZero() {
			f.leftEar, f.rightEar = idleEars(now.Sub(c.idle.started).Seconds())
		}
	case actionExpect:
		f.pose(poseExpectStart, poseExpect, ramp(seconds, .050, .23))
		f.tilt = .018 * limit(input.look)
		f.squash = .010 * pulse(seconds, .11, .45)
	case actionPress:
		f.pose(poseFistReady, poseFist, ramp(seconds, .024, .13))
		f.lift = 2.5 * pulse(seconds, .065, .28)
		f.tilt = -.028 * pulse(seconds, .07, .31)
		transition = .087
	case actionHang:
		c.hang(&f, now, seconds)
		transition = .14
	case actionLand:
		c.land(&f, seconds)
		transition = .15
	case actionTerminal:
		c.terminal(&f, now, seconds, reacting)
	case actionSnack:
		animateSnack(&f, seconds)
		transition = .19
	}

	if input.still {
		pose := poseIdle
		switch action {
		case actionExpect:
			pose = poseExpect
		case actionPress:
			pose = poseFist
		case actionHang:
			pose = poseHang
		case actionTerminal:
			pose = poseTerminal
			if reacting {
				pose = poseTerminalSmile
			}
		}
		f = singlePose(pose)
		if reacting && action == actionTerminal {
			f.reaction, f.bubble = c.reaction, 1
		}
	} else if c.transitioning {
		f = blendMotion(c.from, f, ramp(seconds, 0, transition))
		c.transitioning = seconds < transition
	}
	c.visual, c.lastFrame, c.still = f, now, input.still
	return f
}

func (c *companionState) hang(f *motionFrame, now time.Time, age float64) {
	decay := math.Exp(-max(0, now.Sub(c.lastDrag).Seconds()-.02) / .115)
	vx, vy := c.velocityX*decay, c.velocityY*decay
	target := -.23*vx + .025*math.Sin(age*7.7)
	// A damped swing starts below the head and carries through reversals.
	remaining := min(.08, max(0, now.Sub(c.lastFrame).Seconds()))
	for remaining > 0 {
		dt := min(.008, remaining)
		c.swingVelocity += ((target-c.swing)*170 - 13*c.swingVelocity) * dt
		c.swing += c.swingVelocity * dt
		remaining -= dt
	}
	f.pose(poseHang, poseHangSwing, min(.62, 2.6*math.Abs(c.swing)))
	f.tilt = c.swing
	f.lift = ramp(age, 0, .22) * (12 + 2.7*vy)
	f.boots = c.swing*38 + 2.4*math.Sin(age*9.2-.7)
	f.tail = c.swing*52 + 2*math.Sin(age*7.3-1.4)
	f.squash = -.018 * pulse(age, .035, .22)
}

func (c *companionState) land(f *motionFrame, age float64) {
	if age < .195 {
		f.pose(poseHang, poseLand, ramp(age, .035, .16))
	} else {
		f.pose(poseLand, poseIdle, ramp(age, .195, .245))
	}
	fall := min(1, age/.18)
	f.lift = c.from.lift*(1-fall*fall) + 1.55*pulse(age, .20, .17)
	f.tilt = c.from.tilt * (1 - ramp(age, 0, .26))
	f.squash = .024 * pulse(age, .14, .19)
	f.boots = c.from.boots * (1 - ramp(age, 0, .20))
	f.tail = c.from.tail * (1 - ramp(age, 0, .32))
}

func (c *companionState) terminal(f *motionFrame, now time.Time, age float64, reacting bool) {
	tapAge := now.Sub(c.tappedAt).Seconds()
	var smile float64
	if reacting {
		if tapAge < .10 {
			f.tap = mix(c.tapFrom, 1, ramp(tapAge, 0, .10))
		} else {
			f.tap = 1 - ramp(tapAge, .135, .16)
		}
		sinceOpen := now.Sub(c.feedbackAt).Seconds()
		sinceResult := now.Sub(c.reacted).Seconds()
		holdEnd := .74
		if c.reaction == companionMemoDue {
			holdEnd = 2.45
		} else if c.reaction == companionMemoSoon || c.reaction == companionMemoDone {
			holdEnd = 1.75
		}
		smile = ramp(sinceOpen, .112, .14) * (1 - ramp(sinceResult, holdEnd-.14, .35))
		f.reaction = c.reaction
		f.bubble = ramp(sinceOpen, .10, .15) * (1 - ramp(sinceResult, holdEnd, .29))
		f.bubbleRise = 3.5*ramp(sinceOpen, .10, .24) + 2.5*ramp(sinceResult, holdEnd, .29)
		switch c.reaction {
		case companionMemoDone:
			f.weights = [poseCount]float64{}
			f.weights[poseSnackHappy] = smile
			f.weights[poseTerminalSmile] = 1 - smile
			f.headTilt = .085 * smile
			f.lift = 2.2 * pulse(sinceResult, .05, .45)
			f.stars = pulse(sinceResult, .10, 1.45)
			return
		case companionMemoDue:
			f.weights = [poseCount]float64{}
			bounce := math.Abs(math.Sin(sinceResult * 8.5))
			f.weights[poseFist] = .65 * (1 - ramp(sinceResult, 2.3, .4))
			f.weights[poseTerminalTap] = 1 - f.weights[poseFist]
			f.lift = 4.2 * bounce * (1 - ramp(sinceResult, 2.2, .5))
			f.tilt = .045 * math.Sin(sinceResult*11.0) * (1 - ramp(sinceResult, 2.2, .5))
			return
		case companionMemoSoon:
			f.weights = [poseCount]float64{}
			f.weights[poseExpect] = smile
			f.weights[poseTerminal] = 1 - smile
			f.headTilt = -.05 * smile
			f.leftEar = -.14 * earFlick(math.Mod(sinceResult, .9))
			f.rightEar = .12 * earFlick(math.Mod(sinceResult, .9)-.08)
			return
		}
	}
	f.weights = [poseCount]float64{}
	f.weights[poseTerminal], f.weights[poseTerminalSmile] = (1-f.tap)*(1-smile), (1-f.tap)*smile
	f.weights[poseTerminalTap] = f.tap
	amplitude := 1 - f.tap
	f.fingerX = amplitude * 2.6 * math.Sin(age*5.0)
	f.fingerY = amplitude * (2.1*math.Sin(age*5.0-.9) - 1.3)
	f.squash += .006 * f.tap
}

func singlePose(pose companionPose) motionFrame {
	var f motionFrame
	f.weights[pose] = 1
	return f
}

func (f *motionFrame) pose(before, after companionPose, progress float64) {
	f.weights = [poseCount]float64{}
	f.weights[before] = 1 - progress
	f.weights[after] += progress
}

func blendMotion(a, b motionFrame, t float64) motionFrame {
	if t >= 1 {
		return b
	}
	for i := range b.weights {
		b.weights[i] = mix(a.weights[i], b.weights[i], t)
	}
	b.fingerX, b.fingerY = mix(a.fingerX, b.fingerX, t), mix(a.fingerY, b.fingerY, t)
	b.boots, b.tail = mix(a.boots, b.boots, t), mix(a.tail, b.tail, t)
	b.lift, b.tilt = mix(a.lift, b.lift, t), mix(a.tilt, b.tilt, t)
	b.headTilt = mix(a.headTilt, b.headTilt, t)
	b.leftEar, b.rightEar = mix(a.leftEar, b.leftEar, t), mix(a.rightEar, b.rightEar, t)
	b.squash, b.breath = mix(a.squash, b.squash, t), mix(a.breath, b.breath, t)
	b.biteLift, b.jaw, b.cheek = mix(a.biteLift, b.biteLift, t), mix(a.jaw, b.jaw, t), mix(a.cheek, b.cheek, t)
	if b.stars == 0 {
		b.stars = a.stars * (1 - t)
	}
	if b.reaction == 0 && a.reaction != 0 {
		b.reaction, b.bubble, b.bubbleRise = a.reaction, a.bubble*(1-t), a.bubbleRise
	}
	return b
}

func idleEars(age float64) (left, right float64) {
	const first, interval = 1.75, 5.6
	if age < first {
		return 0, 0
	}
	cycle := int((age - first) / interval)
	phase := age - first - float64(cycle)*interval
	lead, follow := .178*earFlick(phase), .109*earFlick(phase-.075)
	if cycle%2 == 0 {
		return -lead, follow
	}
	return -follow, lead
}

// The tip flicks out, springs past its resting position and settles at the root.
func earFlick(age float64) float64 {
	switch {
	case age < 0 || age >= .33:
		return 0
	case age < .082:
		return ramp(age, 0, .082)
	case age < .155:
		return mix(1, -.43, ramp(age, .082, .073))
	case age < .220:
		return mix(-.43, .16, ramp(age, .155, .065))
	default:
		return .16 * (1 - ramp(age, .220, .110))
	}
}

func mix(a, b, t float64) float64 { return a + (b-a)*t }
func limit(x float64) float64     { return max(-1, min(1, x)) }

func ramp(t, start, duration float64) float64 {
	x := max(0, min(1, (t-start)/duration))
	return x * x * (3 - 2*x)
}

func pulse(t, start, duration float64) float64 {
	return ramp(t, start, duration*.40) * (1 - ramp(t, start+duration*.40, duration*.60))
}
