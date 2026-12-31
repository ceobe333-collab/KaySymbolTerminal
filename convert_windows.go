package main

import (
	"fmt"
	"math"
	"syscall"
	"time"
	"unsafe"
)

const (
	multilineStyle = wsChild | 0x00200000 | 0x0004 | 0x0040 | 0x1000 // VSCROLL, MULTILINE, AUTOVSCROLL, WANTRETURN
	readOnly       = 0x0800
	emLimitText    = 0xc5
	emSetSel       = 0xb1
	emSetReadOnly  = 0xcf
	emSetTextEx    = 0x400 + 97
	emSetBGColor   = 0x400 + 67
	emExLimitText  = 0x400 + 53
	emGetScrollPos = 0x400 + 221
	emSetScrollPos = 0x400 + 222
	emSetZoom      = 0x400 + 225
	maxInput       = 1 << 20
)

type conversionReply struct {
	seq    uint64
	result converted
	err    error
}
type converterState struct {
	bounds                                          [2]box
	queuedCopy                                      bool
	offsets                                         [2]int
	input, output, prevInput, richDLL               uintptr
	rich, formatFailed, setting, ime, busy, limited bool
	source                                          string
	result                                          converted
	seq                                             uint64
	worker                                          chan conversionReply
	due                                             time.Time
	copied                                          time.Time
	failure                                         bool
}

var inputCallback = syscall.NewCallback(sourceProcedure)

func sourceProcedure(window, msg, w, l uintptr) uintptr {
	c := &app.convert
	switch msg {
	case wmIMEStart:
		c.ime = true
	case wmIMEEnd, wmKillFocus:
		c.ime = false
	}
	return call(callWindow, c.prevInput, window, msg, w, l)
}

func (a *application) pair() direction { return direction{a.prefs.Source, a.prefs.Target} }
func (a *application) railCount() int {
	if a.settings || a.memoMode {
		return 4
	}
	if a.converting {
		return len(scripts)
	}
	return len(categories)
}
func (a *application) fieldFocus() uintptr {
	if a.settings || a.deckMode || a.memoMode && !a.memoEditorActive() {
		return a.panel
	}
	if a.converting {
		return a.convert.input
	}
	return a.edit
}
func (a *application) createEditors() bool {
	c := &a.convert
	if c.input != 0 && c.output != 0 {
		return true
	}
	// Use the system Rich Edit from System32 only.
	if c.richDLL == 0 {
		c.richDLL = call(proc(kernel32, "LoadLibraryExW"), uintptr(unsafe.Pointer(textPointer("Msftedit.dll"))), 0, 0x800)
	}
	c.input = a.create("EDIT", "", 0, multilineStyle, a.panel, 21)
	if c.richDLL != 0 {
		c.output = a.create("RICHEDIT50W", "", 0, multilineStyle|readOnly, a.panel, 22)
	}
	c.rich = c.output != 0
	if !c.rich {
		c.output = a.create("EDIT", "", 0, multilineStyle|readOnly, a.panel, 22)
	}
	if c.input == 0 || c.output == 0 {
		if c.input != 0 {
			call(destroyWindow, c.input)
		}
		if c.output != 0 {
			call(destroyWindow, c.output)
		}
		c.input, c.output = 0, 0
		return false
	}
	c.bounds = [2]box{}
	c.prevInput = call(setWindowLong, c.input, signed(-4), inputCallback)
	call(sendMessage, c.input, emLimitText, maxInput, 0)
	if c.rich {
		call(sendMessage, c.output, emExLimitText, 0, 8*maxInput)
	}
	a.setOriginal(c.source)
	a.positionEditors()
	a.formatEditors(false)
	return true
}

func (a *application) setOriginal(value string) {
	c := &a.convert
	c.source = value
	if c.input != 0 {
		c.setting = true
		call(setWindowText, c.input, uintptr(unsafe.Pointer(textPointer(windowsLines(value)))))
		call(sendMessage, c.input, emSetSel, 0, 0)
		c.setting = false
	}
}
func (a *application) onSourceEdit() {
	c := &a.convert
	if c.setting || !a.opened || !a.converting {
		return
	}
	length := int(call(getWindowTextLength, c.input))
	buf := make([]uint16, length+1)
	n := call(getWindowText, c.input, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	c.source = normalizeLines(syscall.UTF16ToString(buf[:n]))
	if length < maxInput-1 {
		c.limited = false
	}
	a.requestConversion()
}
func (a *application) requestConversion() {
	c := &a.convert
	c.seq++
	c.queuedCopy = false
	c.copied = time.Time{}
	c.failure = false
	c.due = time.Time{}
	a.status = ""
	if c.source == "" {
		c.busy = false
		c.result = converted{}
		a.renderResult(false)
	} else {
		if !c.busy {
			call(setWindowText, c.output, uintptr(unsafe.Pointer(textPointer(""))))
		}
		c.busy = true
		c.due = time.Now().Add(38 * time.Millisecond)
	}
	a.redraw()
}

// Only one request runs at a time. While it runs, keep just the latest
// text/direction; completions are accepted by the owning window thread.
func (a *application) advanceConversion(now time.Time) {
	c := &a.convert
	if c.worker != nil {
		select {
		case msg := <-c.worker:
			c.worker = nil
			if msg.seq == c.seq {
				c.busy = false
				c.failure = msg.err != nil
				if a.converting && !a.settings {
					a.status = ""
				}
				c.result = msg.result
				if c.queuedCopy {
					c.queuedCopy = false
					if a.opened && a.converting && !a.settings && call(getForegroundWindow) == a.panel {
						a.copyResult()
					}
				}
				if c.output != 0 {
					a.renderResult(false)
				}
				a.redraw()
			}
		default:
			return
		}
	}
	if !c.busy || now.Before(c.due) {
		return
	}
	ch := make(chan conversionReply, 1)
	c.worker = ch
	dir, value, seq, terms := a.pair(), c.source, c.seq, a.prefs.RegionTerms
	go func() {
		result, err := convertTerms(value, dir, terms)
		ch <- conversionReply{seq, result, err}
	}()
}

func (a *application) positionEditors() { a.placeEditors(a.motion().editorOffsets(time.Now())) }
func (a *application) placeEditors(offsets [2]int) {
	c := &a.convert
	if c.input == 0 {
		return
	}
	c.offsets = offsets
	for i, b := range []box{inputEditor, outputEditor} {
		b.x += offsets[i]
		handle := []uintptr{c.input, c.output}[i]
		x, y := float64(b.x)+float64(b.w)/2, float64(b.y)+float64(b.h)/2
		px, py := a.panelTilt.project(x, y)
		// Keep the text layout fixed during motion. Moving a native editor by
		// integer pixels avoids both line reflow and repeated font scaling.
		ox, oy := a.workOffset()
		left := ox + a.draw.px(b.x) + int(math.Round((px-x)*a.panelScale))
		top := oy + a.draw.px(b.y) + int(math.Round((py-y)*a.panelScale))
		b = box{left, top, a.draw.px(b.w), a.draw.px(b.h)}
		if c.bounds[i] != b {
			c.bounds[i] = b
			call(setWindowPos, handle, 0, signed(left), signed(top), uintptr(b.w), uintptr(b.h), swpNoZOrder|swpNoActivate|swpNoCopyBits)
		}
	}
}
func (a *application) showFields() {
	state := a.memoNativeEditState(time.Now())
	a.memoEditsState = state
	showEdit := !a.settings && !a.standby && !a.converting && !a.deckMode && (!a.memoMode || state == 1 || state == 2)
	showMemoTime := !a.settings && !a.standby && !a.converting && !a.deckMode && a.memoMode && state == 1
	showConv := !a.settings && !a.standby && !a.deckMode && a.converting
	for _, h := range []uintptr{a.edit, a.memoTimeEdit, a.convert.input, a.convert.output} {
		if h == 0 {
			continue
		}
		mode := uintptr(swHide)
		if (h == a.edit && showEdit) || (h == a.memoTimeEdit && showMemoTime) || ((h == a.convert.input || h == a.convert.output) && showConv) {
			mode = swShowNoActivate
		}
		call(showWindow, h, mode)
		if h == a.edit || h == a.memoTimeEdit {
			if mode == swShowNoActivate {
				a.editNeedsRedraw = true
				call(invalidateRect, h, 0, 1)
			} else if h == a.edit {
				a.lastEditRect = box{}
			} else {
				a.lastMemoTimeRect = box{}
			}
		}
	}
	if a.opened && call(getForegroundWindow) == a.panel {
		call(setFocus, a.fieldFocus())
	}
}

func (a *application) formatEditors(preserve bool) {
	c := &a.convert
	if c.input == 0 {
		return
	}
	call(sendMessage, c.input, wmSetFont, a.draw.font(17, 400, false), 1)
	call(invalidateRect, c.input, 0, 1)
	if c.rich {
		call(sendMessage, c.output, emSetBGColor, 0, uintptr(field))
		dpi := uintptr(96)
		if getSystemDPI.Find() == nil {
			dpi = max(1, call(getSystemDPI))
		}
		call(sendMessage, c.output, emSetZoom, uintptr(math.Round(a.panelScale*960)), dpi*10)
	} else {
		call(sendMessage, c.output, wmSetFont, a.draw.font(17, 400, false), 1)
		call(invalidateRect, c.output, 0, 1)
	}
	if !c.busy {
		a.renderResult(preserve)
	}
}

func (a *application) renderResult(preserve bool) {
	c := &a.convert
	if c.output == 0 {
		return
	}
	c.formatFailed = false
	if !c.rich || c.result.text == "" {
		call(setWindowText, c.output, uintptr(unsafe.Pointer(textPointer(windowsLines(c.result.text)))))
		return
	}
	var pos point
	var start, end uint32
	if preserve {
		call(sendMessage, c.output, emGetScrollPos, 0, uintptr(unsafe.Pointer(&pos)))
		call(sendMessage, c.output, 0xb0, uintptr(unsafe.Pointer(&start)), uintptr(unsafe.Pointer(&end)))
	}
	data := append(c.result.rtf(a.prefs.Highlight, dayMode, a.draw.family), 0)
	params := [2]uint32{0, 0} // ST_DEFAULT / CP_ACP; RTF is ASCII with Unicode escapes.
	call(sendMessage, c.output, emSetReadOnly, 0, 0)
	ok := call(sendMessage, c.output, emSetTextEx, uintptr(unsafe.Pointer(&params[0])), uintptr(unsafe.Pointer(&data[0])))
	if ok == 0 {
		params = [2]uint32{0x20, 1200}
		call(sendMessage, c.output, emSetTextEx, uintptr(unsafe.Pointer(&params[0])), uintptr(unsafe.Pointer(textPointer(windowsLines(c.result.text)))))
		c.formatFailed = true
	}
	call(sendMessage, c.output, emSetReadOnly, 1, 0)
	call(sendMessage, c.output, emSetSel, uintptr(start), uintptr(end))
	call(sendMessage, c.output, emSetScrollPos, 0, uintptr(unsafe.Pointer(&pos)))
	call(invalidateRect, c.output, 0, 1)
}
func (a *application) restartPanel(now time.Time) {
	m := &a.pickerMotion
	tilt := a.panelTilt
	m.begin(now)
	if !a.followsPointer() {
		tilt = panelTilt{}
		a.panelTilt = tilt
	}
	m.holdPointer(tilt)
	if a.settings {
		m.rail.jump(float64(a.settingsPage))
		return
	}
	if a.converting {
		m.rail.jump(float64(a.prefs.Target))
	} else {
		idx := a.activeCategory()
		m.rail.jump(float64(idx))
		m.categoryScroll.jump(float64(clamp(idx-1, 0, len(categories)-rows)))
		m.page.jump(float64(a.page))
		a.inspectSelection(now, a.selected)
	}
}
func (a *application) switchPanel(convert bool) {
	if a.pending != nil || a.recording {
		return
	}
	if convert && !a.createEditors() {
		a.status = a.ui("无法创建文字输入框", "Could not create editor")
		a.redraw()
		return
	}
	if !a.settings && !a.standby && !a.memoMode && !a.deckMode && convert == a.converting {
		call(setFocus, a.fieldFocus())
		return
	}
	a.settings = false
	a.standby = false
	a.memoMode = false
	a.deckMode = false
	a.navDrawerMode = navDrawerClosed
	a.navDrawerTween.jump(0)
	a.converting = convert
	a.updateSearchCue()
	a.convert.queuedCopy = false
	a.status = ""
	a.resumeKeys = nil
	a.wheel, a.categoryWheelDelta = 0, 0
	a.restartPanel(time.Now())
	a.pickerMotion.updateHeader(time.Now(), a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
	a.positionSearchEdit()
	a.showFields()
	a.redraw()
}
func (a *application) setPair(dir direction) {
	if dir == a.pair() {
		return
	}
	a.prefs.Source, a.prefs.Target = dir.From, dir.To
	a.prefs.save()
	now := time.Now()
	a.pickerMotion.selectCategory(now, int(dir.To))
	a.pickerMotion.inspected = now
	a.pickerMotion.switched = now
	a.requestConversion()
	call(setFocus, a.convert.input)
}
func (a *application) swapText() {
	c := &a.convert
	if c.busy || c.failure || c.limited {
		return
	}
	if len(utf16Text(windowsLines(c.result.text)))-1 > maxInput {
		a.status = a.ui("结果过长，请分段交换", "Result too long to swap")
		a.redraw()
		return
	}
	c.limited = false
	a.setOriginal(c.result.text)
	a.setPair(a.pair().reverse())
}
func (c *converterState) canCopy() bool {
	return !c.busy && !c.limited && !c.failure && c.result.text != ""
}
func (a *application) copyResult() {
	c := &a.convert
	if c.busy && !c.limited {
		c.queuedCopy = true
		c.due = time.Time{}
		a.redraw()
		return
	}
	if !c.canCopy() {
		return
	}
	if writeClipboard(a.buddy, windowsLines(c.result.text)) {
		c.copied = time.Now()
		a.react(companionCopied, c.copied)
		a.status = a.ui("已复制转换结果 · 纯文本", "Result copied as plain text")
	} else {
		a.status = a.ui("剪贴板正忙 · 请重试", "Clipboard busy · try again")
	}
	a.redraw()
}

func (a *application) conversionStatus() string {
	c := &a.convert
	switch {
	case c.limited:
		return a.ui("输入已达到上限，请分段粘贴", "Input limit reached. Paste in smaller sections.")
	case c.failure:
		return a.ui("离线词典读取失败", "Could not load the offline dictionaries")
	case a.status != "":
		return a.status
	case c.busy && c.queuedCopy:
		return a.ui("转换完成后自动复制", "Copying when ready")
	case c.busy:
		return a.ui("正在转换…", "Converting…")
	case !c.rich || c.formatFailed:
		return a.ui("纯文本模式 · 系统未能显示高亮", "Plain text · highlights unavailable")
	case c.source == "":
		return a.ui("在右上方选择原文类型，输入或粘贴文字即可转换", "Choose the input type and type or paste text")
	case c.result.changed == 0:
		return a.ui("转换完成 · 文字没有变化", "Done · text unchanged")
	}
	return fmt.Sprintf(a.ui("已转换 · 结果中有 %d 个字发生变化", "Done · %d changed characters"), c.result.changed)
}
func (a *application) conversionClick(x, y int) bool {
	for i := range scripts {
		b, t := a.motion().railItem(i, time.Now())
		if b.onKey(x, y) && t >= .42 {
			a.setPair(a.pair().selectSide(variant(i), false))
			return true
		}
		if sourceKey(i).inside(x, y) {
			a.setPair(a.pair().selectSide(variant(i), true))
			return true
		}
	}
	c := &a.convert
	switch {
	case headerRegionalBox(a.headerLayout(time.Now())).inside(x, y):
		a.prefs.RegionTerms = !a.prefs.RegionTerms
		a.prefs.save()
		a.pickerMotion.inspected = time.Now()
		a.requestConversion()
	case exchangeKey.inside(x, y):
		a.swapText()
	case highlightKey.inside(x, y) && c.rich:
		a.prefs.Highlight = !a.prefs.Highlight
		a.prefs.save()
		if !c.busy {
			a.renderResult(true)
		}
		a.status = ""
		a.redraw()
	case copyTextKey.inside(x, y):
		a.copyResult()
	case clearTextKey.inside(x-a.convert.offsets[0], y):
		c.limited = false
		a.setOriginal("")
		a.requestConversion()
		call(setFocus, c.input)
	case pasteTextKey.inside(x-a.convert.offsets[0], y):
		call(setFocus, c.input)
		call(sendMessage, c.input, 0x0302, 0, 0)
	case inputFrame.inside(x, y):
		call(setFocus, c.input)
	case outputFrame.inside(x, y):
		call(setFocus, c.output)
	default:
		return false
	}
	return true
}
func (a *application) overConversion(x, y int) bool {
	for i := range scripts {
		b, t := a.motion().railItem(i, time.Now())
		if b.onKey(x, y) && t >= .42 || sourceKey(i).inside(x, y) {
			return true
		}
	}
	return headerRegionalBox(a.headerLayout(time.Now())).inside(x, y) || exchangeKey.inside(x, y) || highlightKey.inside(x, y) || copyTextKey.inside(x, y) || clearTextKey.inside(x-a.convert.offsets[0], y) || pasteTextKey.inside(x-a.convert.offsets[0], y)
}

// Handle local commands before TranslateMessage so a consumed shortcut
// never inserts a newline or leaks into an editor control.
func (a *application) panelShortcut(msg message) bool {
	if !a.opened || a.recording || a.composing || a.convert.ime || msg.Message != wmKeyDown || call(getForegroundWindow) != a.panel {
		return false
	}
	key := msg.WParam
	if a.inWork() && key == 0x7a {
		if msg.LParam&(1<<30) == 0 {
			a.surfaceCmd("fit")
		}
		return true
	}
	mods := shortcutModifiers(keyboardActive)
	repeat := msg.LParam&(1<<30) != 0
	action := a.matchPanelAction(uint16(key), mods)
	if action == "" && a.inWork() && key == vkTab && mods == modControl {
		action = hotkeySwitchMode
	}
	if action != "" {
		switch action {
		case hotkeySwitchMode:
			if a.workBusy() {
				a.blockedWork()
				return true
			}
			if !repeat {
				now := time.Now()
				order := a.prefs.navOrder()
				cur := a.activeNavModuleID()
				next := order[0]
				for i := range order {
					if order[i] == cur {
						next = order[(i+1)%len(order)]
						break
					}
				}
				a.activateNavModule(next, now)
			}
			return true
		case hotkeySettings:
			if a.workBusy() {
				a.blockedWork()
				return true
			}
			if !repeat {
				a.changeSettings(!a.settings)
			}
			return true
		case hotkeyCopy:
			if a.settings {
				return false
			}
			if !repeat {
				if a.converting {
					a.copyResult()
				} else if !a.deckMode && !a.memoMode && a.selected >= 0 {
					a.choose(a.results[a.selected], true)
				}
			}
			return true
		case hotkeyScriptTC, hotkeyScriptHK, hotkeyScriptTW, hotkeyScriptCN:
			if a.settings || !a.converting {
				return false
			}
			if !repeat {
				var target variant
				switch action {
				case hotkeyScriptTC:
					target = common
				case hotkeyScriptHK:
					target = hongKong
				case hotkeyScriptTW:
					target = taiwan
				case hotkeyScriptCN:
					target = mainland
				}
				a.setPair(a.pair().selectSide(target, false))
			}
			return true
		}
	}
	if a.settings || !a.converting {
		return false
	}
	if mods&^uint16(modControl) != 0 {
		return false
	}
	ctrl := mods&modControl != 0
	c := &a.convert
	switch {
	case key == vkEscape:
		if !repeat {
			a.hidePanel()
		}
	case key == vkTab && !ctrl:
		if msg.Window == c.input {
			call(setFocus, c.output)
		} else {
			call(setFocus, c.input)
		}
	case ctrl && key == 'A' && (msg.Window == c.input || msg.Window == c.output):
		call(sendMessage, msg.Window, emSetSel, 0, signed(-1))
	default:
		return false
	}
	return true
}
