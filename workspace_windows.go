package main

import (
	"time"
	"unsafe"
)

func (a *application) inWork() bool { return a.panel != 0 && a.panel == a.desk.board && !a.strip }
func (a *application) workID() string {
	if !a.inWork() || !a.opened {
		return ""
	}
	switch {
	case a.settings:
		return "settings"
	case a.converting:
		return "convert"
	case a.deckMode:
		switch a.tape.stage {
		case deckStageBeat:
			return "library"
		case deckStageSynth:
			return "studio"
		}
		return "deck"
	case a.memoMode:
		switch a.memos.subTab {
		case memoTabWorld:
			return "world"
		case memoTabDaily:
			return "daily"
		case memoTabTimer:
			return "chrono"
		}
		if a.memos.rightView == memoViewCompose {
			if a.memos.editingEventID != "" {
				return "edit"
			}
			return "new"
		}
		return "events"
	}
	return "symbols"
}
func (a *application) workBusy() bool {
	return a.opened && (a.pending != nil || a.composing || a.convert.ime || a.recording || a.memoMode && (a.memos.rightView == memoViewCompose || a.memos.dailyEditOpen || a.memos.worldAddOpen))
}
func (a *application) workOffset() (int, int) {
	if a.inWork() {
		return a.view.x, a.view.y
	}
	return 0, 0
}
func (a *application) fitWork() {
	if !a.inWork() || a.desk.graphics == nil {
		return
	}
	var r winRect
	call(getClientRect, a.panel, uintptr(unsafe.Pointer(&r)))
	if r.Right < 2 || r.Bottom < 2 {
		return
	}
	a.view = fitWorkViewport(int(r.Right), int(r.Bottom), a.desk.graphics.scale)
	a.panelScale = a.view.scale
	d := a.draw
	d.resize(a.panelScale)
	d.dirty = true
	a.panelTilt = panelTilt{}
	a.panelPointer = point{-1, -1}
	a.lastEditRect = box{}
	a.lastMemoTimeRect = box{}
	a.positionSearchEdit()
	call(sendMessage, a.edit, wmSetFont, d.font(16, 400, false), 1)
	if a.memoTimeEdit != 0 {
		call(sendMessage, a.memoTimeEdit, wmSetFont, d.font(15, 600, true), 1)
	}
	a.formatEditors(true)
}
func (a *application) refreshWork() {
	if a.quit || a.desk.switching {
		return
	}
	a.desk.hover = ""
	a.desk.key = ""
	a.desk.press = ""
	a.desk.shell.searching = false
	a.refreshDesk(time.Now(), true)
	call(invalidateRect, a.desk.board, 0, 0)
}
func (a *application) routeWorkMessage(msg, w, l uintptr) bool {
	if !a.inWork() || !a.opened {
		return false
	}
	h := &a.desk
	switch msg {
	case wmColorEdit, 0x138, wmCommand, wmActivate, wmSetFocus, wmSysKeyDown, wmMouseWheel:
		return true
	case wmKeyDown:
		return w != 0x7a || a.recording
	case wmLButtonDown, wmRButtonUp, wmMouseMove, wmLButtonUp:
		if h.press != "" {
			return false
		}
		pt := messagePoint(l)
		inside := a.view.inside(int(pt.X), int(pt.Y))
		if msg == wmLButtonDown && inside {
			h.workDrag = true
			call(setCapture, h.board)
		}
		if msg == wmLButtonUp && h.workDrag {
			h.workDrag = false
			call(releaseCapture)
			return true
		}
		if inside || h.workDrag {
			if h.hover != "" {
				h.hover = ""
				a.refreshDesk(time.Now(), true)
			}
			return true
		}
	case wmCaptureChanged, wmCancelMode:
		if h.workDrag {
			a.cancelWorkDrag()
			a.redraw()
		}
	}
	return false
}
func (a *application) blockedWork() {
	a.desk.flash(time.Now(), a.ui("请先保存或取消当前编辑", "Save or cancel the current edit first"))
	a.refreshDesk(time.Now(), true)
	a.activatePicker()
}
func (a *application) workBar(now time.Time) {
	d := a.draw
	id := a.workID()
	d.fill(box{0, 0, panelWidth, 74}, field)
	d.fill(box{16, 21, 5, 32}, amber)
	d.text(workTitle(id, a.prefs.Language == "en"), box{33, 12, 286, 48}, 23, 760, false, ink, dtLeft)
	d.segment(16, 70, 888, 70, brightLine)
	d.fill(box{16, 69, 120, 2}, amber)
	h := a.headerLayout(now)
	switch id {
	case "symbols":
		a.paintSearch(h)
	case "convert":
		b := headerRegionalBox(h)
		a.panelButton(b, "", "", true, false)
		d.border(box{b.x + 11, b.y + 11, 17, 17}, field, brightLine)
		if a.prefs.RegionTerms {
			d.icon("check", b.x+11, b.y+11, amber)
		}
		d.text(a.ui("地区用词", "Local terms"), box{b.x + 37, b.y, b.w - 43, b.h}, 14, 600, false, ink, dtLeft)
	default:
		status := a.ui("本机时间   /   ", "LOCAL TIME   /   ") + now.Format("15:04")
		if a.settings {
			status = a.ui("设置自动保存", "Auto-save enabled")
		} else if a.memos.timer.running {
			status = a.ui("计时中   /   ", "ACTIVE   /   ") + formatTimerClock(a.memos.timer.remaining)
		}
		d.text(status, h.search, 14, 620, true, aqua, dtRight)
	}
	label := a.ui("返回  Esc", "Back   Esc")
	if a.workBusy() {
		label = a.ui("取消  Esc", "Cancel  Esc")
	}
	a.panelButton(workBack, "left", label, true, false)
}
func (a *application) workBackAction() {
	if a.pending != nil || a.composing || a.convert.ime {
		return
	}
	if a.recording {
		a.stopShortcutRecording()
		a.redraw()
		return
	}
	if a.memoMode && !a.settings && (a.memos.rightView != memoViewList || a.memos.worldAddOpen || a.memos.dailyEditOpen || a.memos.filterDropdownOpen) {
		a.key(vkEscape, false)
		return
	}
	a.hidePanel()
}

var workBack = box{756, 16, 132, 42}

func (a *application) advanceSurface(now time.Time) {
	h := &a.desk
	if !h.expanded || h.hideAll || a.quit || !h.wasMoving {
		return
	}
	if call(isIconic, h.board) != 0 || call(isWindowVisible, h.board) == 0 || call(getForegroundWindow) != h.board {
		return
	}
	a.refreshDesk(now, true)
}

// An interrupted drag must not adjust a control in the next section.
func (a *application) cancelWorkDrag() {
	if !a.desk.workDrag {
		return
	}
	a.desk.workDrag = false
	a.memos.draggingDial, a.memos.draggingSlider, a.memos.draggingTimer = false, false, false
	a.memos.draggingTimerRing, a.memos.draggingKnob = 0, 0
	a.memos.detailPressSlot = -1
	a.tape.draggingGain, a.tape.draggingSeek, a.tape.draggingStem = false, false, false
	a.tape.scrubDir, a.tape.scrubActive = 0, false
	a.synth.dragKnob, a.synth.dragVol = -1, false
	if call(proc(user32, "GetCapture")) == a.desk.board {
		call(releaseCapture)
	}
}

// Keep the clocks live when decorative motion is off.
func (a *application) ambientDue(now time.Time) bool {
	if a.settings || a.standby {
		return false
	}
	if a.prefs.ReduceMotion {
		frame := time.Second
		if a.memoMode && a.memos.timer.running || a.deckMode && a.tape.playing {
			frame = 125 * time.Millisecond
		}
		return now.Truncate(frame) != a.lastAmbient.Truncate(frame)
	}
	return now.Sub(a.lastAmbient) >= 80*time.Millisecond
}
