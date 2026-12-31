package main

import (
	"math"
	"time"
)

const (
	themeEndfield = "endfield"
	themeRhineLab = "rhinelab"
)

// themeTokens defines a pluggable visual and motion profile so themes swap
// palette, highlights, and mechanical damping parameters without hardcoding
// colors in renderers.
type themeTokens struct {
	id, nameZH, nameEN string
	light              bool

	base, header, sidebar, field, tileFill, tileOver, goldTile, goldInk color
	line, quietLine, brightLine, ink, muted, dim                        color
	amber, hotAmber, aqua, terminalInk, faceplate, plateLine            color
	dialWhite                                                           color
	resultGuide, matteDark, opticRim, opticGlass, opticMarks            color
	paleEdge, candidateFace, candidateHoverFace                         color
	candidateSelectedEdge, candidateBacking                             color
	candidateBackingEdge, candidateBezel, candidateFlash                color
	cardBacking, cardGasket, wireSilver                                 color
	glassEdge, rimLight, probeGlow, plateInk                            color

	easeBias, easeTail float64
	tintSteps          int
}

var endfieldTheme = themeTokens{
	id:     themeEndfield,
	nameZH: "终末地 · 工业机能",
	nameEN: "Endfield Industrial",
	light:  false,

	base:                  rgb(22, 24, 27),
	header:                rgb(32, 35, 40),
	sidebar:               rgb(27, 30, 34),
	field:                 rgb(17, 19, 22),
	tileFill:              rgb(36, 40, 46),
	tileOver:              rgb(51, 57, 65),
	goldTile:              rgb(94, 74, 30),
	goldInk:               rgb(255, 244, 206),
	line:                  rgb(60, 66, 74),
	quietLine:             rgb(47, 52, 59),
	brightLine:            rgb(96, 106, 118),
	ink:                   rgb(236, 240, 243),
	muted:                 rgb(162, 173, 184),
	dim:                   rgb(118, 129, 140),
	amber:                 rgb(245, 190, 68),
	hotAmber:              rgb(255, 220, 112),
	aqua:                  rgb(92, 206, 214),
	terminalInk:           rgb(22, 24, 27),
	faceplate:             rgb(230, 236, 240),
	plateLine:             rgb(74, 82, 92),
	dialWhite:             rgb(242, 244, 238),
	resultGuide:           rgb(53, 66, 81),
	matteDark:             rgb(9, 12, 16),
	opticRim:              rgb(73, 88, 103),
	opticGlass:            rgb(35, 44, 52),
	opticMarks:            rgb(67, 83, 92),
	paleEdge:              rgb(144, 160, 169),
	candidateFace:         rgb(235, 238, 236),
	candidateHoverFace:    rgb(244, 234, 198),
	candidateSelectedEdge: rgb(214, 180, 86),
	candidateBacking:      rgb(52, 61, 69),
	candidateBackingEdge:  rgb(98, 114, 124),
	candidateBezel:        rgb(116, 132, 139),
	candidateFlash:        rgb(255, 226, 62),
	cardBacking:           rgb(48, 55, 62),
	cardGasket:            rgb(88, 100, 106),
	wireSilver:            rgb(138, 156, 164),
	glassEdge:             rgb(98, 114, 124),
	rimLight:              rgb(226, 234, 232),
	probeGlow:             rgb(245, 215, 102),
	plateInk:              rgb(44, 48, 46),

	easeBias:  0.65,
	easeTail:  0.35,
	tintSteps: 32,
}

// rhineLabTheme implements the P2 Rhine Lab aesthetic inspired by the 2022 PV
// "特别映像 [莱茵生命：访问]" (SYNTHESIZE INFORMATION / ANALYSIS OS) & Lone Trail:
//   - Alabaster lab warm-white canvas with fine Swiss square grid & optical crosshairs
//   - Frosted translucent acrylic archive slabs with micro corner registration pins
//   - High-contrast Matte Carbon Monolith Black active blocks (CMPT CTRL / NRG / VISUALIZED)
//   - Surgical Rhine High-Vis Orange focal dots & bars + Acid Phosphor Lime telemetry cues
var rhineLabTheme = themeTokens{
	id:     themeRhineLab,
	nameZH: "莱茵生命 · 访问",
	nameEN: "Rhine Lab Access OS",
	light:  true,

	base:                  rgb(239, 238, 234),
	header:                rgb(250, 249, 246),
	sidebar:               rgb(247, 246, 242),
	field:                 rgb(235, 234, 229),
	tileFill:              rgb(249, 248, 245),
	tileOver:              rgb(255, 255, 253),
	goldTile:              rgb(24, 27, 30),
	goldInk:               rgb(250, 250, 248),
	line:                  rgb(198, 199, 193),
	quietLine:             rgb(218, 219, 213),
	brightLine:            rgb(104, 110, 116),
	ink:                   rgb(24, 27, 30),
	muted:                 rgb(86, 92, 98),
	dim:                   rgb(114, 120, 126),
	amber:                 rgb(226, 86, 18),
	hotAmber:              rgb(244, 134, 46),
	aqua:                  rgb(82, 118, 16),
	terminalInk:           rgb(20, 23, 26),
	faceplate:             rgb(255, 255, 253),
	plateLine:             rgb(174, 177, 172),
	dialWhite:             rgb(20, 23, 26),
	resultGuide:           rgb(188, 190, 185),
	matteDark:             rgb(214, 213, 207),
	opticRim:              rgb(116, 122, 128),
	opticGlass:            rgb(243, 242, 238),
	opticMarks:            rgb(154, 158, 160),
	paleEdge:              rgb(162, 166, 168),
	candidateFace:         rgb(252, 252, 250),
	candidateHoverFace:    rgb(255, 243, 234),
	candidateSelectedEdge: rgb(226, 86, 18),
	candidateBacking:      rgb(220, 219, 213),
	candidateBackingEdge:  rgb(182, 185, 181),
	candidateBezel:        rgb(192, 194, 189),
	candidateFlash:        rgb(234, 94, 22),
	cardBacking:           rgb(216, 215, 209),
	cardGasket:            rgb(176, 179, 175),
	wireSilver:            rgb(122, 128, 134),
	glassEdge:             rgb(138, 142, 146),
	rimLight:              rgb(255, 255, 255),
	probeGlow:             rgb(226, 86, 18),
	plateInk:              rgb(241, 240, 236),

	easeBias:  0.56,
	easeTail:  0.44,
	tintSteps: 36,
}

var rhineLimeBright = rgb(196, 228, 48)

func themeByID(id string) themeTokens {
	if id == themeRhineLab {
		return rhineLabTheme
	}
	return endfieldTheme
}

var (
	activeTheme = endfieldTheme
	dayMode     bool
)

func applyTheme(t themeTokens) {
	activeTheme = t
	dayMode = t.light
	base, header, sidebar = t.base, t.header, t.sidebar
	field, tileFill, tileOver, goldTile = t.field, t.tileFill, t.tileOver, t.goldTile
	goldInk = t.goldInk
	line, quietLine, brightLine = t.line, t.quietLine, t.brightLine
	ink, muted, dim = t.ink, t.muted, t.dim
	amber, hotAmber, aqua = t.amber, t.hotAmber, t.aqua
	terminalInk, faceplate, plateLine = t.terminalInk, t.faceplate, t.plateLine
	dialWhite = t.dialWhite
	resultGuide, matteDark = t.resultGuide, t.matteDark
	opticRim, opticGlass, opticMarks = t.opticRim, t.opticGlass, t.opticMarks
	paleEdge = t.paleEdge
	candidateFace, candidateHoverFace = t.candidateFace, t.candidateHoverFace
	candidateSelectedEdge, candidateBacking = t.candidateSelectedEdge, t.candidateBacking
	candidateBackingEdge, candidateBezel = t.candidateBackingEdge, t.candidateBezel
	candidateFlash = t.candidateFlash
	cardBacking, cardGasket, wireSilver = t.cardBacking, t.cardGasket, t.wireSilver
	glassEdge, rimLight, probeGlow, plateInk = t.glassEdge, t.rimLight, t.probeGlow, t.plateInk
	if dayMode {
		// Rhine Lab Access OS 4-channel motif: Carbon Black, Surgical Orange, Acid Phosphor Lime, Graphite Slate
		channels = [4]color{rgb(24, 27, 30), rgb(226, 86, 18), rgb(186, 222, 42), rgb(96, 108, 118)}
	} else {
		channels = [4]color{rgb(38, 106, 210), rgb(23, 138, 111), rgb(224, 149, 20), rgb(247, 83, 27)}
	}
}

func applyPaletteByID(id string) {
	applyTheme(themeByID(id))
}

func applyPalette(light bool) {
	if light {
		applyTheme(rhineLabTheme)
		return
	}
	applyTheme(endfieldTheme)
}

func (d *drawing) prepareDial() {
	if d.dayDial == nil {
		d.dayDial = buildRhineDialSurface(1.112)
	}
}

// buildRhineDialSurface synthesizes the frosted translucent optical acrylic disc
// inspired by RHINE LAB: ACCESS ("PERMISSION AUTHORIZED" / "NO.001" archive slabs):
// clean alabaster frosted glass, soft subsurface ivory glow, subtle recessed reticle
// rings, and ultra-delicate laboratory micro-hatch in the upper-right sector.
func buildRhineDialSurface(extent float64) *dib {
	const size = 768
	surface := newDIB(size, size)
	if surface == nil {
		return nil
	}
	for y := range size {
		v := ((float64(y)+.5)*2/size - 1) * extent
		for x := range size {
			u := ((float64(x)+.5)*2/size - 1) * extent
			r := math.Hypot(u, v)
			if r >= extent {
				continue
			}
			light := max(0, 1-1.35*(u+.30)*(u+.30)-1.45*(v+.38)*(v+.38))
			warmEdge := max(0, 1-2.4*(u-.35)*(u-.35)-2.4*(v-.45)*(v-.45))
			speck := float64((x*103^y*173^(x*y)>>5)&3) * 0.35
			edge := 1 - ramp(r, extent-.036, .036)
			if r >= .952 {
				// Crisp translucent frosted polycarbonate rim
				rim := ramp(r, .952, .055)
				rv := 244.0 - 16.0*rim + 8.0*light + speck
				gv := 243.0 - 16.0*rim + 8.0*light + speck
				bv := 238.0 - 17.0*rim + 7.0*light + speck
				putGlassPixel(surface, x, y, rv, gv, bv, 242*edge)
				continue
			}
			// Ultra-subtle recessed concentric measurement rings
			ringCut := 0.0
			if math.Abs(r-0.86) < 0.004 || math.Abs(r-0.62) < 0.0035 {
				ringCut = -7.0
			}
			// Delicate diagonal drafting hatch in upper-right quadrant (NRG sheet motif)
			hatch := 0.0
			if u > 0.16 && v < -0.14 && r < 0.84 && ((x+y)%9 == 0) {
				hatch = -4.2
			}
			rv := clampFloat(242.0+9.0*light+3.5*warmEdge-8.0*r*r+ringCut+hatch+speck, 218, 254)
			gv := clampFloat(241.0+9.0*light+2.5*warmEdge-8.0*r*r+ringCut+hatch+speck, 217, 253)
			bv := clampFloat(236.0+8.0*light+0.5*warmEdge-9.0*r*r+ringCut+hatch+speck, 211, 249)
			putGlassPixel(surface, x, y, rv, gv, bv, 246*edge)
		}
	}
	return surface
}

// daylightBackdrop renders the RHINE LAB: ACCESS / ANALYSIS OS laboratory canvas:
// warm alabaster frosted table, razor-fine Swiss square grid, glowing optical '+'
// alignment crosshairs, faint right-side hexagonal lattice, subtle diagonal guide axes,
// and clean frosted top/bottom console bars separated by 1px graphite lines.
func (d *drawing) daylightBackdrop() {
	width, height := d.px(panelWidth), d.px(panelHeight)
	if d.backdrop == nil || d.backdrop.width != width || d.backdrop.height != height {
		d.backdrop.release()
		d.backdrop = newDIB(width, height)
		if d.backdrop != nil {
			gridStep := max(24, d.px(40))
			for y := range height {
				v := float64(y) / float64(height)
				isGridY := (y % gridStep) == 0
				for x := range width {
					u := float64(x) / float64(width)
					sheen := 7.5 * max(0, 1-1.9*(u-.28)*(u-.28)-1.9*(v-.16)*(v-.16))
					warmGlow := 3.5 * max(0, 1-3.2*(u-.50)*(u-.50)-2.8*(v-.88)*(v-.88))
					grain := float64((x*157^y*97^(x*y)>>4)&3) * 0.30
					grid := 0.0
					if isGridY || (x%gridStep) == 0 {
						grid = -5.5
					}
					rv := clampFloat(238.0+sheen+warmGlow+grain+grid, 222, 252)
					gv := clampFloat(237.0+sheen+warmGlow*0.8+grain+grid, 221, 251)
					bv := clampFloat(232.0+sheen+warmGlow*0.3+grain+grid, 215, 247)
					p := (y*width + x) * 4
					d.backdrop.pixels[p] = uint8(bv)
					d.backdrop.pixels[p+1] = uint8(gv)
					d.backdrop.pixels[p+2] = uint8(rv)
				}
			}
		}
	}
	if d.backdrop != nil {
		call(bitBlt, d.dc, 0, 0, uintptr(width), uintptr(height), d.backdrop.dc, 0, 0, srccopy)
	} else {
		d.fill(box{0, 0, panelWidth, panelHeight}, base)
	}

	// Whisper-subtle 45-degree Swiss drafting axes radiating behind the dial (PV Access frame 1)
	d.flushAA()
	axisCol := rgb(214, 214, 208)
	d.aaSegment(120, 74, 540, 494, 0.9, axisCol, 0.72)
	d.aaSegment(540, 74, 120, 494, 0.9, axisCol, 0.72)

	// Delicate pure-white optical '+' alignment crosshairs on studio grid intersections
	for _, pt := range [4][2]float64{{200, 120}, {468, 120}, {200, 440}, {840, 440}} {
		d.aaSegment(pt[0]-9, pt[1], pt[0]+9, pt[1], 1.1, faceplate, 0.85)
		d.aaSegment(pt[0], pt[1]-9, pt[0], pt[1]+9, 1.1, faceplate, 0.85)
	}

	// Faint right-margin hexagonal molecular honeycomb accents (PV NRG Energy Section)
	hexCol := rgb(222, 222, 216)
	const hr = 14.0
	for row := 0; row < 5; row++ {
		for col := 0; col < 2; col++ {
			cx := 856.0 + float64(col)*21.0
			cy := 148.0 + float64(row)*24.2 + float64(col%2)*12.1
			var pts [6]pointF
			for k := 0; k < 6; k++ {
				ang := float64(k) * math.Pi / 3.0
				pts[k] = pointF{cx + hr*math.Cos(ang), cy + hr*math.Sin(ang)}
			}
			d.aaPolyline(pts[:], 0.85, hexCol, 0.55, true)
		}
	}

	// Frosted top & bottom console bars with crisp 1px architectural graphite borders
	d.fill(box{1, 1, panelWidth - 2, 72}, header)
	d.segment(0, 73, panelWidth, 73, rgb(48, 52, 56))
	// Iconic restrained Access OS registration bar: Carbon Black + Surgical Orange + Acid Lime
	d.fill(box{18, 70, 84, 3}, channels[0])
	d.fill(box{106, 70, 20, 3}, channels[1])
	d.fill(box{130, 70, 26, 3}, channels[2])
	d.fill(box{160, 71, 32, 1}, brightLine)

	d.fill(box{1, 516, panelWidth - 2, panelHeight - 517}, header)
	d.segment(1, 516, panelWidth-1, 516, rgb(56, 60, 64))
	d.segment(16, 2, panelWidth-24, 2, faceplate)
	// Crisp corner framing brackets
	d.strokePath([]point{{8, 86}, {8, 80}, {14, 80}}, brightLine)
	d.strokePath([]point{{panelWidth - 14, 80}, {panelWidth - 8, 80}, {panelWidth - 8, 86}}, brightLine)
	d.strokePath([]point{{8, 504}, {8, 510}, {14, 510}}, brightLine)
	d.strokePath([]point{{panelWidth - 14, 510}, {panelWidth - 8, 510}, {panelWidth - 8, 504}}, brightLine)
	d.strokePath(panelContour(), rgb(118, 123, 128))
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (d *drawing) daylightOptic(o optic, f projectionMotion) {
	d.paintOpticAnimated(o, f, time.Now(), true, 1.0, 0)
}

// deviceKey renders a Rhine Lab frosted acrylic slab / carbon monolith keycap:
// sharp architectural rectangle, soft pale cast shadow, 1px hairline border,
// specular top edge, and micro corner registration pins (PV "NO.001" archive motif).
func (d *drawing) deviceKey(b box, fill, edge color) {
	if b.w < 4 || b.h < 4 {
		d.border(b, fill, edge)
		return
	}
	// Subtle diffused studio drop shadow beneath acrylic plate
	d.fill(box{b.x + 1, b.y + b.h, b.w - 1, 2}, rgb(220, 219, 213))
	d.border(b, fill, edge)
	// Specular highlight along inner top rim on light frosted slabs
	r := int(fill & 255)
	g := int((fill >> 8) & 255)
	bl := int((fill >> 16) & 255)
	luma := (r*299 + g*587 + bl*114) / 1000
	if luma > 140 {
		d.segment(b.x+1, b.y+1, b.x+b.w-2, b.y+1, faceplate)
		// Subtle 2x2 silver-graphite corner fastener dots
		pin := rgb(174, 178, 174)
		d.fill(box{b.x + 3, b.y + 3, 2, 2}, pin)
		d.fill(box{b.x + b.w - 5, b.y + b.h - 5, 2, 2}, pin)
	} else {
		// Micro registration pip on matte carbon monolith buttons
		d.fill(box{b.x + 3, b.y + 3, 2, 2}, rgb(82, 88, 94))
	}
}

// drawRhineLabEmblem renders a pixel-accurate single-pass SDF replica of the
// official Rhine Lab insignia (aspect 2.204:1, continuous 43deg infinity ribbon
// with crisp perpendicular butt-cut gap on the upper-right incoming leg, plus
// bold "+" inside the left lobe and "-" inside the right lobe).
// maxW and maxH specify the logical bounding box; the emblem scales uniformly.
func (d *drawing) drawRhineLabEmblem(cx, cy, maxW, maxH float64, fg color) {
	h := min(maxH, maxW/2.204)
	if h < 4.0 {
		return
	}
	if d.target == nil {
		// GDI fallback when no software DIB target is bound
		rc := 0.408 * h
		dx := 0.602 * h
		d.oval(box{int(cx - dx - rc), int(cy - rc), int(rc * 2), int(rc * 2)}, fg, true)
		d.oval(box{int(cx + dx - rc), int(cy - rc), int(rc * 2), int(rc * 2)}, fg, true)
		return
	}
	d.flushAA()

	s := d.scale
	H := h * s
	px0, py0 := cx*s, cy*s

	dx := 0.602 * H
	rc := 0.408 * H
	halfSW := max(0.75, 0.092*H)
	sinA := rc / dx
	alpha := math.Asin(sinA)
	cosA := math.Cos(alpha)
	tangDist := math.Sqrt(dx*dx - rc*rc)
	halfAp := math.Pi*0.5 + alpha
	caAp, saAp := math.Cos(halfAp), math.Sin(halfAp)
	stub := 0.206 * H
	gapEnd := 0.372 * H

	symDx := 0.618 * H
	plusHW := 0.178 * H
	minusHW := 0.162 * H
	symHT := max(0.55, 0.052*H)

	feather := 0.95
	padX := int(math.Ceil(dx + rc + halfSW + feather + 1.5))
	padY := int(math.Ceil(rc + halfSW + feather + 1.5))

	minX, minY, maxX, maxY := d.clipBoundsPx()
	xMin := max(minX, int(math.Floor(px0))-padX)
	xMax := min(maxX-1, int(math.Ceil(px0))+padX)
	yMin := max(minY, int(math.Floor(py0))-padY)
	yMax := min(maxY-1, int(math.Ceil(py0))+padY)
	if xMin > xMax || yMin > yMax {
		return
	}

	sdOBox := func(px, py, ux, uy, sMin, sMax, hw float64) float64 {
		proj := px*ux + py*uy
		norm := -px*uy + py*ux
		sMid := 0.5 * (sMin + sMax)
		sHalf := 0.5 * (sMax - sMin)
		ds := math.Abs(proj-sMid) - sHalf
		dn := math.Abs(norm) - hw
		ox, oy := max(ds, 0.0), max(dn, 0.0)
		return math.Hypot(ox, oy) + min(max(ds, dn), 0.0)
	}
	sdArc := func(px, py, bx float64) float64 {
		rx := px * bx
		ry := math.Abs(py)
		if math.Atan2(ry, rx) <= halfAp {
			return math.Abs(math.Hypot(rx, ry)-rc) - halfSW
		}
		return math.Hypot(rx-rc*caAp, ry-rc*saAp) - halfSW
	}

	pixels := d.target.pixels
	stride := d.target.width * 4
	for py := yMin; py <= yMax; py++ {
		fy := float64(py) + 0.5 - py0
		rowOff := py * stride
		for px := xMin; px <= xMax; px++ {
			fx := float64(px) + 0.5 - px0
			dMin := sdArc(fx+dx, fy, -1.0)
			if v := sdArc(fx-dx, fy, 1.0); v < dMin {
				dMin = v
			}
			if v := sdOBox(fx, fy, cosA, sinA, -tangDist, tangDist, halfSW); v < dMin {
				dMin = v
			}
			if v := sdOBox(fx, fy, cosA, -sinA, -tangDist, stub, halfSW); v < dMin {
				dMin = v
			}
			if v := sdOBox(fx, fy, cosA, -sinA, gapEnd, tangDist, halfSW); v < dMin {
				dMin = v
			}
			if v := sdOBox(fx+symDx, fy, 1.0, 0.0, -plusHW, plusHW, symHT); v < dMin {
				dMin = v
			}
			if v := sdOBox(fx+symDx, fy, 0.0, 1.0, -plusHW, plusHW, symHT); v < dMin {
				dMin = v
			}
			if v := sdOBox(fx-symDx, fy, 1.0, 0.0, -minusHW, minusHW, symHT); v < dMin {
				dMin = v
			}
			cov := (feather*0.5 - dMin) / feather
			if cov > 0 {
				if cov > 1 {
					cov = 1
				}
				blendPixelBGRA(pixels, rowOff+px*4, fg, cov)
			}
		}
	}
}

// drawRhineLogoMark paints the exact Rhine Lab emblem inside a Carbon Black
// header badge with a surgical Rhine Orange accent square.
func (d *drawing) drawRhineLogoMark(b box) {
	d.fill(box{b.x + 1, b.y + b.h, b.w - 1, 2}, rgb(218, 217, 211))
	d.border(b, rgb(24, 27, 30), rgb(24, 27, 30))
	// Surgical Rhine Orange top-right stamp square (PV BSN motif)
	d.fill(box{b.x + b.w - 7, b.y + 2, 5, 5}, amber)
	cx := float64(b.x) + float64(b.w)*0.5
	cy := float64(b.y) + float64(b.h)*0.56
	d.drawRhineLabEmblem(cx, cy, float64(b.w)-8.0, float64(b.h)-13.0, faceplate)
}

// releaseThemeSurfaces drops cached DIBs that bake in theme colors so live
// theme switching cleanly regenerates textures on the next paint frame.
func (d *drawing) releaseThemeSurfaces() {
	if d == nil {
		return
	}
	d.backdrop.release()
	d.backdrop = nil
	d.projection.release()
	d.projection = nil
	d.projectionGray.release()
	d.projectionGray = nil
	d.dayDial.release()
	d.dayDial = nil
	d.dayPlate.release()
	d.dayPlate = nil
	d.dayContrast.release()
	d.dayContrast = nil
	d.probePlate.release()
	d.probePlate = nil
}

// Preserved channel accent palette (updated dynamically inside applyTheme).
var channels = [4]color{rgb(38, 106, 210), rgb(23, 138, 111), rgb(224, 149, 20), rgb(247, 83, 27)}
