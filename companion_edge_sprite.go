package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
)

type spritePixel func(x, y int, b, g, r, a uint8)

type edgeArt struct {
	head, ear  *image.RGBA
	mirrorBrim bool
}

func loadEdgeArt() (edgeArt, error) {
	file, err := os.Open("assets/kay-edge.png")
	if err != nil {
		return edgeArt{}, err
	}
	defer file.Close()
	sheet, err := png.Decode(file)
	if err != nil {
		return edgeArt{}, err
	}
	if sheet.Bounds().Size() != image.Pt(336, 336) {
		return edgeArt{}, fmt.Errorf("invalid edge art size: %v", sheet.Bounds().Size())
	}
	head := image.NewRGBA(image.Rect(0, 0, 336, 336))
	draw.Draw(head, head.Bounds(), sheet, image.Point{}, draw.Src)
	ear := head.SubImage(image.Rect(54, 14, 154, 128)).(*image.RGBA)
	return edgeArt{head: head, ear: ear}, nil
}

const (
	earScale   = .40
	earRootX   = 112
	earRootY   = 99
	earAnchorY = 34
	earTilt    = 48 * math.Pi / 180
)

func renderEdge(art edgeArt, frame dockFrame, scale float64, width, height int, over spritePixel) {
	if frame.park <= .002 || frame.side == noSide {
		return
	}
	const unit = .353
	step := 1 / (scale * unit)
	earAlpha := frame.park * (1 - ramp(frame.peek, .04, .69))
	headAlpha := frame.park * ramp(frame.peek, .08, .83)
	crop := (1 - frame.peek) * 71
	earStep := 1 / (scale * earScale)
	earRecess := (4 + 6*frame.peek) / earScale
	earSin, earCos := math.Sincos(earTilt + frame.ear)
	peekEar := bendEar(213, 106, frame.ear*.9)
	if frame.side == rightSide || art.mirrorBrim {
		peekEar = bendEar(112, 106, -frame.ear*.9)
	}
	for y := 0; y < min(height, int(160*scale)); y++ {
		earY := (float64(y) + .5 - earAnchorY*scale) * earStep
		headY := (float64(y) + .5 - (9+4*(1-frame.peek))*scale) * step
		for dx := 0; dx < min(width, int(68*scale)); dx++ {
			x := dx
			along := (float64(dx) + .5) * step
			headX := 159 + along + crop
			if frame.side == rightSide {
				x = width - 1 - dx
			}
			if frame.side == rightSide || art.mirrorBrim {
				headX = 174 - along - crop
			}
			// Rotate the original ear using a uniform scale. The window only
			// clips the root, where it meets the wall, on either side.
			if earAlpha >= .005 {
				earX := (float64(dx)+.5)*earStep + earRecess
				u := earRootX - earX*earCos - earY*earSin
				v := earRootY - earX*earSin + earY*earCos
				sampleEdge(art.ear, x, y, u, v, earAlpha, over)
			}
			if headAlpha >= .005 {
				u, v := peekEar.sample(headX, headY)
				sampleEdge(art.head, x, y, u, v, headAlpha, over)
			}
		}
	}
}

func sampleEdge(art *image.RGBA, x, y int, u, v, alpha float64, over spritePixel) {
	if alpha < .005 || u < float64(art.Rect.Min.X) || v < float64(art.Rect.Min.Y) ||
		u >= float64(art.Rect.Max.X-1) || v >= float64(art.Rect.Max.Y-1) {
		return
	}
	ix, iy := int(u), int(v)
	dx, dy := u-float64(ix), v-float64(iy)
	off, stride := art.PixOffset(ix, iy), art.Stride
	p := art.Pix
	a := alpha * interpolate(p, off+3, stride, dx, dy)
	if a >= .5 {
		over(x, y, uint8(math.Round(alpha*interpolate(p, off+2, stride, dx, dy))),
			uint8(math.Round(alpha*interpolate(p, off+1, stride, dx, dy))),
			uint8(math.Round(alpha*interpolate(p, off, stride, dx, dy))), uint8(math.Round(a)))
	}
}
