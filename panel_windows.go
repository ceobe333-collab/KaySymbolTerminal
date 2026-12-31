package main

import (
	"math"
	"os"
	"path/filepath"
	"time"
	"unsafe"
)

func panelProcedure(window, msg, w, l uintptr) uintptr {
	a := app
	if a.strip {
		if msg == wmMouseActivate {
			return 3
		}
		if msg == wmPaint {
			a.paintStrip(window)
			return 0
		}
		if a.stripMouse(msg, l) {
			return 0
		}
	}
	switch msg {
	case wmPaint:
		return call(defWindow, window, msg, w, l)
	case wmEraseBackground:
		return 1
	case wmColorEdit, 0x138:
		if l != 0 && (l == a.edit || l == a.memoTimeEdit || l == a.convert.input || l == a.convert.output && !a.convert.rich) {
			call(setTextColor, w, uintptr(ink))
			call(setBkMode, w, 2)
			call(setBackground, w, uintptr(field))
			return a.draw.brush(field)
		}
	case wmCommand:
		if l != 0 && l == a.convert.input {
			switch hi(w) {
			case 0x300:
				a.onSourceEdit()
			case 0x501:
				a.convert.limited = true
				a.redraw()
			}
			return 0
		}
		if l == a.memoTimeEdit && hi(w) == 0x0300 && a.opened {
			a.onMemoTimeEditChange()
			return 0
		}
		if l == a.edit && hi(w) == 0x0300 && !a.changingEdit && a.opened {
			a.updateQuery(windowText(a.edit))
		}
		return 0
	case wmMouseActivate:
		if a.pending == nil && call(getForegroundWindow) != a.panel {
			a.captureDestination(call(getForegroundWindow), false)
		}
		a.preview = false
		position := cursorPosition()
		call(screenToClient, a.panel, uintptr(unsafe.Pointer(&position)))
		x, y := a.panelPoint(position)
		if closeKey.inside(x, y) || !a.settings && !a.converting &&
			(a.hitTile(x, y) >= 0 || copyKey.inside(x, y) || insertKey.inside(x, y) ||
				previousKey.inside(x, y) || nextKey.inside(x, y)) {
			return 3 // MA_NOACTIVATE preserves the current input target for toolbar actions.
		}
		if a.pending != nil {
			a.pending.userFocus = true
		}
	case wmActivate:
		if lo(w) != 0 && a.opened {
			a.preview = false
			focus := a.fieldFocus()
			if !a.settings && !a.converting && a.pending != nil && a.pending.resume != 0 && !a.pending.userFocus {
				focus = a.pending.resume
			}
			call(setFocus, focus)
			a.schedulePickerReplay()
			a.redraw()
			return 0
		} else if a.recording {
			a.stopShortcutRecording()
			a.shortcutStatus = ""
		}
		a.enforceTopmost(false)
		a.redraw()
	case wmSetFocus:
		a.redraw()
	case wmMouseMove:
		a.trackPanelPointer(messagePoint(l), time.Now())
		a.memoMouseMove(a.hoverX, a.hoverY)
		a.deckStudioMouseMove(a.hoverX, a.hoverY)
		if a.interactivePoint(a.hoverX, a.hoverY) || a.tape.draggingGain || a.tape.draggingSeek || a.tape.draggingStem || a.synth.dragKnob >= 0 || a.synth.dragVol {
			call(setCursor, a.hand)
		}
	case wmLButtonDown:
		x, y := a.panelPoint(messagePoint(l))
		if a.navDrawerMode == navDrawerClosed && a.deckStudioMouseDown(x, y) {
			return 0
		}
		if !a.memoMouseDown(x, y) {
			a.redraw()
		}
	case wmLButtonUp, wmRButtonUp:
		if a.memos.detailPressSlot >= 0 {
			a.memos.detailPressSlot = -1
		}
		x, y := a.panelPoint(messagePoint(l))
		if msg == wmLButtonUp && a.navDrawerMode != navDrawerClosed {
			if a.navDrawerClick(x, y) {
				return 0
			}
		}
		if msg == wmRButtonUp && a.deckStudioRightClick(x, y) {
			return 0
		}
		if msg == wmLButtonUp && a.deckStudioClick(x, y) {
			a.redraw()
			return 0
		}
		a.redraw()
		a.panelClick(x, y, msg == wmRButtonUp)
		return 0
	case wmMouseWheel:
		a.panelWheel(w, l)
		return 0
	case wmKeyDown:
		if w == vkReturn && l&(1<<30) != 0 && !a.recording {
			return 0
		}
		if a.key(w, false) {
			return 0
		}
	case wmSysKeyDown:
		if a.recording {
			a.captureShortcut(w)
			return 0
		}
	case wmDPIChanged:
		if a.strip {
			a.fitStrip()
		}
		return 0
	case wmDropFiles:
		a.handleDropFiles(w)
		return 0
	case wmClose:
		a.hidePanel()
		return 0
	}
	return call(defWindow, window, msg, w, l)
}

func editProcedure(window, msg, w, l uintptr) uintptr {
	a := app
	switch msg {
	case wmEraseBackground:
		if a != nil && a.draw != nil {
			var rc winRect
			if call(getClientRect, window, uintptr(unsafe.Pointer(&rc))) != 0 {
				call(fillRect, w, uintptr(unsafe.Pointer(&rc)), a.draw.brush(field))
				return 1
			}
		}
	case wmIMEStart:
		a.composing = true
	case wmIMEEnd, wmKillFocus:
		a.composing = false
	case wmKeyDown:
		if w == vkReturn && l&(1<<30) != 0 && !a.composing {
			return 0
		}
		if !a.composing && a.key(w, true) {
			return 0
		}
	case wmChar:
		if !a.composing && (w == vkReturn || w == vkTab || w == vkEscape) {
			return 0
		}
	case wmSetFocus:
		a.redraw()
		a.schedulePickerReplay()
	case wmMouseMove:
		position := cursorPosition()
		call(screenToClient, a.panel, uintptr(unsafe.Pointer(&position)))
		a.trackPanelPointer(position, time.Now())
	case wmMouseWheel:
		a.panelWheel(w, l)
		return 0
	}
	return call(callWindow, a.oldEdit, window, msg, w, l)
}

func messagePoint(l uintptr) point {
	return point{int32(int16(lo(l))), int32(int16(hi(l)))}
}

func (a *application) panelPoint(position point) (int, int) {
	if a.inWork() {
		return a.view.pointAt(int(position.X), int(position.Y), a.panelTilt)
	}
	return a.panelTilt.logical(int(position.X), int(position.Y), a.panelScale)
}

func (a *application) key(key uintptr, editing bool) bool {
	if a.strip {
		switch key {
		case vkUp:
			a.stepSelection(-1)
			return true
		case vkDown:
			a.stepSelection(1)
			return true
		case vkNext:
			a.stepSelection(stripCount)
			return true
		case vkPrior:
			a.stepSelection(-stripCount)
			return true
		case 0x71:
			a.expandStrip()
			return true
		}
	}
	if a.recording {
		a.captureShortcut(key)
		return true
	}
	if key == vkEscape {
		if a.inWork() && (a.settings || a.converting) {
			a.hidePanel()
			return true
		}
		if a.navDrawerMode != navDrawerClosed {
			a.setNavDrawer(navDrawerClosed, -1, time.Now())
			a.redraw()
			return true
		}
		if a.memoMode && (a.memos.rightView != memoViewList || a.memos.worldAddOpen || a.memos.dailyEditOpen) {
			a.closeMemoSubView()
			return true
		}
		if a.memoMode && a.memos.filterDropdownOpen {
			a.memos.filterDropdownOpen = false
			a.redraw()
			return true
		}
		if a.settings {
			a.changeSettings(false)
		} else if a.converting {
			now := time.Now()
			a.beginPanelTransition(box{1, 74, panelWidth - 2, 441}, -1, now)
			a.switchPanel(false)
			a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
			a.positionSearchEditAt(now)
			a.redraw()
		} else if a.standby {
			now := time.Now()
			a.standby = false
			idx := a.activeCategory()
			a.pickerMotion.rail.jump(float64(idx))
			a.pickerMotion.categoryScroll.jump(float64(clamp(idx-1, 0, len(categories)-rows)))
			a.pickerMotion.triggerModeSwitch(now, a.prefs.ReduceMotion)
			a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
			a.positionSearchEdit()
			a.showFields()
			a.redraw()
		} else {
			a.hidePanel()
		}
		return true
	}
	if action := a.matchPanelAction(uint16(key), shortcutModifiers(keyboardActive)); action == hotkeySettings {
		a.changeSettings(!a.settings)
		return true
	} else if action == hotkeyCopy && !a.settings && !a.converting && !a.memoMode && !a.deckMode && a.selected >= 0 {
		a.choose(a.results[a.selected], true)
		return true
	}
	if a.settings || a.converting || a.standby {
		return false
	}
	if a.deckMode {
		return a.deckStudioKeyDown(key)
	}
	if a.memoMode {
		if a.memoEditorActive() {
			if key == vkReturn {
				a.confirmMemoComposer()
				return true
			}
			return false
		}
		switch key {
		case vkReturn:
			if a.memos.rightView == memoViewDetail {
				a.toggleMemoDone()
			} else if _, cur := a.memos.currentItem(); cur != nil {
				a.memos.setRightView(memoViewDetail, time.Now(), a.prefs.ReduceMotion)
				a.redraw()
			}
			return true
		case vkPrior:
			if a.memos.page > 0 {
				a.memos.page--
				a.memos.selected = a.memos.page * memoPerPage
				a.memos.triggerListPage(-1, time.Now(), a.prefs.ReduceMotion)
				a.redraw()
			}
			return true
		case vkNext:
			if a.memos.page+1 < a.memos.pageCount() {
				a.memos.page++
				a.memos.selected = a.memos.page * memoPerPage
				a.memos.triggerListPage(1, time.Now(), a.prefs.ReduceMotion)
				a.redraw()
			}
			return true
		case vkDown:
			if len(a.memos.filtered) > 0 {
				a.memos.selected = clamp(a.memos.selected+2, 0, len(a.memos.filtered)-1)
				a.memos.page = a.memos.selected / memoPerPage
				a.redraw()
			}
			return true
		case vkUp:
			if len(a.memos.filtered) > 0 {
				a.memos.selected = clamp(a.memos.selected-2, 0, len(a.memos.filtered)-1)
				a.memos.page = a.memos.selected / memoPerPage
				a.redraw()
			}
			return true
		}
		return false
	}
	switch key {
	case vkTab:
		if editing {
			call(setFocus, a.panel)
		} else {
			call(setFocus, a.edit)
		}
		a.redraw()
	case vkReturn:
		if a.selected >= 0 {
			a.choose(a.results[a.selected], keyboardActive(vkControl))
		}
	case vkDown:
		a.stepSelection(columns)
	case vkUp:
		a.stepSelection(-columns)
	case vkPrior:
		a.setPage(a.page - 1)
	case vkNext:
		a.setPage(a.page + 1)
	case vkLeft, vkRight, vkHome, vkEnd:
		if editing {
			return false
		}
		switch key {
		case vkLeft:
			a.stepSelection(-1)
		case vkRight:
			a.stepSelection(1)
		case vkHome:
			a.setPage(0)
		case vkEnd:
			a.setPage(a.lastPage())
		}
	case 'C':
		if editing || !keyboardActive(vkControl) || a.selected < 0 {
			return false
		}
		a.copySymbol(a.results[a.selected])
	default:
		return false
	}
	return true
}

func (a *application) syncEdit(value string) {
	a.changingEdit = true
	call(setWindowText, a.edit, uintptr(unsafe.Pointer(textPointer(value))))
	a.changingEdit = false
	a.editNeedsRedraw = true
}

func (a *application) flushNativeEdits() {
	for _, h := range []uintptr{a.edit, a.memoTimeEdit} {
		if h != 0 && call(isWindowVisible, h) != 0 {
			call(redrawWindow, h, 0, 0, rdwInvalidate|rdwErase|rdwUpdateNow)
		}
	}
}

func (a *application) positionSearchEdit() {
	a.positionSearchEditAt(time.Now())
}

func (a *application) positionSearchEditAt(now time.Time) bool {
	a.positionEditors()
	moved := false
	ox, oy := a.workOffset()
	b, t := a.headerLayout(now).edit, a.panelTilt
	if a.strip {
		b = stripEdit
	}
	if a.memoEditorActive() {
		if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose && a.memos.catManageOpen {
			b = memoCatInputEdit
		} else {
			b = memoComposeTitleEdit
			if a.memoTimeEdit != 0 {
				tb := memoComposeTimeEdit
				if a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen {
					tb = dailyEditTimeEdit
				}
				mRect := box{ox + a.draw.px(tb.x), oy + a.draw.px(tb.y), a.draw.px(tb.w), a.draw.px(tb.h)}
				if mRect != a.lastMemoTimeRect {
					a.lastMemoTimeRect = mRect
					call(setWindowPos, a.memoTimeEdit, 0, signed(mRect.x), signed(mRect.y),
						uintptr(mRect.w), uintptr(mRect.h), swpNoZOrder|swpNoActivate|swpNoCopyBits)
					moved = true
				}
			}
		}
	}
	if a.edit == 0 {
		return moved
	}
	midY := float64(b.y) + float64(b.h)/2
	left, _ := t.project(float64(b.x), midY)
	right, _ := t.project(float64(b.x+b.w), midY)
	_, top := t.project(float64(b.x)+float64(b.w)/2, float64(b.y))
	x := int(math.Round(left * a.panelScale))
	y := int(math.Round(top * a.panelScale))
	w := int(math.Round(right*a.panelScale)) - x
	h := a.draw.px(b.y+b.h) - a.draw.px(b.y)
	x += ox
	y += oy
	nextRect := box{x, y, w, h}
	if nextRect != a.lastEditRect {
		a.lastEditRect = nextRect
		call(setWindowPos, a.edit, 0, signed(x), signed(y), uintptr(w), uintptr(h), swpNoZOrder|swpNoActivate|swpNoCopyBits)
		moved = true
	}
	return moved
}

func (a *application) activeNavModuleID() string {
	switch {
	case a.deckMode:
		return navDeck
	case a.standby || a.converting:
		return navSlot
	case a.memoMode:
		return navMemo
	default:
		return navSymbol
	}
}

func (a *application) isOverflowModule(id string) bool {
	order := a.prefs.navOrder()
	for i := 3; i < len(order); i++ {
		if order[i] == id {
			return true
		}
	}
	return false
}

func (a *application) activeHeaderTab() int {
	if a.settings {
		return -1 // Top-right Settings button stays compact (never expands)
	}
	id := a.activeNavModuleID()
	order := a.prefs.navOrder()
	for i := 0; i < 3 && i < len(order); i++ {
		if order[i] == id {
			return i
		}
	}
	return 3
}

func (a *application) navOrderRank(id string) int {
	order := a.prefs.navOrder()
	for i, v := range order {
		if v == id {
			return i
		}
	}
	return len(order)
}

func (a *application) headerLayout(now time.Time) headerMetrics {
	if a.inWork() {
		return headerMetrics{search: box{354, 16, 380, 42}, edit: box{387, 25, 302, 24}, clear: box{697, 22, 30, 30}}
	}
	order := a.prefs.navOrder()
	var pinnedW [3]int
	for i := 0; i < 3; i++ {
		if spec, ok := navModuleByID(order[i]); ok {
			pinnedW[i] = spec.ExpandedW
		} else {
			pinnedW[i] = 92
		}
	}
	return computeHeaderLayout(a.motion().headerFactors(now), pinnedW)
}

func (a *application) activateNavModule(id string, now time.Time) {
	a.expandStrip()
	a.stopShortcutRecording()
	a.setNavDrawer(navDrawerClosed, -1, now)
	prevMod := a.activeNavModuleID()
	if a.settings {
		prevMod = "_settings"
	}
	dir := 1
	if prevMod != "_settings" && a.navOrderRank(id) < a.navOrderRank(prevMod) {
		dir = -1
	}
	if prevMod == "_settings" {
		dir = -1
	}
	a.memos.worldAddOpen = false
	a.memos.dailyEditOpen = false
	a.memos.editingHabitID = ""
	a.memos.editingEventID = ""
	a.memos.calendarOpen = false
	a.memos.catManageOpen = false
	a.memos.catEditIdx = -1
	a.memos.filterDropdownOpen = false

	switch id {
	case navSymbol:
		if prevMod != navSymbol || a.settings || a.converting {
			a.beginPanelTransition(box{1, 74, panelWidth - 2, 441}, dir, now)
		}
		wasOther := (a.memoMode || a.standby || a.deckMode) && !a.settings && !a.converting
		a.standby, a.memoMode, a.deckMode = false, false, false
		if a.prefs.LastSection != launchSymbol {
			a.prefs.LastSection = launchSymbol
			a.prefs.save()
		}
		if wasOther {
			a.updateSearchCue()
			a.status = ""
			idx := a.activeCategory()
			a.pickerMotion.rail.jump(float64(idx))
			a.pickerMotion.categoryScroll.jump(float64(clamp(idx-1, 0, len(categories)-rows)))
			a.pickerMotion.triggerModeSwitch(now, a.prefs.ReduceMotion)
			a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
			a.syncHeaderTimer(now)
			a.positionSearchEditAt(now)
			a.showFields()
			a.redraw()
			return
		}
		a.switchPanel(false)
		a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
		a.syncHeaderTimer(now)
		a.positionSearchEditAt(now)
	case navMemo:
		alreadyMemo := a.memoMode && !a.settings && !a.standby && !a.converting && !a.deckMode
		if !alreadyMemo {
			a.beginPanelTransition(box{1, 74, panelWidth - 2, 441}, dir, now)
		}
		a.settings, a.standby, a.converting, a.deckMode, a.memoMode = false, false, false, false, true
		a.memos.rightView = memoViewList
		a.memos.rightSlide.jump(1)
		if a.prefs.LastSection != launchMemo {
			a.prefs.LastSection = launchMemo
			a.prefs.save()
		}
		a.updateSearchCue()
		a.memos.filter()
		a.pickerMotion.categoryScroll.jump(0)
		a.pickerMotion.selectCategory(now, a.memos.subTab)
		if !alreadyMemo {
			a.pickerMotion.triggerModeSwitch(now, a.prefs.ReduceMotion)
		}
		a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
		a.syncHeaderTimer(now)
		a.positionSearchEditAt(now)
		a.showFields()
		a.redraw()
	case navDeck:
		alreadyDeck := a.deckMode && !a.settings && !a.standby && !a.converting && !a.memoMode
		if !alreadyDeck {
			a.beginPanelTransition(box{1, 74, panelWidth - 2, 441}, dir, now)
		}
		a.settings, a.standby, a.converting, a.memoMode, a.deckMode = false, false, false, false, true
		if a.prefs.LastSection != launchDeck {
			a.prefs.LastSection = launchDeck
			a.prefs.save()
		}
		a.status = ""
		a.updateSearchCue()
		if !alreadyDeck {
			a.pickerMotion.triggerModeSwitch(now, a.prefs.ReduceMotion)
		}
		a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
		a.syncHeaderTimer(now)
		a.positionSearchEditAt(now)
		a.showFields()
		a.redraw()
	case navSlot:
		// Direct launch to primary SLOT secondary tool (Script Converter), no intermediate standby screen
		a.beginPanelTransition(box{1, 74, panelWidth - 2, 441}, dir, now)
		a.switchPanel(true)
	}
}

func (a *application) updateQuery(query string) {
	a.query, a.status, a.wheel = query, "", 0
	if a.memoMode {
		return
	}
	a.refresh(false)
}

func (a *application) refresh(animateBank bool) {
	a.results = a.catalog.results(a.category, a.query, a.prefs.History)
	a.page, a.selected = 0, -1
	if len(a.results) != 0 {
		a.selected = 0
	}
	now := time.Now()
	a.pickerMotion.resetTiles()
	a.pickerMotion.page.jump(0)
	a.pickerMotion.selectCategory(now, a.activeCategory())
	if animateBank {
		a.pickerMotion.switched = now
	} else {
		a.pickerMotion.switched = time.Time{}
	}
	a.inspectSelection(now, a.selected)
	a.redraw()
}

func (a *application) activeCategory() int {
	if a.category == "recent" && a.query != "" {
		return 1
	}
	for index, section := range categories {
		if section.ID == a.category {
			return index
		}
	}
	return 0
}

func (a *application) inspectSelection(now time.Time, index int) {
	id := -1
	if index >= 0 && index < len(a.results) {
		id = a.results[index]
	}
	a.pickerMotion.inspect(now, id)
}

func (a *application) motion() pickerMotion {
	m := a.pickerMotion
	m.mechanical = a.prefs.Light
	if a.prefs.ReduceMotion {
		return m.settled()
	}
	return m
}

func (a *application) setTheme(id string) {
	a.commitThemeWithTransition(id, time.Now())
}

func (a *application) lastPage() int { return max(0, (len(a.results)-1)/perPage) }

func (a *application) setPage(page int) {
	page = clamp(page, 0, a.lastPage())
	if len(a.results) > 0 && page != a.page {
		a.moveSelection(page * perPage)
	}
}

func (a *application) stepSelection(amount int) {
	if len(a.results) > 0 {
		a.moveSelection(clamp(a.selected+amount, 0, len(a.results)-1))
	}
}

func (a *application) moveSelection(index int) {
	now := time.Now()
	a.selected, a.page, a.status = index, index/perPage, ""
	a.pickerMotion.browse(now, a.page)
	a.inspectSelection(now, index)
	a.redraw()
}

func (a *application) selectVisibleTile(index int, copyOnly bool) {
	a.selected, a.page = index, index/perPage
	a.pickerMotion.page.jump(float64(a.page))
	a.inspectSelection(time.Now(), index)
	a.choose(a.results[index], copyOnly)
}

func (a *application) scrollPage(amount int) {
	a.wheel += amount
	for a.wheel >= 120 {
		a.setPage(a.page - 1)
		a.wheel -= 120
	}
	for a.wheel <= -120 {
		a.setPage(a.page + 1)
		a.wheel += 120
	}
}

func (a *application) panelWheel(w, l uintptr) {
	if a.strip {
		a.stripScroll(w)
		return
	}
	if a.settings || a.converting || a.standby {
		return
	}
	if a.deckMode {
		position := messagePoint(l)
		call(screenToClient, a.panel, uintptr(unsafe.Pointer(&position)))
		x, y := a.panelPoint(position)
		amount := int(int16(hi(w)))
		a.deckStudioWheel(x, y, amount)
		return
	}
	if a.memoMode {
		position := messagePoint(l)
		call(screenToClient, a.panel, uintptr(unsafe.Pointer(&position)))
		x, y := a.panelPoint(position)
		amount := int(int16(hi(w)))
		a.memoWheel(x, y, amount)
		return
	}
	position := messagePoint(l)
	call(screenToClient, a.panel, uintptr(unsafe.Pointer(&position)))
	x, y := a.panelPoint(position)
	amount := int(int16(hi(w)))
	if categoryWheel.inside(x, y) {
		a.categoryWheelDelta += amount
		if steps := a.categoryWheelDelta / 120; steps != 0 {
			a.categoryWheelDelta %= 120
			a.scrollCategories(-steps)
		}
		return
	}
	if a.deckStudioWheel(x, y, amount) {
		return
	}
	if !a.settings {
		a.scrollPage(amount)
	}
}

func (a *application) scrollCategories(rows int) {
	first := int(a.pickerMotion.categoryScroll.target)
	a.pickerMotion.scrollCategories(time.Now(), first+rows)
	a.redraw()
}

func (a *application) setCategory(id string) {
	if !a.settings && a.category == id && a.query == "" {
		return
	}
	a.category, a.settings, a.status, a.query, a.wheel = id, false, "", "", 0
	call(showWindow, a.edit, swShowNoActivate)
	a.syncEdit("")
	a.refresh(true)
	call(setFocus, a.edit)
}

func (a *application) changeSettings(show bool) {
	a.expandStrip()
	if a.settings != show {
		dir := 1
		if !show {
			dir = -1
		}
		a.beginPanelTransition(box{1, 74, panelWidth - 2, 441}, dir, time.Now())
	}
	a.settings = show
	a.convert.queuedCopy = false
	if show {
		a.startupEnabled, _ = startupRegistered()
	}
	a.status = ""
	a.stopShortcutRecording()
	a.shortcutStatus = ""
	if show {
		a.settingsPage = basicPage
	}
	a.restartPanel(time.Now())
	a.positionSearchEdit()
	a.showFields()
	a.redraw()
}

func (a *application) setTopmost() {
	a.prefs.Topmost = !a.prefs.Topmost
	if !a.prefs.Topmost {
		a.manualTopOverride = false
	}
	a.enforceTopmost(true)
	a.prefs.save()
}

func (a *application) showLicenses() {
	data, err := assets.ReadFile("assets/Third-Party-Notices.txt")
	path := preferencePath()
	if err == nil && path != "" {
		path = filepath.Join(filepath.Dir(path), "Third-Party-Notices.txt")
		err = os.MkdirAll(filepath.Dir(path), 0700)
		if err == nil {
			err = os.WriteFile(path, data, 0600)
		}
		if err == nil && call(proc(shell32, "ShellExecuteW"), a.panel,
			uintptr(unsafe.Pointer(textPointer("open"))), uintptr(unsafe.Pointer(textPointer(path))), 0, 0, 1) > 32 {
			return
		}
	}
	tell(a.panel, a.ui("刻录终端 · 许可与来源", "KayDeck · Notices and credits"),
		a.ui("非官方同人作品。\nEmoji 与检索数据使用 Unicode、CLDR 和 Noto Emoji。\n字体基于 Noto Sans CJK SC。",
			"Unofficial fan project.\nEmoji and search data use Unicode, CLDR and Noto Emoji.\nThe UI font is based on Noto Sans CJK SC."))
}

func (a *application) panelClick(x, y int, right bool) {
	if !a.opened {
		return
	}
	a.preview = false
	hit := func(target box) bool { return target.inside(x, y) }
	if right {
		if a.converting || a.memoMode || a.deckMode || a.settings || a.standby {
			return
		}
		if tile := a.hitTile(x, y); !a.settings && tile >= 0 {
			a.selectVisibleTile(tile, true)
		}
		return
	}
	if a.inWork() && hit(workBack) {
		a.workBackAction()
		return
	}
	if !a.inWork() && hit(closeKey) {
		a.hidePanel()
		return
	}
	now := time.Now()
	hdr := a.headerLayout(now)
	order := a.prefs.navOrder()
	for i := 0; i < 3; i++ {
		if hit(hdr.pinned[i]) {
			a.triggerClickFlash(hdr.pinned[i], now)
			if order[i] == navSlot {
				// Pinned SLOT opens direct secondary-tool dropdown right beneath this button
				if a.navDrawerMode == navDrawerSlot && a.navDrawerSlotIdx == i {
					a.setNavDrawer(navDrawerClosed, -1, now)
				} else {
					a.setNavDrawer(navDrawerSlot, i, now)
				}
				playTapeSFX(tapeSFXClick)
				a.redraw()
				return
			}
			a.activateNavModule(order[i], now)
			return
		}
	}
	if hit(hdr.expand) {
		a.triggerClickFlash(hdr.expand, now)
		if a.navDrawerMode == navDrawerExpand {
			a.setNavDrawer(navDrawerClosed, -1, now)
		} else {
			a.setNavDrawer(navDrawerExpand, -1, now)
		}
		playTapeSFX(tapeSFXClick)
		a.redraw()
		return
	}
	if hit(hdr.settings) {
		a.triggerClickFlash(hdr.settings, now)
		a.setNavDrawer(navDrawerClosed, -1, now)
		a.standby = false
		a.memoMode = false
		a.deckMode = false
		a.updateSearchCue()
		a.changeSettings(!a.settings)
		a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
		a.positionSearchEdit()
		return
	}
	if a.settings {
		insideHotkeyBtn := false
		if a.settingsPage == keysPage {
			scope := hotkeyScopes[clamp(a.keysScope, 0, len(hotkeyScopes)-1)].key
			actions := hotkeyActionsForScope(scope)
			for i, act := range actions {
				if !act.Reserved && hit(hotkeyButtonBox(i)) {
					insideHotkeyBtn = true
					break
				}
			}
		}
		if !insideHotkeyBtn {
			a.stopShortcutRecording()
			a.shortcutStatus = ""
		}
		if idx := a.hitCategory(x, y); idx >= 0 && idx < len(settingsSections) {
			now := time.Now()
			if idx != a.settingsPage {
				dir := 1
				if idx < a.settingsPage {
					dir = -1
				}
				a.beginPanelTransition(box{236, 78, 654, 434}, dir, now)
			}
			a.settingsPage = idx
			if idx != displayPage {
				a.tape.clearRackHover(now, a.prefs.ReduceMotion)
			}
			a.pickerMotion.selectCategory(now, idx)
			a.pickerMotion.switched = now
			a.redraw()
			return
		}
		if !a.isActiveSettingsTarget(x, y) {
			a.redraw()
			return
		}
		switch {
		case a.settingsPage == displayPage && hit(displayOpenDeckKey):
			a.activateNavModule(navDeck, now)
			return
		case a.settingsPage == displayPage && hit(motionKey):
			a.prefs.ReduceMotion = !a.prefs.ReduceMotion
			a.prefs.save()
			if a.prefs.ReduceMotion {
				a.pickerMotion = a.pickerMotion.settled()
			}
		case a.settingsPage == displayPage && hit(followKey):
			a.prefs.FollowCursor = !a.prefs.FollowCursor
			a.prefs.save()
		case a.settingsPage == displayPage && hit(buddyLyricKey):
			a.prefs.HideBuddyLyrics = !a.prefs.HideBuddyLyrics
			a.prefs.save()
			a.updateLyricOverlay(now)
		case a.settingsPage == displayPage && hit(chineseKey):
			a.setLanguage("zh")
		case a.settingsPage == displayPage && hit(englishKey):
			a.setLanguage("en")
		case a.settingsPage == displayPage && hit(launchLastKey):
			a.prefs.LaunchSection = launchLast
			a.prefs.save()
		case a.settingsPage == displayPage && hit(launchSymbolKey):
			a.prefs.LaunchSection = launchSymbol
			a.prefs.save()
		case a.settingsPage == displayPage && hit(launchMemoKey):
			a.prefs.LaunchSection = launchMemo
			a.prefs.save()
		case a.settingsPage == displayPage && hit(launchDeckKey):
			a.prefs.LaunchSection = launchDeck
			a.prefs.save()
		case a.settingsPage == displayPage:
			for i := 0; i < 4; i++ {
				if hit(navOrderLeftBtn(i)) {
					if a.prefs.moveNavModule(i, -1) {
						a.prefs.save()
						playTapeSFX(tapeSFXClick)
						a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
						a.positionSearchEditAt(now)
					}
					break
				}
				if hit(navOrderRightBtn(i)) {
					if a.prefs.moveNavModule(i, 1) {
						a.prefs.save()
						playTapeSFX(tapeSFXClick)
						a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
						a.positionSearchEditAt(now)
					}
					break
				}
			}
		case a.settingsPage == keysPage && hit(hotkeyResetAll):
			a.resetAllShortcuts()
		case a.settingsPage == keysPage:
			switchedScope := false
			for i := range hotkeyScopes {
				if hit(hotkeyScopeTabBox(i)) {
					a.keysScope = i
					a.stopShortcutRecording()
					a.shortcutStatus = ""
					switchedScope = true
					break
				}
			}
			if !switchedScope {
				scope := hotkeyScopes[clamp(a.keysScope, 0, len(hotkeyScopes)-1)].key
				actions := hotkeyActionsForScope(scope)
				for i, act := range actions {
					if !act.Reserved && hit(hotkeyButtonBox(i)) {
						a.startShortcutRecordingFor(act.ID)
						break
					}
				}
			}
		case a.settingsPage == aboutPage && hit(licensesKey):
			a.showLicenses()
		case a.settingsPage == basicPage && (hit(clickMode) || hit(hoverMode)):
			if a.desk.shell.windowed != hit(hoverMode) {
				a.surfaceCmd("fit")
			}
		case a.settingsPage == basicPage && hit(topmostKey):
			a.setTopmost()
		case a.settingsPage == basicPage && hit(edgeHideKey):
			a.prefs.FixedLyrics = !a.prefs.FixedLyrics
			if a.prefs.FixedLyrics {
				a.prefs.HideBuddyLyrics = false
			}
			a.prefs.save()
			a.updateLyricOverlay(now)
		case a.settingsPage == basicPage && hit(startupOption):
			a.toggleStartup()
		case a.settingsPage == basicPage && hit(fullscreenKey):
			a.prefs.FullscreenYield = !a.prefs.FullscreenYield
			a.manualTopOverride = false
			a.prefs.save()
			a.enforceTopmost(true)
		case a.settingsPage == basicPage && hit(alertToastKey):
			a.prefs.AlertChannel = alertChannelToast
			a.prefs.save()
			playReminderChime(true)
		case a.settingsPage == basicPage && hit(alertSystemKey):
			a.prefs.AlertChannel = alertChannelSystem
			a.prefs.save()

		case a.settingsPage == basicPage && hit(exitKey):
			call(postMessage, a.buddy, wmClose, 0, 0)
		}
		a.redraw()
		return
	}
	if a.standby {
		if hit(slotToolCardBox(0)) {
			a.standby = false
			a.memoMode = false
			a.switchPanel(true)
			return
		}
		if hit(standbyBackKey) {
			now := time.Now()
			a.standby = false
			a.converting = false
			idx := a.activeCategory()
			a.pickerMotion.rail.jump(float64(idx))
			a.pickerMotion.categoryScroll.jump(float64(clamp(idx-1, 0, len(categories)-rows)))
			a.pickerMotion.triggerModeSwitch(now, a.prefs.ReduceMotion)
			a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
			a.positionSearchEdit()
			a.showFields()
			a.redraw()
		}
		return
	}
	if a.memoMode {
		a.memoClick(x, y)
		return
	}
	if a.converting {
		a.conversionClick(x, y)
		return
	}
	if hit(categoryPrev) {
		a.scrollCategories(-1)
		return
	}
	if hit(categoryNext) {
		a.scrollCategories(1)
		return
	}
	if category := a.hitCategory(x, y); category >= 0 {
		a.setCategory(categories[category].ID)
		return
	}
	actionsVisible := a.motion().actions(time.Now()) > .26
	switch {
	case hit(hdr.clear) && a.query != "":
		a.syncEdit("")
		a.updateQuery("")
		call(setFocus, a.edit)
	case hit(hdr.search):
		call(setFocus, a.edit)
	case hit(previousKey):
		a.setPage(a.page - 1)
	case hit(nextKey):
		a.setPage(a.page + 1)
	case actionsVisible && hit(copyKey) && len(a.recovery) != 0:
		a.copyRecovery()
	case actionsVisible && hit(copyKey) && a.selected >= 0:
		a.choose(a.results[a.selected], true)
	case actionsVisible && hit(insertKey) && a.selected >= 0:
		if a.copyMode() {
			if a.copyGlyphs([]string{a.catalog.items[a.results[a.selected]].Glyph}) {
				a.leaveSurface()
			}
		} else {
			a.choose(a.results[a.selected], false)
		}
	default:
		if tile := a.hitTile(x, y); tile >= 0 {
			a.selectVisibleTile(tile, keyboardActive(vkControl))
		}
	}
}

func (a *application) hitTile(x, y int) int {
	return a.motion().tileAt(x, y, len(a.results), time.Now(), a.prefs.ReduceMotion)
}

func (a *application) hitCategory(x, y int) int {
	return a.motion().categoryAt(x, y, time.Now())
}

func (a *application) activeSettingsTargets(now time.Time) []box {
	_ = now
	return settingsTargets(a.settingsPage)
}

func (a *application) isActiveSettingsTarget(x, y int) bool {
	for _, b := range a.activeSettingsTargets(time.Now()) {
		if b.inside(x, y) {
			return true
		}
	}
	return false
}

func (a *application) interactivePoint(x, y int) bool {
	if a.inWork() && workBack.inside(x, y) {
		return true
	}
	hdr := a.headerLayout(time.Now())
	if a.navDrawerMode != navDrawerClosed {
		if a.navDrawerHoverID(hdr, x, y) >= 0 {
			return true
		}
	}
	if hdr.pinned[0].inside(x, y) || hdr.pinned[1].inside(x, y) || hdr.pinned[2].inside(x, y) || hdr.expand.inside(x, y) || closeKey.inside(x, y) || hdr.settings.inside(x, y) {
		return true
	}
	if a.settings {
		idx := a.hitCategory(x, y)
		return idx >= 0 && idx < 4 || a.isActiveSettingsTarget(x, y)
	}
	if a.deckMode {
		if a.tape.stage == deckStageTape && a.tape.rackHitSlot(x, y, time.Now(), a.prefs.ReduceMotion) >= 0 {
			return true
		}
		if a.tape.stage == deckStageSynth && synthKeybedBox.inside(x, y) {
			return true
		}
		for _, b := range deckStudioControlBoxes(a.tape.stage, a.synth.voice, a.synth.stripMode) {
			if b.inside(x, y) {
				return true
			}
		}
		return false
	}
	if a.standby {
		return slotToolCardBox(0).inside(x, y) || standbyBackKey.inside(x, y)
	}
	if a.memoMode {
		return a.isMemoTarget(x, y)
	}
	if a.converting {
		return a.overConversion(x, y)
	}
	return a.hitCategory(x, y) >= 0 ||
		categoryPrev.inside(x, y) && a.pickerMotion.categoryScroll.target > 0 ||
		categoryNext.inside(x, y) && a.pickerMotion.categoryScroll.target < float64(len(categories)-rows) ||
		closeKey.inside(x, y) || settingsKey.inside(x, y) ||
		(!a.settings && (a.hitTile(x, y) >= 0 || previousKey.inside(x, y) ||
			nextKey.inside(x, y) || copyKey.inside(x, y) || insertKey.inside(x, y) ||
			hdr.clear.inside(x, y) && a.query != ""))
}

func (a *application) trackPanelPointer(position point, now time.Time) {
	if a.strip {
		x, y := a.panelPoint(position)
		if x != a.hoverX || y != a.hoverY {
			a.hoverX = x
			a.hoverY = y
			a.requestFrame()
		}
		return
	}
	if !a.opened {
		return
	}
	if a.followsPointer() {
		ox, oy := a.workOffset()
		a.pickerMotion.followPointer(now, float64(int(position.X)-ox)/a.panelScale, float64(int(position.Y)-oy)/a.panelScale, a.prefs.ReduceMotion)
	}
	if a.panelPointer != position {
		a.panelPointer = position
		a.updatePanelHover(now, true)
		// Keep hit testing synchronous, but coalesce high-polling-rate mice
		// into one paint on the shared animation clock.
		a.pointerPending = a.followsPointer() || a.draw.hotID != a.hoverID(now) || a.draw.hotTile != a.pickerMotion.hoveredTile
	} else if a.followsPointer() && a.pickerMotion.pointerTilt(now) != a.panelTilt {
		a.pointerPending = true
	}
}

func (a *application) updatePanelHover(now time.Time, moved bool) {
	a.hoverX, a.hoverY = -1, -1
	if a.panelPointer.X >= 0 && a.panelPointer.Y >= 0 {
		a.hoverX, a.hoverY = a.panelPoint(a.panelPointer)
	}
	hdr := a.headerLayout(now)
	hoverTab := -1
	switch {
	case hdr.pinned[0].inside(a.hoverX, a.hoverY):
		hoverTab = 0
	case hdr.pinned[1].inside(a.hoverX, a.hoverY):
		hoverTab = 1
	case hdr.pinned[2].inside(a.hoverX, a.hoverY):
		hoverTab = 2
	case hdr.expand.inside(a.hoverX, a.hoverY):
		if a.isOverflowModule(a.activeNavModuleID()) || a.navDrawerMode == navDrawerExpand {
			hoverTab = 3
		}
		// Top-right Settings button intentionally excluded from hoverTab so it never expands on hover.
	}
	if a.pickerMotion.updateHeader(now, a.activeHeaderTab(), hoverTab, a.prefs.ReduceMotion) {
		if a.draw != nil {
			a.draw.dirty = true
		}
		a.pointerPending = false
		a.syncHeaderTimer(now)
		a.requestFrame()
	}
	m := a.motion()
	if a.deckMode && !a.settings && a.tape.stage == deckStageTape {
		if a.tape.updateRackHover(a.hoverX, a.hoverY, now, a.prefs.ReduceMotion) {
			if a.draw != nil {
				a.draw.dirty = true
			}
			a.requestFrame()
		}
	} else if a.tape.hoveredRack >= 0 {
		a.tape.clearRackHover(now, a.prefs.ReduceMotion)
	}
	if a.memoMode && !a.settings && !a.standby && !a.converting && a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewDetail {
		if a.memos.updateDetailHover(a.hoverX, a.hoverY, now, a.prefs.ReduceMotion) {
			if a.draw != nil {
				a.draw.dirty = true
			}
			a.requestFrame()
		}
	}
	if a.settings || a.memoMode || a.converting || a.deckMode || m.page.active(now) {
		a.pickerMotion.hoverTile(now, -1)
		return
	}
	index := m.tileAt(a.hoverX, a.hoverY, len(a.results), now, a.prefs.ReduceMotion)
	if moved || index != m.hoveredTile {
		preview := a.selected
		if index >= 0 {
			preview = index
		}
		a.inspectSelection(now, preview)
		a.pickerMotion.hoverTile(now, index)
	}
}

func (a *application) followsPointer() bool {
	return !a.strip && !a.prefs.ReduceMotion && !a.memoEditorActive() && trackingEnabled(a.prefs.FollowCursor, a.converting || a.deckMode, a.settings)
}
func (a *application) redraw() {
	if a.draw != nil {
		a.draw.dirty = true
	}
	a.requestFrame()
}
func (a *application) requestFrame() {
	if a.opened && a.panel != 0 {
		if a.inWork() {
			v := a.view
			r := winRect{int32(v.x), int32(v.y), int32(v.x + v.w), int32(v.y + v.h)}
			call(invalidateRect, a.panel, uintptr(unsafe.Pointer(&r)), 0)
		} else {
			call(invalidateRect, a.panel, 0, 0)
		}
	}
}

func (a *application) over(b box) bool { return b.inside(a.hoverX, a.hoverY) }

func (a *application) paintPanelInto(surface uintptr) {
	now := time.Now()
	if a.memos.timer.running {
		a.stepMemoTimer(now)
	}
	a.stepTapeDeck(now)
	if a.followsPointer() && a.panelPointer.X >= 0 && (keyHeld(vkLButton) || keyHeld(vkRButton)) {
		// Keep targets and the edit caret steady while the user presses or drags.
		a.pickerMotion.holdPointer(a.panelTilt)
	}
	d := a.draw
	width, height := d.px(panelWidth), d.px(panelHeight)
	d.prepareArtwork(width, height)
	tilt := a.pickerMotion.pointerTilt(now)
	if !a.followsPointer() || d.buffer == nil {
		tilt = panelTilt{}
	}
	a.panelTilt = tilt
	editMoved := a.positionSearchEditAt(now)
	if a.converting && !a.settings {
		if offsets := a.motion().editorOffsets(now); offsets != a.convert.offsets {
			a.placeEditors(offsets)
		}
	}
	if a.memoMode && !a.settings && !a.standby && !a.converting {
		if want := a.memoNativeEditState(now); want != a.memoEditsState {
			if a.positionSearchEditAt(now) {
				editMoved = true
			}
			a.showFields()
			if want != 0 && call(getForegroundWindow) == a.panel {
				call(setFocus, a.edit)
			}
		}
	}
	a.updatePanelHover(now, false)

	a.compositePanel(now, surface)
	if editMoved || a.editNeedsRedraw {
		a.editNeedsRedraw = false
		a.flushNativeEdits()
	}
}

const headerTimerID = 3

func (a *application) syncHeaderTimer(now time.Time) {
	if a.buddy == 0 {
		return
	}
	want := a.opened && !a.inWork() && !a.prefs.ReduceMotion && a.pickerMotion.headerActive(now)
	if want && !a.headerTimer {
		a.headerTimer = true
		call(setTimer, a.buddy, headerTimerID, 16, 0)
	} else if !want && a.headerTimer {
		a.headerTimer = false
		call(proc(user32, "KillTimer"), a.buddy, headerTimerID)
	}
}
