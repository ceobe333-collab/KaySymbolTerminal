package main

import (
	"bytes"

	"image"
	"image/draw"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

type color uintptr

func rgb(r, g, b uint8) color { return color(uint32(r) | uint32(g)<<8 | uint32(b)<<16) }

// toGrayscale converts an RGB color to neutral monochrome luminance (BT.709).
func toGrayscale(c color) color {
	r := float64(c & 255)
	g := float64((c >> 8) & 255)
	b := float64((c >> 16) & 255)
	l := uint8(math.Round(0.2126*r + 0.7152*g + 0.0722*b))
	return rgb(l, l, l)
}

func buildGrayscaleCopy(src *dib) *dib {
	if src == nil {
		return nil
	}
	dst := newDIB(src.width, src.height)
	if dst == nil {
		return nil
	}
	for i := 0; i < len(src.pixels); i += 4 {
		b := float64(src.pixels[i+0])
		g := float64(src.pixels[i+1])
		r := float64(src.pixels[i+2])
		a := src.pixels[i+3]
		l := uint8(math.Round(0.2126*r + 0.7152*g + 0.0722*b))
		dst.pixels[i+0] = l
		dst.pixels[i+1] = l
		dst.pixels[i+2] = l
		dst.pixels[i+3] = a
	}
	return dst
}

var (
	base        = rgb(23, 28, 36)
	header      = rgb(43, 51, 63)
	sidebar     = rgb(28, 34, 44)
	field       = rgb(16, 21, 28)
	tileFill    = rgb(210, 216, 216)
	tileOver    = rgb(239, 243, 233)
	goldTile    = rgb(94, 74, 30)
	goldInk     = rgb(255, 244, 206)
	line        = rgb(63, 74, 90)
	quietLine   = rgb(42, 52, 65)
	brightLine  = rgb(119, 137, 154)
	ink         = rgb(240, 243, 238)
	muted       = rgb(175, 190, 202)
	dim         = rgb(138, 154, 167)
	amber       = rgb(251, 217, 62)
	hotAmber    = rgb(255, 237, 123)
	aqua        = rgb(180, 214, 218)
	terminalInk = rgb(24, 31, 38)
	faceplate   = rgb(229, 235, 233)
	plateLine   = rgb(156, 170, 178)
	dialWhite   = rgb(242, 244, 238)
)

const (
	fontUI      uint8 = 0
	fontMono    uint8 = 1
	fontDisplay uint8 = 2
	fontLatin   uint8 = 3
)

type fontKey struct {
	size, weight int
	style        uint8
	light        bool
}

type dib struct {
	dc, bitmap, previous uintptr
	pixels               []byte
	width, height        int
}

type bitmapHeader struct {
	Size              uint32
	Width, Height     int32
	Planes, Bits      uint16
	Compression       uint32
	SizeImage         uint32
	XRate, YRate      int32
	Colors, Important uint32
}

func newDIB(width, height int) *dib {
	dc := call(createDC, 0)
	if dc == 0 {
		return nil
	}
	header := bitmapHeader{Size: uint32(unsafe.Sizeof(bitmapHeader{})), Width: int32(width),
		Height: -int32(height), Planes: 1, Bits: 32}
	var memory unsafe.Pointer
	bitmap := call(createDIB, dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&memory)), 0, 0)
	if bitmap == 0 || memory == nil {
		call(deleteDC, dc)
		return nil
	}
	return &dib{
		dc: dc, bitmap: bitmap, previous: call(selectObject, dc, bitmap),
		pixels: unsafe.Slice((*byte)(memory), width*height*4),
		width:  width, height: height,
	}
}

func (b *dib) release() {
	if b != nil {
		call(selectObject, b.dc, b.previous)
		call(deleteObject, b.bitmap)
		call(deleteDC, b.dc)
	}
}

func readImage(path string) (*image.RGBA, error) {
	data, err := assets.ReadFile(path)
	if err != nil {
		return nil, err
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	result := image.NewRGBA(decoded.Bounds())
	draw.Draw(result, result.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
	return result, nil
}

func imageDIB(source *image.RGBA) *dib {
	result := newDIB(source.Bounds().Dx(), source.Bounds().Dy())
	if result == nil {
		return nil
	}
	for i := 0; i < len(result.pixels); i += 4 {
		result.pixels[i+0] = source.Pix[i+2]
		result.pixels[i+1] = source.Pix[i+1]
		result.pixels[i+2] = source.Pix[i+0]
		result.pixels[i+3] = source.Pix[i+3]
	}
	return result
}

type drawing struct {
	pressing                       bool
	scale                          float64
	dc                             uintptr
	brushes                        map[color]uintptr
	pens                           map[color]uintptr
	fonts                          map[fontKey]uintptr
	paleGlyph                      map[int]bool
	decoder                        glyphDecoder
	thumbs, enlargements           glyphCache
	buffer                         *dib
	large                          *dib
	target                         *dib
	flat                           []uint32
	dirty, wasMoving               bool
	hotID, hotTile                 int
	focus                          uintptr
	dayDial, dayPlate, dayContrast *dib
	backdrop                       *dib
	projection                     *dib
	projectionGray                 *dib
	probePlate                     *dib

	family             string
	latinFamily        string
	displayFamily      string
	rhineLatinFamily   string
	rhineDisplayFamily string
	queueText     bool
	textRuns  []panelLabel
	clips     []box
}

// loadOptionalUserFonts privately registers any .ttf/.otf font files placed
// inside ./fonts/ or %APPDATA%\KaySymbolTerminal\fonts\ (e.g. MiSans, Manrope).
func loadOptionalUserFonts() {
	if addFontResourceEx.Find() != nil {
		return
	}
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "fonts"))
	}
	if cfg, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs, filepath.Join(cfg, "KaySymbolTerminal", "fonts"))
	}
	const frPrivate = 0x10
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext == ".ttf" || ext == ".otf" || ext == ".ttc" {
				full := filepath.Join(dir, e.Name())
				call(addFontResourceEx, uintptr(unsafe.Pointer(textPointer(full))), frPrivate, 0)
			}
		}
	}
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

func newDrawing() *drawing {
	loadOptionalUserFonts()
	data, err := assets.ReadFile("assets/ui.otf")
	var count uint32
	loaded := err == nil && len(data) > 0 &&
		call(addFontMemory, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), 0, uintptr(unsafe.Pointer(&count))) != 0
	runtime.KeepAlive(data)

	// Global CJK / UI font priority matching MiSans geometric humanist style:
	// Prefers MiSans -> HarmonyOS Sans SC -> OPPO Sans -> Alibaba PuHuiTi -> Noto Sans SC
	// -> bundled Kay Terminal Sans (Noto Sans CJK SC) -> Microsoft YaHei UI.
	family := "Microsoft YaHei UI"
	for _, cand := range []string{
		"MiSans", "MiSans VF",
		"HarmonyOS Sans SC", "OPPO Sans",
		"Alibaba PuHuiTi 3.0", "Alibaba PuHuiTi 2.0",
		"Noto Sans SC", "Source Han Sans SC", "PingFang SC",
		"Kay Terminal Sans", "Microsoft YaHei UI", "Microsoft JhengHei UI",
	} {
		if cand == "Kay Terminal Sans" && !loaded {
			continue
		}
		if availableFamily(cand) {
			family = cand
			break
		}
	}

	// Global Latin / numeric UI font priority matching Manrope modern neo-grotesque style.
	latinFamily := family
	for _, cand := range []string{
		"Manrope", "Manrope Variable",
		"Plus Jakarta Sans", "DM Sans", "Inter",
		"MiSans", "HarmonyOS Sans",
		"Segoe UI Variable Text", "Segoe UI Variable Display", "Segoe UI",
	} {
		if availableFamily(cand) {
			latinFamily = cand
			break
		}
	}

	// Display condensed industrial font strictly preserved for central dial & card countdowns.
	displayFamily := latinFamily
	for _, cand := range []string{"Bahnschrift Condensed", "Bahnschrift SemiCondensed", "Bahnschrift", "Arial Narrow", "Segoe UI"} {
		if availableFamily(cand) {
			displayFamily = cand
			break
		}
	}
	// Rhine Lab Swiss Neo-Grotesk Latin & Display font priority (Helvetica Neue / Inter / Manrope / Bahnschrift).
	rhineLatin := latinFamily
	for _, cand := range []string{"Helvetica Neue", "Inter", "Manrope", "MiSans", "Segoe UI Variable Text", "Arial", "Segoe UI"} {
		if availableFamily(cand) {
			rhineLatin = cand
			break
		}
	}
	rhineDisplay := displayFamily
	for _, cand := range []string{"Helvetica Neue", "Inter", "Manrope", "Bahnschrift SemiBold", "Bahnschrift", "Segoe UI Variable Display", "Arial"} {
		if availableFamily(cand) {
			rhineDisplay = cand
			break
		}
	}
	return &drawing{family: family, latinFamily: latinFamily, displayFamily: displayFamily,
		rhineLatinFamily: rhineLatin, rhineDisplayFamily: rhineDisplay,
		scale: 1, brushes: make(map[color]uintptr), pens: make(map[color]uintptr),
		fonts: make(map[fontKey]uintptr), paleGlyph: make(map[int]bool),
	}
}

func (d *drawing) resize(scale float64) {
	if d.scale == scale {
		return
	}
	d.dirty = true
	d.scale = scale
	for key, handle := range d.fonts {
		call(deleteObject, handle)
		delete(d.fonts, key)
	}
}

func (d *drawing) dispose() {
	d.buffer.release()
	d.large.release()
	d.dayDial.release()
	d.dayPlate.release()
	d.dayContrast.release()
	d.backdrop.release()
	d.projection.release()
	d.projectionGray.release()
	d.probePlate.release()
	d.thumbs.dispose()
	d.enlargements.dispose()
	for _, brush := range d.brushes {
		call(deleteObject, brush)
	}
	for _, pen := range d.pens {
		call(deleteObject, pen)
	}
	for _, font := range d.fonts {
		call(deleteObject, font)
	}
}

func (d *drawing) px(value int) int { return int(math.Round(float64(value) * d.scale)) }

func (d *drawing) rect(b box) winRect {
	return winRect{int32(d.px(b.x)), int32(d.px(b.y)), int32(d.px(b.x + b.w)), int32(d.px(b.y + b.h))}
}

func (d *drawing) brush(value color) uintptr {
	handle := d.brushes[value]
	if handle == 0 {
		handle = call(createSolidBrush, uintptr(value))
		d.brushes[value] = handle
	}
	return handle
}

func (d *drawing) pen(value color) uintptr {
	handle := d.pens[value]
	if handle == 0 {
		width := uintptr(max(1, d.px(1)))
		handle = call(createPen, 0, width, uintptr(value))
		d.pens[value] = handle
	}
	return handle
}

func (d *drawing) font(size, weight int, mono bool) uintptr {
	style := fontUI
	if mono {
		style = fontMono
	}
	return d.fontStyled(size, weight, style)
}

func (d *drawing) fontStyled(size, weight int, style uint8) uintptr {
	key := fontKey{size, weight, style, dayMode}
	handle := d.fonts[key]
	if handle != 0 {
		return handle
	}
	family := d.family
	switch style {
	case fontDisplay:
		if dayMode && d.rhineDisplayFamily != "" {
			family = d.rhineDisplayFamily
		} else if d.displayFamily != "" {
			family = d.displayFamily
		}
	case fontLatin, fontMono:
		// Route Latin/numeric/meta runs to clean Swiss Neo-Grotesk in Rhine Lab or Manrope in Endfield.
		if dayMode && d.rhineLatinFamily != "" {
			family = d.rhineLatinFamily
		} else if d.latinFamily != "" {
			family = d.latinFamily
		}
		if size <= 10 && weight > 600 {
			weight = 600
		} else if weight >= 750 && strings.Contains(strings.ToLower(family), "manrope") {
			weight = 800
		}
	default:
		if size <= 10 && weight > 500 {
			weight = 500
		} else if weight >= 750 {
			weight = 700
		}
	}
	handle = call(createFont, signed(-max(11, d.px(size))), 0, 0, 0, uintptr(weight),
		0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(textPointer(family))))
	d.fonts[key] = handle
	return handle
}

func (d *drawing) fill(b box, fill color) {
	area := d.rect(b)
	call(fillRect, d.dc, uintptr(unsafe.Pointer(&area)), d.brush(fill))
}

func (d *drawing) border(b box, fill, stroke color) {
	d.fill(b, stroke)
	d.fill(box{b.x + 1, b.y + 1, b.w - 2, b.h - 2}, fill)
}

func (d *drawing) keyFace(b box, fill, edge color) {
	if dayMode {
		d.deviceKey(b, fill, edge)
		return
	}
	d.keyShape(b, edge)
	d.keyShape(box{b.x + 1, b.y + 1, b.w - 2, b.h - 2}, fill)
}

func (d *drawing) keyShape(b box, fill color) {
	x, y, right, bottom := int32(b.x), int32(b.y), int32(b.x+b.w), int32(b.y+b.h)
	d.shape([]point{{x + 6, y}, {right - 3, y}, {right, y + 3}, {right - 6, bottom - 2},
		{right - 9, bottom}, {x + 3, bottom}, {x, bottom - 3}}, fill)
}

// keyTopSpan / keyBottomSpan return horizontal coordinates strictly inside the
// chamfered keyShape polygon so highlights never poke past the sloped corners.
func keyTopSpan(b box) (int, int) {
	return b.x + 7, b.x + b.w - 5
}

func keyBottomSpan(b box) (int, int) {
	return b.x + 4, b.x + b.w - 10
}

func cardContour(b arcCard) [8]point {
	left, foot := int32(b.leftAt(0)), int32(b.leftAt(b.h))
	top, bottom, width := int32(b.y), int32(b.y+b.h), int32(b.w)
	return [8]point{{left + 4, top}, {left + width - 4, top}, {left + width, top + 4},
		{foot + width, bottom - 4}, {foot + width - 4, bottom}, {foot + 4, bottom},
		{foot, bottom - 4}, {left, top + 4}}
}

func (d *drawing) arcShape(b arcCard, fill color) {
	points := cardContour(b)
	d.shape(points[:], fill)
}

func (d *drawing) arcFace(b arcCard, fill, edge color) {
	d.arcShape(b, edge)
	b.x, b.y, b.w, b.h = b.x+1, b.y+1, b.w-2, b.h-2
	d.arcShape(b, fill)
}

func (d *drawing) scaledSurface(surface *dib, b box, opacity uint8) {
	if surface != nil && opacity > 0 {
		call(alphaBlend, d.dc, signed(d.px(b.x)), signed(d.px(b.y)), uintptr(d.px(b.w)), uintptr(d.px(b.h)),
			surface.dc, 0, 0, uintptr(surface.width), uintptr(surface.height), 0x01000000|uintptr(opacity)<<16)
	}
}

func (d *drawing) pushClip(b box) uintptr {
	d.clips = append(d.clips, b)
	state := call(saveDC, d.dc)
	if state != 0 {
		r := d.rect(b)
		call(intersectClip, d.dc, signed(int(r.Left)), signed(int(r.Top)), signed(int(r.Right)), signed(int(r.Bottom)))
	}
	return state
}

func (d *drawing) popClip(state uintptr) {
	d.clips = d.clips[:len(d.clips)-1]
	if state != 0 {
		call(restoreDC, d.dc, state)
	}
}

func (d *drawing) segment(x1, y1, x2, y2 int, stroke color) {
	old := call(selectObject, d.dc, d.pen(stroke))
	call(moveTo, d.dc, signed(d.px(x1)), signed(d.px(y1)), 0)
	call(lineTo, d.dc, signed(d.px(x2)), signed(d.px(y2)))
	call(selectObject, d.dc, old)
}

func (d *drawing) shape(vertices []point, fill color) {
	points := make([]point, len(vertices))
	for i, p := range vertices {
		points[i] = point{int32(d.px(int(p.X))), int32(d.px(int(p.Y)))}
	}
	oldBrush := call(selectObject, d.dc, d.brush(fill))
	oldPen := call(selectObject, d.dc, call(getStockObject, 8))
	call(polygon, d.dc, uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)))
	call(selectObject, d.dc, oldPen)
	call(selectObject, d.dc, oldBrush)
}

func (d *drawing) strokePath(points []point, stroke color) {
	var scaled [96]point
	for i, p := range points {
		scaled[i] = point{int32(d.px(int(p.X))), int32(d.px(int(p.Y)))}
	}
	old := call(selectObject, d.dc, d.pen(stroke))
	call(polyline, d.dc, uintptr(unsafe.Pointer(&scaled[0])), uintptr(len(points)))
	call(selectObject, d.dc, old)
}

func (d *drawing) oval(b box, fill color, hollow bool) {
	brush := d.brush(fill)
	if hollow {
		brush = call(getStockObject, 5)
	}
	oldBrush := call(selectObject, d.dc, brush)
	oldPen := call(selectObject, d.dc, d.pen(fill))
	rect := d.rect(b)
	call(ellipse, d.dc, signed(int(rect.Left)), signed(int(rect.Top)),
		signed(int(rect.Right)), signed(int(rect.Bottom)))
	call(selectObject, d.dc, oldPen)
	call(selectObject, d.dc, oldBrush)
}

func (d *drawing) text(value string, b box, size, weight int, mono bool, fill color, layout uintptr) {
	d.drawLabel(value, b, size, weight, mono, fill, layout|dtVCenter|dtSingleLine)
}

func (d *drawing) displayText(value string, b box, size, weight int, fill color, layout uintptr) {
	d.drawStyledLabel(value, b, size, weight, fontDisplay, fill, layout|dtVCenter|dtSingleLine)
}

// paintDialBigNumber renders high-impact bold condensed white numerals for the
// central dial (matching industrial DIN-style clock typography with circular colon dots).
func (d *drawing) paintDialBigNumber(value string, cx, cy, size int, fill color, opacity float64) {
	if len(value) == 5 && value[2] == ':' {
		halfH := size/2 + 8
		gap := max(8, size/5)
		d.displayText(value[:2], box{cx - 112, cy - halfH, 112 - gap, halfH * 2}, size, 700, fill, dtRight)
		d.displayText(value[3:], box{cx + gap, cy - halfH, 112 - gap, halfH * 2}, size, 700, fill, dtLeft)
		d.flushAA()
		dotR := max(2.8, float64(size)*0.068)
		dotDy := float64(size) * 0.165
		d.aaFillCircle(float64(cx), float64(cy)-dotDy, dotR, fill, opacity)
		d.aaFillCircle(float64(cx), float64(cy)+dotDy, dotR, fill, opacity)
		return
	}
	halfH := size/2 + 8
	d.displayText(value, box{cx - 116, cy - halfH, 232, halfH * 2}, size, 700, fill, dtCenter)
}

func (d *drawing) maskTextRuns(cover box) {
	if !d.queueText || len(d.textRuns) == 0 {
		return
	}
	kept := d.textRuns[:0]
	for _, r := range d.textRuns {
		b := r.b
		if b.x < cover.x+cover.w && b.x+b.w > cover.x && b.y < cover.y+cover.h && b.y+b.h > cover.y {
			continue
		}
		kept = append(kept, r)
	}
	clear(d.textRuns[len(kept):])
	d.textRuns = kept
}

func (d *drawing) drawLabel(value string, b box, size, weight int, mono bool, fill color, layout uintptr) {
	style := fontUI
	if mono {
		style = fontMono
	}
	d.drawStyledLabel(value, b, size, weight, style, fill, layout)
}

func (d *drawing) drawStyledLabel(value string, b box, size, weight int, style uint8, fill color, layout uintptr) {
	if value == "" {
		return
	}
	if style == fontUI && isASCII(value) {
		style = fontLatin
	}
	if d.queueText {
		r := panelLabel{value, b, size, weight, style, fill, layout, box{}}
		if len(d.clips) > 0 {
			r.clip = d.clips[len(d.clips)-1]
		}
		d.textRuns = append(d.textRuns, r)
		return
	}
	d.printLabelStyled(value, d.rect(b), size, weight, style, fill, layout)
}

func (d *drawing) printLabelStyled(value string, rect winRect, size, weight int, style uint8, fill color, layout uintptr) {
	old := call(selectObject, d.dc, d.fontStyled(size, weight, style))
	call(setBkMode, d.dc, transparent)
	call(setTextColor, d.dc, uintptr(fill))
	call(drawText, d.dc, uintptr(unsafe.Pointer(textPointer(value))), signed(-1), uintptr(unsafe.Pointer(&rect)),
		layout|dtNoPrefix|dtEllipsis)
	call(selectObject, d.dc, old)
}

type glyphEntry struct {
	index  int
	bitmap *dib
}
type glyphCache []glyphEntry

func (c glyphCache) dispose() {
	for _, e := range c {
		e.bitmap.release()
	}
}
func (d *drawing) glyphSurface(index, size int, large bool) *dib {
	cache, limit := &d.thumbs, perPage*3
	if large {
		cache, limit = &d.enlargements, 4
	}
	list := *cache
	for i, v := range list {
		if v.index == index && v.bitmap.width == size {
			copy(list[i:], list[i+1:])
			list[len(list)-1] = v
			return v.bitmap
		}
	}
	p := d.decoder.load(index)
	if p == nil {
		return nil
	}
	b := newDIB(size, size)
	if b == nil {
		return nil
	}
	sizeGlyph(b.pixels, p, size)
	if len(list) == limit {
		list[0].bitmap.release()
		copy(list, list[1:])
		list = list[:len(list)-1]
	}
	*cache = append(list, glyphEntry{index, b})
	return b
}
func (d *drawing) glyphIsPale(item *symbol) bool {
	if pale, ok := d.paleGlyph[item.atlas]; ok {
		return pale
	}
	pale := paleSymbol(d.decoder.load(item.atlas))
	d.paleGlyph[item.atlas] = pale
	return pale
}
func (d *drawing) glyphOpacity(item *symbol, x, y, size int, opacity uint8) {
	if opacity == 0 {
		return
	}
	if frame := d.glyphSurface(item.atlas, d.px(size), size > 52); frame != nil {
		d.scaledSurface(frame, box{x, y, size, size}, opacity)
		return
	}
	d.text(item.Glyph, box{x, y, size, size}, size-2, 500, false, ink, dtCenter)
}

func (d *drawing) icon(name string, x, y int, fill color) {
	d.iconSize(name, x, y, 16, fill)
}

func (d *drawing) iconSize(name string, x, y, size int, fill color) {
	unit := func(value int) int { return (value*size + 8) / 16 }
	uf := func(value int) float64 { return float64(value) * float64(size) / 16.0 }
	strokeW := max(1.05, float64(size)/13.5)
	path := func(points ...int) {
		if d.target != nil {
			d.flushAA()
			for i := 2; i < len(points); i += 2 {
				d.aaSegment(float64(x)+uf(points[i-2]), float64(y)+uf(points[i-1]), float64(x)+uf(points[i]), float64(y)+uf(points[i+1]), strokeW, fill, 1)
			}
			return
		}
		for i := 2; i < len(points); i += 2 {
			d.segment(x+unit(points[i-2]), y+unit(points[i-1]), x+unit(points[i]), y+unit(points[i+1]), fill)
		}
	}
	pixel := func(xo, yo int) {
		if d.target != nil {
			d.aaDot(float64(x)+uf(xo)+uf(1), float64(y)+uf(yo)+uf(1), max(0.9, float64(size)/14.0), fill, 1)
			return
		}
		d.fill(box{x + unit(xo), y + unit(yo), unit(2), unit(2)}, fill)
	}
	circle := func(xo, yo, w, h int) {
		if d.target != nil {
			d.aaEllipseArc(float64(x)+uf(xo)+uf(w)*0.5, float64(y)+uf(yo)+uf(h)*0.5, uf(w)*0.5, uf(h)*0.5, 0, 360, strokeW, fill, 1)
			return
		}
		d.oval(box{x + unit(xo), y + unit(yo), unit(w), unit(h)}, fill, true)
	}
	ptf := func(u, v float64) pointF { return pointF{float64(x) + u*float64(size)/16.0, float64(y) + v*float64(size)/16.0} }
	poly := func(coords ...float64) {
		pts := make([]pointF, 0, len(coords)/2)
		for i := 0; i+1 < len(coords); i += 2 {
			pts = append(pts, ptf(coords[i], coords[i+1]))
		}
		d.aaFillPolygon(pts, fill, 1)
	}
	_ = poly
	switch name {
	case "glyph":
		// Solid 4-point Endfield star + satellite dot
		poly(7.5, 1.5, 9.6, 6.2, 14.2, 8.2, 9.6, 10.2, 7.5, 14.8, 5.4, 10.2, 0.8, 8.2, 5.4, 6.2)
		d.aaFillCircle(float64(x)+13.2*float64(size)/16.0, float64(y)+3.0*float64(size)/16.0, max(1.1, float64(size)/10.5), fill, 1)
	case "memo":
		// Solid rounded checklist/memo pad with adaptive-contrast negative-space lines
		cutCol := header
		if (int(fill&255)*299+int((fill>>8)&255)*587+int((fill>>16)&255)*114)/1000 > 140 {
			cutCol = terminalInk
		}
		d.aaFillRoundedRect(float64(x)+2.2*float64(size)/16.0, float64(y)+1.8*float64(size)/16.0, 11.6*float64(size)/16.0, 12.6*float64(size)/16.0, 2.0*float64(size)/16.0, fill, 1)
		d.aaFillRoundedRect(float64(x)+4.6*float64(size)/16.0, float64(y)+5.6*float64(size)/16.0, 6.8*float64(size)/16.0, 1.6*float64(size)/16.0, 0.5*float64(size)/16.0, cutCol, 1)
		d.aaFillRoundedRect(float64(x)+4.6*float64(size)/16.0, float64(y)+9.2*float64(size)/16.0, 4.8*float64(size)/16.0, 1.6*float64(size)/16.0, 0.5*float64(size)/16.0, cutCol, 1)
	case "bell":
		// Solid reminder bell silhouette
		poly(8.0, 2.0, 11.5, 4.2, 12.6, 10.6, 14.2, 12.2, 1.8, 12.2, 3.4, 10.6, 4.5, 4.2)
		d.aaFillCircle(float64(x)+8.0*float64(size)/16.0, float64(y)+13.6*float64(size)/16.0, 1.6*float64(size)/16.0, fill, 1)
	case "deck":
		// Solid cassette deck silhouette with negative-space dual spool reels
		cutCol := header
		if (int(fill&255)*299+int((fill>>8)&255)*587+int((fill>>16)&255)*114)/1000 > 140 {
			cutCol = terminalInk
		}
		d.aaFillRoundedRect(float64(x)+1.4*float64(size)/16.0, float64(y)+3.0*float64(size)/16.0, 13.2*float64(size)/16.0, 10.0*float64(size)/16.0, 1.8*float64(size)/16.0, fill, 1)
		d.aaFillCircle(float64(x)+5.3*float64(size)/16.0, float64(y)+8.0*float64(size)/16.0, 1.85*float64(size)/16.0, cutCol, 1)
		d.aaFillCircle(float64(x)+10.7*float64(size)/16.0, float64(y)+8.0*float64(size)/16.0, 1.85*float64(size)/16.0, cutCol, 1)
		d.aaFillRoundedRect(float64(x)+5.4*float64(size)/16.0, float64(y)+7.3*float64(size)/16.0, 5.2*float64(size)/16.0, 1.4*float64(size)/16.0, 0.5*float64(size)/16.0, cutCol, 1)
	case "more":
		// Minimal three-dot / drawer expand indicator
		d.aaFillCircle(float64(x)+3.6*float64(size)/16.0, float64(y)+8.0*float64(size)/16.0, 1.45*float64(size)/16.0, fill, 1)
		d.aaFillCircle(float64(x)+8.0*float64(size)/16.0, float64(y)+8.0*float64(size)/16.0, 1.45*float64(size)/16.0, fill, 1)
		d.aaFillCircle(float64(x)+12.4*float64(size)/16.0, float64(y)+8.0*float64(size)/16.0, 1.45*float64(size)/16.0, fill, 1)
	case "slot":
		// Solid chamfered tactical diamond module with adaptive inner cutout
		cutCol := header
		if (int(fill&255)*299+int((fill>>8)&255)*587+int((fill>>16)&255)*114)/1000 > 140 {
			cutCol = terminalInk
		}
		poly(8.0, 1.4, 14.6, 8.0, 8.0, 14.6, 1.4, 8.0)
		d.aaFillRoundedRect(float64(x)+6.0*float64(size)/16.0, float64(y)+6.0*float64(size)/16.0, 4.0*float64(size)/16.0, 4.0*float64(size)/16.0, 0.7*float64(size)/16.0, cutCol, 1)
	case "light":
		circle(5, 5, 7, 7)
		for _, p := range [][4]int{{8, 0, 8, 3}, {8, 13, 8, 16}, {0, 8, 3, 8}, {13, 8, 16, 8}, {2, 2, 4, 4}, {12, 12, 14, 14}, {2, 14, 4, 12}, {12, 4, 14, 2}} {
			path(p[:]...)
		}
	case "dark":
		path(10, 1, 6, 2, 3, 5, 2, 9, 4, 13, 8, 15, 12, 14, 15, 10, 11, 11, 7, 8, 7, 4, 10, 1)
	case "swap":
		// Solid staggered bidirectional arrow blocks
		poly(2.0, 4.0, 10.2, 4.0, 10.2, 1.8, 14.6, 5.4, 10.2, 9.0, 10.2, 6.8, 2.0, 6.8)
		poly(14.0, 9.2, 5.8, 9.2, 5.8, 7.0, 1.4, 10.6, 5.8, 14.2, 5.8, 12.0, 14.0, 12.0)
	case "recent":
		circle(2, 2, 13, 13)
		path(8, 4, 8, 8, 11, 10)
	case "all":
		for _, offset := range []point{{2, 2}, {9, 2}, {2, 9}, {9, 9}} {
			d.aaFillRoundedRect(float64(x)+uf(int(offset.X)), float64(y)+uf(int(offset.Y)), 5.0*float64(size)/16.0, 5.0*float64(size)/16.0, 1.0*float64(size)/16.0, fill, 1)
		}
	case "faces":
		circle(2, 2, 13, 13)
		pixel(5, 6)
		pixel(10, 6)
		path(5, 10, 7, 12, 10, 12, 12, 10)
	case "people":
		d.aaFillCircle(float64(x)+8.0*float64(size)/16.0, float64(y)+4.6*float64(size)/16.0, 2.9*float64(size)/16.0, fill, 1)
		poly(2.5, 14.2, 2.5, 11.4, 5.2, 9.0, 10.8, 9.0, 13.5, 11.4, 13.5, 14.2)
	case "nature":
		path(3, 13, 5, 5, 14, 2, 12, 10, 6, 13, 3, 13, 2, 15)
		path(4, 12, 10, 7)
	case "food":
		path(3, 2, 3, 7, 7, 7, 7, 2)
		path(5, 2, 5, 14)
		path(12, 14, 12, 2, 10, 4, 10, 8, 12, 8)
	case "travel":
		path(4, 11, 4, 4, 6, 2, 11, 2, 13, 4, 13, 11, 11, 13, 6, 13, 4, 11)
		path(4, 8, 13, 8)
		path(6, 13, 4, 16)
		path(11, 13, 13, 16)
	case "places":
		path(3, 14, 3, 6, 8, 2, 13, 6, 13, 14, 3, 14)
		path(7, 14, 7, 9, 10, 9, 10, 14)
	case "activity":
		path(9, 2, 4, 9, 8, 9, 7, 15, 14, 7, 10, 7, 9, 2)
	case "objects":
		path(2, 6, 8, 2, 14, 6, 14, 12, 8, 15, 2, 12, 2, 6, 8, 9, 14, 6)
		path(8, 9, 8, 15)
	case "signs":
		path(2, 9, 7, 9, 10, 6, 6, 3, 2, 5)
		pixel(5, 12)
		pixel(11, 12)
	case "tech":
		path(2, 14, 8, 2, 14, 14, 2, 14)
		path(8, 6, 8, 10)
		pixel(7, 11)
	case "flags":
		path(4, 15, 4, 2, 14, 2, 12, 6, 14, 10, 4, 10)
	case "search":
		circle(1, 1, 11, 11)
		path(10, 10, 15, 15)
	case "keyboard":
		path(1, 3, 15, 3, 15, 13, 1, 13, 1, 3)
		for _, u := range []int{3, 6, 9, 12} {
			path(u, 6, u+1, 6)
			path(u, 8, u+1, 8)
		}
		path(5, 11, 11, 11)
	case "screen":
		path(1, 2, 15, 2, 15, 11, 1, 11, 1, 2)
		path(8, 11, 8, 14)
		path(4, 14, 12, 14)
		path(3, 8, 6, 5, 9, 8, 12, 5)
	case "document":
		path(3, 1, 10, 1, 14, 5, 14, 15, 3, 15, 3, 1)
		path(10, 1, 10, 5, 14, 5)
		path(5, 8, 12, 8)
		path(5, 11, 11, 11)
	case "settings":
		// Solid precision 8-tooth gear silhouette
		{
			cx := float64(x) + 8.0*float64(size)/16.0
			cy := float64(y) + 8.0*float64(size)/16.0
			d.aaFillRing(cx, cy, 5.4*float64(size)/16.0, 2.35*float64(size)/16.0, fill, 1)
			for i := range 8 {
				ang := float64(i) * math.Pi / 4
				ca, sa := math.Cos(ang), math.Sin(ang)
				pa, pb := -sa, ca
				r0, r1, hw := 4.4*float64(size)/16.0, 6.9*float64(size)/16.0, 1.35*float64(size)/16.0
				d.aaFillPolygon([]pointF{
					{cx + r0*ca - hw*pa, cy + r0*sa - hw*pb},
					{cx + r1*ca - hw*0.82*pa, cy + r1*sa - hw*0.82*pb},
					{cx + r1*ca + hw*0.82*pa, cy + r1*sa + hw*0.82*pb},
					{cx + r0*ca + hw*pa, cy + r0*sa + hw*pb},
				}, fill, 1)
			}
		}
	case "close":
		// Bold solid chamfered cross
		if d.target != nil {
			d.flushAA()
			w := max(1.85, float64(size)/8.0)
			d.aaSegment(float64(x)+uf(3), float64(y)+uf(3), float64(x)+uf(13), float64(y)+uf(13), w, fill, 1)
			d.aaSegment(float64(x)+uf(13), float64(y)+uf(3), float64(x)+uf(3), float64(y)+uf(13), w, fill, 1)
		} else {
			path(3, 3, 13, 13)
			path(13, 3, 3, 13)
		}
	case "left":
		path(10, 4, 6, 8, 10, 12)
	case "right":
		path(6, 4, 10, 8, 6, 12)
	case "up":
		path(4, 10, 8, 6, 12, 10)
	case "down":
		path(4, 6, 8, 10, 12, 6)
	case "enter":
		path(14, 3, 14, 10, 3, 10)
		path(6, 7, 3, 10, 6, 13)
	case "copy":
		path(6, 3, 14, 3, 14, 12, 6, 12, 6, 3)
		path(3, 6, 3, 15, 11, 15)
	case "check":
		path(3, 8, 7, 12, 14, 4)
	}
}

func availableFamily(name string) bool {
	dc := call(createDC, 0)
	if dc == 0 {
		return false
	}
	defer call(deleteDC, dc)
	f := call(createFont, signed(-15), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(textPointer(name))))
	if f == 0 {
		return false
	}
	old := call(selectObject, dc, f)
	var face [64]uint16
	call(proc(gdi32, "GetTextFaceW"), dc, 64, uintptr(unsafe.Pointer(&face[0])))
	call(selectObject, dc, old)
	call(deleteObject, f)
	return strings.EqualFold(syscall.UTF16ToString(face[:]), name)
}

type panelLabel struct {
	value        string
	b            box
	size, weight int
	style        uint8
	fill         color
	layout       uintptr
	clip         box
}

func (d *drawing) crispLabels(dc uintptr, t panelTilt) {
	d.queueText = false
	d.dc = dc
	for _, l := range d.textRuns {
		b := l.b
		x, y := float64(b.x)+float64(b.w)/2, float64(b.y)+float64(b.h)/2
		px, py := t.project(x, y)
		dx, dy := int32(math.Round((px-x)*d.scale)), int32(math.Round((py-y)*d.scale))
		r := d.rect(b)
		r.Left += dx
		r.Right += dx
		r.Top += dy
		r.Bottom += dy
		var state uintptr
		if l.clip.w != 0 {
			c := l.clip
			_, top := t.project(x, float64(c.y))
			_, bottom := t.project(x, float64(c.y+c.h))
			state = call(saveDC, dc)
			if state != 0 {
				call(intersectClip, dc, signed(d.px(c.x)-12), signed(int(math.Round(top*d.scale))), signed(d.px(c.x+c.w)+12), signed(int(math.Round(bottom*d.scale))))
			}
		}
		d.printLabelStyled(l.value, r, l.size, l.weight, l.style, l.fill, l.layout)
		if state != 0 {
			call(restoreDC, dc, state)
		}
	}
	// Retain the device-independent label list until the next scene change.
}
