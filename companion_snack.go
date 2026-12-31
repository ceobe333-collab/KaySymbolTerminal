package main

import "math"

const (
	firstChewAt  = 1.46
	secondBiteAt = firstChewAt + 1.0
	thirdBiteAt  = 2.90
	lastBiteAt   = 3.52
	lastChewAt   = 3.86
	delightAt    = lastChewAt + .50
	handsDownAt  = 5.45
	eyesOpenAt   = 5.75
)

func animateSnack(f *motionFrame, age float64) {
	switch {
	case age < .38:
		f.pose(poseIdle, poseSnackTake, ramp(age, .035, .285))
	case age < 1.04:
		f.pose(poseSnackTake, poseSnackHold, ramp(age, .38, .29))
	case age < firstChewAt:
		f.pose(poseSnackHold, poseSnackOpen, ramp(age, 1.04, .25))
		f.biteLift = 4.6 * pulse(age, 1.27, .19)
	case age < secondBiteAt:
		f.pose(poseSnackOpen, poseSnackNibble, ramp(age, firstChewAt, .15))
		chew(f, age-firstChewAt, 1)
	case age < thirdBiteAt:
		bite(f, age-secondBiteAt, poseSnackNibble, poseSnackNibbleOpen, poseSnackTwo)
	case age < lastBiteAt:
		bite(f, age-thirdBiteAt, poseSnackTwo, poseSnackTwoOpen, poseSnackHalf)
	case age < lastChewAt:
		bite(f, age-lastBiteAt, poseSnackHalf, poseSnackHalfOpen, poseSnackEmpty)
	case age < delightAt:
		f.pose(poseSnackEmpty, poseSnackEmpty, 1)
		chew(f, age-lastChewAt, .50)
	default:
		finishSnack(f, age)
	}
}

func finishSnack(f *motionFrame, age float64) {
	switch {
	case age < handsDownAt:
		f.pose(poseSnackEmpty, poseSnackHappy, ramp(age, delightAt, .24))
	case age < eyesOpenAt:
		// Keep the smile's eyes closed while lowering the hands.
		f.pose(poseSnackHappy, poseBlink, ramp(age, handsDownAt, eyesOpenAt-handsDownAt))
	default:
		f.pose(poseBlink, poseIdle, ramp(age, eyesOpenAt, .16))
	}
	f.headTilt = .092 * ramp(age, delightAt+.10, .37) * (1 - ramp(age, handsDownAt, .30))
	f.lift = 1.6 * pulse(age, 4.51, .37)
	f.stars = pulse(age, 4.58, .90)
}

func bite(f *motionFrame, age float64, before, open, after companionPose) {
	if age < .17 {
		f.pose(before, open, ramp(age, .025, .12))
	} else {
		f.pose(open, after, ramp(age, .17, .13))
	}
	f.biteLift = 3.8 * pulse(age, .065, .235)
	f.jaw = 1.8 * pulse(age, .06, .20)
}

func chew(f *motionFrame, age, duration float64) {
	settle := ramp(age, 0, .10) * (1 - ramp(age, duration-.115, .115))
	beat := math.Sin(age*2*math.Pi*4.1 - .9)
	f.jaw = (1.3 + 1.5*beat) * settle
	f.cheek = (3.4 + 1.35*beat) * settle
}

func renderSnackStars(frame motionFrame, scale float64, width, height int, over spritePixel) {
	if frame.stars <= .005 {
		return
	}
	stars := [...]struct{ x, y, size, delay float64 }{
		{34, 46, 8.7, .00}, {115, 31, 7.6, .06}, {119, 67, 5.3, .13}, {28, 75, 4.7, .18},
	}
	for i, star := range stars {
		visible := ramp(frame.stars, star.delay, .47)
		x := star.x + (star.x-75)*.12*(1-frame.stars)
		y := star.y - (1-frame.stars)*6
		radius := star.size * (.60 + .40*visible)
		angle := .16 * float64(i-1)
		sin, cos := math.Sincos(angle)
		for py := max(0, int((y-radius-1)*scale)); py < min(height, int((y+radius+1)*scale)); py++ {
			for px := max(0, int((x-radius-1)*scale)); px < min(width, int((x+radius+1)*scale)); px++ {
				dx, dy := (float64(px)+.5)/scale-x, (float64(py)+.5)/scale-y
				u, v := math.Abs(dx*cos-dy*sin)/radius, math.Abs(dx*sin+dy*cos)/radius
				distance := (math.Sqrt(u) + math.Sqrt(v) - 1) * radius
				alpha := clampUnit(.6-distance*scale) * visible
				if alpha > 0 {
					core := clampUnit(-distance * scale)
					over(px, py, uint8(alpha*mix(68, 138, core)), uint8(alpha*mix(169, 220, core)), uint8(alpha*252), uint8(alpha*255))
				}
			}
		}
	}
}
