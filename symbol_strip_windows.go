package main

import (
	"math"
	"time"
	"unsafe"
)

const stripW = 528
const stripH = 166
const stripCount = 9

var stripEdit = box{27, 22, 302, 25}
var stripMore = box{352, 12, 106, 42}
var stripClose = box{467, 12, 46, 42}
var stripCopy = box{393, 119, 121, 40}

func stripTile(i int) box { return box{15 + 56*i, 65, 50, 48} }
func (a *application) stripIndex(x, y int) int {
	for i := range stripCount {
		if stripTile(i).inside(x, y) {
			return i
		}
	}
	return -1
}
func (a *application) fitStrip() {
	mon := monitorForPoint(cursorPosition())
	area := workArea(mon)
	a.panelScale = min(float64(monitorDPI(mon))/96, float64(area.Right-area.Left-8)/stripW, float64(area.Bottom-area.Top-8)/stripH)
	a.draw.resize(a.panelScale)
	w, h := a.draw.px(stripW), a.draw.px(stripH)
	pt := cursorPosition()
	x := clamp(int(pt.X)-w/2, int(area.Left), int(area.Right)-w)
	y := int(pt.Y) + a.draw.px(19)
	if y+h > int(area.Bottom) {
		y = max(int(area.Top), int(pt.Y)-h-a.draw.px(19))
	}
	call(setWindowPos, a.panel, a.zOrder(), signed(x), signed(y), uintptr(w), uintptr(h), swpNoActivate)
	a.panelTilt = panelTilt{}
	a.positionSearchEdit()
	call(sendMessage, a.edit, wmSetFont, a.draw.font(16, 500, false), 1)
}
func (a *application) expandStrip() {
	if !a.strip || !a.opened {
		return
	}
	if a.pending != nil || a.composing {
		return
	}
	// Preserve the bound destination, query, highlighted symbol and page when
	// moving from the quick strip into the desktop. Only the strip is destroyed.
	target, bound, query, sel, page, category := a.target, a.inputBound, a.query, a.selected, a.page, a.category
	a.hidePanel()
	a.forceSection = launchSymbol
	a.openPanel(true, false)
	a.forceSection = ""
	if !a.opened {
		return
	}
	a.target, a.inputBound = target, bound
	a.category = category
	a.syncEdit(query)
	a.updateQuery(query)
	a.selected = clamp(sel, -1, len(a.results)-1)
	a.page = page
	if a.selected >= 0 {
		a.page = a.selected / perPage
	}
	a.pickerMotion.page.jump(float64(a.page))
	a.refreshWork()
	a.redraw()
}
func (a *application) stripMouse(msg, l uintptr) bool {
	switch msg {
	case wmMouseActivate:
		return false
	case wmLButtonDown:
		return true
	case wmMouseMove, wmLButtonUp, wmRButtonUp:
		x, y := a.panelPoint(messagePoint(l))
		idx := a.stripIndex(x, y)
		if msg == wmMouseMove {
			if idx >= 0 || stripMore.inside(x, y) || stripClose.inside(x, y) || stripCopy.inside(x, y) {
				call(setCursor, a.hand)
			}
			a.trackPanelPointer(messagePoint(l), time.Now())
			return true
		}
		switch {
		case stripClose.inside(x, y):
			a.hidePanel()
		case stripMore.inside(x, y):
			a.expandStrip()
			a.focusPanel()
		case stripCopy.inside(x, y) && len(a.recovery) > 0:
			a.copyRecovery()
		case stripCopy.inside(x, y) && a.selected >= 0 && a.selected < len(a.results):
			a.copySymbol(a.results[a.selected])
		case idx >= 0:
			i := max(0, a.selected/stripCount)*stripCount + idx
			if i < len(a.results) {
				a.selectVisibleTile(i, msg == wmRButtonUp)
			}
		}
		return true
	}
	return false
}
func (a *application) paintStrip(window uintptr) {
	var paint paintStruct
	target := call(beginPaint, window, uintptr(unsafe.Pointer(&paint)))
	defer call(endPaint, window, uintptr(unsafe.Pointer(&paint)))
	if target == 0 {
		return
	}
	d := a.draw
	w, h := d.px(stripW), d.px(stripH)
	if a.quickBitmap == nil || a.quickBitmap.width != w || a.quickBitmap.height != h {
		a.quickBitmap.release()
		a.quickBitmap = newDIB(w, h)
	}
	if a.quickBitmap == nil {
		return
	}
	savedDC, queue := d.dc, d.queueText
	d.dc, d.queueText = a.quickBitmap.dc, false
	d.border(box{0, 0, stripW, stripH}, kPanel, kEdge)
	d.fill(box{1, 1, stripW - 2, 3}, kGold)
	d.border(box{15, 12, 324, 42}, field, kEdge)
	button := func(b box, label string) {
		bg, fg := kKey, kWhite
		if b.inside(a.hoverX, a.hoverY) {
			bg, fg = kGold, kVoid
		}
		d.border(b, bg, kEdge)
		d.text(label, b, 14, 650, false, fg, dtCenter)
	}
	button(stripMore, a.ui("完整检索", "Expand"))
	button(stripClose, "×")
	label := a.ui("复制所选", "Copy")
	if len(a.recovery) > 0 {
		label = a.ui("复制待发", "Recover")
	}
	button(stripCopy, label)
	for i := range stripCount {
		b := stripTile(i)
		n := (max(0, a.selected)/stripCount)*stripCount + i
		if n >= len(a.results) {
			d.border(b, field, kEdge)
			continue
		}
		item := &a.catalog.items[a.results[n]]
		fg, bg := kEdge, kWhite
		if d.glyphIsPale(item) {
			bg = kDown
		}
		if n == a.selected || b.inside(a.hoverX, a.hoverY) {
			fg = kGold
		}
		d.fill(b, fg)
		d.fill(box{b.x + 2, b.y + 2, b.w - 4, b.h - 4}, bg)
		d.glyphOpacity(item, b.x+8, b.y+7, 34, 255)
	}
	msg := a.status
	if msg == "" {
		if len(a.results) == 0 {
			msg = a.ui("没有匹配的符号", "No matches")
		} else {
			msg = a.ui("回车插入   /   右键复制   /   滚轮翻页", "Enter to insert · Right-click to copy · Scroll for more")
			if !a.target.exists() {
				msg = a.ui("未连接输入窗口，可直接复制", "No target · copy available")
			}
		}
	}
	d.text(msg, box{15, 119, 370, 40}, 14, 550, false, kFog, dtLeft)
	call(bitBlt, target, 0, 0, uintptr(w), uintptr(h), d.dc, 0, 0, srccopy)
	d.dc, d.queueText = savedDC, queue
	if a.editNeedsRedraw {
		a.editNeedsRedraw = false
		a.flushNativeEdits()
	}
}
func (a *application) stripScroll(w uintptr) {
	if len(a.results) == 0 {
		return
	}
	dir := -1
	if int16(hi(w)) < 0 {
		dir = 1
	}
	a.moveSelection(clamp((max(0, a.selected)/stripCount+dir)*stripCount, 0, int(math.Floor(float64(len(a.results)-1)/stripCount))*stripCount))
}
