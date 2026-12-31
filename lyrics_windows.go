package main

import (
	"fmt"
	"math"
	"time"
	"unsafe"
)

const (
	lyricClass = "KaySymbolTerminal.Lyric"
	lyricFullW = 292
	lyricFullH = 44
	lyricMiniW = 240
	lyricMiniH = 28
)

var (
	lyricBtnPrev = box{lyricFullW - 60, 4, 17, 16}
	lyricBtnPlay = box{lyricFullW - 41, 4, 17, 16}
	lyricBtnNext = box{lyricFullW - 22, 4, 17, 16}
)

type lyricOverlayState struct {
	window      uintptr
	dib         *dib
	textDIB     *dib
	visible     bool
	hovering    bool
	hoverX      int
	hoverY      int
	scale       float64
	lastKey     string
	lastX       int
	lastY       int
	lastW       int
	lastH       int
	compact     bool
	lastLineIdx int
	lineSince   time.Time
}

func lyricProcedure(window, msg, w, l uintptr) uintptr {
	a := app
	if a == nil {
		return call(defWindow, window, msg, w, l)
	}
	switch msg {
	case wmMouseActivate:
		return 3 // MA_NOACTIVATE
	case wmEraseBackground:
		return 1
	case wmMouseMove:
		pt := messagePoint(l)
		sc := max(1.0, a.lyric.scale)
		a.lyric.hovering = true
		a.lyric.hoverX = int(math.Round(float64(pt.X) / sc))
		a.lyric.hoverY = int(math.Round(float64(pt.Y) / sc))
		call(setCursor, a.hand)
		a.lyric.lastKey = ""
		a.updateLyricOverlay(time.Now())
		return 0
	case wmLButtonUp:
		pt := messagePoint(l)
		sc := max(1.0, a.lyric.scale)
		lx := int(math.Round(float64(pt.X) / sc))
		ly := int(math.Round(float64(pt.Y) / sc))
		a.handleLyricOverlayClick(lx, ly)
		return 0
	}
	return call(defWindow, window, msg, w, l)
}

func (a *application) ensureLyricWindow() bool {
	if a.lyric.window != 0 {
		return true
	}
	ex := uintptr(wsExToolWindow | wsExNoActivate | wsExLayered)
	if a.shouldBeTopmost() {
		ex |= wsExTopmost
	}
	a.lyric.window = a.create(lyricClass, "KayDeck Lyrics", ex, wsPopup, 0, 0)
	return a.lyric.window != 0
}

func (a *application) releaseLyricWindow() {
	if a.lyric.window != 0 {
		call(destroyWindow, a.lyric.window)
		a.lyric.window = 0
	}
	a.lyric.dib.release()
	a.lyric.dib = nil
	a.lyric.textDIB.release()
	a.lyric.textDIB = nil
	a.lyric.visible = false
	a.lyric.lastKey = ""
}

func (a *application) lyricControlBoxes(compact bool) (prevB, playB, nextB box) {
	if compact {
		return box{lyricMiniW - 60, 6, 17, 16}, box{lyricMiniW - 41, 6, 17, 16}, box{lyricMiniW - 22, 6, 17, 16}
	}
	return lyricBtnPrev, lyricBtnPlay, lyricBtnNext
}

func (a *application) handleLyricOverlayClick(x, y int) {
	now := time.Now()
	prevB, playB, nextB := a.lyricControlBoxes(a.lyric.compact)
	switch {
	case prevB.inside(x, y):
		playTapeSFX(tapeSFXClick)
		a.tapePrevTrackAction()
	case playB.inside(x, y):
		playTapeSFX(tapeSFXClick)
		a.toggleTapePlayPause(now)
	case nextB.inside(x, y):
		playTapeSFX(tapeSFXClick)
		a.tapeNextTrackAction()
	default:
		if !a.opened {
			a.openPanel(true, false)
		}
		a.activateNavModule(navDeck, now)
		a.focusPanel()
	}
	a.lyric.lastKey = ""
	a.updateLyricOverlay(now)
}

// updateLyricOverlay positions & renders the crisp 2x-supersampled OLED song/lyric sub-window
// directly centered 4px beneath Kay's clockPlate, with smooth marquee for long lyric lines.
func (a *application) updateLyricOverlay(now time.Time) {
	shouldShow := !a.prefs.HideBuddyLyrics &&
		a.buddy != 0 &&
		!a.dock.parked() &&
		!a.tape.ejected &&
		a.tape.hasAudioFile &&
		(a.tape.playing || a.tape.audioPaused)

	if !shouldShow {
		if a.lyric.visible && a.lyric.window != 0 {
			call(showWindow, a.lyric.window, swHide)
			a.lyric.visible = false
			a.lyric.hovering = false
		}
		return
	}
	if !a.ensureLyricWindow() {
		return
	}

	bounds := windowBounds(a.buddy)
	mon := windowMonitor(a.buddy)
	area := workArea(mon)
	scale := float64(max(a.buddyDPI, 96)) / 96.0
	a.lyric.scale = scale

	curPt := cursorPosition()
	if a.lyric.visible {
		lBounds := windowBounds(a.lyric.window)
		if lBounds.contains(curPt) {
			a.lyric.hovering = true
			a.lyric.hoverX = int(math.Round(float64(curPt.X-lBounds.Left) / scale))
			a.lyric.hoverY = int(math.Round(float64(curPt.Y-lBounds.Top) / scale))
		} else if a.lyric.hovering {
			a.lyric.hovering = false
			a.lyric.hoverX, a.lyric.hoverY = -1, -1
		}
	}

	tr := a.tape.currentTrack()
	posMs := a.tape.currentPosMs()
	hasLyrics := a.tape.lyrics.valid()
	lyricTxt := ""
	lyricIdx := -1
	if hasLyrics {
		lyricTxt, lyricIdx = a.tape.lyrics.lineAt(posMs)
	}
	if lyricIdx != a.lyric.lastLineIdx {
		a.lyric.lastLineIdx = lyricIdx
		a.lyric.lineSince = now
	}
	compact := !hasLyrics
	a.lyric.compact = compact

	logW, logH := lyricFullW, lyricFullH
	if compact {
		logW, logH = lyricMiniW, lyricMiniH
	}
	w := int(math.Round(float64(logW) * scale))
	h := int(math.Round(float64(logH) * scale))

	buddyCX := int(bounds.Left+bounds.Right) / 2
	x := clamp(buddyCX-w/2, int(area.Left)+6, max(int(area.Left)+6, int(area.Right)-w-6))
	y := int(bounds.Bottom) + int(math.Round(4.0*scale))
	if y+h > int(area.Bottom)-4 {
		y = max(int(area.Top)+4, int(bounds.Top)-h-int(math.Round(4.0*scale)))
	}

	// Compute smooth marquee scroll step (updated at ~20Hz only when lyric overflows)
	scrollBucket := 0
	scrollSec := 0.0
	if !compact && !a.prefs.ReduceMotion && !a.lyric.lineSince.IsZero() {
		el := now.Sub(a.lyric.lineSince).Seconds()
		if el > 1.15 {
			scrollSec = el - 1.15
			scrollBucket = int(scrollSec * 18.0)
		}
	}
	eqFrame := 0
	if a.tape.playing && !a.prefs.ReduceMotion {
		eqFrame = int(now.UnixMilli()/120) % 12
	}
	progBucket := int(math.Round(clamp01(a.tape.tapePos) * 140.0))
	key := fmt.Sprintf("%s|%d|%v|%v|%v|%d|%d|%v|%d|%d|%d|%d",
		tr.Title, lyricIdx, a.tape.playing, a.tape.vocalOn, a.lyric.hovering, a.lyric.hoverX/4, a.lyric.hoverY/4, dayMode, eqFrame, progBucket, scrollBucket, w)

	posChanged := x != a.lyric.lastX || y != a.lyric.lastY || w != a.lyric.lastW || h != a.lyric.lastH
	if a.lyric.visible && !posChanged && a.lyric.lastKey == key {
		return
	}
	a.lyric.lastKey = key
	a.lyric.lastX, a.lyric.lastY, a.lyric.lastW, a.lyric.lastH = x, y, w, h

	if a.lyric.dib == nil || a.lyric.dib.width != w || a.lyric.dib.height != h {
		a.lyric.dib.release()
		a.lyric.dib = newDIB(w, h)
		if a.lyric.dib == nil {
			return
		}
	}
	clear(a.lyric.dib.pixels)

	// Draw crisp semi-transparent OLED shell matching Kay's clockPlate
	c := buddyCanvas{dib: a.lyric.dib, scale: scale, opacity: 255}
	brR, brG, brB := uint8(108), uint8(124), uint8(138)
	accR, accG, accB := uint8(245), uint8(190), uint8(68)
	titleR, titleG, titleB := uint8(168), uint8(216), uint8(224) // Calm silver-cyan (low glare)
	if dayMode {
		brR, brG, brB = 78, 84, 90
		accR, accG, accB = 226, 86, 18
		titleR, titleG, titleB = 246, 168, 108 // Calm warm lab-orange (eliminates neon acid-green bloom!)
	}
	if a.lyric.hovering {
		brR, brG, brB = accR, accG, accB
	}
	c.roundBoxAA(1, 1, float64(logW-2), float64(logH-2), 5.5, 1.0, 12, 16, 22, 232, brR, brG, brB, 235)
	c.roundBoxAA(3, 3, float64(logW-6), float64(logH-6), 3.5, 0.6, 9, 12, 18, 185, 42, 52, 64, 150)
	c.rect(3, 6, 2, logH-12, accR, accG, accB, 235)

	// Bottom ultra-thin 2px progress bar
	railW := logW - 14
	c.rect(7, logH-5, railW, 2, 42, 50, 60, 180)
	fillW := max(2, int(math.Round(float64(railW)*clamp01(a.tape.tapePos))))
	c.rect(7, logH-5, fillW, 2, accR, accG, accB, 240)

	// Left animated 3-bar mini EQ
	for k := 0; k < 3; k++ {
		bh := 3
		if a.tape.playing {
			if a.prefs.ReduceMotion {
				bh = 4 + (k%2)*3
			} else {
				bh = 3 + int(math.Round((0.5+0.5*math.Sin(float64(eqFrame)*0.7+float64(k)*1.8))*6.0))
			}
		}
		eqY := 15 - bh
		if compact {
			eqY = 17 - bh
		}
		colR, colG, colB := accR, accG, accB
		if !a.tape.playing {
			colR, colG, colB = 136, 146, 156
		}
		c.rect(10+k*3, eqY, 2, bh, colR, colG, colB, 240)
	}

	titleRight := logW - 10
	if a.lyric.hovering {
		titleRight = logW - 66
	}
	titleStr := tr.Title
	if tr.hasDualStem() {
		if a.tape.vocalOn {
			titleStr += " · VOCAL"
		} else {
			titleStr += " · INST"
		}
	}
	if compact {
		a.drawLayeredAlphaText(titleStr, box{24, 4, max(40, titleRight-24), 18}, 12, 550, 244, 247, 245, 250, 0)
	} else {
		a.drawLayeredAlphaText(titleStr, box{24, 3, max(40, titleRight-24), 16}, 10.5, 550, titleR, titleG, titleB, 240, 0)
		a.drawLayeredAlphaText(lyricTxt, box{10, 19, logW - 20, 18}, 12.0, 500, 248, 250, 248, 255, scrollSec)
	}

	if a.lyric.hovering {
		prevB, playB, nextB := a.lyricControlBoxes(compact)
		drawMicro := func(b box, kind string) {
			hov := b.inside(a.lyric.hoverX, a.lyric.hoverY)
			bgR, bgG, bgB, bgA := uint8(28), uint8(34), uint8(42), uint8(225)
			fgR, fgG, fgB := uint8(226), uint8(234), uint8(240)
			if hov {
				bgR, bgG, bgB, bgA = accR, accG, accB, 245
				fgR, fgG, fgB = 18, 21, 26
			}
			c.roundBoxAA(float64(b.x), float64(b.y), float64(b.w), float64(b.h), 2.5, 0.7, bgR, bgG, bgB, bgA, brR, brG, brB, 190)
			mx := float64(b.x) + float64(b.w)*0.5
			my := float64(b.y) + float64(b.h)*0.5
			switch kind {
			case "prev":
				c.aaSeg(mx+2.2, my-3.0, mx-2.2, my, 1.3, fgR, fgG, fgB, 250)
				c.aaSeg(mx-2.2, my, mx+2.2, my+3.0, 1.3, fgR, fgG, fgB, 250)
			case "next":
				c.aaSeg(mx-2.2, my-3.0, mx+2.2, my, 1.3, fgR, fgG, fgB, 250)
				c.aaSeg(mx+2.2, my, mx-2.2, my+3.0, 1.3, fgR, fgG, fgB, 250)
			case "pause":
				c.aaSeg(mx-2.0, my-3.0, mx-2.0, my+3.0, 1.6, fgR, fgG, fgB, 250)
				c.aaSeg(mx+2.0, my-3.0, mx+2.0, my+3.0, 1.6, fgR, fgG, fgB, 250)
			case "play":
				c.aaSeg(mx-2.0, my-3.0, mx+2.6, my, 1.5, fgR, fgG, fgB, 250)
				c.aaSeg(mx+2.6, my, mx-2.0, my+3.0, 1.5, fgR, fgG, fgB, 250)
				c.aaSeg(mx-2.0, my-3.0, mx-2.0, my+3.0, 1.3, fgR, fgG, fgB, 250)
			}
		}
		drawMicro(prevB, "prev")
		if a.tape.playing {
			drawMicro(playB, "pause")
		} else {
			drawMicro(playB, "play")
		}
		drawMicro(nextB, "next")
	}

	to := point{int32(x), int32(y)}
	size := nativeSize{int32(w), int32(h)}
	from := point{}
	blend := uint32(255)<<16 | 0x01000000
	call(updateLayered, a.lyric.window, 0, uintptr(unsafe.Pointer(&to)), uintptr(unsafe.Pointer(&size)), a.lyric.dib.dc, uintptr(unsafe.Pointer(&from)), 0, uintptr(unsafe.Pointer(&blend)), 2)

	if !a.lyric.visible {
		call(setWindowPos, a.lyric.window, a.zOrder(), signed(x), signed(y), uintptr(w), uintptr(h), swpNoActivate)
		call(showWindow, a.lyric.window, swShowNoActivate)
		a.lyric.visible = true
	} else if posChanged {
		call(setWindowPos, a.lyric.window, a.zOrder(), signed(x), signed(y), uintptr(w), uintptr(h), swpNoActivate)
	}
}

// drawLayeredAlphaText renders ultra-crisp text on a 2x-supersampled offscreen DIB using
// proper Latin/CJK font selection, true Rec.601 luminance downsampling + optical gamma 1.25
// (zero bold bloating or muddy strokes), and automatic smooth marquee scrolling when overflowing.
func (a *application) drawLayeredAlphaText(text string, b box, size float64, weight int, r, g, bl, alpha uint8, scrollSec float64) {
	if text == "" || a.lyric.dib == nil || a.draw == nil {
		return
	}
	sc := max(1.0, a.lyric.scale)
	pw := max(4, int(math.Round(float64(b.w)*sc)))
	ph := max(4, int(math.Round(float64(b.h)*sc)))

	// 2x supersampling buffer dimensions
	ssW := pw * 2
	ssH := ph * 2
	if a.lyric.textDIB == nil || a.lyric.textDIB.width < ssW || a.lyric.textDIB.height < ssH {
		a.lyric.textDIB.release()
		a.lyric.textDIB = newDIB(max(ssW, 760), max(ssH, 64))
		if a.lyric.textDIB == nil {
			return
		}
	}
	td := a.lyric.textDIB
	clear(td.pixels)

	// Select clean Latin font for ASCII English lyrics, CJK font for Chinese/mixed text!
	family := a.draw.family
	if isASCII(text) {
		if dayMode && a.draw.rhineLatinFamily != "" {
			family = a.draw.rhineLatinFamily
		} else if a.draw.latinFamily != "" {
			family = a.draw.latinFamily
		}
	}
	if family == "" {
		family = "Segoe UI"
	}

	fH := max(18, int(math.Round(size*sc*2.0)))
	font := call(createFont, signed(-fH), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 4, 0, uintptr(unsafe.Pointer(textPointer(family))))
	if font == 0 {
		return
	}
	defer call(deleteObject, font)

	oldF := call(selectObject, td.dc, font)
	call(setBkMode, td.dc, transparent)
	call(setTextColor, td.dc, uintptr(rgb(255, 255, 255)))

	// Measure true pixel width at 2x to decide whether smooth marquee scroll is needed
	utf16Len := len([]rune(text))
	var sz nativeSize
	textW2x := ssW
	if getTextExtentPoint32W.Find() == nil && utf16Len > 0 {
		u16 := utf16Text(text)
		if len(u16) > 1 && call(getTextExtentPoint32W, td.dc, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), uintptr(unsafe.Pointer(&sz))) != 0 {
			textW2x = int(sz.Width)
		}
	}

	flags := uintptr(dtLeft | dtVCenter | dtSingleLine | dtNoPrefix)
	rc := winRect{0, 0, int32(ssW), int32(ssH)}
	if textW2x > ssW+4 && scrollSec > 0 {
		overflow := textW2x - ssW + int(math.Round(16.0*sc))
		pxPerSec := 52.0 * sc // 26 logical px/sec at 2x -> gentle readable marquee
		shift := int(math.Round(scrollSec * pxPerSec))
		if shift > overflow {
			shift = overflow
		}
		rc.Left = int32(-shift)
		rc.Right = int32(textW2x + 32)
	} else if textW2x > ssW+4 {
		flags |= dtEllipsis
	}

	call(drawText, td.dc, uintptr(unsafe.Pointer(textPointer(text))), signed(-1), uintptr(unsafe.Pointer(&rc)), flags)
	call(selectObject, td.dc, oldF)
	call(gdiFlush)

	// 2x2 box downsample + optical gamma 1.25 (keeps strokes razor-sharp and never bloated!)
	dst := buddyCanvas{dib: a.lyric.dib, scale: sc, opacity: 255}
	ox := int(math.Round(float64(b.x) * sc))
	oy := int(math.Round(float64(b.y) * sc))
	stride := td.width * 4

	for y := 0; y < ph; y++ {
		dy := oy + y
		if dy < 0 || dy >= a.lyric.dib.height {
			continue
		}
		r0 := (y * 2) * stride
		r1 := (y*2 + 1) * stride
		for x := 0; x < pw; x++ {
			dx := ox + x
			if dx < 0 || dx >= a.lyric.dib.width {
				continue
			}
			c0 := (x * 2) * 4
			c1 := (x*2 + 1) * 4
			// Average luminance across the 2x2 supersample quad
			sum := int(td.pixels[r0+c0])*114 + int(td.pixels[r0+c0+1])*587 + int(td.pixels[r0+c0+2])*299 +
				int(td.pixels[r0+c1])*114 + int(td.pixels[r0+c1+1])*587 + int(td.pixels[r0+c1+2])*299 +
				int(td.pixels[r1+c0])*114 + int(td.pixels[r1+c0+1])*587 + int(td.pixels[r1+c0+2])*299 +
				int(td.pixels[r1+c1])*114 + int(td.pixels[r1+c1+1])*587 + int(td.pixels[r1+c1+2])*299
			if sum == 0 {
				continue
			}
			norm := float64(sum) / (4.0 * 1000.0 * 255.0)
			// Optical gamma 1.25 prevents light-on-dark stroke bloom
			covF := math.Pow(norm, 1.25)
			cov := uint8(math.Round(covF * float64(alpha)))
			if cov > 0 {
				dst.over(dx, dy, bl, g, r, cov)
			}
		}
	}
}
