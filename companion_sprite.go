package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
)

func loadCompanionPoses() ([poseCount]*image.RGBA, error) {
	var poses [poseCount]*image.RGBA
	file, err := os.Open("assets/kay-interactions.png")
	if err != nil {
		return poses, err
	}
	defer file.Close()
	atlas, err := png.Decode(file)
	if err != nil {
		return poses, err
	}
	if atlas.Bounds().Size() != image.Pt(poseWidth*poseColumns, poseHeight*int(poseCount)/poseColumns) {
		return poses, fmt.Errorf("invalid companion atlas size: %v", atlas.Bounds().Size())
	}
	for i := range poses {
		x, y := i%poseColumns*poseWidth, i/poseColumns*poseHeight
		cell := image.NewRGBA(image.Rect(0, 0, poseWidth, poseHeight))
		draw.Draw(cell, cell.Bounds(), atlas, image.Pt(x, y), draw.Src)
		poses[i] = cell
	}
	return poses, nil
}

type spritePoint struct{ x, y float64 }

const (
	earLeft = iota
	earRight
	eyeLeft
	eyeRight
	mouth
	collar
	handLeft
	handRight
	prop
	kneeLeft
	kneeRight
	bootLeft
	bootRight
	tailTip
	rigPointCount
)

type spriteRig [rigPointCount]spritePoint

// Landmarks are measured in atlas-cell coordinates. Registering the eyes,
// ears, hands and feet before blending keeps their outlines together in motion.
var poseRigs = [poseCount]spriteRig{
	poseIdle:        {{120, 22}, {207, 22}, {139, 186}, {193, 181}, {166, 203}, {164, 224}, {120, 303}, {215, 304}, {164, 271}, {144, 332}, {187, 333}, {131, 375}, {194, 375}, {277, 294}},
	poseBlink:       {{120, 22}, {207, 22}, {139, 186}, {193, 181}, {166, 203}, {164, 224}, {120, 303}, {215, 304}, {164, 271}, {144, 332}, {187, 333}, {131, 375}, {194, 375}, {277, 294}},
	poseFistReady:   {{102, 26}, {193, 22}, {135, 184}, {190, 179}, {166, 203}, {165, 225}, {122, 227}, {194, 277}, {165, 270}, {147, 333}, {187, 331}, {130, 375}, {196, 375}, {280, 297}},
	poseExpectStart: {{117, 19}, {201, 17}, {138, 172}, {191, 171}, {166, 191}, {164, 215}, {148, 295}, {178, 295}, {164, 285}, {149, 329}, {181, 329}, {130, 375}, {195, 375}, {277, 282}},
	poseExpect:      {{83, 54}, {178, 38}, {130, 206}, {182, 200}, {157, 222}, {160, 248}, {152, 307}, {179, 307}, {165, 293}, {149, 333}, {181, 331}, {138, 377}, {191, 377}, {276, 282}},
	poseFist:        {{152, 16}, {237, 28}, {147, 167}, {199, 177}, {170, 199}, {168, 217}, {100, 176}, {202, 274}, {166, 270}, {145, 326}, {190, 329}, {130, 373}, {199, 375}, {276, 290}},
	poseHang:        {{118, 41}, {207, 40}, {141, 180}, {193, 178}, {169, 201}, {166, 224}, {126, 294}, {208, 296}, {166, 270}, {147, 321}, {178, 325}, {149, 360}, {184, 377}, {274, 287}},
	poseHangSwing:   {{112, 41}, {204, 40}, {138, 181}, {190, 179}, {164, 203}, {166, 226}, {121, 297}, {208, 298}, {166, 273}, {139, 322}, {180, 321}, {111, 365}, {200, 374}, {280, 287}},
	poseLand:        {{116, 41}, {205, 44}, {132, 192}, {184, 190}, {158, 210}, {160, 232}, {110, 309}, {218, 310}, {165, 283}, {138, 329}, {183, 334}, {129, 375}, {195, 375}, {279, 298}},
	poseTerminal:    {{118, 16}, {210, 16}, {139, 176}, {193, 175}, {166, 196}, {164, 216}, {121, 244}, {193, 272}, {171, 251}, {141, 328}, {186, 327}, {129, 373}, {195, 374}, {267, 292}},
	poseTerminalTap: {{118, 16}, {210, 16}, {139, 176}, {193, 175}, {166, 196}, {164, 216}, {137, 250}, {193, 272}, {171, 251}, {141, 328}, {186, 327}, {129, 373}, {195, 374}, {267, 292}},
	poseTerminalSmile: {{118, 16}, {210, 16}, {139, 176}, {193, 175}, {166, 196}, {164, 216},
		{121, 244}, {193, 272}, {171, 251}, {141, 328}, {186, 327}, {129, 373}, {195, 374}, {267, 292}},
	poseSnackTake:       snackRig(108, 263, 197, 281, 113, 242),
	poseSnackHold:       snackRig(139, 265, 195, 264, 165, 251),
	poseSnackOpen:       snackRig(137, 243, 195, 242, 166, 229),
	poseSnackNibble:     snackRig(134, 265, 197, 263, 166, 247),
	poseSnackTwo:        snackRig(137, 266, 196, 265, 166, 249),
	poseSnackHalf:       snackRig(136, 268, 197, 266, 166, 255),
	poseSnackEmpty:      snackRig(137, 239, 196, 239, 166, 243),
	poseSnackHappy:      snackRig(130, 206, 204, 209, 166, 223),
	poseSnackNibbleOpen: snackRig(137, 242, 195, 242, 166, 228),
	poseSnackTwoOpen:    snackRig(138, 244, 196, 243, 166, 232),
	poseSnackHalfOpen:   snackRig(137, 232, 196, 231, 166, 226),
}

func snackRig(leftX, leftY, rightX, rightY, propX, propY float64) spriteRig {
	return spriteRig{{119, 18}, {209, 18}, {140, 177}, {193, 176}, {166, 198}, {165, 220},
		{leftX, leftY}, {rightX, rightY}, {propX, propY}, {143, 329}, {187, 329}, {129, 374}, {196, 374}, {274, 292}}
}

var rigRadius = [rigPointCount]float64{65, 65, 47, 47, 35, 45, 49, 49, 40, 52, 52, 49, 49, 64}

const (
	warpStep = 16
	warpW    = poseWidth/warpStep + 2
	warpH    = poseHeight/warpStep + 2
)

type spriteWarp struct {
	points [warpH][warpW]spritePoint
	active bool
}

type spriteLayer struct {
	art  *image.RGBA
	mix  float64
	warp spriteWarp
}

type spriteTransform struct {
	cos, sin, x, y float64
}

// Align the most visible parts of the head as two continuous regions. The
// localized rig below then takes over from the chin down through the boots.
func alignPair(left, right, targetLeft, targetRight spritePoint) spriteTransform {
	u, v := right.x-left.x, right.y-left.y
	x, y := targetRight.x-targetLeft.x, targetRight.y-targetLeft.y
	length := x*x + y*y
	a, b := (u*x+v*y)/length, (v*x-u*y)/length
	return spriteTransform{a, b,
		left.x - a*targetLeft.x + b*targetLeft.y,
		left.y - b*targetLeft.x - a*targetLeft.y}
}

func (s spriteTransform) at(x, y float64) spritePoint {
	return spritePoint{s.cos*x - s.sin*y + s.x, s.sin*x + s.cos*y + s.y}
}

func inverseWarp(pose, target spriteRig, cheek float64) (warp spriteWarp) {
	warp.active = cheek > .12
	var shift spriteRig
	for i, ref := range target {
		shift[i] = spritePoint{pose[i].x - ref.x, pose[i].y - ref.y}
		warp.active = warp.active || math.Abs(shift[i].x)+math.Abs(shift[i].y) > .12
	}
	if !warp.active {
		return warp
	}
	ear := alignPair(pose[earLeft], pose[earRight], target[earLeft], target[earRight])
	eye := alignPair(pose[eyeLeft], pose[eyeRight], target[eyeLeft], target[eyeRight])
	top := (target[earLeft].y + target[earRight].y) * .5
	middle := (target[eyeLeft].y + target[eyeRight].y) * .5
	headOffset := func(x, y float64) spritePoint {
		position := clampUnit((y - top) / (middle - top))
		edges := 1 - ramp(y, target[mouth].y-3, 58)
		a, b := ear.at(x, y), eye.at(x, y)
		return spritePoint{(mix(a.x, b.x, position) - x) * edges, (mix(a.y, b.y, position) - y) * edges}
	}
	for i, ref := range target {
		base := headOffset(ref.x, ref.y)
		shift[i].x -= base.x
		shift[i].y -= base.y
	}
	for j := range warp.points {
		for i := range warp.points[j] {
			x, y := float64(i*warpStep), float64(j*warpStep)
			var move spritePoint
			var total float64
			for k, anchor := range target {
				dx, dy := x-anchor.x, y-anchor.y
				radius := rigRadius[k]
				falloff := 1 - (dx*dx+dy*dy)/(radius*radius)
				if falloff > 0 {
					weight := 3 * falloff * falloff * falloff
					move.x += weight * shift[k].x
					move.y += weight * shift[k].y
					total += weight
				}
			}
			base := headOffset(x, y)
			if cheek > .12 {
				// The right cheek is on the viewer's left. A narrow field makes
				// it swell outward without moving both eyes or the other cheek.
				dx, dy := (x-(target[mouth].x-26))/29, (y-(target[mouth].y+3))/19
				puff := max(0.0, 1-dx*dx-dy*dy)
				base.x += cheek * puff * puff
			}
			warp.points[j][i] = spritePoint{base.x + move.x/max(1, total), base.y + move.y/max(1, total)}
		}
	}
	return warp
}

func (w *spriteWarp) apply(x, y float64) (float64, float64) {
	if !w.active || x < 0 || x >= poseWidth || y < 0 || y >= poseHeight {
		return x, y
	}
	gx, gy := x/warpStep, y/warpStep
	i, j := int(gx), int(gy)
	u, v := gx-float64(i), gy-float64(j)
	a, b, c, d := w.points[j][i], w.points[j][i+1], w.points[j+1][i], w.points[j+1][i+1]
	return x + mix(mix(a.x, b.x, u), mix(c.x, d.x, u), v), y + mix(mix(a.y, b.y, u), mix(c.y, d.y, u), v)
}

type companionRenderer struct {
	layers [poseCount]spriteLayer
}

type earBend struct {
	rootX, rootY float64
	sin, cos     float64
}

func bendEar(rootX, rootY, angle float64) earBend {
	sin, cos := math.Sincos(angle)
	return earBend{rootX, rootY, sin, cos}
}

func (e earBend) sample(x, y float64) (float64, float64) {
	dx, dy := x-e.rootX, y-e.rootY
	across := math.Abs(dx)
	if e.sin == 0 || dy >= 0 || across >= 53 {
		return x, y
	}
	// Blend the rotation into the hair at the base without displacing the face.
	weight := (1 - ramp(dy, -57, 57)) * (1 - ramp(across, 30, 23))
	return x + (dx*(e.cos-1)+dy*e.sin)*weight, y + (dy*(e.cos-1)-dx*e.sin)*weight
}

func (r *companionRenderer) draw(poses [poseCount]*image.RGBA, frame motionFrame, scale float64, width, height int,
	over func(x, y int, b, g, r, a uint8)) {
	const centerX, foot, cellHeight = 76, 159, 154
	const unit = cellHeight / float64(poseHeight)
	var indexes [poseCount]companionPose
	count := 0
	total := 0.0
	for i, weight := range frame.weights {
		if weight >= .004 && poses[i] != nil {
			indexes[count] = companionPose(i)
			count++
			total += weight
		}
	}
	if count == 0 {
		return
	}
	var rig spriteRig
	for _, index := range indexes[:count] {
		weight := frame.weights[index] / total
		for i, p := range poseRigs[index] {
			rig[i].x += p.x * weight
			rig[i].y += p.y * weight
		}
	}
	rig[handLeft].x += frame.fingerX
	rig[handLeft].y += frame.fingerY
	rig[mouth].y += frame.jaw
	rig[bootLeft].x += frame.boots
	rig[bootRight].x += frame.boots * .73
	rig[tailTip].x += frame.tail
	layers := &r.layers
	for i, index := range indexes[:count] {
		layers[i].art, layers[i].mix = poses[index], frame.weights[index]/total
		layers[i].warp = inverseWarp(poseRigs[index], rig, frame.cheek)
	}

	suspended := frame.weights[poseHang] + frame.weights[poseHangSwing]
	pivotY := mix(poseFloor, 105, suspended)
	sin, cos := math.Sincos(frame.tilt)
	headSin, headCos := math.Sincos(frame.headTilt)
	const earRootDepth = 80
	leftEar := bendEar(rig[earLeft].x, rig[earLeft].y+earRootDepth, frame.leftEar)
	rightEar := bendEar(rig[earRight].x, rig[earRight].y+earRootDepth, frame.rightEar)
	lastEarRow := max(leftEar.rootY, rightEar.rootY)
	movingEars := frame.leftEar != 0 || frame.rightEar != 0
	neck := rig[collar]
	neck.y += 8
	pixel := 1 / (scale * unit)
	squash := frame.squash + frame.breath/poseHeight
	left := max(0, int((centerX-75)*scale))
	right := min(width, int((centerX+75)*scale))
	for y := 0; y < min(height, int((foot+11)*scale)); y++ {
		v := (float64(y)+.5)*pixel + (frame.lift-foot)/unit + poseFloor - pivotY
		u := (float64(left)+.5)*pixel - centerX/unit
		sx, sy := 164+u*cos+v*sin, pivotY-u*sin+v*cos
		for x := left; x < right; x++ {
			var result [4]float64
			xSource, ySource := sx, sy-(poseFloor-sy)*squash
			if frame.headTilt != 0 && ySource < neck.y+44 {
				dx, dy := xSource-neck.x, ySource-neck.y
				turn := 1 - ramp(ySource, neck.y-12, 56)
				xSource += (dx*(headCos-1) + dy*headSin) * turn
				ySource += (dy*(headCos-1) - dx*headSin) * turn
			}
			if movingEars && ySource < lastEarRow {
				xSource, ySource = leftEar.sample(xSource, ySource)
				xSource, ySource = rightEar.sample(xSource, ySource)
			}
			if frame.biteLift > .07 {
				// Sample the upper torso as one short vertical motion. The
				// source mapping stays monotone, so the gloves cannot double.
				across := ramp(sx, 90, 37) * (1 - ramp(sx, 206, 39))
				vertical := ramp(ySource, 199, 18) * (1 - ramp(ySource, 239, 77))
				ySource += frame.biteLift * across * vertical
			}
			for i := range count {
				layer := &layers[i]
				px, py := layer.warp.apply(xSource, ySource)
				if px < 0 || py < 0 || px >= poseWidth-1 || py >= poseHeight-1 {
					continue
				}
				ix, iy := int(px), int(py)
				dx, dy := px-float64(ix), py-float64(iy)
				stride := layer.art.Stride
				off := iy*stride + ix*4
				pixels := layer.art.Pix
				a := interpolate(pixels, off+3, stride, dx, dy)
				if a == 0 {
					continue
				}
				result[3] += layer.mix * a
				for ch := range 3 {
					result[ch] += layer.mix * interpolate(pixels, off+ch, stride, dx, dy)
				}
			}
			if result[3] >= .5 {
				if count > 1 && result[3] < 254.5 {
					// Keep partially occluded outlines crisp during a pose mix.
					a := result[3] / 255
					factor := .37 + .63*a*(3-2*a)
					for i := range result {
						result[i] *= factor
					}
				}
				over(x, y, uint8(result[2]+.5), uint8(result[1]+.5), uint8(result[0]+.5), uint8(result[3]+.5))
			}
			sx += cos * pixel
			sy -= sin * pixel
		}
	}
}

func interpolate(pixels []byte, index, stride int, x, y float64) float64 {
	top := mix(float64(pixels[index]), float64(pixels[index+4]), x)
	bottom := mix(float64(pixels[index+stride]), float64(pixels[index+stride+4]), x)
	return mix(top, bottom, y)
}
