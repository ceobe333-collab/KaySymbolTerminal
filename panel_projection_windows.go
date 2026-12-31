package main

import (
	"math"
	"time"
	"unsafe"
)

const (
	panelTransitionDuration = 210 * time.Millisecond
	clickFlashDuration      = 170 * time.Millisecond
	navDrawerDuration       = 150 * time.Millisecond
	switchTweenDuration     = 140 * time.Millisecond
)

type panelTransitionState struct {
	active     bool
	started    time.Time
	duration   time.Duration
	clip       box // logical panel coordinates
	dir        int // +1 slides incoming from right, -1 from left
	fromPixels []uint32
	toPixels   []uint32
	fromW      int
	fromH      int
}

func (a *application) beginPanelTransition(clip box, dir int, now time.Time) {
	if a.prefs.ReduceMotion || !a.opened || a.draw == nil || a.draw.buffer == nil {
		a.panelTrans.active = false
		return
	}
	src := a.draw.buffer.pixels32()
	if len(src) == 0 {
		return
	}
	if dir == 0 {
		dir = 1
	}
	if cap(a.panelTrans.fromPixels) < len(src) {
		a.panelTrans.fromPixels = make([]uint32, len(src))
	} else {
		a.panelTrans.fromPixels = a.panelTrans.fromPixels[:len(src)]
	}
	copy(a.panelTrans.fromPixels, src)
	a.panelTrans.fromW = a.draw.buffer.width
	a.panelTrans.fromH = a.draw.buffer.height
	a.panelTrans.clip = clip
	a.panelTrans.dir = dir
	a.panelTrans.started = now
	a.panelTrans.duration = panelTransitionDuration
	a.panelTrans.active = true
}

func (a *application) triggerClickFlash(b box, now time.Time) {
	if a.prefs.ReduceMotion {
		return
	}
	a.clickFlashBox = b
	a.clickFlashAt = now
}

func (a *application) clickFlashActive(now time.Time) bool {
	return !a.prefs.ReduceMotion && !a.clickFlashAt.IsZero() && now.Sub(a.clickFlashAt) < clickFlashDuration
}

func (a *application) switchTweensActive(now time.Time) bool {
	if a.prefs.ReduceMotion || len(a.switchTweens) == 0 {
		return false
	}
	for _, tw := range a.switchTweens {
		if tw.active(now) {
			return true
		}
	}
	return false
}

func (a *application) switchProgress(key string, on bool, now time.Time) float64 {
	target := 0.0
	if on {
		target = 1.0
	}
	if a.prefs.ReduceMotion {
		return target
	}
	if a.switchTweens == nil {
		a.switchTweens = make(map[string]panelTween, 12)
	}
	tw, ok := a.switchTweens[key]
	if !ok {
		tw.jump(target)
		a.switchTweens[key] = tw
		return target
	}
	if tw.target != target {
		tw.move(now, target, switchTweenDuration)
		a.switchTweens[key] = tw
	}
	return clamp01(tw.at(now))
}

func (a *application) compositePanelTransition(now time.Time) {
	pt := &a.panelTrans
	if !pt.active || a.draw == nil || a.draw.buffer == nil {
		return
	}
	dst := a.draw.buffer.pixels32()
	w, h := a.draw.buffer.width, a.draw.buffer.height
	if w != pt.fromW || h != pt.fromH || len(pt.fromPixels) != len(dst) {
		pt.active = false
		return
	}
	t := uiProgress(now, pt.started, 0, pt.duration)
	if t >= 1.0 {
		pt.active = false
		return
	}
	e := uiEase(t)
	d := a.draw
	x0 := clamp(d.px(pt.clip.x), 0, w)
	y0 := clamp(d.px(pt.clip.y), 0, h)
	x1 := clamp(d.px(pt.clip.x+pt.clip.w), x0, w)
	y1 := clamp(d.px(pt.clip.y+pt.clip.h), y0, h)
	cw, ch := x1-x0, y1-y0
	if cw <= 0 || ch <= 0 {
		pt.active = false
		return
	}
	need := cw * ch
	if cap(pt.toPixels) < need {
		pt.toPixels = make([]uint32, need)
	} else {
		pt.toPixels = pt.toPixels[:need]
	}
	for row := 0; row < ch; row++ {
		copy(pt.toPixels[row*cw:(row+1)*cw], dst[(y0+row)*w+x0:(y0+row)*w+x1])
	}

	maxShift := float64(max(12, d.px(32)))
	outDx := int(math.Round(float64(-pt.dir) * maxShift * e))
	inDx := int(math.Round(float64(pt.dir) * maxShift * (1.0 - e)))
	fracIn := uint32(math.Round(e * 256.0))
	if fracIn > 256 {
		fracIn = 256
	}
	fromPx := pt.fromPixels
	toPx := pt.toPixels

	for row := 0; row < ch; row++ {
		py := y0 + row
		dstRow := py * w
		toRow := row * cw
		for col := 0; col < cw; col++ {
			// Sample outgoing snapshot shifted out
			origX := clamp(x0+col-outDx, x0, x1-1)
			srcOut := fromPx[dstRow+origX]
			// Sample incoming snapshot shifted in
			inCol := clamp(col-inDx, 0, cw-1)
			srcIn := toPx[toRow+inCol]
			dst[dstRow+x0+col] = blendRGB(srcOut, srcIn, fracIn)
		}
	}

	// Subtle Endfield kinetic amber scan highlight gliding across top edge of transitioned area
	scanAlpha := math.Sin(t*math.Pi) * 0.72
	if scanAlpha > 0.02 && y0+1 < h {
		barW := max(24, cw/4)
		center := x0 + int(math.Round(float64(cw)*e))
		if pt.dir < 0 {
			center = x1 - int(math.Round(float64(cw)*e))
		}
		bx0 := clamp(center-barW/2, x0, x1)
		bx1 := clamp(center+barW/2, x0, x1)
		sr, sg, sb := uint8(245), uint8(190), uint8(68)
		if dayMode {
			sr, sg, sb = 226, 86, 18
		}
		for py := y0; py < min(h, y0+2); py++ {
			rowOff := py * w
			for px := bx0; px < bx1; px++ {
				dst[rowOff+px] = blendPixel32(dst[rowOff+px], sr, sg, sb, scanAlpha)
			}
		}
	}
}

func (b *dib) pixels32() []uint32 {
	return unsafe.Slice((*uint32)(unsafe.Pointer(&b.pixels[0])), b.width*b.height)
}

func (d *drawing) prepareArtwork(w, h int) {
	if d.buffer != nil && d.buffer.width == w && d.buffer.height == h {
		return
	}
	d.dirty = true
	d.buffer.release()
	d.large.release()
	d.large = nil
	d.buffer = newDIB(w, h)
	d.flat = nil
	if d.buffer == nil {
		return
	}
	d.flat = make([]uint32, w*h)
	// Bound the staging DIB on large/very high DPI displays. Such displays
	// already render the artwork with more than 2 device pixels per UI unit.
	if w*h <= 760000 {
		d.large = newDIB(w*2, h*2)
	}
	for k, handle := range d.pens {
		call(deleteObject, handle)
		delete(d.pens, k)
	}
}

func (a *application) sceneMoving(now time.Time) bool {
	m := &a.pickerMotion
	if a.panelTrans.active {
		if now.Sub(a.panelTrans.started) >= a.panelTrans.duration {
			a.panelTrans.active = false
		} else {
			return true
		}
	}
	if a.navDrawerTween.active(now) || a.clickFlashActive(now) || a.switchTweensActive(now) {
		return true
	}
	if a.tapeDeckAnimating(now) {
		return true
	}
	if a.memoMode && !a.settings && !a.prefs.ReduceMotion && a.memos.animating(now, false) {
		return true
	}
	if a.converting && now.Sub(a.convert.copied) < tileFlashDuration {
		return true
	}
	if m.tilesAnimating(now, a.prefs.ReduceMotion) {
		return true
	}
	if a.prefs.ReduceMotion {
		return false
	}
	return now.Sub(m.opened) < openDuration || now.Sub(m.switched) < categoryDuration ||
		now.Sub(m.inspected) < linkDuration || m.page.active(now) || m.rail.active(now) || m.categoryScroll.active(now) || m.dialSwitch.active(now) || m.modeSlide.active(now)
}

func (a *application) hoverID(now time.Time) int {
	x, y := a.hoverX, a.hoverY
	if a.inWork() && workBack.inside(x, y) {
		return 991
	}
	if x < 0 || y < 0 {
		return -1
	}
	if v := a.motion().categoryAt(x, y, now); v >= 0 && v < a.railCount() {
		return 100 + v
	}
	hdr := a.headerLayout(now)
	if a.navDrawerMode != navDrawerClosed {
		if id := a.navDrawerHoverID(hdr, x, y); id >= 0 {
			return id
		}
	}
	for i, b := range [...]box{hdr.pinned[0], hdr.pinned[1], hdr.pinned[2], hdr.expand, hdr.settings, closeKey} {
		if b.inside(x, y) {
			return 200 + i
		}
	}
	var controls []box
	switch {
	case a.settings:
		controls = a.activeSettingsTargets(now)
	case a.deckMode:
		if a.tape.stage == deckStageTape {
			if slot := a.tape.rackHitSlot(x, y, now, a.prefs.ReduceMotion); slot >= 0 {
				return 340 + slot
			}
		}
		if a.tape.stage == deckStageSynth {
			if slot, _, _, _ := a.synth.hitKeybed(x, y); slot >= 0 {
				return 360 + slot
			}
		}
		controls = deckStudioControlBoxes(a.tape.stage, a.synth.voice, a.synth.stripMode)
	case a.standby:
		controls = []box{slotToolCardBox(0), standbyBackKey}
	case a.memoMode:
		if a.memos.subTab == memoTabTimer {
			if timerStartPusher().onKey(x, y) {
				return 350
			}
			if timerResetPusher().onKey(x, y) {
				return 351
			}
		}
		controls = make([]box, 0, 128)
		if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose && a.memos.calendarOpen {
			controls = append(controls, memoCalPrevBtn, memoCalNextBtn, memoCalTodayBtn, memoCalTomorrowBtn, memoCalCloseBtn, memoComposeCalBtn)
			for r := 0; r < 6; r++ {
				for c := 0; c < 7; c++ {
					controls = append(controls, memoCalCellBox(r, c))
				}
			}
		} else if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose && a.memos.catManageOpen {
			controls = append(controls, memoCatDoneBtn, memoCatSubmitBtn, memoCatPrevBtn, memoCatNextBtn, memoComposeCancelKey, memoComposeConfirmKey)
			for i := 0; i < memoCatManagePerPage; i++ {
				controls = append(controls, memoCatRenameBtn(i), memoCatDeleteBtn(i))
			}
		} else {
			for i := 0; i < memoPerPage; i++ {
				controls = append(controls, memoEventDetailBtn(i), worldCityPrimaryBtn(i), worldCityDeleteBtn(i), dailyHabitEditBtn(i), memoCardBox(i), worldAddCardBox(i))
			}
			for i := 0; i < 4; i++ {
				controls = append(controls, timerPresetBox(i), dailyEditorSlotSeg(i))
			}
			for i := 0; i < 6; i++ {
				controls = append(controls, timerAdjustBox(i))
			}
			for i := 0; i < 4; i++ {
				controls = append(controls, memoComposeQuickPill(i))
			}
			_, visCount, paged := a.memos.railWindow()
			for i := 0; i < visCount; i++ {
				controls = append(controls, memoComposeTypeSegPaged(i, visCount, paged))
			}
			controls = append(controls, memoDialAddBtn, memoFilterBtn, memoDailyToggleBtn, timerModeCountdown, timerModeStopwatch,
				memoDetailBackKey, memoDetailEditKey, memoDetailTypeKey, memoDetailUrgKey, memoDetailTitleKey, memoDetailTimeKey, memoDetailLeadKey,
				memoDetailDoneKey, memoDetailSnoozeKey, memoDetailDelKey,
				memoComposeTimeFrame, memoComposeCalBtn, memoComposeTitleFrame, memoComposeCatManageBtn, memoComposeCatPrevBtn, memoComposeCatNextBtn, memoComposeSliderBox, memoComposeUrgKnob, memoComposeLeadKnob,
				memoComposeCancelKey, memoComposeConfirmKey, dailyEditCancelKey, dailyEditDelKey, dailyEditConfirmKey, previousKey, nextKey)
		}
	case a.converting:
		for i := range scripts {
			if sourceKey(i).inside(x, y) {
				return 300 + i
			}
		}
		controls = []box{headerRegionalBox(hdr), exchangeKey, highlightKey, copyTextKey, clearTextKey, pasteTextKey}
	default:
		controls = []box{hdr.clear, previousKey, nextKey, copyKey, insertKey, categoryPrev, categoryNext, hdr.search}
	}
	for i, b := range controls {
		if b.inside(x, y) {
			return 400 + i
		}
	}
	return -1
}

func (a *application) compositePanel(now time.Time, surface uintptr) {
	d := a.draw
	if d.buffer == nil {
		a.desk.flash(now, a.ui("绘制内存不足，请减小显示尺寸", "Insufficient display memory"))
		return
	}
	moving := a.sceneMoving(now)
	token := a.hoverID(now)
	pressed := keyHeld(vkLButton) && a.pickerHover
	m := a.pickerMotion
	ambientDue := a.ambientDue(now)
	changed := d.dirty || moving || ambientDue || d.wasMoving || d.hotID != token || d.pressing != pressed || d.hotTile != m.hoveredTile || d.focus != call(getFocus)
	d.wasMoving = moving
	// Flush pending GDI reads of the previous BitBlt before workers touch memory.
	call(gdiFlush)
	if changed {
		d.dirty = false
		if ambientDue {
			a.lastAmbient = now
		}
		d.hotID, d.hotTile, d.pressing, d.focus = token, m.hoveredTile, pressed, call(getFocus)
		d.queueText = true
		clear(d.textRuns)
		d.textRuns = d.textRuns[:0]
		d.dc = d.buffer.dc
		d.target = d.buffer
		if d.large != nil {
			d.dc = d.large.dc
			d.target = d.large
			d.scale = a.panelScale * 2
		}
		a.drawPanel(now)
		d.target = nil
		d.scale = a.panelScale
		call(gdiFlush)
		if d.large != nil {
			resolveArtwork(d.flat, d.large.pixels32(), d.buffer.width, d.buffer.height)
		} else {
			copy(d.flat, d.buffer.pixels32())
		}
	}
	projectArtwork(d.buffer.pixels32(), d.flat, d.buffer.width, d.buffer.height, a.panelTilt, a.panelScale)
	d.crispLabels(d.buffer.dc, a.panelTilt)
	if a.themeTrans.active {
		call(gdiFlush)
		a.compositeThemeTransition(now)
	}
	if a.panelTrans.active {
		call(gdiFlush)
		a.compositePanelTransition(now)
	}
	ox, oy := a.workOffset()
	call(bitBlt, surface, signed(ox), signed(oy), uintptr(d.buffer.width), uintptr(d.buffer.height), d.buffer.dc, 0, 0, srccopy)
}
