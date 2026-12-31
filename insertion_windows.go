package main

import (
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	insertionTimer = 2
	inputInterval  = 15
	focusTimeout   = 850 * time.Millisecond
	releaseTimeout = 1600 * time.Millisecond
	returnTimeout  = 420 * time.Millisecond
)

type destination struct {
	window, focus   uintptr
	thread, process uintptr
	label           string
}

type insertion struct {
	target destination
	resume uintptr
	glyphs []string

	started, activating, nextTry   time.Time
	settling, outputSeen           time.Time
	returning                      time.Time
	focus                          stableFocus
	keyHook, mouseHook             uintptr
	outputTag                      uintptr
	interrupted, failed, userFocus bool
	keys                           []deferredKey
	suppressed                     [256]bool
}

func windowClassName(window uintptr) string {
	var class [64]uint16
	call(getClassName, window, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	return strings.ToLower(syscall.UTF16ToString(class[:]))
}

func isShellSurface(window uintptr) bool {
	switch windowClassName(window) {
	case "progman", "workerw", "shell_traywnd", "shell_secondarytraywnd", "#32768":
		return true
	}
	return false
}

func (a *application) captureDestination(top uintptr, fromTray bool) {
	if a.inputBound || top == 0 || top == a.panel || top == a.buddy {
		return
	}
	if isShellSurface(top) {
		a.target = destination{}
		if fromTray && a.lastTarget.exists() {
			a.target = a.lastTarget
		}
		return
	}
	var process uint32
	thread := call(getWindowThread, top, uintptr(unsafe.Pointer(&process)))
	if thread == 0 || uintptr(process) == call(getCurrentPID) {
		return
	}
	d := destination{window: top, thread: thread, process: uintptr(process)}
	if !d.exists() {
		a.target = destination{}
		return
	}
	d.focus = d.focusedWindow(false)
	if call(getForegroundWindow) != top {
		return
	}
	if a.target.window == top && a.target.process == d.process {
		d.label = a.target.label
	} else {
		d.label = strings.TrimSpace(windowText(top))
	}
	a.target = d
	if d.focus != 0 {
		a.lastTarget = d
	}
}

func (d destination) exists() bool {
	if d.window == 0 || call(isWindow, d.window) == 0 || call(isIconic, d.window) != 0 ||
		call(isWindowEnabled, d.window) == 0 || call(isWindowVisible, d.window) == 0 {
		return false
	}
	var process uint32
	return call(getWindowThread, d.window, uintptr(unsafe.Pointer(&process))) == d.thread && uintptr(process) == d.process
}

func (d destination) focusedWindow(allowDormantEdit bool) uintptr {
	gui := guiThreadInfo{Size: uint32(unsafe.Sizeof(guiThreadInfo{}))}
	if call(getGUIThreadInfo, d.thread, uintptr(unsafe.Pointer(&gui))) == 0 || gui.Flags&0x1E != 0 {
		return 0
	}
	focus := gui.Focus
	if allowDormantEdit && focus == 0 && gui.Active == 0 && d.focus != 0 && nativeEdit(d.focus) {
		// Windows may clear the thread's active focus when our picker takes
		// focus. The original edit can still receive EM_REPLACESEL directly.
		focus = d.focus
	}
	if focus == 0 || call(getAncestor, focus, 2) != d.window ||
		call(isWindowEnabled, focus) == 0 || call(isWindowVisible, focus) == 0 {
		return 0
	}
	return focus
}

type editDelivery int

const (
	editBlocked editDelivery = iota
	editConfirmed
	editUncertain
)

func nativeEdit(window uintptr) bool {
	switch windowClassName(window) {
	case "edit", "richedit20w", "richedit50w", "richedit60w", "richeditd2d", "richeditd2dpt":
		return call(isWindowUnicode, window) != 0
	}
	return false
}

func selection(window uintptr) (start, end uint32, ok bool) {
	_, ok = boundedMessage(window, 0x00B0, uintptr(unsafe.Pointer(&start)), uintptr(unsafe.Pointer(&end)))
	return
}

func replaceSelection(window uintptr, stillTarget func() bool, text string) editDelivery {
	const windowStyle, password, readOnly, numeric = -16, 0x0020, 0x0800, 0x2000
	if call(getWindowLong, window, signed(windowStyle))&(password|readOnly|numeric) != 0 {
		return editBlocked
	}
	value := textPointer(text)
	if value == nil {
		return editBlocked
	}
	start, _, before := selection(window)
	if !before || !stillTarget() {
		return editBlocked
	}
	err, ok := boundedMessage(window, 0x00C2, 1, uintptr(unsafe.Pointer(value)))
	if !ok {
		if err == syscall.ERROR_ACCESS_DENIED {
			return editBlocked
		}
		return editUncertain
	}
	endStart, end, after := selection(window)
	if after && endStart == end && end == start+uint32(len(utf16Text(text))-1) {
		return editConfirmed
	}
	return editUncertain
}

//go:uintptrescapes
func boundedMessage(window, message, w, l uintptr) (error, bool) {
	const blockAbortHungExit = 0x0001 | 0x0002 | 0x0020
	var result uintptr
	value, _, err := sendMessageTimeout.Call(window, message, w, l,
		blockAbortHungExit, 42, uintptr(unsafe.Pointer(&result)))
	return err, value != 0
}

func (a *application) choose(index int, copyOnly bool) {
	if !a.opened || index < 0 || index >= len(a.catalog.items) {
		return
	}
	a.preview = false
	glyph := a.catalog.items[index].Glyph
	if copyOnly || a.copyMode() {
		if a.inWork() {
			a.pickerMotion.flashTile(time.Now(), a.selected)
		}
		a.copyGlyphs([]string{glyph})
		return
	}
	now := time.Now()
	a.pickerMotion.flashTile(now, a.selected)
	if a.pending != nil {
		a.pending.glyphs = append(a.pending.glyphs, glyph)
		a.redraw()
		return
	}
	foreground := call(getForegroundWindow)
	if a.inputBound && (!a.target.exists() || (foreground != a.panel && foreground != a.target.window)) {
		a.target = destination{}
		a.preserveOutput([]string{glyph}, a.ui("未连接原窗口", "No original target"), now)
		a.redraw()
		return
	}
	a.captureDestination(foreground, false)
	a.startInsertion([]string{glyph}, foreground, now)
}

func (a *application) startInsertion(glyphs []string, foreground uintptr, now time.Time) {
	r := &insertion{target: a.target, glyphs: glyphs, started: now}
	if foreground == a.panel {
		r.resume = a.panel
		if call(getFocus) == a.edit {
			r.resume = a.edit
		}
	}
	a.pending = r
	a.status = a.ui("正在发送…", "Sending…")
	a.redraw()
	event := call(setTimer, a.buddy, insertionTimer, inputInterval, 0)
	call(postMessage, a.buddy, wmInsertion, 0, 0)
	if event == 0 {
		// A failed timer must not leave a request waiting indefinitely.
		a.failInsertion(r, false, now)
	}
}

func (a *application) processInsertion(now time.Time) {
	r := a.pending
	if r == nil {
		return
	}
	foreground := call(getForegroundWindow)
	if r.interrupted || r.target.window != 0 && foreground != 0 && foreground != a.panel && foreground != r.target.window {
		a.finishInterrupted(r)
		return
	}
	if !r.returning.IsZero() {
		a.restorePicker(r, foreground, now)
		return
	}
	if !r.settling.IsZero() {
		if now.Sub(r.settling) < 110*time.Millisecond ||
			r.keyHook != 0 && r.outputSeen.IsZero() && now.Sub(r.settling) < 240*time.Millisecond ||
			!r.outputSeen.IsZero() && now.Sub(r.outputSeen) < 70*time.Millisecond {
			return
		}
		r.settling = time.Time{}
		if len(r.glyphs) == 0 {
			a.returnFromInsertion(r, now)
			return
		}
		// Keep collecting rapid choices while the target already has focus.
		r.activating, r.nextTry = now, time.Time{}
	}
	if !r.target.exists() {
		a.failInsertion(r, false, now)
		return
	}

	// Standard edit controls can accept text while the picker owns focus. Verify
	// the remembered field is still the target thread's focus before writing.
	focus := r.target.focusedWindow(foreground == a.panel && r.activating.IsZero())
	if foreground != 0 && r.activating.IsZero() && focus != 0 && focus == r.target.focus && nativeEdit(focus) {
		a.writeNative(r, focus, foreground, now)
		return
	}
	if r.activating.IsZero() && (heldModifiers() || keyHeld(vkReturn)) {
		if now.Sub(r.started) >= releaseTimeout {
			a.failInsertion(r, false, now)
		}
		return
	}
	if r.activating.IsZero() {
		r.activating = now
		r.mouseHook = call(setWindowsHook, 14, handoffMouseCallback, a.module, 0)
		if r.resume != 0 {
			r.keyHook = call(setWindowsHook, 13, handoffKeyboardCallback, a.module, 0)
		}
	}
	if now.Sub(r.activating) >= focusTimeout {
		a.failInsertion(r, false, now)
		return
	}
	if now.Before(r.nextTry) {
		return
	}
	if foreground == a.panel {
		r.focus.ready(0, now)
		r.nextTry = now.Add(70 * time.Millisecond)
		call(allowForeground, call(getCurrentPID))
		call(setForegroundWindow, r.target.window)
		return
	}
	if foreground != r.target.window || !r.focus.ready(outputFocus(r.target.window, r.target.focus, focus), now) || heldModifiers() {
		return
	}
	if nativeEdit(focus) {
		a.writeNative(r, focus, foreground, now)
		return
	}
	if _, responsive := boundedMessage(focus, 0, 0, 0); !responsive {
		r.nextTry = now.Add(70 * time.Millisecond)
		return
	}
	if r.interrupted || call(getForegroundWindow) != r.target.window || r.target.focusedWindow(false) != focus {
		r.focus.ready(0, now)
		return
	}
	a.inputSerial++
	r.outputTag, r.outputSeen = 0x4B410000|uintptr(a.inputSerial&0xffff), time.Time{}
	glyphs := r.glyphs
	count, total := sendUnicode(strings.Join(glyphs, ""), r.outputTag)
	if count != total || count == 0 {
		if count != 0 {
			// An incomplete send can already have changed the target. Hold the
			// original symbols for explicit copy and never resend them invisibly.
			a.recovery = append(a.recovery, glyphs...)
			r.glyphs = nil
		}
		a.failInsertion(r, count != 0, time.Now())
		return
	}
	r.glyphs = nil
	r.target.focus, a.target.focus = focus, focus
	a.rememberOutput(glyphs, now, companionInserted)
	a.status = a.ui("符号已发送 · 可继续选择", "Symbols sent · choose another")
	a.redraw()
	r.settling = time.Now()
	if r.resume == 0 && len(r.glyphs) == 0 {
		a.returnFromInsertion(r, now)
	}
}

func (a *application) writeNative(r *insertion, focus, foreground uintptr, now time.Time) {
	glyphs := r.glyphs
	switch replaceSelection(focus, func() bool {
		return !r.interrupted && call(getForegroundWindow) == foreground &&
			r.target.exists() && r.target.focusedWindow(foreground == a.panel && r.activating.IsZero()) == focus
	}, strings.Join(glyphs, "")) {
	case editConfirmed:
		r.glyphs = nil
		r.target.focus, a.target.focus = focus, focus
		a.rememberOutput(glyphs, now, companionInserted)
		a.status = a.ui("已插入 · 可继续选择", "Inserted · choose another symbol")
		a.redraw()
		a.returnFromInsertion(r, time.Now())
	case editUncertain:
		a.recovery = append(a.recovery, glyphs...)
		r.glyphs = nil
		a.failInsertion(r, true, time.Now())
	case editBlocked:
		a.failInsertion(r, false, time.Now())
	}
}

func (a *application) failInsertion(r *insertion, uncertain bool, now time.Time) {
	r.failed = true
	if uncertain {
		a.status = a.ui("发送结果待确认 · 可复制该批符号", "Check the target · batch available to copy")
	} else {
		a.preserveOutput(r.glyphs, a.ui("目标暂不可写", "Target unavailable"), now)
	}
	r.glyphs = nil
	a.returnFromInsertion(r, now)
	a.redraw()
}

func (a *application) finishInterrupted(r *insertion) {
	if len(r.glyphs) != 0 {
		a.preserveOutput(r.glyphs, a.ui("目标已切换", "Target changed"), time.Now())
	}
	a.stopInsertion()
	a.resumeKeys = nil
	a.redraw()
}

func (a *application) returnFromInsertion(r *insertion, now time.Time) {
	r.returning, r.nextTry = now, time.Time{}
	a.restorePicker(r, call(getForegroundWindow), now)
}

func (a *application) restorePicker(r *insertion, foreground uintptr, now time.Time) {
	if r.resume != 0 && a.opened && !a.settings {
		if foreground == a.panel {
			focus := call(getFocus)
			if focus != r.resume && !r.userFocus {
				call(setFocus, r.resume)
				focus = call(getFocus)
			}
			if focus == r.resume || r.userFocus && (focus == a.edit || focus == a.panel) {
				a.stopInsertion()
				a.keepPickerKeys(r.keys, now)
				if len(r.glyphs) > 0 {
					a.startInsertion(r.glyphs, a.panel, now)
				} else {
					a.schedulePickerReplay()
				}
				a.redraw()
				return
			}
		}
		if now.Sub(r.returning) < returnTimeout {
			if foreground == r.target.window && !now.Before(r.nextTry) {
				r.nextTry = now.Add(65 * time.Millisecond)
				call(setForegroundWindow, a.panel)
			}
			return
		}
		a.keepPickerKeys(r.keys, now)
		if !r.failed && len(a.recovery) == 0 && len(r.glyphs) == 0 {
			a.status = a.ui("点击搜索框继续键盘输入", "Click search to resume keyboard input")
		}
	}
	if len(r.glyphs) > 0 {
		a.preserveOutput(r.glyphs, a.ui("焦点交接超时", "Focus handoff timed out"), now)
	}
	a.stopInsertion()
	a.redraw()
}

func (a *application) stopInsertion() {
	if r := a.pending; r != nil {
		a.pending = nil
		if r.keyHook != 0 {
			call(unhookWindows, r.keyHook)
		}
		if r.mouseHook != 0 {
			call(unhookWindows, r.mouseHook)
		}
		call(killTimer, a.buddy, insertionTimer)
	}
}

func (a *application) rememberOutput(glyphs []string, now time.Time, reaction companionReaction) {
	a.prefs.remember(glyphs...)
	a.historySave = now.Add(650 * time.Millisecond)
	a.react(reaction, now)
}

func (a *application) preserveOutput(glyphs []string, reason string, now time.Time) {
	if len(glyphs) == 0 {
		return
	}
	if len(a.recovery) == 0 && writeClipboard(a.buddy, strings.Join(glyphs, "")) {
		a.rememberOutput(glyphs, now, companionCopied)
		a.status = reason + a.ui(" · 符号已复制", " · symbols copied")
		return
	}
	a.recovery = append(a.recovery, glyphs...)
	a.status = reason + a.ui(" · 可复制待发送内容", " · pending symbols can be copied")
}

func (a *application) copyRecovery() {
	if writeClipboard(a.buddy, strings.Join(a.recovery, "")) {
		a.rememberOutput(a.recovery, time.Now(), companionCopied)
		a.recovery = nil
		a.status = a.ui("该批符号已复制 · Ctrl+V 粘贴", "Batch copied · Ctrl+V to paste")
	} else {
		a.status = a.ui("剪贴板正忙 · 待发送内容已保留", "Clipboard busy · pending symbols retained")
	}
	a.redraw()
}

func (a *application) copySymbol(index int) {
	a.copyGlyphs([]string{a.catalog.items[index].Glyph})
}

func (a *application) copyMode() bool { return a.inWork() && !a.inputBound && a.target.window == 0 }
func (a *application) copyGlyphs(glyphs []string) bool {
	ok := writeClipboard(a.buddy, strings.Join(glyphs, ""))
	if ok {
		a.rememberOutput(glyphs, time.Now(), companionCopied)
		a.status = a.ui("已复制 · Ctrl+V 粘贴", "Copied · Ctrl+V to paste")
	} else {
		a.status = a.ui("剪贴板正忙 · 请重试", "Clipboard is busy · try again")
	}
	a.redraw()
	return ok
}
