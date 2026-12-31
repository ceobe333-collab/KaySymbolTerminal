package main

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unsafe"
)

func urgentRed() color {
	if dayMode {
		return rgb(206, 52, 34)
	}
	return rgb(245, 96, 68)
}

func urgencyColor(level int) color {
	switch level {
	case 0:
		return dim
	case 1:
		return aqua
	case 2:
		return amber
	default:
		return urgentRed()
	}
}

func (a *application) uiCategory(name string) string {
	return localizeEventCategory(name, a.prefs.Language != "en")
}

func (a *application) uiDailySlot(slotZH string) string {
	return localizeDailySlot(slotZH, a.prefs.Language != "en")
}

func (a *application) uiHabitTitle(title string) string {
	return localizeHabitTitle(title, a.prefs.Language != "en")
}

func grayBlend(c color, g float64) color {
	if g <= 0.005 {
		return c
	}
	if g >= 0.995 {
		return toGrayscale(c)
	}
	return tint(c, toGrayscale(c), g)
}

func packRGB(c color) uint32 {
	return uint32(c) & 0x00ffffff
}

func unpackRGB(v uint32) color {
	return color(v & 0x00ffffff)
}

func eventDetailTargetColors(it memoEvent, now time.Time) (urgCol, barCol, statusCol color) {
	urgCol = urgencyColor(it.Urgency)
	barCol = amber
	statusCol = amber
	if it.Done {
		return toGrayscale(urgCol), toGrayscale(dim), toGrayscale(muted)
	}
	if !now.Before(it.DueAt) {
		statusCol = urgentRed()
		barCol = urgentRed()
	} else if it.Urgency >= 3 {
		barCol = urgentRed()
	}
	return urgCol, barCol, statusCol
}

func (a *application) doneDetailGrayMix(now time.Time) float64 {
	if !a.memoMode || a.settings || a.standby || a.converting {
		return 0
	}
	if a.memos.subTab != memoTabEvents || a.memos.rightView != memoViewDetail {
		return 0
	}
	_, cur := a.memos.currentItem()
	if cur == nil {
		return 0
	}
	return a.memos.detailGrayLevel(*cur, now, a.prefs.ReduceMotion)
}

func (a *application) syncDetailColors(cur *memoEvent, now time.Time) (urgCol, barCol, statusCol color, prog float64) {
	if cur == nil {
		return amber, amber, amber, 1.0
	}
	s := &a.memos
	reduced := a.prefs.ReduceMotion
	tUrg, tBar, tStatus := eventDetailTargetColors(*cur, now)
	overdue := !cur.Done && !now.Before(cur.DueAt)
	tProg := eventProgress(*cur, now)
	if s.detailItemID != cur.ID {
		s.detailItemID = cur.ID
		s.detailPrevDone = cur.Done
		s.detailPrevUrg = cur.Urgency
		s.detailPrevOverdue = overdue
		s.detailPrevDueAt = cur.DueAt
		grayVal := 0.0
		if cur.Done {
			grayVal = 1.0
		}
		s.detailGrayTween.jump(grayVal)
		s.detailUrgRGBFrom, s.detailUrgRGBTo = packRGB(tUrg), packRGB(tUrg)
		s.detailBarRGBFrom, s.detailBarRGBTo = packRGB(tBar), packRGB(tBar)
		s.detailStatusRGBFrom, s.detailStatusRGBTo = packRGB(tStatus), packRGB(tStatus)
		s.detailColorTween.jump(1)
		s.detailProgFrom, s.detailProgTo, s.detailLastProg = tProg, tProg, tProg
		s.detailProgTween.jump(1)
		return tUrg, tBar, tStatus, tProg
	}
	ct := 1.0
	if !reduced {
		ct = clamp01(s.detailColorTween.at(now))
	}
	curUrg := tint(unpackRGB(s.detailUrgRGBFrom), unpackRGB(s.detailUrgRGBTo), ct)
	curBar := tint(unpackRGB(s.detailBarRGBFrom), unpackRGB(s.detailBarRGBTo), ct)
	curStatus := tint(unpackRGB(s.detailStatusRGBFrom), unpackRGB(s.detailStatusRGBTo), ct)
	doneChanged := cur.Done != s.detailPrevDone
	urgChanged := cur.Urgency != s.detailPrevUrg
	overdueChanged := overdue != s.detailPrevOverdue
	dueChanged := !cur.DueAt.Equal(s.detailPrevDueAt)
	if doneChanged {
		grayTarget := 0.0
		if cur.Done {
			grayTarget = 1.0
		}
		if reduced {
			s.detailGrayTween.jump(grayTarget)
		} else {
			s.detailGrayTween.move(now, grayTarget, memoDetailGrayDuration)
		}
		s.triggerDetailPulse(detailSlotStatus, now, reduced)
		s.triggerDetailPulse(detailSlotDone, now, reduced)
		s.startDetailProgTransition(s.detailLastProg, tProg, now, reduced)
		s.detailPrevDone = cur.Done
	} else if dueChanged {
		s.startDetailProgTransition(s.detailLastProg, tProg, now, reduced)
		s.triggerDetailPulse(detailSlotProg, now, reduced)
	}
	if doneChanged || urgChanged || overdueChanged {
		s.startDetailColorTransition(packRGB(curUrg), packRGB(tUrg), packRGB(curBar), packRGB(tBar), packRGB(curStatus), packRGB(tStatus), now, reduced)
		if overdueChanged {
			s.triggerDetailPulse(detailSlotStatus, now, reduced)
		}
		s.detailPrevUrg = cur.Urgency
		s.detailPrevOverdue = overdue
	}
	if dueChanged {
		s.detailPrevDueAt = cur.DueAt
	}
	ct = 1.0
	if !reduced {
		ct = clamp01(s.detailColorTween.at(now))
	}
	urgCol = tint(unpackRGB(s.detailUrgRGBFrom), unpackRGB(s.detailUrgRGBTo), ct)
	barCol = tint(unpackRGB(s.detailBarRGBFrom), unpackRGB(s.detailBarRGBTo), ct)
	statusCol = tint(unpackRGB(s.detailStatusRGBFrom), unpackRGB(s.detailStatusRGBTo), ct)
	prog = s.detailProgValue(tProg, now, reduced)
	return urgCol, barCol, statusCol, prog
}

func (a *application) drawSpinRefreshIcon(cx, cy, r, spinDeg float64, col color, alpha float64) {
	d := a.draw
	if alpha <= 0.01 || r <= 1.0 {
		return
	}
	d.flushAA()
	startDeg := -60.0 + spinDeg
	endDeg := startDeg + 258.0
	d.aaEllipseArc(cx, cy, r, r, startDeg, endDeg, 1.45, col, alpha)
	rad := endDeg * math.Pi / 180.0
	sn, cs := math.Sincos(rad)
	tipX, tipY := cx+r*cs, cy+r*sn
	// Tangent direction (clockwise)
	tx, ty := -sn, cs
	nx, ny := cs, sn
	headLen := max(2.8, r*0.62)
	headW := max(2.0, r*0.44)
	d.aaFillPolygon([]pointF{
		{tipX + tx*headLen*0.55, tipY + ty*headLen*0.55},
		{tipX - tx*headLen*0.55 + nx*headW, tipY - ty*headLen*0.55 + ny*headW},
		{tipX - tx*headLen*0.55 - nx*headW, tipY - ty*headLen*0.55 - ny*headW},
	}, col, alpha)
}

func (a *application) memoEditorActive() bool {
	if !a.memoMode {
		return false
	}
	return (a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose) ||
		(a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen)
}

// memoNativeEditState returns:
//
//	0 = hide both native EDIT controls (list, detail, calendar dropdown, or sliding)
//	1 = show memoTimeEdit + a.edit (Event Composer / Daily Habit Editor)
//	2 = show only a.edit (Category Manager add/rename input)
func (a *application) memoNativeEditState(now time.Time) int {
	if !a.memoEditorActive() {
		return 0
	}
	if !a.prefs.ReduceMotion && a.memos.rightSlide.active(now) {
		return 0
	}
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose {
		if a.memos.calendarOpen {
			return 0
		}
		if a.memos.catManageOpen {
			return 2
		}
	}
	return 1
}

func (a *application) memoNeedsNativeEdits(now time.Time) bool {
	return a.memoNativeEditState(now) != 0
}

func (a *application) openCategoryManager() {
	a.memos.draftTitle = windowText(a.edit)
	a.memos.calendarOpen = false
	a.memos.catManageOpen = true
	a.memos.catEditIdx = -1
	a.memos.ensureCategoriesValid()
	a.syncEdit("")
	a.query = ""
	a.updateSearchCue()
	a.positionSearchEdit()
	a.showFields()
	call(setFocus, a.edit)
	a.redraw()
}

func (a *application) closeCategoryManager() {
	a.memos.catManageOpen = false
	a.memos.catEditIdx = -1
	a.memos.ensureCategoriesValid()
	a.syncEdit(a.memos.draftTitle)
	a.query = a.memos.draftTitle
	a.syncMemoTimeEdit(a.memos.draft.dueAt)
	a.updateSearchCue()
	a.positionSearchEdit()
	a.showFields()
	call(setFocus, a.edit)
	a.redraw()
}

func (a *application) submitCategoryInput() {
	name := windowText(a.edit)
	if a.memos.catEditIdx >= 0 {
		oldName, ok := a.memos.renameEventCategory(a.memos.catEditIdx, name)
		if ok {
			newName := a.memos.categories[clamp(a.memos.catEditIdx, 0, len(a.memos.categories)-1)]
			a.memos.save()
			a.status = fmt.Sprintf(a.ui("分类「%s」已更新为「%s」", "Renamed %s to %s"), a.uiCategory(oldName), a.uiCategory(newName))
			a.memos.catEditIdx = -1
			a.syncEdit("")
			a.query = ""
		} else {
			a.status = a.ui("分类名不能为空或重复", "Category name invalid or duplicate")
		}
	} else {
		if a.memos.addEventCategory(name) {
			added := a.memos.categories[clamp(a.memos.draft.typeIdx, 0, len(a.memos.categories)-1)]
			a.memos.save()
			a.status = fmt.Sprintf(a.ui("已新增分类「%s」", "Added category %s"), a.uiCategory(added))
			a.syncEdit("")
			a.query = ""
		} else {
			a.status = a.ui("分类名无效、重复或已达上限", "Category invalid, duplicate, or limit reached")
		}
	}
	a.redraw()
}

func (a *application) panelButtonDetail(b box, icon, label string, enabled, primary bool, slot int, grayAmt float64, now time.Time) {
	d := a.draw
	grayAmt = clamp01(grayAmt)
	reduced := a.prefs.ReduceMotion
	hov := 0.0
	if enabled {
		hov = a.memos.detailHoverLevel(slot, a.over(b), now, reduced)
	}
	pulse := a.memos.detailPulseStrength(slot, now, reduced)
	var fill, stroke, foreground color
	if !enabled {
		fill, stroke, foreground = toGrayscale(field), toGrayscale(line), toGrayscale(dim)
	} else if primary {
		if dayMode {
			fill = tint(goldTile, amber, hov)
			stroke = tint(goldTile, ink, hov)
			foreground = rgb(255, 255, 255)
		} else {
			fill = tint(goldTile, hotAmber, hov)
			stroke = tint(hotAmber, faceplate, hov)
			foreground = tint(goldInk, terminalInk, hov)
		}
	} else {
		if dayMode {
			fill = tint(header, faceplate, hov)
			stroke = tint(brightLine, ink, hov)
			foreground = ink
		} else {
			fill = tint(header, opticRim, hov)
			stroke = tint(brightLine, aqua, hov)
			foreground = ink
		}
	}
	if enabled && grayAmt > 0.005 {
		fill = grayBlend(fill, grayAmt)
		stroke = grayBlend(stroke, grayAmt)
		foreground = grayBlend(foreground, grayAmt)
	}
	if pulse > 0.01 {
		pCol := amber
		if primary {
			pCol = hotAmber
		} else if slot == detailSlotSnooze {
			pCol = aqua
		}
		pCol = grayBlend(pCol, grayAmt)
		fill = tint(fill, pCol, 0.28*pulse)
		stroke = tint(stroke, pCol, 0.90*pulse)
	}
	pressed := enabled && !reduced && a.over(b) && (a.memos.detailPressSlot == slot || d.pressing)
	if pressed {
		b.y += 2
		b.h -= 2
		if primary {
			stroke = hotAmber
		} else {
			stroke = grayBlend(amber, grayAmt)
		}
	}
	d.keyFace(b, fill, stroke)
	if enabled {
		tx1, tx2 := keyTopSpan(b)
		if tx2 > tx1 {
			d.segment(tx1, b.y+1, tx2, b.y+1, grayBlend(tint(fill, faceplate, .24), grayAmt))
		}
		bx1, bx2 := keyBottomSpan(b)
		if primary && bx2 > bx1+2 {
			d.fill(box{bx1 + 1, b.y + b.h - 3, max(4, bx2-bx1-2), 2}, amber)
		} else if (hov > 0.02 || pulse > 0.02) && bx2 > bx1 {
			hilite := tint(stroke, aqua, .72*max(hov, pulse))
			d.segment(bx1, b.y+b.h-2, bx2, b.y+b.h-2, grayBlend(hilite, grayAmt))
		}
	}
	switch {
	case icon == "":
		d.text(label, b, 13, 650, false, foreground, dtCenter)
	case label == "":
		d.icon(icon, b.x+(b.w-16)/2, b.y+(b.h-16)/2, foreground)
	default:
		iconDy := 0
		if slot == detailSlotDone && pulse > 0.02 {
			iconDy = -int(math.Round(2.5 * math.Sin(pulse*math.Pi)))
		}
		d.icon(icon, b.x+13, b.y+(b.h-16)/2+iconDy, foreground)
		d.text(label, box{b.x + 34, b.y, b.w - 41, b.h}, 14, 600, false, foreground, dtLeft)
	}
}

func (a *application) syncMemoTimeEditText(txt string) {
	if a.memoTimeEdit == 0 {
		return
	}
	a.changingMemoTime = true
	call(setWindowText, a.memoTimeEdit, uintptr(unsafe.Pointer(textPointer(txt))))
	a.changingMemoTime = false
}

func (a *application) syncMemoTimeEdit(t time.Time) {
	a.syncMemoTimeEditText(t.Format("2006-01-02 15:04"))
}

func (a *application) syncDailyTimeEdit(hour, minute int) {
	a.syncMemoTimeEditText(fmt.Sprintf("%02d:%02d", clamp(hour, 0, 23), clamp(minute, 0, 59)))
}

func (a *application) onMemoTimeEditChange() {
	if a.changingMemoTime || !a.opened || !a.memoMode {
		return
	}
	raw := windowText(a.memoTimeEdit)
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose {
		if parsed, ok := parseDateTimeInput(raw, a.memos.draft.dueAt); ok {
			a.memos.draft.dueAt = parsed
			a.redraw()
		}
		return
	}
	if a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen {
		if parsed, ok := parseDateTimeInput(raw, time.Now()); ok {
			a.memos.habitDraft.hour = parsed.Hour()
			a.memos.habitDraft.minute = parsed.Minute()
			a.memos.setHabitDraftSlot(slotIndexForHour(parsed.Hour()), time.Now(), a.prefs.ReduceMotion)
			a.redraw()
		}
	}
}

func (a *application) openMemoComposer() {
	now := time.Now()
	a.memos.openComposer(now, a.prefs.ReduceMotion)
	a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
	a.syncEdit("")
	a.query = ""
	a.syncMemoTimeEdit(a.memos.draft.dueAt)
	a.updateSearchCue()
	a.positionSearchEdit()
	a.showFields()
	if a.prefs.ReduceMotion {
		call(setFocus, a.edit)
	}
	a.redraw()
}

func (a *application) openMemoEventEditor(focusTime bool) {
	now := time.Now()
	cur := a.memos.openEventEditor(now, a.prefs.ReduceMotion)
	if cur == nil {
		return
	}
	a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
	a.syncEdit(cur.Title)
	a.query = cur.Title
	a.syncMemoTimeEdit(a.memos.draft.dueAt)
	a.updateSearchCue()
	a.positionSearchEdit()
	a.showFields()
	if a.prefs.ReduceMotion {
		if focusTime && a.memoTimeEdit != 0 {
			call(setFocus, a.memoTimeEdit)
		} else {
			call(setFocus, a.edit)
		}
	}
	a.redraw()
}

func (a *application) openDailyHabitEditor(habit *dailyHabit) {
	now := time.Now()
	a.memos.openDailyEditor(habit, now, a.prefs.ReduceMotion)
	a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
	title := ""
	if habit != nil {
		title = habit.Title
	}
	a.syncEdit(title)
	a.query = title
	a.syncDailyTimeEdit(a.memos.habitDraft.hour, a.memos.habitDraft.minute)
	a.updateSearchCue()
	a.positionSearchEdit()
	a.showFields()
	if a.prefs.ReduceMotion {
		call(setFocus, a.edit)
	}
	a.redraw()
}

func (a *application) closeMemoSubView() {
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose {
		if a.memos.calendarOpen {
			a.memos.calendarOpen = false
			a.positionSearchEdit()
			a.showFields()
			a.redraw()
			return
		}
		if a.memos.catManageOpen {
			a.closeCategoryManager()
			return
		}
	}
	now := time.Now()
	wasEditingEvent := a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose && a.memos.editingEventID != ""
	if wasEditingEvent {
		a.memos.setRightView(memoViewDetail, now, a.prefs.ReduceMotion)
	} else {
		a.memos.setRightView(memoViewList, now, a.prefs.ReduceMotion)
	}
	a.memos.worldAddOpen = false
	a.memos.dailyEditOpen = false
	a.memos.editingHabitID = ""
	a.memos.calendarOpen = false
	a.memos.catManageOpen = false
	a.memos.catEditIdx = -1
	a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
	a.syncEdit("")
	a.query = ""
	a.updateSearchCue()
	a.showFields()
	a.redraw()
}

func (a *application) confirmMemoComposer() {
	now := time.Now()
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose && a.memos.catManageOpen {
		a.submitCategoryInput()
		return
	}
	if a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen {
		if a.memoTimeEdit != 0 {
			if parsed, ok := parseDateTimeInput(windowText(a.memoTimeEdit), now); ok {
				a.memos.habitDraft.hour = parsed.Hour()
				a.memos.habitDraft.minute = parsed.Minute()
			}
		}
		wasEdit := a.memos.editingHabitID != ""
		dTitle := resolveDailyTitle(windowText(a.edit), a.memos.habitDraft.slotIdx, a.prefs.Language != "en")
		h := a.memos.commitDailyEditor(dTitle, now, a.prefs.ReduceMotion)
		a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
		a.memos.save()
		a.syncEdit("")
		a.query = ""
		a.updateSearchCue()
		a.showFields()
		dispTitle := a.uiHabitTitle(h.Title)
		if wasEdit {
			a.status = fmt.Sprintf(a.ui("已更新日常提醒「%s」· %02d:%02d", "Updated daily %s · %02d:%02d"), dispTitle, h.Hour, h.Minute)
		} else {
			a.status = fmt.Sprintf(a.ui("已新增日常提醒「%s」· %02d:%02d", "Added daily %s · %02d:%02d"), dispTitle, h.Hour, h.Minute)
			a.react(companionInserted, now)
		}
		a.redraw()
		return
	}
	if a.memoTimeEdit != 0 {
		if parsed, ok := parseDateTimeInput(windowText(a.memoTimeEdit), a.memos.draft.dueAt); ok {
			a.memos.draft.dueAt = parsed
		}
	}
	cats := a.memos.eventCategories()
	fallbackType := cats[clamp(a.memos.draft.typeIdx, 0, len(cats)-1)]
	eTitle := resolveComposerTitle(windowText(a.edit), fallbackType, a.prefs.Language != "en")
	item, wasEdit := a.memos.commitComposer(eTitle, now, a.prefs.ReduceMotion)
	if item != nil {
		a.desk.goTo(&a.memos, item.ID)
		a.desk.page = -1
	}
	if item != nil && a.desk.editFromDesk {
		a.memos.save()
		if unsaved[memosPath()] {
			a.status = a.ui("尚未保存，请检查配置目录", "Unsaved · check the configuration folder")
		} else {
			a.desk.flash(now, a.ui("事项已保存", "Task saved"))
		}
		a.hidePanel()
		if a.desk.expanded {
			call(setForegroundWindow, a.desk.board)
		}
		return
	}
	a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
	a.memos.save()
	a.syncEdit("")
	a.query = ""
	a.updateSearchCue()
	a.showFields()
	if item != nil {
		if wasEdit {
			a.status = fmt.Sprintf(a.ui("已更新「%s」· %s [%s]", "Updated %s · %s [%s]"),
				item.Title, item.DueAt.Format("15:04"), a.uiCategory(item.EventType))
		} else {
			a.status = fmt.Sprintf(a.ui("已录入「%s」· %s [%s]", "Added %s · %s [%s]"),
				item.Title, item.DueAt.Format("15:04"), a.uiCategory(item.EventType))
			a.react(companionInserted, now)
		}
	}
	a.redraw()
}

func (a *application) toggleMemoDone() {
	now := time.Now()
	_, prev := a.memos.currentItem()
	curID := ""
	if prev != nil {
		curID = prev.ID
		if a.memos.rightView == memoViewDetail {
			a.syncDetailColors(prev, now)
		}
	}
	done, ok := a.memos.toggleDoneSelected(now)
	if !ok {
		return
	}
	a.memos.save()
	kept := a.memos.filterKeepID(curID)
	if a.memos.rightView == memoViewDetail {
		if kept {
			if _, cur := a.memos.currentItem(); cur != nil {
				a.syncDetailColors(cur, now)
			}
			if done {
				a.memos.triggerDetailFloat("✓ 已完成", "✓ DONE", now, a.prefs.ReduceMotion)
			} else {
				a.memos.triggerDetailFloat("↺ 已重开", "↺ REOPENED", now, a.prefs.ReduceMotion)
			}
			a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
		} else {
			a.memos.setRightView(memoViewList, now, a.prefs.ReduceMotion)
			a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
		}
	}
	if done {
		a.status = a.ui("事项已完成", "Task complete")
		a.react(companionMemoDone, now)
	} else {
		a.status = a.ui("已重新打开该事项", "Event reopened")
	}
	a.redraw()
}

// stepMemoTimer advances the timer/stopwatch from both the 60Hz animation clock
// and background ticks so cursor-follow mouse traffic never freezes the readout.
func (a *application) stepMemoTimer(now time.Time) {
	if a.memos.advanceTimer(now) {
		a.memos.timerPulseAt = now
		a.memos.timerPulseUrgent = true
		if a.prefs.ReduceMotion {
			a.memos.timerRunTween.jump(0)
		} else {
			a.memos.timerRunTween.move(now, 0, timerRunDuration)
		}
		a.memos.activeAlert = a.ui("倒计时结束！", "Timer finished!")
		a.memos.alertUntil = now.Add(14 * time.Second)
		a.status = a.memos.activeAlert
		a.react(companionMemoDue, now)

		a.memos.ensureTimerPreset()
		label := formatDurationPreset(a.memos.timer.presetSec)
		a.dispatchReminderAlert(alertNotice{
			kind:     alertKindTimerDone,
			badge:    a.ui("倒计时结束 // CHRONO COMPLETE", "TIMER COMPLETE // CHRONO"),
			title:    fmt.Sprintf(a.ui("%s 倒计时已完成", "%s timer finished"), label),
			subtitle: fmt.Sprintf(a.ui("今日累计完成 %d 次 · 可一键再计一次", "Completed %d today · Click Restart"), a.memos.timer.completedCnt),
			duration: 14 * time.Second,
		}, now)
		if a.opened {
			a.redraw()
		}
	}
}

func (a *application) pollMemoReminders(now time.Time) {
	a.stepMemoTimer(now)
	preDue, onDue, dailyDue := a.memos.checkReminders(now)
	if preDue == nil && onDue == nil && dailyDue == nil {
		return
	}
	a.memos.save()
	switch {
	case onDue != nil:
		catLabel := a.uiCategory(onDue.EventType)
		a.memos.activeAlert = fmt.Sprintf(a.ui("到时提醒：[%s] %s", "Due now: [%s] %s"), catLabel, onDue.Title)
		a.memos.alertUntil = now.Add(14 * time.Second)
		a.status = a.memos.activeAlert
		a.react(companionMemoDue, now)

		a.dispatchReminderAlert(alertNotice{
			kind:     alertKindMemoDue,
			badge:    a.ui("到时提醒 // MOMENT DUE", "MOMENT DUE // ALERT"),
			title:    onDue.Title,
			subtitle: fmt.Sprintf("[%s]  %s  ·  %s", catLabel, memoUrgencyLevels[clamp(onDue.Urgency, 0, 3)].code, onDue.DueAt.Format("15:04")),
			eventID:  onDue.ID,
			duration: 14 * time.Second,
		}, now)
	case dailyDue != nil:
		hTitle := a.uiHabitTitle(dailyDue.Title)
		hSlot := a.uiDailySlot(dailyDue.SlotZH)
		a.memos.activeAlert = fmt.Sprintf(a.ui("日常提醒：%s", "Daily reminder: %s"), hTitle)
		a.memos.alertUntil = now.Add(12 * time.Second)
		a.status = a.memos.activeAlert
		a.react(companionMemoDue, now)

		a.dispatchReminderAlert(alertNotice{
			kind:     alertKindDailyDue,
			badge:    a.ui("日常提醒 // DAILY HABIT", "DAILY REMINDER // HABIT"),
			title:    hTitle,
			subtitle: fmt.Sprintf("[%s]  %02d:%02d  ·  STREAK %dD", hSlot, dailyDue.Hour, dailyDue.Minute, dailyDue.Streak),
			habitID:  dailyDue.ID,
			duration: 12 * time.Second,
		}, now)
	case preDue != nil:
		catLabel := a.uiCategory(preDue.EventType)
		a.memos.activeAlert = fmt.Sprintf(a.ui("提前 %d 分钟提醒：[%s] %s", "In %dm: [%s] %s"),
			preDue.RemindBeforeMin, catLabel, preDue.Title)
		a.memos.alertUntil = now.Add(9 * time.Second)
		a.status = a.memos.activeAlert
		a.react(companionMemoSoon, now)
		a.dispatchReminderAlert(alertNotice{
			kind:     alertKindMemoSoon,
			badge:    fmt.Sprintf(a.ui("提前 %d 分钟提醒 // UPCOMING", "IN %d MIN // UPCOMING"), preDue.RemindBeforeMin),
			title:    preDue.Title,
			subtitle: fmt.Sprintf("[%s]  %s  ·  %s", catLabel, memoUrgencyLevels[clamp(preDue.Urgency, 0, 3)].code, preDue.DueAt.Format("15:04")),
			eventID:  preDue.ID,
			duration: 9 * time.Second,
		}, now)
	}
	if a.opened {
		a.redraw()
	}
}

// paintDialAddButton renders the circular "+" button below the dial with Endfield circuit wiring.
func (a *application) paintDialAddButton(ready float64, grayMix float64) {
	d := a.draw
	gc := func(c color) color {
		return grayBlend(c, grayMix)
	}
	cx, cy := float64(lensX), float64(memoDialAddBtn.y+memoDialAddBtn.h/2)
	r := float64(memoDialAddBtn.w) / 2.0
	active := (a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose) ||
		(a.memos.subTab == memoTabWorld && a.memos.worldAddOpen) ||
		(a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen)
	hovered := math.Hypot(float64(a.hoverX)-cx, float64(a.hoverY)-cy) <= r+2

	wireCol := gc(tint(base, wireSilver, .82*ready))
	if active || hovered {
		wireCol = gc(tint(base, probeGlow, ready))
	}
	topY := lensY + rimPortRadius
	botY := memoDialAddBtn.y - 1
	d.strokePath([]point{{int32(lensX), int32(topY)}, {int32(lensX), int32(botY)}}, wireCol)
	d.strokePath([]point{{int32(lensX - 4), int32(topY + 2)}, {int32(lensX - 4), int32(botY - 3)}, {int32(lensX - 1), int32(botY)}}, gc(tint(base, opticMarks, .9*ready)))
	d.strokePath([]point{{int32(lensX + 4), int32(topY + 2)}, {int32(lensX + 4), int32(botY - 3)}, {int32(lensX + 1), int32(botY)}}, gc(tint(base, opticMarks, .9*ready)))
	d.fill(box{lensX - 2, topY - 2, 5, 4}, wireCol)

	plusIdle := rgb(255, 255, 255)
	if dayMode {
		plusIdle = ink
	}
	fillCol, rimCol, plusCol := header, opticRim, plusIdle
	if active {
		fillCol, rimCol, plusCol = goldTile, hotAmber, goldInk
	} else if hovered {
		fillCol, rimCol, plusCol = tileOver, amber, plusIdle
	}
	d.flushAA()
	d.aaFillCircle(cx, cy, r, gc(tint(base, fillCol, ready)), 1)
	d.aaEllipseArc(cx, cy, r, r, 0, 360, 1.5, gc(tint(base, rimCol, ready)), 1)
	d.aaEllipseArc(cx, cy, r-4.5, r-4.5, -140, 40, 1.0, gc(tint(base, aqua, .65*ready)), 1)
	arm := 7.5
	d.aaSegment(cx-arm, cy, cx+arm, cy, 2.2, gc(tint(base, plusCol, ready)), 1)
	d.aaSegment(cx, cy-arm, cx, cy+arm, 2.2, gc(tint(base, plusCol, ready)), 1)
}

// paintTimerPushers draws two clean, decluttered Endfield chronograph pushers
// anchored to the right of the dual-ring dial (Start/Pause & Reset/Lap).
func (a *application) paintTimerPushers(ready float64, now time.Time) {
	d := a.draw
	t := &a.memos.timer
	runT := a.memos.timerRunTween.at(now)
	if a.prefs.ReduceMotion {
		if t.running {
			runT = 1
		} else {
			runT = 0
		}
	}
	flashAt := func(idx int) float64 {
		if a.prefs.ReduceMotion || a.memos.timerPusherFlash[idx].IsZero() {
			return 0
		}
		p := uiProgress(now, a.memos.timerPusherFlash[idx], 0, timerPusherDuration)
		if p >= 1 {
			return 0
		}
		return 1.0 - uiEase(p)
	}
	// Clean short rim-to-card connector that stops strictly outside the white outer ring (no visual tangle).
	drawCleanLead := func(card arcCard, active float64, accent color) {
		midY := card.y + card.h/2
		portX := rimPortX(midY, 1) + 9
		edgeX := card.leftAt(card.h/2) - 1
		if edgeX-portX < 4 {
			return
		}
		col := tint(base, tint(wireSilver, accent, .75*active), .78*ready)
		d.segment(portX, midY, edgeX, midY, col)
		d.fill(box{portX - 1, midY - 2, 3, 4}, col)
		d.fill(box{edgeX - 2, midY - 1, 3, 3}, col)
	}

	// Upper pusher: Start / Pause
	sFlash := flashAt(0)
	startCard := timerStartPusher()
	if sFlash > 0.01 {
		startCard.x -= int(math.Round(3.0 * sFlash))
	}
	startLbl := a.ui("开始", "Start")
	stateTag := "READY"
	if t.running {
		startLbl = a.ui("暂停", "Pause")
		stateTag = "ACTIVE"
	}
	startActive := 0.72 + 0.28*runT
	startHov := startCard.onKey(a.hoverX, a.hoverY)
	sFill := tint(goldTile, tint(sidebar, aqua, .30), runT)
	sStroke := tint(hotAmber, aqua, runT)
	sInk := tint(goldInk, dialWhite, runT)
	if dayMode {
		sStroke = tint(ink, aqua, runT)
	}
	if startHov {
		if dayMode {
			sFill = tint(amber, tint(faceplate, aqua, .22), runT)
			sStroke = ink
			sInk = tint(rgb(255, 255, 255), ink, runT)
		} else {
			sFill = tint(sFill, faceplate, .14)
			sStroke = tint(sStroke, hotAmber, .45)
			sInk = dialWhite
		}
		startActive = 1.0
	}
	if sFlash > 0.01 {
		sFill = tint(sFill, hotAmber, 0.42*sFlash)
		sStroke = dialWhite
		startActive = 1.0
	}
	drawCleanLead(startCard, startActive, tint(amber, aqua, runT))
	d.paintStackedCard(startCard, tint(base, sFill, ready), tint(base, sStroke, ready), ready, startActive*ready)
	// Clean vector Play triangle / Pause bars centered nicely in upper cavity
	sIconCX := float64(startCard.leftAt(26) + startCard.w/2)
	sIconCY := float64(startCard.y + 26)
	d.flushAA()
	sIconCol := tint(base, sInk, ready)
	if t.running {
		d.aaFillRoundedRect(sIconCX-6.5, sIconCY-7.5, 4.4, 15.0, 1.0, sIconCol, 1)
		d.aaFillRoundedRect(sIconCX+2.1, sIconCY-7.5, 4.4, 15.0, 1.0, sIconCol, 1)
	} else {
		d.aaFillPolygon([]pointF{
			{sIconCX - 5.2, sIconCY - 8.0},
			{sIconCX + 7.6, sIconCY},
			{sIconCX - 5.2, sIconCY + 8.0},
		}, sIconCol, 1)
	}
	d.text(startLbl, box{startCard.leftAt(48), startCard.y + 42, startCard.w, 20}, 14, 700, false, tint(base, sInk, ready), dtCenter)
	d.text(stateTag, box{startCard.leftAt(66), startCard.y + 62, startCard.w, 13}, 9, 700, true, tint(base, tint(sInk, muted, .38), ready), dtCenter)

	// Lower pusher: Reset / Lap
	rFlash := flashAt(1)
	resetCard := timerResetPusher()
	if rFlash > 0.01 {
		resetCard.x -= int(math.Round(3.0 * rFlash))
	}
	resetLbl := a.ui("复位", "Reset")
	subTag := "CLR"
	isLap := t.stopwatchMode && t.running
	if isLap {
		resetLbl = a.ui("计次", "Lap")
		subTag = "SPLIT"
	}
	resetHov := resetCard.onKey(a.hoverX, a.hoverY)
	rFill, rStroke, rInk := header, brightLine, ink
	rActive := 0.25
	if isLap {
		if dayMode {
			rFill, rStroke, rInk = goldTile, ink, goldInk
		} else {
			rFill, rStroke, rInk = tint(sidebar, amber, .24), amber, goldInk
		}
		rActive = 0.85
	}
	if resetHov {
		rFill, rStroke, rInk = tint(header, aqua, .24), aqua, dialWhite
		rActive = 0.95
	}
	if rFlash > 0.01 {
		rFill = tint(rFill, amber, 0.52*rFlash)
		rStroke = hotAmber
		rInk = dialWhite
		rActive = 1.0
	}
	drawCleanLead(resetCard, rActive, tint(aqua, amber, rActive))
	d.paintStackedCard(resetCard, tint(base, rFill, ready), tint(base, rStroke, ready), ready, rActive*ready)
	// Clean vector Reset circular arrow / Lap flag-cross in upper cavity
	rIconCX := float64(resetCard.leftAt(26) + resetCard.w/2)
	rIconCY := float64(resetCard.y + 26)
	d.flushAA()
	rIconCol := tint(base, rInk, ready)
	if isLap {
		d.aaEllipseArc(rIconCX, rIconCY, 7.6, 7.6, 0, 360, 1.8, rIconCol, 1)
		d.aaSegment(rIconCX, rIconCY-4.0, rIconCX, rIconCY+4.0, 1.8, rIconCol, 1)
		d.aaSegment(rIconCX-4.0, rIconCY, rIconCX+4.0, rIconCY, 1.8, rIconCol, 1)
	} else {
		d.aaEllipseArc(rIconCX, rIconCY, 7.2, 7.2, -135, 165, 2.0, rIconCol, 1)
		d.aaFillPolygon([]pointF{
			{rIconCX - 7.8, rIconCY - 6.8},
			{rIconCX - 2.0, rIconCY - 7.8},
			{rIconCX - 4.4, rIconCY - 2.0},
		}, rIconCol, 1)
	}
	d.text(resetLbl, box{resetCard.leftAt(48), resetCard.y + 42, resetCard.w, 20}, 14, 700, false, tint(base, rInk, ready), dtCenter)
	d.text(subTag, box{resetCard.leftAt(66), resetCard.y + 62, resetCard.w, 13}, 9, 700, true, tint(base, tint(rInk, muted, .42), ready), dtCenter)
}

// paintMemoDial24hRing draws the shared 24-hour interactive draggable ring dial
// used by both Memo Event Composer and Daily Habit Time Editor.
func (a *application) paintMemoDial24hRing(hour, minute int, topText, subText, hintText string, detail, sw float64) {
	d := a.draw
	cx, cy := float64(lensX), float64(lensY)
	tone := func(c color) color { return tint(plateInk, c, detail) }
	rise := int(math.Round(10.0 * (1.0 - sw)))

	d.flushAA()
	bandR := 112.0
	daySpan := 180.0 * sw
	d.aaEllipseArc(cx, cy, bandR, bandR, 180, 180+daySpan, 10.0, tint(opticGlass, amber, .42*detail), .88)
	d.aaEllipseArc(cx, cy, bandR, bandR, 0, daySpan, 10.0, tint(opticGlass, aqua, .28*detail), .88)
	d.aaEllipseArc(cx, cy, bandR-6.5, bandR-6.5, 0, 360*sw, 1.0, tone(opticRim), .85)
	d.aaEllipseArc(cx, cy, bandR+6.5, bandR+6.5, 0, 360*sw, 1.0, tone(opticRim), .85)

	for h := 0; h < 24; h++ {
		ang := (float64(h)/24.0*360.0 + 90.0) * math.Pi / 180.0
		sn, cs := math.Sincos(ang)
		r0, r1, w := 120.0, 126.0, 1.1
		col := tone(glassEdge)
		if h%6 == 0 {
			r0, r1, w = 118.0, 130.0, 1.8
			col = tone(rimLight)
		}
		d.aaSegment(cx+r0*cs, cy+r0*sn, cx+r1*cs, cy+r1*sn, w, col, detail)
	}

	d.text("12", box{lensX - 18, lensY - 102, 36, 18}, 12, 700, true, tone(amber), dtCenter)
	d.text("00", box{lensX - 18, lensY + 84, 36, 18}, 12, 700, true, tone(aqua), dtCenter)
	d.text("06", box{lensX - 106, lensY - 9, 24, 18}, 12, 700, true, tone(ink), dtCenter)
	d.text("18", box{lensX + 82, lensY - 9, 24, 18}, 12, 700, true, tone(ink), dtCenter)

	handleDeg := dialAngleForHM(hour, minute)
	handleRad := handleDeg * math.Pi / 180.0
	hx := cx + bandR*math.Cos(handleRad)
	hy := cy + bandR*math.Sin(handleRad)
	d.aaFillCircle(hx, hy, 10.0, tint(base, hotAmber, detail), 1)
	d.aaFillCircle(hx, hy, 5.5, tint(base, faceplate, detail), 1)
	d.aaEllipseArc(hx, hy, 12.5, 12.5, 0, 360, 1.2, tint(base, amber, .85*detail), 1)

	periodCol := aqua
	if hour >= 6 && hour < 18 {
		periodCol = amber
	}
	d.text(topText, box{lensX - 78, lensY - 70 + rise, 156, 20}, 12, 700, true, tone(periodCol), dtCenter)
	d.paintDialBigNumber(fmt.Sprintf("%02d:%02d", hour, minute), lensX, lensY-22+rise, 50, tone(dialWhite), detail)
	d.text(subText, box{lensX - 84, lensY + 14 + rise, 168, 22}, 13, 650, true, tone(amber), dtCenter)
	d.text(hintText, box{lensX - 84, lensY + 42 + rise, 168, 18}, 11, 500, false, tone(muted), dtCenter)
}

// paintTimerDial renders a distinct Dual-Ring Chronograph dial:
//   - Outer ring (r=118): Seconds (0..60s) with 60 perimeter ticks
//   - Inner ring (r=98):  Minutes (0..60m) with 12 major radial markers
//
// Countdown supports dragging inner/outer rings independently; Stopwatch sweeps both rings continuously.
func (a *application) paintTimerDial(now time.Time, detail, sw float64) {
	d := a.draw
	t := &a.memos.timer
	cx, cy := float64(lensX), float64(lensY)
	tone := func(c color) color { return tint(plateInk, c, detail) }
	rise := int(math.Round(10.0 * (1.0 - sw)))
	const outerR = 118.0
	const innerR = 98.0

	runT := a.memos.timerRunTween.at(now)
	resetT := a.memos.timerResetTween.at(now)
	if a.prefs.ReduceMotion {
		if t.running {
			runT = 1
		} else {
			runT = 0
		}
		resetT = 1
	}

	d.flushAA()
	// Dual concentric recessed tracks
	d.aaEllipseArc(cx, cy, outerR, outerR, 0, 360*sw, 7.2, tint(opticGlass, opticRim, .55*detail), .88)
	d.aaEllipseArc(cx, cy, innerR, innerR, 0, 360*sw, 7.2, tint(opticGlass, opticRim, .44*detail), .88)
	d.aaEllipseArc(cx, cy, outerR+4.5, outerR+4.5, 0, 360*sw, 0.9, tone(opticRim), .72)
	d.aaEllipseArc(cx, cy, innerR-4.8, innerR-4.8, 0, 360*sw, 0.9, tone(opticRim), .62)

	// Action feedback expanding pulse spanning both rings
	if !a.prefs.ReduceMotion && !a.memos.timerPulseAt.IsZero() {
		p := uiProgress(now, a.memos.timerPulseAt, 0, timerPulseDuration)
		if p < 1 {
			e := uiEase(p)
			pCol := aqua
			if a.memos.timerPulseUrgent {
				pCol = amber
			}
			pAlpha := (1.0 - e) * 0.72 * detail
			d.aaEllipseArc(cx, cy, innerR-4+26*e, innerR-4+26*e, 0, 360, 1.5, pCol, pAlpha*0.75)
			d.aaEllipseArc(cx, cy, outerR+2+14*e, outerR+2+14*e, -130+35*e, 130+35*e, 2.0, tint(pCol, dialWhite, .35), pAlpha)
		}
	}

	// Outer ring 60-second ticks
	for i := 0; i < 60; i++ {
		ang := (float64(i)/60.0*360.0 - 90.0) * math.Pi / 180.0
		sn, cs := math.Sincos(ang)
		r0, r1, w := outerR+5.5, outerR+9.0, 0.85
		col := tone(opticMarks)
		if i%15 == 0 {
			r0, r1, w = outerR+4.5, outerR+11.5, 1.7
			col = tone(rimLight)
		} else if i%5 == 0 {
			r0, r1, w = outerR+5.0, outerR+10.0, 1.25
			col = tone(glassEdge)
		}
		d.aaSegment(cx+r0*cs, cy+r0*sn, cx+r1*cs, cy+r1*sn, w, col, detail)
	}
	// Inner ring 12-division minute markers
	for i := 0; i < 12; i++ {
		ang := (float64(i)/12.0*360.0 - 90.0) * math.Pi / 180.0
		sn, cs := math.Sincos(ang)
		w := 1.0
		col := tone(opticMarks)
		if i%3 == 0 {
			w = 1.5
			col = tone(glassEdge)
		}
		d.aaSegment(cx+(innerR-8.5)*cs, cy+(innerR-8.5)*sn, cx+(innerR-5.5)*cs, cy+(innerR-5.5)*sn, w, col, detail)
	}

	minFrac, secFrac := a.memos.currentTimerRings()
	dispDur := t.remaining
	if t.stopwatchMode {
		dispDur = t.elapsed
	}
	if resetT < 0.995 {
		minFrac = mix(a.memos.timerResetFromMinFrac, a.memos.timerResetToMinFrac, resetT)
		secFrac = mix(a.memos.timerResetFromSecFrac, a.memos.timerResetToSecFrac, resetT)
		dispDur = time.Duration(math.Round(mix(float64(a.memos.timerResetFromDur), float64(a.memos.timerResetToDur), resetT)))
	}

	// Ring colors: inner=minutes (amber), outer=seconds (aqua -> hotAmber/coral when active/urgent)
	minCol := tint(amber, tint(amber, aqua, .18), runT)
	secCol := tint(aqua, hotAmber, runT*0.85)
	if !t.stopwatchMode && t.running && t.remaining <= 15*time.Second {
		secCol = urgentRed()
		minCol = urgentRed()
	}

	minSweep := clamp01(minFrac) * 360.0 * sw
	secSweep := clamp01(secFrac) * 360.0 * sw
	if minSweep > 0.6 {
		d.aaEllipseArc(cx, cy, innerR, innerR, -90, -90+minSweep, 7.2, tint(opticGlass, minCol, .92*detail), .96)
	}
	if secSweep > 0.6 {
		d.aaEllipseArc(cx, cy, outerR, outerR, -90, -90+secSweep, 7.2, tint(opticGlass, secCol, .92*detail), .96)
	}

	// Dual ring head knobs/markers (inner=minute handle, outer=second handle)
	mRad := (-90.0 + minSweep) * math.Pi / 180.0
	sRad := (-90.0 + secSweep) * math.Pi / 180.0
	mx, my := cx+innerR*math.Cos(mRad), cy+innerR*math.Sin(mRad)
	sx, sy := cx+outerR*math.Cos(sRad), cy+outerR*math.Sin(sRad)

	mKnobR := 5.6
	sKnobR := 5.6
	if !t.stopwatchMode {
		mKnobR = mix(7.6, 5.2, runT)
		sKnobR = mix(7.6, 5.2, runT)
		if a.memos.draggingTimerRing == 1 {
			mKnobR = 9.0
		} else if a.memos.draggingTimerRing == 2 {
			sKnobR = 9.0
		}
	}
	d.aaFillCircle(mx, my, mKnobR, tint(base, minCol, detail), 1)
	d.aaFillCircle(mx, my, mKnobR*0.46, tint(base, dialWhite, detail), 1)
	d.aaFillCircle(sx, sy, sKnobR, tint(base, secCol, detail), 1)
	d.aaFillCircle(sx, sy, sKnobR*0.46, tint(base, dialWhite, detail), 1)

	// Central readout kept comfortably inside r=88
	if t.stopwatchMode {
		subText := fmt.Sprintf(a.ui("已计次 %d 圈", "%d Laps"), len(t.laps))
		if t.running {
			subText = a.ui("秒表运行中…", "Running…")
		} else if resetT < 0.995 {
			subText = a.ui("双环飞返归零…", "Flyback reset…")
		}
		d.text("DUAL  //  STOPWATCH", box{lensX - 72, lensY - 64 + rise, 144, 16}, 10, 700, true, tone(aqua), dtCenter)
		d.paintDialBigNumber(formatStopwatch(dispDur), lensX, lensY-22+rise, 32, tone(dialWhite), detail)
		d.text(subText, box{lensX - 76, lensY + 14 + rise, 152, 20}, 12, 650, true, tone(secCol), dtCenter)
		d.text(a.ui("内环分 · 外环秒", "Inner Min · Outer Sec"), box{lensX - 72, lensY + 38 + rise, 144, 16}, 10, 550, false, tone(muted), dtCenter)
		return
	}

	a.memos.ensureTimerPreset()
	secs := int(math.Ceil(dispDur.Seconds()))
	if secs < 0 {
		secs = 0
	}
	bigText := formatTimerClock(dispDur)
	bigSize := 50
	if secs >= 3600 {
		bigSize = 31
	}
	topTag := "DUAL  //  TIMER"
	subText := fmt.Sprintf(a.ui("设定 %s", "Set %s"), formatDurationPreset(max(1, secs)))
	hintText := a.ui("内环拖分 · 外环拖秒", "Inner: Min · Outer: Sec")
	if resetT < 0.995 {
		subText = a.ui("双环飞返复位…", "Flyback reset…")
	} else if t.running {
		subText = a.ui("预计 ", "End ") + now.Add(t.remaining).Format("15:04:05")
		if a.prefs.AlertChannel == alertChannelSystem {
			hintText = a.ui("归零：系统通知", "Alert: System")
		} else {
			hintText = a.ui("归零：弹窗 + 音效", "Alert: Toast + Sound")
		}
	} else if t.remaining == 0 {
		subText = a.ui("计时已完成", "Completed")
		hintText = a.ui("右侧复位重新开始", "Press Reset")
	}
	d.text(topTag, box{lensX - 72, lensY - 64 + rise, 144, 16}, 10, 700, true, tone(aqua), dtCenter)
	d.paintDialBigNumber(bigText, lensX, lensY-22+rise, bigSize, tone(dialWhite), detail)
	d.text(subText, box{lensX - 76, lensY + 14 + rise, 152, 20}, 12, 650, true, tone(minCol), dtCenter)
	d.text(hintText, box{lensX - 72, lensY + 38 + rise, 144, 16}, 10, 550, false, tone(muted), dtCenter)
}

// paintDailyDial renders the Daily Reminders percentage & circular ring progress dial,
// with dimmed dark-gray OFF state and smooth energized startup animation.
func (a *application) paintDailyDial(now time.Time, detail, sw float64) {
	if a.memos.dailyEditOpen {
		h := a.memos.habitDraft.hour
		m := a.memos.habitDraft.minute
		slot := dailySlotLabels[clamp(a.memos.habitDraft.slotIdx, 0, len(dailySlotLabels)-1)]
		topTag := a.ui("日常时刻 · "+slot.zh, "DAILY · "+slot.en)
		subTxt := a.ui("新增日常提醒", "New Daily Habit")
		if a.memos.editingHabitID != "" {
			subTxt = a.ui("编辑日常提醒", "Edit Daily Habit")
		}
		a.paintMemoDial24hRing(h, m, topTag, subTxt, a.ui("拖动外环或滚轮设定时间", "Drag ring or scroll time"), detail, sw)
		return
	}

	d := a.draw
	cx, cy := float64(lensX), float64(lensY)
	done, total, streak := a.memos.dailyProgress(now)
	pct := 0
	if total > 0 {
		pct = int(math.Round(float64(done) * 100.0 / float64(total)))
	}
	enabled := a.memos.isDailyEnabled(now)
	power := a.memos.dailyPowerTween.at(now)
	if a.prefs.ReduceMotion {
		if enabled {
			power = 1
		} else {
			power = 0
		}
	}
	ringRatio := a.memos.dailyRingTween.at(now)
	if a.prefs.ReduceMotion {
		if total > 0 {
			ringRatio = float64(done) / float64(total)
		} else {
			ringRatio = 0
		}
	}
	rise := int(math.Round(10.0 * (1.0 - sw)))

	// Color palette smoothly transitions from dark gray (power=0) to vibrant active (power=1)
	offInk := rgb(94, 104, 114)
	offDim := rgb(68, 76, 86)
	offTrack := rgb(44, 52, 60)
	if dayMode {
		offInk = rgb(118, 124, 128)
		offDim = rgb(138, 144, 148)
		offTrack = rgb(206, 208, 202)
	}
	tone := func(activeCol, offCol color) color {
		return tint(plateInk, tint(offCol, activeCol, power), detail)
	}

	d.flushAA()
	bandR := 112.0
	// Full background circular progress track
	d.aaEllipseArc(cx, cy, bandR, bandR, 0, 360*sw, 9.0, tint(opticGlass, tint(offTrack, opticRim, .6*power), .85*detail), .9)
	d.aaEllipseArc(cx, cy, bandR-6.0, bandR-6.0, 0, 360*sw, 1.0, tone(opticRim, offTrack), .85)
	d.aaEllipseArc(cx, cy, bandR+6.0, bandR+6.0, 0, 360*sw, 1.0, tone(opticRim, offTrack), .85)

	// 24 subtle radial segment ticks
	for i := 0; i < 24; i++ {
		ang := (float64(i)/24.0*360.0 - 90.0) * math.Pi / 180.0
		sn, cs := math.Sincos(ang)
		r0, r1, w := 120.5, 125.5, 1.0
		if i%6 == 0 {
			r0, r1, w = 118.5, 128.5, 1.6
		}
		d.aaSegment(cx+r0*cs, cy+r0*sn, cx+r1*cs, cy+r1*sn, w, tone(glassEdge, offTrack), detail)
	}

	// Startup energizing sweep halo when powering ON (0 < power < 0.99)
	if !a.prefs.ReduceMotion && enabled && power > 0.01 && power < 0.99 {
		haloSweep := 360.0 * power
		haloAlpha := (1.0 - power*0.65) * 0.85 * detail
		d.aaEllipseArc(cx, cy, bandR+12.0, bandR+12.0, -90, -90+haloSweep, 2.2, aqua, haloAlpha)
		d.aaEllipseArc(cx, cy, bandR-12.0, bandR-12.0, -90+haloSweep*0.4, -90+haloSweep, 1.6, amber, haloAlpha)
	}

	// Circular completion progress arc (sweeps clockwise from top -90deg)
	arcAccent := amber
	if done == total && total > 0 {
		arcAccent = aqua
	}
	effSweep := 360.0 * clamp01(ringRatio) * sw
	if enabled && power < 0.99 {
		effSweep *= power
	}
	if effSweep > 0.8 {
		arcCol := tint(offDim, arcAccent, power)
		d.aaEllipseArc(cx, cy, bandR, bandR, -90, -90+effSweep, 9.0, tint(opticGlass, arcCol, .92*detail), .96)
		// Leading progress cap dot
		endRad := (-90.0 + effSweep) * math.Pi / 180.0
		ex, ey := cx+bandR*math.Cos(endRad), cy+bandR*math.Sin(endRad)
		d.aaFillCircle(ex, ey, 5.2, tint(base, arcCol, detail), 1)
	}

	topTag := "DAILY  //  ACTIVE"
	if !enabled {
		topTag = "DAILY  //  STANDBY OFF"
	} else if done == total && total > 0 {
		topTag = "DAILY  //  COMPLETE"
	}
	subText := fmt.Sprintf(a.ui("已完成 %d / %d · 连胜 %d天", "%d / %d Done · %dD"), done, total, streak)
	footerText := a.ui("点击右侧条目打卡 · 下方 + 新增", "Click right to check · + to add")
	if !enabled {
		subText = a.ui("今日日常提醒已关闭", "Today's reminders OFF")
		footerText = a.ui("点击右上开关启动今日提醒", "Toggle switch top-right to enable")
	}

	d.text(topTag, box{lensX - 94, lensY - 92 + rise, 188, 22}, 12, 700, true, tone(aqua, offDim), dtCenter)
	d.segment(lensX-74, lensY-66+rise, lensX+74, lensY-66+rise, tone(glassEdge, offTrack))
	d.paintDialBigNumber(fmt.Sprintf("%d%%", pct), lensX, lensY-22+rise, 50, tone(dialWhite, offInk), detail)
	d.text(subText, box{lensX - 104, lensY + 14 + rise, 208, 24}, 14, 650, true, tone(arcAccent, offDim), dtCenter)
	d.segment(lensX-82, lensY+45+rise, lensX+82, lensY+45+rise, tone(glassEdge, offTrack))
	d.text(footerText, box{lensX - 98, lensY + 53 + rise, 196, 26}, 13, 600, false, tone(muted, offDim), dtCenter)
}

// paintMemoDial renders the live holographic readout inside the central dial.
func (a *application) paintMemoDial(m pickerMotion, now time.Time, detail, sw float64) {
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose {
		draftT := a.memos.draft.dueAt
		zh := a.prefs.Language != "en"
		period := a.ui("夜间", "NIGHT")
		if draftT.Hour() >= 6 && draftT.Hour() < 18 {
			period = a.ui("白昼", "DAY")
		}
		a.paintMemoDial24hRing(draftT.Hour(), draftT.Minute(),
			draftT.Format("01/02")+"  ·  "+period,
			formatCountdown(draftT.Sub(now), zh),
			a.ui("拖动或滚轮调节时刻", "Drag ring or scroll time"),
			detail, sw)
		return
	}
	if a.memos.subTab == memoTabTimer {
		a.paintTimerDial(now, detail, sw)
		return
	}
	if a.memos.subTab == memoTabDaily {
		a.paintDailyDial(now, detail, sw)
		return
	}

	d := a.draw
	mid, y := lensX, lensY
	dialGrayMix := a.doneDetailGrayMix(now)
	tone := func(c color) color {
		c = tint(plateInk, c, detail)
		return grayBlend(c, dialGrayMix)
	}
	zh := a.prefs.Language != "en"
	rise := int(math.Round(10.0 * (1.0 - sw)))

	var topTag, bigText, subText, footerText string
	topCol := aqua
	subCol := amber
	bigSize := 50
	var curEvent *memoEvent
	if a.memos.subTab == memoTabWorld {
		a.memos.ensureCitiesValid()
		c := a.memos.cities[clamp(a.memos.citySelected, 0, len(a.memos.cities)-1)]
		ct, diffMin := cityLocalTime(c, now)
		if c.ID == a.memos.primaryCityID {
			topTag = c.Tag + a.ui("  //  主显示", "  //  PRIMARY")
			topCol = amber
		} else {
			topTag = c.Tag + "  //  WORLD"
		}
		bigText = ct.Format("15:04")
		subText = formatCityDiffLong(diffMin, ct.Format("01/02"), zh)
		footerText = a.ui(c.NameZH, c.NameEN)
	} else {
		_, curEvent = a.memos.currentItem()
		if curEvent == nil {
			topTag = "TODAY  //  STANDBY"
			bigText = now.Format("15:04")
			subText = a.ui("暂无选中事件", "No event selected")
			footerText = a.ui("点击下方 + 新建事件", "Click + below to add")
		} else {
			urgCol := urgencyColor(curEvent.Urgency)
			topTag = fmt.Sprintf("%s  //  %s", memoUrgencyLevels[clamp(curEvent.Urgency, 0, 3)].code, a.uiCategory(curEvent.EventType))
			if curEvent.Done {
				t := curEvent.CompletedAt
				if t.IsZero() {
					t = curEvent.DueAt
				}
				bigText = t.Format("15:04")
				subText = a.ui("已完成 · 完成时刻", "DONE · Completed")
				topCol = muted
				subCol = muted
			} else {
				topCol = urgCol
				bigText = curEvent.DueAt.Format("15:04")
				subText = formatCountdown(curEvent.DueAt.Sub(now), zh)
				colorKeep := 1.0 - dialGrayMix
				// Requirement 2: Subtle periodic game-style inner-edge vignette glow when approaching due time
				// (高/Urgency=2 -> yellow amber, 紧急/Urgency=3 -> red; 低/常规 -> no glow).
				d.flushAA()
				if colorKeep > 0.05 && sw > 0.65 && memoApproachingWarn(*curEvent, now) {
					var glowCol color
					var glowAlpha float64
					if curEvent.Urgency == 2 {
						glowCol = amber // amber/orange for 高
						if a.prefs.ReduceMotion {
							glowAlpha = 0.18
						} else {
							wave := math.Pow(0.5-0.5*math.Cos(time.Since(appStart).Seconds()*(2*math.Pi/2.8)), 1.3)
							glowAlpha = 0.08 + 0.17*wave
						}
					} else {
						glowCol = urgentRed() // red for 紧急
						if a.prefs.ReduceMotion {
							glowAlpha = 0.24
						} else {
							wave := math.Pow(0.5-0.5*math.Cos(time.Since(appStart).Seconds()*(2*math.Pi/1.8)), 1.3)
							glowAlpha = 0.10 + 0.24*wave
						}
					}
					d.aaInnerVignetteGlow(float64(mid), float64(y), 136.5, 92.0, glowCol, glowAlpha*detail*sw*colorKeep)
				}
				// Requirement 1: Keep top & bottom urgency arcs only (breathing dot removed).
				pulse := 1.0
				if !a.prefs.ReduceMotion && curEvent.Urgency >= 3 {
					pulse = 0.65 + 0.35*math.Sin(time.Since(appStart).Seconds()*4.4)
				}
				arcCol := grayBlend(urgCol, dialGrayMix)
				d.aaEllipseArc(float64(mid), float64(y), 116.0, 116.0, -118, -62, 2.4, arcCol, 0.72*detail*pulse)
				d.aaEllipseArc(float64(mid), float64(y), 116.0, 116.0, 62, 118, 2.0, arcCol, 0.45*detail*pulse)
			}
			footerText = curEvent.Title
		}
	}

	d.text(topTag, box{mid - 94, y - 92 + rise, 188, 22}, 12, 700, true, tone(topCol), dtCenter)
	d.segment(mid-74, y-66+rise, mid+74, y-66+rise, tone(glassEdge))
	d.paintDialBigNumber(bigText, mid, y-22+rise, bigSize, tone(dialWhite), detail)
	d.text(subText, box{mid - 104, y + 14 + rise, 208, 24}, 14, 650, true, tone(subCol), dtCenter)
	d.segment(mid-82, y+45+rise, mid+82, y+45+rise, tone(glassEdge))
	d.text(footerText, box{mid - 98, y + 53 + rise, 196, 26}, 13, 600, false, tone(ink), dtCenter)
}

func (a *application) paintMemo(m pickerMotion, now time.Time) {
	d := a.draw
	rightX := 496
	if a.memos.subTab == memoTabTimer {
		rightX = 602
	}
	headGrayMix := a.doneDetailGrayMix(now)
	headBarCol := tint(amber, toGrayscale(dim), headGrayMix)
	headInkCol := tint(ink, toGrayscale(muted), headGrayMix)
	headGuideCol := grayBlend(resultGuide, headGrayMix)
	headSubCol := tint(aqua, toGrayscale(dim), headGrayMix)
	d.fill(box{rightX, 94, 3, 18}, headBarCol)
	heading := a.ui("任务列表", "Task List")
	switch {
	case a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewDetail:
		heading = a.ui("事件详情", "Event Detail")
	case a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose:
		if a.memos.catManageOpen {
			heading = a.ui("分类管理", "Categories")
		} else if a.memos.editingEventID != "" {
			heading = a.ui("编辑时刻", "Edit Moment")
		} else {
			heading = a.ui("录入时刻", "New Moment")
		}
	case a.memos.subTab == memoTabWorld:
		if a.memos.worldAddOpen {
			heading = a.ui("添加城市", "Add City")
		} else {
			heading = a.ui("世界时钟", "World Clock")
		}
	case a.memos.subTab == memoTabTimer:
		heading = a.ui("计时控制", "Chronograph")
	case a.memos.subTab == memoTabDaily:
		if a.memos.dailyEditOpen {
			if a.memos.editingHabitID != "" {
				heading = a.ui("编辑日常", "Edit Daily")
			} else {
				heading = a.ui("新增日常", "New Daily")
			}
		} else {
			heading = a.ui("日常提醒", "Daily Reminders")
		}
	}
	d.text(heading, box{rightX + 11, 81, 220, 40}, 20, 750, false, headInkCol, dtLeft)
	d.segment(rightX, 114, 888, 114, headGuideCol)

	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewList {
		fl := memoFilterLabels[clamp(a.memos.filterIdx, 0, len(memoFilterLabels)-1)]
		a.panelButton(memoFilterBtn, "", a.ui(fl.zh, fl.en)+" ▾", true, a.memos.filterDropdownOpen)
	} else if a.memos.subTab == memoTabDaily && !a.memos.dailyEditOpen {
		on := a.memos.isDailyEnabled(now)
		lbl := a.ui("○ 今日提醒：关", "○ Today: OFF")
		if on {
			lbl = a.ui("● 今日提醒：开", "● Today: ON")
		}
		a.panelButton(memoDailyToggleBtn, "", lbl, true, on)
	} else if a.memos.subTab == memoTabWorld && !a.memos.worldAddOpen {
		a.memos.ensureCitiesValid()
		d.text(fmt.Sprintf(a.ui("%d 个城市", "%d cities"), len(a.memos.cities)), box{740, 84, 148, 30}, 13, 600, true, headSubCol, dtRight)
	} else if a.memos.subTab == memoTabTimer {
		d.text(a.ui("双环计时", "DUAL-RING"), box{740, 84, 148, 30}, 12, 650, true, headSubCol, dtRight)
	} else {
		sub := memoLeftTabs[clamp(a.memos.subTab, 0, 3)]
		d.text(a.ui(sub.zh, sub.en), box{740, 84, 148, 30}, 13, 600, false, headSubCol, dtRight)
	}

	slide := min(a.memos.rightSlide.at(now), m.modeSlide.at(now))
	if a.prefs.ReduceMotion {
		slide = 1
	}
	offsetX := int(math.Round((1.0 - slide) * 40.0))

	pageOffsetX := a.memos.listPageOffsetX(now, a.prefs.ReduceMotion)
	switch a.memos.subTab {
	case memoTabWorld:
		if a.memos.worldAddOpen {
			a.paintWorldAddView(now, offsetX+pageOffsetX)
		} else {
			a.paintWorldClock(now, offsetX+pageOffsetX)
		}
	case memoTabTimer:
		a.paintTimerView(now, offsetX)
	case memoTabDaily:
		if a.memos.dailyEditOpen {
			a.paintDailyEditor(now, offsetX)
		} else {
			a.paintDailyView(now, offsetX+pageOffsetX)
		}
	default:
		switch a.memos.rightView {
		case memoViewDetail:
			a.paintEventDetail(now, offsetX)
		case memoViewCompose:
			a.paintEventComposer(now, offsetX)
		default:
			a.paintEventsView(now, offsetX+pageOffsetX)
		}
	}

	// Dropdown overlay on top of right cards when open.
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewList && a.memos.filterDropdownOpen {
		dropBox := box{770, 111, 120, 4*28 + 4}
		d.maskTextRuns(dropBox)
		d.border(dropBox, field, amber)
		for i, f := range memoFilterLabels {
			b := memoFilterOptionBox(i)
			fill, txt := sidebar, ink
			if i == a.memos.filterIdx {
				fill, txt = goldTile, goldInk
			} else if b.inside(a.hoverX, a.hoverY) {
				fill = tileOver
			}
			d.fill(b, fill)
			d.text(a.ui(f.zh, f.en), box{b.x + 12, b.y, b.w - 20, b.h}, 13, 600, false, txt, dtLeft)
		}
	}
}

func (a *application) memoListCardStyle(b box, active, done bool, flash float64) (fill, stroke, barCol, titleInk, bodyInk color) {
	hovered := b.inside(a.hoverX, a.hoverY)
	fill, stroke = sidebar, line
	titleInk, bodyInk = ink, muted
	barCol = rgb(148, 162, 174)
	if done {
		barCol = rgb(92, 104, 116)
		titleInk = muted
	}
	if active {
		fill = tint(sidebar, faceplate, .06)
		stroke = tint(brightLine, amber, .24)
		barCol = amber
		if done {
			titleInk = ink
		}
	} else if hovered {
		fill = tint(sidebar, faceplate, .10)
		stroke = brightLine
		barCol = rgb(216, 224, 230)
	}
	if flash > 0.01 {
		fill = tint(fill, goldTile, 0.85*flash)
		stroke = tint(stroke, hotAmber, flash)
		titleInk = tint(titleInk, goldInk, 0.72*flash)
		barCol = hotAmber
	}
	return
}

func countdownFontSize(txt string) int {
	if len(txt) >= 9 {
		return 19
	}
	if len(txt) >= 6 {
		return 22
	}
	return 26
}

func (a *application) drawSquareFrame(b box, fill, stroke, tickCol color) {
	d := a.draw
	d.border(b, fill, stroke)
	// Subtle tactical corner registration ticks (Endfield industrial micro-detail)
	d.fill(box{b.x + 1, b.y + 1, 5, 1}, tickCol)
	d.fill(box{b.x + 1, b.y + 1, 1, 5}, tickCol)
	d.fill(box{b.x + b.w - 6, b.y + b.h - 2, 5, 1}, tickCol)
	d.fill(box{b.x + b.w - 2, b.y + b.h - 6, 1, 5}, tickCol)
}

func (a *application) drawSquareArrowBtn(b box, active, hovered, gray bool) {
	d := a.draw
	fill, stroke, tickCol, iconCol := field, line, opticRim, muted
	if gray {
		fill, stroke, tickCol, iconCol = toGrayscale(field), toGrayscale(quietLine), rgb(94, 94, 94), rgb(120, 120, 120)
		if dayMode {
			fill, stroke, tickCol, iconCol = toGrayscale(field), toGrayscale(quietLine), rgb(156, 156, 156), rgb(118, 118, 118)
		}
		if hovered {
			fill, stroke, tickCol, iconCol = rgb(58, 58, 58), rgb(138, 138, 138), rgb(176, 176, 176), rgb(212, 212, 212)
			if dayMode {
				fill, stroke, tickCol, iconCol = rgb(216, 216, 216), rgb(116, 116, 116), rgb(88, 88, 88), rgb(44, 44, 44)
			}
		}
	} else if hovered {
		fill, stroke, tickCol, iconCol = tint(field, amber, .20), amber, hotAmber, dialWhite
	} else if active {
		fill, stroke, tickCol, iconCol = tint(field, amber, .10), tint(line, amber, .58), amber, amber
	} else {
		iconCol = ink
	}
	a.drawSquareFrame(b, fill, stroke, tickCol)
	cx, cy := float64(b.x)+float64(b.w)/2.0, float64(b.y)+float64(b.h)/2.0
	d.flushAA()
	// Bold industrial stem + angled chevron arrow + trailing tactical micro-bar
	d.aaSegment(cx-8.0, cy-4.0, cx-8.0, cy+4.0, 1.5, tickCol, 0.9)
	d.aaSegment(cx-4.8, cy, cx+5.6, cy, 2.1, iconCol, 1)
	d.aaFillPolygon([]pointF{
		{cx + 1.4, cy - 6.2},
		{cx + 8.6, cy},
		{cx + 1.4, cy + 6.2},
		{cx + 3.6, cy},
	}, iconCol, 1)
}

func (a *application) drawSquareEditArrowBtn(b box, hovered bool) {
	d := a.draw
	fill, stroke, tickCol, iconCol := field, line, opticRim, ink
	if hovered {
		fill, stroke, tickCol, iconCol = tint(field, amber, .20), amber, hotAmber, dialWhite
	}
	a.drawSquareFrame(b, fill, stroke, tickCol)
	cx, cy := float64(b.x)+float64(b.w)/2.0, float64(b.y)+float64(b.h)/2.0
	d.flushAA()
	// Industrial upper-right diagonal arrow inside edit-bar frame (zero text)
	d.aaSegment(cx-6.8, cy+6.8, cx+4.8, cy-4.8, 2.1, iconCol, 1)
	d.aaFillPolygon([]pointF{
		{cx - 0.8, cy - 6.2},
		{cx + 6.8, cy - 6.8},
		{cx + 6.2, cy + 0.8},
		{cx + 3.4, cy - 3.4},
	}, iconCol, 1)
	d.aaSegment(cx-7.0, cy-1.5, cx-7.0, cy+7.0, 1.4, tickCol, 0.9)
	d.aaSegment(cx-7.0, cy+7.0, cx+1.5, cy+7.0, 1.4, tickCol, 0.9)
}

func (a *application) drawSquareStarBtn(b box, isPrimary, hovered bool) {
	d := a.draw
	fill, stroke, tickCol, iconCol := field, line, opticRim, muted
	if isPrimary {
		fill, stroke, tickCol, iconCol = tint(field, amber, .18), amber, hotAmber, amber
	} else if hovered {
		fill, stroke, tickCol, iconCol = tint(field, amber, .12), brightLine, amber, dialWhite
	}
	a.drawSquareFrame(b, fill, stroke, tickCol)
	cx, cy := float64(b.x)+float64(b.w)/2.0, float64(b.y)+float64(b.h)/2.0
	var pts []pointF
	for i := 0; i < 10; i++ {
		r := 8.0
		if i%2 == 1 {
			r = 3.5
		}
		ang := (-90.0 + float64(i)*36.0) * math.Pi / 180.0
		pts = append(pts, pointF{cx + r*math.Cos(ang), cy + r*math.Sin(ang)})
	}
	d.flushAA()
	if isPrimary {
		d.aaFillPolygon(pts, iconCol, 1)
	} else {
		d.aaPolyline(pts, 1.35, iconCol, 1, true)
	}
}

func (a *application) drawSquareCrossBtn(b box, enabled, hovered bool) {
	d := a.draw
	fill, stroke, tickCol, iconCol := field, line, quietLine, dim
	if enabled {
		tickCol, iconCol = opticRim, muted
		if hovered {
			redC := urgentRed()
			fill, stroke, tickCol, iconCol = tint(field, redC, .22), redC, redC, rgb(255, 255, 255)
		}
	}
	a.drawSquareFrame(b, fill, stroke, tickCol)
	cx, cy := float64(b.x)+float64(b.w)/2.0, float64(b.y)+float64(b.h)/2.0
	d.flushAA()
	d.aaSegment(cx-4.8, cy-4.8, cx+4.8, cy+4.8, 1.9, iconCol, 1)
	d.aaSegment(cx+4.8, cy-4.8, cx-4.8, cy+4.8, 1.9, iconCol, 1)
}

func (a *application) drawSquarePlusBtn(b box, hovered bool) {
	d := a.draw
	fill, stroke, tickCol, iconCol := field, tint(line, aqua, .45), aqua, aqua
	if hovered {
		fill, stroke, tickCol, iconCol = tint(field, aqua, .22), aqua, dialWhite, dialWhite
	}
	a.drawSquareFrame(b, fill, stroke, tickCol)
	cx, cy := float64(b.x)+float64(b.w)/2.0, float64(b.y)+float64(b.h)/2.0
	d.flushAA()
	d.aaSegment(cx-5.5, cy, cx+5.5, cy, 2.0, iconCol, 1)
	d.aaSegment(cx, cy-5.5, cx, cy+5.5, 2.0, iconCol, 1)
}

func (a *application) paintEventsView(now time.Time, offsetX int) {
	d := a.draw
	start := a.memos.page * memoPerPage
	if len(a.memos.filtered) == 0 {
		emptyBox := box{496 + offsetX, 122, 392, 312}
		d.border(emptyBox, sidebar, line)
		d.text(a.ui("暂无事件 · 点击表盘下方「+」新建时刻", "No events · Click + below dial to add"),
			emptyBox, 14, 600, false, muted, dtCenter)
	} else {
		for slot := 0; slot < memoPerPage; slot++ {
			pos := start + slot
			if pos >= len(a.memos.filtered) {
				break
			}
			item := a.memos.items[a.memos.filtered[pos]]
			b := memoCardBox(slot)
			b.x += offsetX
			active := pos == a.memos.selected
			flash := a.memos.cardFlashStrength(memoTabEvents, pos, now, a.prefs.ReduceMotion)
			fill, stroke, barCol, titleInk, bodyInk := a.memoListCardStyle(b, active, item.Done, flash)

			// Requirement 6: Completed cards are strictly monochrome grayscale
			if item.Done {
				fill = toGrayscale(tint(sidebar, field, .22))
				stroke = toGrayscale(quietLine)
				barCol = toGrayscale(dim)
				if active {
					fill = toGrayscale(tint(sidebar, faceplate, .07))
					stroke = toGrayscale(brightLine)
					barCol = toGrayscale(muted)
				}
				titleInk = toGrayscale(dim)
				bodyInk = rgb(92, 92, 92)
				if dayMode {
					bodyInk = rgb(140, 140, 140)
				}
			}

			d.border(b, fill, stroke)
			d.fill(box{b.x, b.y, 4, b.h}, barCol)

			// Requirement 5: Compact LED urgency indicator dot
			d.flushAA()
			ledX, ledY := float64(b.x+16), float64(b.y+22)
			ledCol := urgencyColor(item.Urgency)
			if item.Done {
				ledCol = rgb(96, 96, 96)
				d.aaFillCircle(ledX, ledY, 3.3, ledCol, 0.85)
			} else {
				pulse := 1.0
				if !a.prefs.ReduceMotion && item.Urgency >= 3 {
					pulse = 0.65 + 0.35*math.Sin(time.Since(appStart).Seconds()*5.2)
				}
				if item.Urgency >= 2 {
					d.aaFillCircle(ledX, ledY, 6.8, ledCol, 0.28*pulse)
				}
				d.aaFillCircle(ledX, ledY, 3.6, ledCol, 0.96*pulse)
			}

			title := item.Title
			if item.Done {
				title = "✓ " + title
			}
			// Requirement 3: Scheduled time moved to left; stacked remaining countdown on right in dial display font; square icon-only arrow button.
			d.text(title, box{b.x + 26, b.y + 10, 186, 24}, 15, 700, false, titleInk, dtLeft)
			timeCol := ink
			if item.Done {
				timeCol = rgb(108, 108, 108)
			} else if active {
				timeCol = amber
			}
			d.text(item.DueAt.Format("15:04"), box{b.x + 14, b.y + 40, 42, 22}, 12, 700, true, timeCol, dtLeft)
			meta := fmt.Sprintf("· [%s] %s", a.uiCategory(item.EventType), memoUrgencyLevels[clamp(item.Urgency, 0, 3)].code)
			metaCol := bodyInk
			if !item.Done && item.Urgency >= 3 {
				metaCol = urgencyColor(item.Urgency)
			}
			d.text(meta, box{b.x + 56, b.y + 40, 156, 22}, 11, 600, false, metaCol, dtLeft)

			sepCol := quietLine
			if item.Done {
				sepCol = rgb(58, 58, 58)
				if dayMode {
					sepCol = rgb(198, 198, 194)
				}
			}
			d.segment(b.x+216, b.y+13, b.x+216, b.y+b.h-13, sepCol)

			if item.Done {
				d.text(a.ui("剩余时间", "REMAINING"), box{b.x + 222, b.y + 10, 112, 16}, 10, 550, false, rgb(104, 104, 104), dtRight)
				d.text(a.ui("已完成", "DONE"), box{b.x + 222, b.y + 29, 112, 30}, 16, 700, false, rgb(122, 122, 122), dtRight)
			} else {
				rem := item.DueAt.Sub(now)
				cdLbl := a.ui("剩余时间", "REMAINING")
				cdLblCol := muted
				cdNumCol := dialWhite
				if rem <= 0 {
					cdLbl = a.ui("已到时", "OVERDUE")
					cdLblCol = urgentRed()
				}
				cdDigits := formatCountdownDigits(rem)
				d.text(cdLbl, box{b.x + 222, b.y + 10, 112, 16}, 10, 550, false, cdLblCol, dtRight)
				d.displayText(cdDigits, box{b.x + 222, b.y + 27, 112, 34}, countdownFontSize(cdDigits), 700, cdNumCol, dtRight)
			}

			// Square industrial arrow button (no text)
			dBtn := memoEventDetailBtn(slot)
			dBtn.x += offsetX
			a.drawSquareArrowBtn(dBtn, active, dBtn.inside(a.hoverX, a.hoverY), item.Done)
		}
	}

	d.segment(496, footerLineY, panelRightEdge, footerLineY, line)
	d.text(a.ui("单击选中同步表盘 · 右侧箭头查看详情", "Click to select · Arrow opens details"), box{496, footerBtnY, 248, footerBtnH}, 12, 550, false, muted, dtLeft)
	pages := a.memos.pageCount()
	a.panelButton(previousKey, "left", "", a.memos.page > 0, false)
	d.text(fmt.Sprintf("%d / %d", a.memos.page+1, pages), box{788, footerBtnY, 64, footerBtnH}, 12, 650, true, ink, dtCenter)
	a.panelButton(nextKey, "right", "", a.memos.page+1 < pages, false)
}

func (a *application) paintEventDetail(now time.Time, offsetX int) {
	d := a.draw
	_, cur := a.memos.currentItem()
	if cur == nil {
		a.memos.rightView = memoViewList
		a.memos.resetDetailMotion()
		return
	}
	reduced := a.prefs.ReduceMotion
	urgCol, barCol, statusCol, prog := a.syncDetailColors(cur, now)
	grayMix := a.memos.detailGrayLevel(*cur, now, reduced)
	gc := func(c color) color {
		return grayBlend(c, grayMix)
	}

	typePulse := a.memos.detailPulseStrength(detailSlotType, now, reduced)
	urgPulse := a.memos.detailPulseStrength(detailSlotUrg, now, reduced)
	titlePulse := a.memos.detailPulseStrength(detailSlotTitle, now, reduced)
	timePulse := a.memos.detailPulseStrength(detailSlotTime, now, reduced)
	leadPulse := a.memos.detailPulseStrength(detailSlotLead, now, reduced)
	statusPulse := a.memos.detailPulseStrength(detailSlotStatus, now, reduced)
	progPulse := a.memos.detailPulseStrength(detailSlotProg, now, reduced)

	back := memoDetailBackKey
	back.x += offsetX
	editBtn := memoDetailEditKey
	editBtn.x += offsetX
	a.panelButtonDetail(back, "left", a.ui("返回", "Back"), true, false, detailSlotBack, grayMix, now)
	a.panelButtonDetail(editBtn, "memo", a.ui("编辑", "Edit"), true, false, detailSlotEdit, grayMix, now)

	// Top-right status pill with transition flash & clipped vertical detent
	statusLbl := a.ui("● 进行中", "● ACTIVE")
	if cur.Done {
		statusLbl = a.ui("✓ 已完成", "✓ COMPLETED")
	} else if !now.Before(cur.DueAt) {
		statusLbl = a.ui("! 已到时", "! OVERDUE")
	}
	statusBox := box{760 + offsetX, 124, 128, 26}
	stFill := gc(field)
	stStroke := tint(gc(line), statusCol, .55)
	if statusPulse > 0.01 {
		stFill = tint(stFill, statusCol, 0.24*statusPulse)
		stStroke = tint(stStroke, dialWhite, 0.55*statusPulse)
	}
	if dayMode {
		d.fill(box{statusBox.x - 8, statusBox.y + 10, 5, 5}, statusCol)
		stStroke = tint(gc(ink), statusCol, .45)
	}
	d.border(statusBox, stFill, stStroke)
	sClip := d.pushClip(box{statusBox.x + 2, statusBox.y + 1, statusBox.w - 4, statusBox.h - 2})
	sDy := int(math.Round(6.0 * statusPulse))
	d.text(statusLbl, box{statusBox.x, statusBox.y + sDy, statusBox.w, statusBox.h}, 12, 700, true, tint(stFill, statusCol, 1.0-0.45*statusPulse), dtCenter)
	d.popClip(sClip)

	// Main 3-tier Tactical Dossier Card (smoothly desaturates when cur.Done)
	card := box{496 + offsetX, 160, 392, 276}
	d.border(card, gc(sidebar), gc(line))
	effBarCol := barCol
	if urgPulse > 0.01 {
		effBarCol = tint(barCol, dialWhite, 0.52*urgPulse)
	}
	barWAccent := 4
	if urgPulse > 0.01 {
		barWAccent = 4 + int(math.Round(2.0*urgPulse))
	}
	d.fill(box{card.x, card.y, barWAccent, card.h}, effBarCol)
	d.fill(box{card.x + card.w - 42, card.y, 42, 3}, effBarCol)

	// Tier 1: Clickable Type & Urgency Pills (smooth hover, press detent, SDF spin icon, flash)
	typePill := memoDetailTypeKey
	typePill.x += offsetX
	tHov := a.memos.detailHoverLevel(detailSlotType, typePill.inside(a.hoverX, a.hoverY), now, reduced)
	if !reduced && a.memos.detailPressSlot == detailSlotType && typePill.inside(a.hoverX, a.hoverY) {
		typePill.y += 1
	}
	tFill := tint(gc(field), gc(tint(field, amber, .14)), tHov)
	tStroke := tint(gc(brightLine), gc(amber), tHov)
	if typePulse > 0.01 {
		tFill = tint(tFill, gc(amber), 0.30*typePulse)
		tStroke = tint(tStroke, gc(hotAmber), 0.90*typePulse)
	}
	d.border(typePill, tFill, tStroke)
	tClip := d.pushClip(box{typePill.x + 2, typePill.y + 1, typePill.w - 20, typePill.h - 2})
	tDy := int(math.Round(7.0 * typePulse))
	d.text(a.uiCategory(cur.EventType), box{typePill.x + 6, typePill.y + tDy, typePill.w - 22, typePill.h}, 11, 700, false, tint(tFill, gc(ink), 1.0-0.50*typePulse), dtCenter)
	d.popClip(tClip)
	tSpin := 18.0*tHov + 360.0*(1.0-typePulse)
	if typePulse <= 0.001 {
		tSpin = 18.0 * tHov
	}
	a.drawSpinRefreshIcon(float64(typePill.x+typePill.w-11), float64(typePill.y+typePill.h/2), 4.2, tSpin, tint(gc(muted), gc(amber), max(tHov, typePulse)), 0.95)

	urgLv := memoUrgencyLevels[clamp(cur.Urgency, 0, 3)]
	urgPill := memoDetailUrgKey
	urgPill.x += offsetX
	uHov := a.memos.detailHoverLevel(detailSlotUrg, urgPill.inside(a.hoverX, a.hoverY), now, reduced)
	if !reduced && a.memos.detailPressSlot == detailSlotUrg && urgPill.inside(a.hoverX, a.hoverY) {
		urgPill.y += 1
	}
	uFill := tint(gc(field), tint(gc(field), urgCol, .16), uHov)
	uStroke := tint(tint(gc(line), urgCol, .70), gc(hotAmber), uHov)
	if urgPulse > 0.01 {
		uFill = tint(uFill, urgCol, 0.34*urgPulse)
		uStroke = tint(uStroke, dialWhite, 0.55*urgPulse)
	}
	d.border(urgPill, uFill, uStroke)
	uClip := d.pushClip(box{urgPill.x + 2, urgPill.y + 1, urgPill.w - 20, urgPill.h - 2})
	uDy := int(math.Round(7.0 * urgPulse))
	d.text(urgLv.code+" · "+a.ui(urgLv.zh, urgLv.en), box{urgPill.x + 5, urgPill.y + uDy, urgPill.w - 20, urgPill.h}, 11, 700, false, tint(uFill, urgCol, 1.0-0.45*urgPulse), dtCenter)
	d.popClip(uClip)
	uSpin := 18.0*uHov + 360.0*(1.0-urgPulse)
	if urgPulse <= 0.001 {
		uSpin = 18.0 * uHov
	}
	a.drawSpinRefreshIcon(float64(urgPill.x+urgPill.w-11), float64(urgPill.y+urgPill.h/2), 4.2, uSpin, tint(urgCol, gc(hotAmber), max(uHov, urgPulse)), 0.95)

	// Clickable Title Row with smooth hover wash & press feedback
	titleBox := memoDetailTitleKey
	titleBox.x += offsetX
	tiHov := a.memos.detailHoverLevel(detailSlotTitle, titleBox.inside(a.hoverX, a.hoverY), now, reduced)
	if !reduced && a.memos.detailPressSlot == detailSlotTitle && titleBox.inside(a.hoverX, a.hoverY) {
		titleBox.y += 1
	}
	if tiHov > 0.01 || titlePulse > 0.01 {
		tdFill := tint(gc(sidebar), gc(faceplate), .08*tiHov)
		if titlePulse > 0.01 {
			tdFill = tint(tdFill, gc(amber), 0.18*titlePulse)
		}
		d.fill(titleBox, tdFill)
		d.fill(box{titleBox.x, titleBox.y + titleBox.h - 2, max(2, int(math.Round(float64(titleBox.w)*max(tiHov, titlePulse)))), 2}, gc(amber))
	}
	d.text(cur.Title, box{titleBox.x + 2, titleBox.y, titleBox.w - 64, titleBox.h}, 21, 750, false, gc(dialWhite), dtLeft)
	editCueCol := tint(gc(dim), gc(amber), max(tiHov, titlePulse))
	d.text(a.ui("修改 ✎", "Edit ✎"), box{titleBox.x + titleBox.w - 60, titleBox.y, 58, titleBox.h}, 11, 600, false, editCueCol, dtRight)
	d.segment(card.x+16, card.y+86, card.x+card.w-16, card.y+86, gc(line))

	// Tier 2: 2-Column Telemetry Grid
	leftTile := memoDetailTimeKey
	leftTile.x += offsetX
	tmHov := a.memos.detailHoverLevel(detailSlotTime, leftTile.inside(a.hoverX, a.hoverY), now, reduced)
	if !reduced && a.memos.detailPressSlot == detailSlotTime && leftTile.inside(a.hoverX, a.hoverY) {
		leftTile.y += 1
	}
	ltFill := gc(field)
	ltStroke := tint(gc(quietLine), gc(aqua), tmHov)
	ltBar := tint(gc(opticRim), gc(aqua), tmHov)
	if timePulse > 0.01 {
		ltFill = tint(ltFill, gc(aqua), 0.18*timePulse)
		ltStroke = tint(ltStroke, gc(aqua), 0.85*timePulse)
		ltBar = gc(aqua)
	}
	d.border(leftTile, ltFill, ltStroke)
	d.fill(box{leftTile.x, leftTile.y, leftTile.w, 2}, ltBar)
	if timePulse > 0.01 {
		scanY := leftTile.y + 3 + int(math.Round(float64(leftTile.h-8)*(1.0-timePulse)))
		d.fill(box{leftTile.x + 2, scanY, leftTile.w - 4, 2}, tint(ltFill, gc(aqua), 0.72*timePulse))
	}
	d.text(a.ui("截止时刻", "DUE MOMENT"), box{leftTile.x + 12, leftTile.y + 8, 96, 16}, 11, 650, false, gc(muted), dtLeft)
	timeCueCol := tint(gc(dim), gc(aqua), max(tmHov, timePulse))
	d.text(a.ui("调整 ✎", "Set ✎"), box{leftTile.x + leftTile.w - 58, leftTile.y + 8, 48, 16}, 10, 650, false, timeCueCol, dtRight)
	dueClip := d.pushClip(box{leftTile.x + 6, leftTile.y + 26, leftTile.w - 12, 44})
	dueDy := int(math.Round(8.0 * timePulse))
	d.displayText(cur.DueAt.Format("15:04"), box{leftTile.x + 12, leftTile.y + 28 + dueDy, leftTile.w - 24, 40}, 34, 700, gc(dialWhite), dtLeft)
	d.popClip(dueClip)
	d.text(cur.DueAt.Format("2006-01-02"), box{leftTile.x + 12, leftTile.y + 72, leftTile.w - 24, 18}, 12, 600, true, gc(muted), dtLeft)

	// Floating feedback badge (+15m / Done / Reopened) anchored above leftTile
	if fp := a.memos.detailFloatProgress(now, reduced); fp >= 0 {
		fe := uiEase(fp)
		fAlpha := 1.0 - fp
		if fp < 0.2 {
			fAlpha = fp / 0.2
		}
		fText := a.ui(a.memos.detailFloatTextZH, a.memos.detailFloatTextEN)
		fColor := aqua
		if cur.Done {
			fColor = dialWhite
		} else if strings.HasPrefix(a.memos.detailFloatTextEN, "+") {
			fColor = amber
		}
		fy := leftTile.y - 16 - int(math.Round(16.0*fe))
		fCol := tint(gc(sidebar), fColor, clamp01(fAlpha))
		d.text(fText, box{leftTile.x + 76, fy, leftTile.w - 76, 18}, 12, 750, true, fCol, dtRight)
	}

	rightTile := box{card.x + 202, card.y + 96, 174, 98}
	rtFill := gc(field)
	rtStroke := tint(gc(quietLine), statusCol, .45)
	if progPulse > 0.01 || statusPulse > 0.01 {
		hilite := max(progPulse, statusPulse)
		rtFill = tint(rtFill, statusCol, 0.14*hilite)
		rtStroke = tint(rtStroke, statusCol, 0.85*hilite)
	}
	d.border(rightTile, rtFill, rtStroke)
	d.fill(box{rightTile.x, rightTile.y, rightTile.w, 2}, statusCol)
	barW := rightTile.w - 24
	if cur.Done {
		d.text(a.ui("完成时刻", "COMPLETED AT"), box{rightTile.x + 12, rightTile.y + 8, rightTile.w - 24, 16}, 11, 650, false, toGrayscale(muted), dtLeft)
		compT := cur.CompletedAt
		if compT.IsZero() {
			compT = cur.DueAt
		}
		rClip := d.pushClip(box{rightTile.x + 6, rightTile.y + 26, rightTile.w - 12, 44})
		rDy := int(math.Round(8.0 * statusPulse))
		d.displayText(compT.Format("15:04"), box{rightTile.x + 12, rightTile.y + 28 + rDy, rightTile.w - 24, 40}, 34, 700, toGrayscale(ink), dtLeft)
		d.popClip(rClip)
		d.text(a.ui("已达成目标", "Completed"), box{rightTile.x + 12, rightTile.y + 70, rightTile.w - 24, 16}, 11, 600, false, toGrayscale(muted), dtLeft)
		d.fill(box{rightTile.x + 12, rightTile.y + 88, barW, 3}, toGrayscale(quietLine))
		d.fill(box{rightTile.x + 12, rightTile.y + 88, max(4, int(math.Round(float64(barW)*prog))), 3}, toGrayscale(dim))
	} else {
		d.text(a.ui("剩余倒计时", "REMAINING"), box{rightTile.x + 12, rightTile.y + 8, rightTile.w - 24, 16}, 11, 650, false, muted, dtLeft)
		rem := cur.DueAt.Sub(now)
		cdTxt := formatCountdownDigits(rem)
		if rem <= 0 {
			cdTxt = a.ui("已到时", "OVERDUE")
		}
		rClip := d.pushClip(box{rightTile.x + 6, rightTile.y + 26, rightTile.w - 12, 44})
		rDy := int(math.Round(7.0 * max(progPulse, statusPulse)))
		d.displayText(cdTxt, box{rightTile.x + 12, rightTile.y + 28 + rDy, rightTile.w - 24, 40}, 30, 700, statusCol, dtLeft)
		d.popClip(rClip)
		barColFill := statusCol
		if progPulse > 0.01 {
			barColFill = tint(statusCol, faceplate, 0.45*progPulse)
		}
		if dayMode {
			// Swiss 1px-framed flat laboratory telemetry bar (PV Energy Section style)
			d.border(box{rightTile.x + 12, rightTile.y + 82, barW, 7}, faceplate, brightLine)
			d.fill(box{rightTile.x + 13, rightTile.y + 83, max(3, int(math.Round(float64(barW-2)*prog))), 5}, barColFill)
		} else {
			d.fill(box{rightTile.x + 12, rightTile.y + 84, barW, 4}, opticRim)
			d.fill(box{rightTile.x + 12, rightTile.y + 84, max(4, int(math.Round(float64(barW)*prog))), 4}, barColFill)
		}
	}

	// Tier 3: Interactive Reminder Policy Row with bell shake, 4-segment dots & SDF spin icon
	leadRow := memoDetailLeadKey
	leadRow.x += offsetX
	ldHov := a.memos.detailHoverLevel(detailSlotLead, leadRow.inside(a.hoverX, a.hoverY), now, reduced)
	if !reduced && a.memos.detailPressSlot == detailSlotLead && leadRow.inside(a.hoverX, a.hoverY) {
		leadRow.y += 1
	}
	leadFill := tint(gc(field), gc(tint(field, amber, .09)), ldHov)
	leadStroke := tint(gc(line), gc(amber), ldHov)
	if leadPulse > 0.01 {
		leadFill = tint(leadFill, gc(aqua), 0.16*leadPulse)
		leadStroke = tint(leadStroke, gc(amber), 0.90*leadPulse)
	}
	d.border(leadRow, leadFill, leadStroke)
	bellDx := 0
	if leadPulse > 0.01 {
		bellDx = int(math.Round(math.Sin(leadPulse*math.Pi*4.0) * 2.6 * leadPulse))
	}
	bellCol := tint(gc(aqua), gc(amber), leadPulse)
	d.icon("bell", leadRow.x+14+bellDx, leadRow.y+16, bellCol)
	d.text(a.ui("提醒策略", "REMINDER"), box{leadRow.x + 38, leadRow.y + 6, 72, 16}, 11, 600, false, gc(muted), dtLeft)
	// Micro segment bar showing active reminder preset index
	activeLeadIdx := 0
	for i, lp := range memoLeadPresets {
		if lp.minutes == cur.RemindBeforeMin {
			activeLeadIdx = i
			break
		}
	}
	for i := 0; i < len(memoLeadPresets); i++ {
		segCol := gc(quietLine)
		if i <= activeLeadIdx {
			baseSeg := gc(aqua)
			if dayMode {
				baseSeg = gc(rhineLimeBright)
			}
			segCol = tint(baseSeg, gc(amber), 0.55*leadPulse)
		}
		d.fill(box{leadRow.x + 114 + i*15, leadRow.y + 12, 12, 3}, segCol)
	}
	leadStr := a.ui("准时提醒", "Remind on time")
	if cur.RemindBeforeMin > 0 {
		leadStr = fmt.Sprintf(a.ui("提前 %d 分钟提醒", "Remind %dm before"), cur.RemindBeforeMin)
	}
	lClip := d.pushClip(box{leadRow.x + 36, leadRow.y + 22, 200, 22})
	lDy := int(math.Round(7.0 * leadPulse))
	d.text(leadStr, box{leadRow.x + 38, leadRow.y + 23 + lDy, 196, 20}, 14, 700, false, tint(leadFill, gc(ink), 1.0-0.45*leadPulse), dtLeft)
	d.popClip(lClip)
	hintCol := tint(gc(muted), gc(amber), max(ldHov, leadPulse))
	d.text(a.ui("点击切换", "Click to cycle"), box{leadRow.x + leadRow.w - 124, leadRow.y, 98, leadRow.h}, 11, 600, false, hintCol, dtRight)
	lSpin := 18.0*ldHov + 360.0*(1.0-leadPulse)
	if leadPulse <= 0.001 {
		lSpin = 18.0 * ldHov
	}
	a.drawSpinRefreshIcon(float64(leadRow.x+leadRow.w-16), float64(leadRow.y+leadRow.h/2), 4.8, lSpin, hintCol, 0.95)

	d.segment(496, footerLineY, panelRightEdge, footerLineY, gc(line))
	// Requirement 9: Only Reopen & Delete stay full-color/active when completed!
	doneLbl := a.ui("标记完成", "Complete")
	if cur.Done {
		doneLbl = a.ui("重新打开", "Reopen")
	}
	a.panelButtonDetail(memoDetailDoneKey, "check", doneLbl, true, true, detailSlotDone, 0, now)
	a.panelButtonDetail(memoDetailSnoozeKey, "recent", a.ui("延15分", "+15m"), !cur.Done, false, detailSlotSnooze, grayMix, now)
	a.panelButtonDetail(memoDetailDelKey, "close", a.ui("删除", "Delete"), true, false, detailSlotDel, 0, now)
}

func (a *application) paintRotaryKnob(b box, title, value string, animVal float64, index, total int, accent color, dragging bool) {
	d := a.draw
	hovered := b.inside(a.hoverX, a.hoverY)
	podStroke := line
	if dragging {
		podStroke = accent
	} else if hovered {
		podStroke = tint(brightLine, accent, .55)
	}
	d.border(b, sidebar, podStroke)
	d.fill(box{b.x, b.y, 3, 24}, accent)

	d.text(title, box{b.x + 12, b.y + 7, 94, 18}, 12, 700, false, ink, dtLeft)
	d.text(a.ui("圆弧拖动/滚轮", "ARC/WHEEL"), box{b.x + 102, b.y + 8, b.w - 112, 16}, 10, 550, true, dim, dtRight)

	cx := float64(b.x + b.w/2)
	cy := float64(b.y + 68)
	rCap := 24.0
	rArc := 33.0
	const startDeg = -225.0
	const sweepDeg = 270.0
	denom := float64(max(1, total-1))
	curDeg := startDeg + (animVal/denom)*sweepDeg

	d.flushAA()
	d.aaEllipseArc(cx, cy, rArc, rArc, startDeg, startDeg+sweepDeg, 3.6, opticRim, 0.85)
	if curDeg > startDeg+1.0 {
		d.aaEllipseArc(cx, cy, rArc, rArc, startDeg, curDeg, 3.8, accent, 0.96)
	}

	for i := 0; i < total; i++ {
		deg := startDeg + (float64(i)/denom)*sweepDeg
		rad := deg * math.Pi / 180.0
		sn, cs := math.Sincos(rad)
		tickCol := opticMarks
		w := 1.4
		if i <= index {
			tickCol = accent
		}
		if i == index {
			w = 2.2
		}
		d.aaSegment(cx+(rArc+4)*cs, cy+(rArc+4)*sn, cx+(rArc+8.5)*cs, cy+(rArc+8.5)*sn, w, tickCol, 1)
	}

	d.aaFillCircle(cx, cy, rCap+2.0, matteDark, 0.85)
	capFill := header
	if dragging {
		capFill = tint(header, accent, .18)
	} else if hovered {
		capFill = tint(header, faceplate, .10)
	}
	d.aaFillCircle(cx, cy, rCap, capFill, 1)
	d.aaEllipseArc(cx, cy, rCap, rCap, 0, 360, 1.3, podStroke, 1)
	d.aaEllipseArc(cx, cy, rCap-1.5, rCap-1.5, -165, -45, 1.2, faceplate, 0.35)
	d.aaEllipseArc(cx, cy, rCap-7.0, rCap-7.0, 0, 360, 1.0, field, 0.7)

	rad := curDeg * math.Pi / 180.0
	sn, cs := math.Sincos(rad)
	d.aaSegment(cx+6.0*cs, cy+6.0*sn, cx+(rCap-3.5)*cs, cy+(rCap-3.5)*sn, 2.6, dialWhite, 1)
	d.aaFillCircle(cx+(rCap-4.5)*cs, cy+(rCap-4.5)*sn, 2.2, accent, 1)

	pill := box{b.x + 22, b.y + 111, b.w - 44, 24}
	d.border(pill, field, tint(line, accent, .55))
	d.text(value, pill, 12, 700, false, accent, dtCenter)
}

func (a *application) paintCategoryManager(now time.Time, offsetX int) {
	d := a.draw
	a.memos.ensureCategoriesValid()
	panel := memoCatPanelBox
	panel.x += offsetX
	d.border(panel, sidebar, line)
	d.fill(box{panel.x, panel.y, 3, 28}, amber)
	d.text(fmt.Sprintf(a.ui("自定义事件分类（%d / %d）", "Categories (%d / %d)"), len(a.memos.categories), memoMaxCategories),
		box{panel.x + 14, panel.y + 10, 260, 22}, 13, 700, false, ink, dtLeft)

	doneBtn := memoCatDoneBtn
	doneBtn.x += offsetX
	a.panelButton(doneBtn, "left", a.ui("返回", "Back"), true, false)

	// Add / Rename input frame (a.edit sits inside when native state == 2)
	inFrame := memoCatInputFrame
	inFrame.x += offsetX
	inStroke := line
	if call(getFocus) == a.edit {
		inStroke = amber
	}
	d.border(inFrame, field, inStroke)
	d.fill(box{inFrame.x, inFrame.y, 3, inFrame.h}, amber)
	if a.memoNativeEditState(now) != 2 {
		preview := a.query
		col := ink
		if preview == "" {
			preview = a.ui("输入分类名称（回车添加/保存）", "Enter category name")
			col = dim
		}
		d.text(preview, box{memoCatInputEdit.x + offsetX, memoCatInputEdit.y, memoCatInputEdit.w, memoCatInputEdit.h}, 13, 500, false, col, dtLeft)
	}

	subBtn := memoCatSubmitBtn
	subBtn.x += offsetX
	subLbl := a.ui("+ 添加", "+ Add")
	if a.memos.catEditIdx >= 0 {
		subLbl = a.ui("保存", "Save")
	}
	a.panelButton(subBtn, "", subLbl, true, true)

	// Category list (4 rows per page)
	start := a.memos.catManagePage * memoCatManagePerPage
	canDel := len(a.memos.categories) > 1
	for slot := 0; slot < memoCatManagePerPage; slot++ {
		idx := start + slot
		if idx >= len(a.memos.categories) {
			break
		}
		name := a.memos.categories[idx]
		r := memoCatRowBox(slot)
		r.x += offsetX
		isEditing := a.memos.catEditIdx == idx
		isCurDraft := a.memos.draft.typeIdx == idx
		rFill, rStroke := field, quietLine
		if isEditing {
			rFill, rStroke = tint(field, amber, .14), amber
		} else if isCurDraft {
			rStroke = brightLine
		}
		d.border(r, rFill, rStroke)
		if isCurDraft || isEditing {
			d.fill(box{r.x, r.y, 3, r.h}, amber)
		}
		d.text(a.uiCategory(name), box{r.x + 14, r.y, 224, r.h}, 14, 700, false, ink, dtLeft)

		rBtn := memoCatRenameBtn(slot)
		rBtn.x += offsetX
		rHov := rBtn.inside(a.hoverX, a.hoverY)
		rbF, rbS, rbI := sidebar, line, muted
		if isEditing || rHov {
			rbF, rbS, rbI = tint(sidebar, aqua, .18), aqua, dialWhite
		}
		d.border(rBtn, rbF, rbS)
		d.text(a.ui("改名", "Edit"), rBtn, 11, 650, false, rbI, dtCenter)

		dBtn := memoCatDeleteBtn(slot)
		dBtn.x += offsetX
		dbF, dbS, dbI := sidebar, quietLine, dim
		if canDel {
			dbS, dbI = line, muted
			if dBtn.inside(a.hoverX, a.hoverY) {
				redC := urgentRed()
				dbF, dbS, dbI = tint(sidebar, redC, .22), redC, rgb(255, 255, 255)
			}
		}
		d.border(dBtn, dbF, dbS)
		d.text(a.ui("删除", "Del"), dBtn, 11, 650, false, dbI, dtCenter)
	}

	pages := max(1, (len(a.memos.categories)+memoCatManagePerPage-1)/memoCatManagePerPage)
	d.text(a.ui("改名自动同步既有事件 · 至少保留 1 项", "Rename updates events · Min 1 item"),
		box{panel.x + 14, 398, 250, 24}, 11, 500, false, muted, dtLeft)
	prevB := memoCatPrevBtn
	prevB.x += offsetX
	nextB := memoCatNextBtn
	nextB.x += offsetX
	a.panelButton(prevB, "left", "", a.memos.catManagePage > 0, false)
	d.text(fmt.Sprintf("%d/%d", a.memos.catManagePage+1, pages), box{818 + offsetX, 398, 28, 24}, 11, 650, true, ink, dtCenter)
	a.panelButton(nextB, "right", "", a.memos.catManagePage+1 < pages, false)

	d.segment(496, footerLineY, panelRightEdge, footerLineY, line)
	a.panelButton(memoComposeCancelKey, "", a.ui("返回录入", "Back to Form"), true, false)
	a.panelButton(memoComposeConfirmKey, "check", subLbl, true, true)
}

func (a *application) paintCalendarDropdown(now time.Time, offsetX int) {
	d := a.draw
	boxC := memoCalDropBox
	boxC.x += offsetX
	d.maskTextRuns(boxC)
	d.border(boxC, sidebar, amber)
	d.fill(box{boxC.x + 1, boxC.y + 1, boxC.w - 2, 36}, field)
	d.segment(boxC.x+1, boxC.y+37, boxC.x+boxC.w-1, boxC.y+37, line)

	if a.memos.calendarYear <= 0 || a.memos.calendarMonth < 1 || a.memos.calendarMonth > 12 {
		a.memos.calendarYear = a.memos.draft.dueAt.Year()
		a.memos.calendarMonth = a.memos.draft.dueAt.Month()
	}
	yr, mo := a.memos.calendarYear, a.memos.calendarMonth

	prevB := memoCalPrevBtn
	prevB.x += offsetX
	nextB := memoCalNextBtn
	nextB.x += offsetX
	a.panelButton(prevB, "left", "", true, false)
	a.panelButton(nextB, "right", "", true, false)
	moLbl := fmt.Sprintf("%04d年 %02d月", yr, int(mo))
	if a.prefs.Language == "en" {
		moLbl = fmt.Sprintf("%04d - %02d", yr, int(mo))
	}
	d.text(moLbl, box{boxC.x + 42, boxC.y + 6, boxC.w - 84, 24}, 13, 700, true, dialWhite, dtCenter)

	// Weekday headers (Monday first)
	wk := [7]string{"一", "二", "三", "四", "五", "六", "日"}
	if a.prefs.Language == "en" {
		wk = [7]string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
	}
	for c := 0; c < 7; c++ {
		col := muted
		if c >= 5 {
			col = aqua
		}
		d.text(wk[c], box{601 + c*40 + offsetX, 206, 38, 18}, 10, 700, false, col, dtCenter)
	}

	grid := calendarMonthDays(yr, mo, a.memos.draft.dueAt.Location())
	curY, curM, curD := a.memos.draft.dueAt.Date()
	todY, todM, todD := now.Date()
	for r := 0; r < 6; r++ {
		for c := 0; c < 7; c++ {
			day := grid[r*7+c]
			cb := memoCalCellBox(r, c)
			cb.x += offsetX
			dy, dm, dd := day.Date()
			inMonth := dm == mo && dy == yr
			isSel := dy == curY && dm == curM && dd == curD
			isToday := dy == todY && dm == todM && dd == todD
			hov := cb.inside(a.hoverX, a.hoverY)

			fill, stroke, txtCol := field, quietLine, muted
			if !inMonth {
				fill, stroke, txtCol = sidebar, sidebar, dim
			}
			if isToday {
				stroke, txtCol = aqua, aqua
			}
			if isSel {
				fill, stroke, txtCol = goldTile, hotAmber, goldInk
			} else if hov {
				fill, stroke, txtCol = tint(field, amber, .22), amber, dialWhite
			}
			d.border(cb, fill, stroke)
			d.text(fmt.Sprintf("%d", dd), cb, 11, 650, true, txtCol, dtCenter)
		}
	}

	d.segment(boxC.x+1, 392, boxC.x+boxC.w-1, 392, line)
	tBtn, tmBtn, clBtn := memoCalTodayBtn, memoCalTomorrowBtn, memoCalCloseBtn
	tBtn.x += offsetX
	tmBtn.x += offsetX
	clBtn.x += offsetX
	a.panelButton(tBtn, "", a.ui("今天", "Today"), true, false)
	a.panelButton(tmBtn, "", a.ui("明天", "Tomorrow"), true, false)
	a.panelButton(clBtn, "", a.ui("收起", "Close"), true, false)
}

func (a *application) paintEventComposer(now time.Time, offsetX int) {
	if a.memos.catManageOpen {
		a.paintCategoryManager(now, offsetX)
		return
	}
	d := a.draw
	focused := call(getFocus)
	sliding := a.memoNativeEditState(now) != 1

	// 1. Tactical Date & Time Cabin + Calendar Dropdown Trigger (Req 7)
	tf := memoComposeTimeFrame
	tf.x += offsetX
	tfStroke := line
	if focused == a.memoTimeEdit || a.memos.calendarOpen {
		tfStroke = aqua
	} else if tf.inside(a.hoverX, a.hoverY) {
		tfStroke = brightLine
	}
	d.border(tf, field, tfStroke)
	d.fill(box{tf.x, tf.y, 3, tf.h}, aqua)
	d.text(a.ui("日期时间", "DATETIME"), box{tf.x + 11, tf.y + 2, 160, 14}, 10, 700, true, aqua, dtLeft)
	if sliding {
		d.text(a.memos.draft.dueAt.Format("2006-01-02 15:04"), box{memoComposeTimeEdit.x + offsetX, memoComposeTimeEdit.y, memoComposeTimeEdit.w, memoComposeTimeEdit.h}, 14, 600, true, ink, dtLeft)
	}
	calBtn := memoComposeCalBtn
	calBtn.x += offsetX
	calLbl := a.ui("日历 ▾", "Cal ▾")
	if a.memos.calendarOpen {
		calLbl = a.ui("收起 ▴", "Hide ▴")
	}
	a.panelButton(calBtn, "", calLbl, true, a.memos.calendarOpen)

	// 2. Tactical Title Cabin
	tlf := memoComposeTitleFrame
	tlf.x += offsetX
	tlfStroke := line
	tlfBar := opticRim
	if focused == a.edit {
		tlfStroke = amber
		tlfBar = amber
	} else if tlf.inside(a.hoverX, a.hoverY) {
		tlfStroke = brightLine
	}
	d.border(tlf, field, tlfStroke)
	d.fill(box{tlf.x, tlf.y, 3, tlf.h}, tlfBar)
	d.text(a.ui("事件标题", "EVENT TITLE"), box{tlf.x + 11, tlf.y + 2, 160, 14}, 10, 700, true, muted, dtLeft)
	if sliding {
		preview := a.query
		previewCol := ink
		if preview == "" {
			preview = a.ui("输入事件标题（回车确认）", "Enter event title (Enter to confirm)")
			previewCol = dim
		}
		d.text(preview, box{memoComposeTitleEdit.x + offsetX, memoComposeTitleEdit.y, memoComposeTitleEdit.w, memoComposeTitleEdit.h}, 14, 500, false, previewCol, dtLeft)
	}

	// 3. Dynamic Customizable Category Rail + Manage Button (Req 8)
	cats := a.memos.eventCategories()
	start, visCount, paged := a.memos.railWindow()
	sb := memoComposeSliderBox
	sb.x += offsetX
	d.text(a.ui("事件分类", "CATEGORY"), box{sb.x, sb.y - 19, 110, 16}, 11, 650, false, muted, dtLeft)
	activeType := a.uiCategory(cats[clamp(a.memos.draft.typeIdx, 0, len(cats)-1)])
	d.text("[ "+activeType+" ]", box{sb.x + 114, sb.y - 19, 214, 16}, 11, 700, true, amber, dtRight)
	mBtn := memoComposeCatManageBtn
	mBtn.x += offsetX
	mF, mS, mI := sidebar, line, aqua
	if mBtn.inside(a.hoverX, a.hoverY) {
		mF, mS, mI = tint(sidebar, aqua, .22), aqua, dialWhite
	}
	d.border(mBtn, mF, mS)
	d.text(a.ui("管理", "Edit"), mBtn, 10, 700, false, mI, dtCenter)

	d.border(sb, field, line)
	if paged {
		pB, nB := memoComposeCatPrevBtn, memoComposeCatNextBtn
		pB.x += offsetX
		nB.x += offsetX
		a.panelButton(pB, "left", "", a.memos.catPage > 0, false)
		a.panelButton(nB, "right", "", start+visCount < len(cats), false)
	}
	if a.memos.draft.typeIdx >= start && a.memos.draft.typeIdx < start+visCount {
		railPos := clamp01(a.memos.typeRailTween.at(now)/float64(max(1, visCount-1))) * float64(max(0, visCount-1))
		if a.prefs.ReduceMotion {
			railPos = float64(a.memos.draft.typeIdx - start)
		}
		seg0 := memoComposeTypeSegPaged(0, visCount, paged)
		seg1 := memoComposeTypeSegPaged(min(1, visCount-1), visCount, paged)
		stepX := seg1.x - seg0.x
		activeCap := box{seg0.x + offsetX + int(math.Round(railPos*float64(stepX))), seg0.y, seg0.w, seg0.h}
		d.border(activeCap, tint(header, amber, .16), tint(brightLine, amber, .55))
		d.fill(box{activeCap.x + 6, activeCap.y + activeCap.h - 2, max(4, activeCap.w-12), 2}, amber)
	}
	for slot := 0; slot < visCount; slot++ {
		idx := start + slot
		seg := memoComposeTypeSegPaged(slot, visCount, paged)
		seg.x += offsetX
		isSel := idx == a.memos.draft.typeIdx
		if !isSel && seg.inside(a.hoverX, a.hoverY) {
			d.fill(seg, tint(field, opticRim, .35))
		}
		txtCol := muted
		weight := 600
		if isSel {
			txtCol = dialWhite
			weight = 750
		}
		catLabel := a.uiCategory(cats[idx])
		catSize := 12
		if paged || len(catLabel) >= 8 {
			catSize = 11
		}
		d.text(catLabel, seg, catSize, weight, false, txtCol, dtCenter)
	}

	// 4. Dual Machined Detented Industrial Rotary Knobs
	urg := memoComposeUrgKnob
	urg.x += offsetX
	urgLv := memoUrgencyLevels[clamp(a.memos.draft.urgency, 0, 3)]
	urgAnim := a.memos.urgKnobTween.at(now)
	if a.prefs.ReduceMotion {
		urgAnim = float64(a.memos.draft.urgency)
	}
	a.paintRotaryKnob(urg, a.ui("紧急程度", "PRIORITY"), urgLv.code+" · "+a.ui(urgLv.zh, urgLv.en),
		urgAnim, a.memos.draft.urgency, len(memoUrgencyLevels), urgencyColor(a.memos.draft.urgency), a.memos.draggingKnob == 1)

	lead := memoComposeLeadKnob
	lead.x += offsetX
	lp := memoLeadPresets[clamp(a.memos.draft.leadIdx, 0, 3)]
	leadAnim := a.memos.leadKnobTween.at(now)
	if a.prefs.ReduceMotion {
		leadAnim = float64(a.memos.draft.leadIdx)
	}
	a.paintRotaryKnob(lead, a.ui("提前提醒", "REMINDER"), a.ui(lp.labelZH, lp.labelEN),
		leadAnim, a.memos.draft.leadIdx, len(memoLeadPresets), aqua, a.memos.draggingKnob == 2)

	// 5. Confirm / Cancel
	d.segment(496, footerLineY, panelRightEdge, footerLineY, line)
	confirmLbl := a.ui("确认录入", "Confirm")
	if a.memos.editingEventID != "" {
		confirmLbl = a.ui("保存修改", "Save")
	}
	a.panelButton(memoComposeCancelKey, "", a.ui("取消", "Cancel"), true, false)
	a.panelButton(memoComposeConfirmKey, "check", confirmLbl, true, true)

	// 6. Calendar Dropdown overlay (masks underlying text queue cleanly)
	if a.memos.calendarOpen {
		a.paintCalendarDropdown(now, offsetX)
	}
}

func (a *application) paintDailyEditor(now time.Time, offsetX int) {
	d := a.draw
	focused := call(getFocus)
	sliding := !a.memoNeedsNativeEdits(now)

	// 1. Daily Time Cabin + 3 Quick Time Pills (09:00 / 14:00 / 21:00)
	tf := memoComposeTimeFrame
	tf.x += offsetX
	tfStroke := line
	if focused == a.memoTimeEdit {
		tfStroke = aqua
	} else if tf.inside(a.hoverX, a.hoverY) {
		tfStroke = brightLine
	}
	d.border(tf, field, tfStroke)
	d.fill(box{tf.x, tf.y, 3, tf.h}, aqua)
	d.text(a.ui("提醒时刻 (HH:MM)", "DAILY TIME (HH:MM)"), box{tf.x + 11, tf.y + 2, 160, 14}, 10, 700, true, aqua, dtLeft)
	if sliding {
		d.text(fmt.Sprintf("%02d:%02d", a.memos.habitDraft.hour, a.memos.habitDraft.minute),
			box{dailyEditTimeEdit.x + offsetX, dailyEditTimeEdit.y, dailyEditTimeEdit.w, dailyEditTimeEdit.h}, 14, 600, true, ink, dtLeft)
	}

	pillTimes := [4]string{"-1m", "+1m", "09:00", "21:00"}
	for i, lbl := range pillTimes {
		pb := memoComposeQuickPill(i)
		pb.x += offsetX
		pFill, pStroke, pInk := sidebar, line, muted
		if pb.inside(a.hoverX, a.hoverY) {
			pFill, pStroke, pInk = tint(sidebar, amber, .18), amber, dialWhite
		}
		d.border(pb, pFill, pStroke)
		d.text(lbl, pb, 11, 650, true, pInk, dtCenter)
	}

	// 2. Daily Habit Title Cabin
	tlf := memoComposeTitleFrame
	tlf.x += offsetX
	tlfStroke := line
	tlfBar := opticRim
	if focused == a.edit {
		tlfStroke = amber
		tlfBar = amber
	} else if tlf.inside(a.hoverX, a.hoverY) {
		tlfStroke = brightLine
	}
	d.border(tlf, field, tlfStroke)
	d.fill(box{tlf.x, tlf.y, 3, tlf.h}, tlfBar)
	d.text(a.ui("日常内容", "HABIT TITLE"), box{tlf.x + 11, tlf.y + 2, 160, 14}, 10, 700, true, muted, dtLeft)
	if sliding {
		preview := a.query
		previewCol := ink
		if preview == "" {
			preview = a.ui("输入日常提醒名称（回车保存）", "Enter habit title (Enter to save)")
			previewCol = dim
		}
		d.text(preview, box{memoComposeTitleEdit.x + offsetX, memoComposeTitleEdit.y, memoComposeTitleEdit.w, memoComposeTitleEdit.h}, 14, 500, false, previewCol, dtLeft)
	}

	// 3. 4-Segment Time Slot Selector (早间 / 午间 / 午后 / 晚间)
	sb := memoComposeSliderBox
	sb.x += offsetX
	d.text(a.ui("所属时段", "TIME SLOT"), box{sb.x, sb.y - 19, 140, 16}, 11, 650, false, muted, dtLeft)
	curSlot := dailySlotLabels[clamp(a.memos.habitDraft.slotIdx, 0, len(dailySlotLabels)-1)]
	d.text("[ "+a.ui(curSlot.zh, curSlot.en)+" ]", box{sb.x + sb.w - 110, sb.y - 19, 110, 16}, 11, 700, true, amber, dtRight)

	d.border(sb, field, line)
	railPos := a.memos.typeRailTween.at(now)
	if a.prefs.ReduceMotion {
		railPos = float64(a.memos.habitDraft.slotIdx)
	}
	seg0 := dailyEditorSlotSeg(0)
	segW := (sb.w - 8) / len(dailySlotLabels)
	slideX := sb.x + 4 + int(math.Round(railPos*float64(segW)))
	activeCap := box{slideX, seg0.y, segW - 2, seg0.h}
	d.border(activeCap, tint(header, amber, .16), tint(brightLine, amber, .55))
	d.fill(box{activeCap.x + 6, activeCap.y + activeCap.h - 2, activeCap.w - 12, 2}, amber)
	for i, sl := range dailySlotLabels {
		seg := dailyEditorSlotSeg(i)
		seg.x += offsetX
		isSel := i == a.memos.habitDraft.slotIdx
		if !isSel && seg.inside(a.hoverX, a.hoverY) {
			d.fill(seg, tint(field, opticRim, .35))
		}
		txtCol := muted
		weight := 600
		if isSel {
			txtCol = dialWhite
			weight = 750
		}
		d.text(a.ui(sl.zh, sl.en), seg, 12, weight, false, txtCol, dtCenter)
	}

	// 4. Info / Tip Card below slot rail
	info := box{496 + offsetX, 298, 392, 134}
	d.border(info, sidebar, line)
	d.fill(box{info.x, info.y, 3, 28}, aqua)
	d.text(a.ui("每日定时提醒规则", "DAILY REMINDER SCHEDULE"), box{info.x + 14, info.y + 10, 260, 20}, 12, 700, true, aqua, dtLeft)
	d.text(a.ui("• 可直接拖动左侧 24h 全息表盘快速设定时刻", "• Drag the 24h holographic dial on the left to pick time"), box{info.x + 14, info.y + 42, info.w - 28, 22}, 12, 500, false, muted, dtLeft)
	d.text(a.ui("• 开启当日提醒后，到点将收到通知", "• Receive notifications when reminders are enabled"), box{info.x + 14, info.y + 68, info.w - 28, 22}, 12, 500, false, muted, dtLeft)
	d.text(a.ui("• 跨日自动重置打卡状态并累计连续达成天数", "• Check-ins reset daily while keeping your streak count"), box{info.x + 14, info.y + 94, info.w - 28, 22}, 12, 500, false, muted, dtLeft)

	// 5. Bottom Actions
	d.segment(496, footerLineY, panelRightEdge, footerLineY, line)
	if a.memos.editingHabitID != "" {
		a.panelButton(dailyEditCancelKey, "", a.ui("取消", "Cancel"), true, false)
		a.panelButton(dailyEditDelKey, "close", a.ui("删除", "Delete"), true, false)
		a.panelButton(dailyEditConfirmKey, "check", a.ui("保存修改", "Save"), true, true)
	} else {
		a.panelButton(memoComposeCancelKey, "", a.ui("取消", "Cancel"), true, false)
		a.panelButton(memoComposeConfirmKey, "check", a.ui("添加日常", "Add Habit"), true, true)
	}
}

func (a *application) paintWorldClock(now time.Time, offsetX int) {
	d := a.draw
	a.memos.ensureCitiesValid()
	start := a.memos.cityPage * memoPerPage
	canDelete := len(a.memos.cities) > 1
	for slot := 0; slot < memoPerPage; slot++ {
		idx := start + slot
		if idx >= len(a.memos.cities) {
			break
		}
		c := a.memos.cities[idx]
		ct, diffMin := cityLocalTime(c, now)
		b := memoCardBox(slot)
		b.x += offsetX
		active := idx == a.memos.citySelected
		isPrimary := c.ID == a.memos.primaryCityID
		flash := a.memos.cardFlashStrength(memoTabWorld, idx, now, a.prefs.ReduceMotion)
		fill, stroke, barCol, titleInk, bodyInk := a.memoListCardStyle(b, active, false, flash)

		d.border(b, fill, stroke)
		d.fill(box{b.x, b.y, 4, b.h}, barCol)

		dayFlag := a.ui("白昼", "DAY")
		if ct.Hour() < 6 || ct.Hour() >= 19 {
			dayFlag = a.ui("夜间", "NIGHT")
		}
		name := a.ui(c.NameZH, c.NameEN)
		if isPrimary {
			name = "★ " + name
		}
		d.text(name, box{b.x + 14, b.y + 10, 174, 24}, 15, 700, false, titleInk, dtLeft)
		diffStr := fmt.Sprintf("%s · %s · %s", formatCityDiffShort(diffMin), c.Tag, dayFlag)
		if c.Tag == "LOC" {
			diffStr = a.ui("本地同步 · ", "Local · ") + dayFlag
		}
		d.text(diffStr, box{b.x + 14, b.y + 40, 174, 22}, 11, 600, false, bodyInk, dtLeft)

		d.segment(b.x+190, b.y+13, b.x+190, b.y+b.h-13, quietLine)
		d.text(a.ui("当前时间", "LOCAL TIME"), box{b.x + 196, b.y + 10, 102, 16}, 10, 550, false, muted, dtRight)
		d.displayText(ct.Format("15:04:05"), box{b.x + 196, b.y + 27, 102, 34}, 22, 700, dialWhite, dtRight)

		pBtn := worldCityPrimaryBtn(slot)
		pBtn.x += offsetX
		a.drawSquareStarBtn(pBtn, isPrimary, pBtn.inside(a.hoverX, a.hoverY))

		dBtn := worldCityDeleteBtn(slot)
		dBtn.x += offsetX
		a.drawSquareCrossBtn(dBtn, canDelete, dBtn.inside(a.hoverX, a.hoverY))
	}
	d.segment(496, footerLineY, panelRightEdge, footerLineY, line)
	d.text(a.ui("点击下方 + 增加城市", "Click + to add a city"), box{496, footerBtnY, 248, footerBtnH}, 12, 550, false, muted, dtLeft)
	pages := a.memos.pageCount()
	a.panelButton(previousKey, "left", "", a.memos.cityPage > 0, false)
	d.text(fmt.Sprintf("%d / %d", a.memos.cityPage+1, pages), box{788, footerBtnY, 64, footerBtnH}, 12, 650, true, ink, dtCenter)
	a.panelButton(nextKey, "right", "", a.memos.cityPage+1 < pages, false)
}

func (a *application) paintWorldAddView(now time.Time, offsetX int) {
	d := a.draw
	back := memoDetailBackKey
	back.x += offsetX
	a.panelButton(back, "left", a.ui("返回时钟", "Back"), true, false)
	d.text(a.ui("覆盖全球全时区 · 点击即可加入", "All global timezones · Click to add"), box{596 + offsetX, 122, 292, 30}, 12, 550, false, muted, dtRight)

	avail := a.memos.availableCitiesToAdd()
	if len(avail) == 0 {
		emptyBox := box{496 + offsetX, 160, 392, 272}
		d.border(emptyBox, sidebar, line)
		d.text(a.ui("已添加全部内置城市", "All built-in cities added"), emptyBox, 14, 600, false, muted, dtCenter)
	} else {
		pages := max(1, (len(avail)+memoPerPage-1)/memoPerPage)
		a.memos.worldAddPage = clamp(a.memos.worldAddPage, 0, pages-1)
		start := a.memos.worldAddPage * memoPerPage
		for slot := 0; slot < memoPerPage; slot++ {
			idx := start + slot
			if idx >= len(avail) {
				break
			}
			c := avail[idx]
			ct, diffMin := cityLocalTime(c, now)
			b := worldAddCardBox(slot)
			b.x += offsetX
			hovered := b.inside(a.hoverX, a.hoverY)
			fill, stroke := sidebar, line
			barCol := rgb(148, 162, 174)
			if hovered {
				fill, stroke, barCol = tint(sidebar, faceplate, .10), amber, amber
			}
			d.border(b, fill, stroke)
			d.fill(box{b.x, b.y, 4, b.h}, barCol)
			d.text(a.ui(c.NameZH, c.NameEN), box{b.x + 14, b.y + 8, 206, 22}, 15, 700, false, ink, dtLeft)
			utcOff := formatCityDiffShort(c.OffsetSec / 60)
			if c.Tag == "LOC" {
				utcOff = "LOC"
			} else {
				utcOff = "UTC" + utcOff
			}
			d.text(fmt.Sprintf("%s · %s · %s", utcOff, formatCityDiffShort(diffMin), c.Tag), box{b.x + 14, b.y + 34, 206, 18}, 11, 600, false, muted, dtLeft)
			d.segment(b.x+228, b.y+11, b.x+228, b.y+b.h-11, quietLine)
			d.text(a.ui("当前时间", "LOCAL TIME"), box{b.x + 234, b.y + 6, 102, 14}, 10, 550, false, muted, dtRight)
			d.displayText(ct.Format("15:04"), box{b.x + 234, b.y + 21, 102, 30}, 22, 700, dialWhite, dtRight)
			addBtn := worldAddActionBtn(slot)
			addBtn.x += offsetX
			a.drawSquarePlusBtn(addBtn, hovered)
		}
	}

	d.segment(496, footerLineY, panelRightEdge, footerLineY, line)
	d.text(fmt.Sprintf(a.ui("可选城市 %d 个（滚轮/翻页浏览）", "%d cities available"), len(avail)), box{496, footerBtnY, 248, footerBtnH}, 12, 550, false, muted, dtLeft)
	pages := a.memos.pageCount()
	a.panelButton(previousKey, "left", "", a.memos.worldAddPage > 0, false)
	d.text(fmt.Sprintf("%d / %d", a.memos.worldAddPage+1, pages), box{788, footerBtnY, 64, footerBtnH}, 12, 650, true, ink, dtCenter)
	a.panelButton(nextKey, "right", "", a.memos.worldAddPage+1 < pages, false)
}

func (a *application) paintTimerView(now time.Time, offsetX int) {
	d := a.draw
	t := &a.memos.timer

	// 1. Top Recessed Segmented Mode Switcher (visually distinct from preset chips & stepper below)
	mBar := timerModeBar
	mBar.x += offsetX
	d.border(mBar, field, line)
	modePos := a.memos.timerModeTween.at(now)
	if a.prefs.ReduceMotion {
		if t.stopwatchMode {
			modePos = 1
		} else {
			modePos = 0
		}
	}
	slideW := timerModeCountdown.w
	slideX := mBar.x + 4 + int(math.Round(modePos*float64(timerModeStopwatch.x-timerModeCountdown.x)))
	capBox := box{slideX, mBar.y + 4, slideW, mBar.h - 8}
	d.border(capBox, tint(header, aqua, .18), tint(brightLine, aqua, .65))
	d.fill(box{capBox.x + 10, capBox.y + capBox.h - 2, capBox.w - 20, 2}, aqua)

	modeTabs := [2]struct {
		b      box
		icon   string
		zh, en string
		active bool
	}{
		{timerModeCountdown, "bell", "倒计时", "Countdown", !t.stopwatchMode},
		{timerModeStopwatch, "recent", "秒表计次", "Stopwatch", t.stopwatchMode},
	}
	for _, mt := range modeTabs {
		b := mt.b
		b.x += offsetX
		if !mt.active && b.inside(a.hoverX, a.hoverY) {
			d.fill(b, tint(field, opticRim, .35))
		}
		col := muted
		w := 600
		if mt.active {
			col = dialWhite
			w = 750
		}
		d.icon(mt.icon, b.x+18, b.y+6, col)
		d.text(a.ui(mt.zh, mt.en), box{b.x + 38, b.y, b.w - 44, b.h}, 13, w, false, col, dtLeft)
	}

	if !t.stopwatchMode {
		// 2. Quick Preset Chips (30s / 5m / 15m / 25m)
		a.memos.ensureTimerPreset()
		d.text(a.ui("快捷预设  //  PRESETS", "QUICK PRESETS"), box{602 + offsetX, 165, 220, 16}, 10, 700, true, muted, dtLeft)
		for i, secs := range timerPresetsSec {
			pb := timerPresetBox(i)
			pb.x += offsetX
			isSel := t.presetSec == secs
			hov := !t.running && pb.inside(a.hoverX, a.hoverY)
			pFill, pStroke, pInk := sidebar, quietLine, muted
			if isSel {
				pFill, pStroke, pInk = tint(sidebar, amber, .16), amber, dialWhite
			} else if hov {
				pFill, pStroke, pInk = tint(sidebar, faceplate, .10), brightLine, ink
			}
			if t.running {
				pInk = dim
			}
			d.border(pb, pFill, pStroke)
			if isSel {
				d.fill(box{pb.x, pb.y, 3, pb.h}, amber)
			}
			d.text(formatDurationPreset(secs), pb, 13, 700, true, pInk, dtCenter)
		}

		// 3. Precision 1-Second Stepper Bar ([-1m] [-10] [-1] | MM:SS | [+1] [+10] [+1m])
		d.text(a.ui("精确微调  //  STEP 1 SEC", "FINE TUNE (1 SEC)"), box{602 + offsetX, 224, 240, 16}, 10, 700, true, muted, dtLeft)
		sBar := timerStepperBar
		sBar.x += offsetX
		d.border(sBar, field, line)
		adjLabels := [6]string{"-1m", "-10", "-1", "+1", "+10", "+1m"}
		for i, lbl := range adjLabels {
			ab := timerAdjustBox(i)
			ab.x += offsetX
			hov := !t.running && ab.inside(a.hoverX, a.hoverY)
			aFill, aStroke, aInk := sidebar, quietLine, ink
			if t.running {
				aInk = dim
			} else if hov {
				aFill, aStroke, aInk = tint(sidebar, aqua, .22), aqua, dialWhite
			}
			d.border(ab, aFill, aStroke)
			d.text(lbl, ab, 10, 700, true, aInk, dtCenter)
		}
		d.text(formatTimerClock(t.remaining), box{714 + offsetX, sBar.y, 62, sBar.h}, 12, 700, true, amber, dtCenter)

		// 4. Active Session Telemetry Card
		info := box{602 + offsetX, 290, 286, 146}
		d.border(info, sidebar, line)
		d.fill(box{info.x, info.y, 3, info.h}, amber)

		totalDur := t.totalDuration
		pct := int(math.Round(clamp01(1.0-t.remaining.Seconds()/totalDur.Seconds()) * 100.0))
		if !t.running && t.remaining == totalDur {
			pct = 0
		}
		d.text(a.ui("专注遥测", "SESSION TELEMETRY"), box{info.x + 14, info.y + 10, 150, 18}, 11, 700, true, aqua, dtLeft)
		d.text(fmt.Sprintf(a.ui("今日完成 %d 次", "DONE %d"), t.completedCnt), box{info.x + 160, info.y + 10, 114, 18}, 11, 650, true, muted, dtRight)

		eta := now.Add(t.remaining).Format("15:04:05")
		d.text(a.ui("预计结束时刻", "FINISH AT"), box{info.x + 14, info.y + 38, 120, 16}, 11, 600, false, muted, dtLeft)
		d.displayText(eta, box{info.x + 14, info.y + 56, 146, 34}, 24, 700, dialWhite, dtLeft)

		d.text(a.ui("已完成进度", "PROGRESS"), box{info.x + 168, info.y + 38, 106, 16}, 11, 600, false, muted, dtRight)
		d.displayText(fmt.Sprintf("%d%%", pct), box{info.x + 168, info.y + 56, 106, 34}, 26, 700, amber, dtRight)

		barW := info.w - 28
		d.fill(box{info.x + 14, info.y + 100, barW, 5}, opticRim)
		d.fill(box{info.x + 14, info.y + 100, max(2, int(math.Round(float64(barW)*float64(pct)/100.0))), 5}, amber)
		alertDesc := a.ui("● 归零提醒：程序弹窗 + 音效", "● Alert: Floating Toast + Sound")
		if a.prefs.AlertChannel == alertChannelSystem {
			alertDesc = a.ui("● 归零提醒：Windows 系统通知", "● Alert: System Notification")
		}
		d.text(alertDesc, box{info.x + 14, info.y + 118, info.w - 28, 18}, 11, 550, false, aqua, dtLeft)
	} else {
		// Top Split Telemetry (Current Lap | Best Lap)
		curLapDur := t.elapsed
		if len(t.laps) > 0 {
			curLapDur = max(0, t.elapsed-t.laps[0])
		}
		var bestLap time.Duration
		for i := range t.laps {
			split := t.laps[i]
			if i+1 < len(t.laps) {
				split = t.laps[i] - t.laps[i+1]
			}
			if bestLap == 0 || split < bestLap {
				bestLap = split
			}
		}
		cBox := box{602 + offsetX, 170, 139, 56}
		bBox := box{749 + offsetX, 170, 139, 56}
		d.border(cBox, field, line)
		d.fill(box{cBox.x, cBox.y, cBox.w, 2}, aqua)
		d.text(a.ui("当前分段", "CUR SPLIT"), box{cBox.x + 10, cBox.y + 7, cBox.w - 20, 14}, 10, 650, true, muted, dtLeft)
		d.text(formatStopwatch(curLapDur), box{cBox.x + 10, cBox.y + 25, cBox.w - 20, 24}, 15, 700, true, dialWhite, dtLeft)

		d.border(bBox, field, line)
		d.fill(box{bBox.x, bBox.y, bBox.w, 2}, amber)
		d.text(a.ui("最快单圈", "BEST LAP"), box{bBox.x + 10, bBox.y + 7, bBox.w - 20, 14}, 10, 650, true, muted, dtLeft)
		bestStr := "--:--.--"
		if bestLap > 0 {
			bestStr = formatStopwatch(bestLap)
		}
		d.text(bestStr, box{bBox.x + 10, bBox.y + 25, bBox.w - 20, 24}, 15, 700, true, amber, dtLeft)

		// Lap List
		lapFrame := box{602 + offsetX, 236, 286, 198}
		d.border(lapFrame, sidebar, line)
		d.text(a.ui("计次记录（圈差 / 累计）", "LAPS (SPLIT / TOTAL)"), box{lapFrame.x + 12, lapFrame.y + 10, 260, 20}, 11, 700, true, aqua, dtLeft)
		if len(t.laps) == 0 {
			d.text(a.ui("运行秒表时按左侧推杆「计次」", "Press Lap pusher while running"),
				box{lapFrame.x + 12, lapFrame.y + 92, lapFrame.w - 24, 28}, 12, 500, false, muted, dtCenter)
		} else {
			for i, lap := range t.laps {
				if i >= 4 {
					break
				}
				split := lap
				if i+1 < len(t.laps) {
					split = lap - t.laps[i+1]
				}
				rowY := lapFrame.y + 38 + i*38
				d.text(fmt.Sprintf("L%02d", len(t.laps)-i), box{lapFrame.x + 12, rowY, 44, 24}, 12, 700, true, amber, dtLeft)
				d.text("+"+formatStopwatch(split), box{lapFrame.x + 60, rowY, 102, 24}, 12, 650, true, aqua, dtLeft)
				d.text(formatStopwatch(lap), box{lapFrame.x + 166, rowY, lapFrame.w - 178, 24}, 13, 700, true, dialWhite, dtRight)
				d.segment(lapFrame.x+12, rowY+29, lapFrame.x+lapFrame.w-12, rowY+29, quietLine)
			}
		}
	}
	d.segment(602, footerLineY, panelRightEdge, footerLineY, line)
	d.text(a.ui("表盘右侧双推杆控制启停 / 计次复位", "Side pushers control Start/Lap/Reset"),
		box{602, footerBtnY, 286, footerBtnH}, 12, 550, false, muted, dtLeft)
}

func (a *application) paintDailyView(now time.Time, offsetX int) {
	d := a.draw
	today := now.Format("2006-01-02")
	enabled := a.memos.isDailyEnabled(now)
	start := a.memos.dailyPage * memoPerPage
	if len(a.memos.habits) == 0 {
		emptyBox := box{496 + offsetX, 122, 392, 312}
		d.border(emptyBox, sidebar, line)
		d.text(a.ui("暂无日常提醒 · 点击表盘下方「+」新增", "No daily habits · Click + below dial to add"),
			emptyBox, 14, 600, false, muted, dtCenter)
	} else {
		for slot := 0; slot < memoPerPage; slot++ {
			idx := start + slot
			if idx >= len(a.memos.habits) {
				break
			}
			h := a.memos.habits[idx]
			done := h.LastDone == today
			b := memoCardBox(slot)
			b.x += offsetX
			active := idx == a.memos.dailySelected
			flash := a.memos.cardFlashStrength(memoTabDaily, idx, now, a.prefs.ReduceMotion)
			fill, stroke, barCol, titleInk, bodyInk := a.memoListCardStyle(b, active, done, flash)
			if !enabled {
				barCol = rgb(78, 88, 98)
				titleInk = muted
				bodyInk = dim
			} else if done && !active && flash <= 0.01 {
				barCol = aqua
			}

			d.border(b, fill, stroke)
			d.fill(box{b.x, b.y, 4, b.h}, barCol)
			title := a.uiHabitTitle(h.Title)
			if done {
				title = "✓ " + title
			}
			d.text(title, box{b.x + 14, b.y + 10, 198, 24}, 15, 700, false, titleInk, dtLeft)
			timeCol := ink
			if !enabled {
				timeCol = dim
			} else if done {
				timeCol = aqua
			} else if active {
				timeCol = amber
			}
			d.text(fmt.Sprintf("%02d:%02d", h.Hour, h.Minute), box{b.x + 14, b.y + 40, 42, 22}, 12, 700, true, timeCol, dtLeft)
			d.text(fmt.Sprintf("· [%s]  %dD", a.uiDailySlot(h.SlotZH), h.Streak), box{b.x + 56, b.y + 40, 156, 22}, 11, 600, false, bodyInk, dtLeft)

			d.segment(b.x+216, b.y+13, b.x+216, b.y+b.h-13, quietLine)
			if !enabled {
				d.text(a.ui("状态", "STATE"), box{b.x + 222, b.y + 10, 112, 16}, 10, 550, false, dim, dtRight)
				d.text(a.ui("已暂停", "PAUSED"), box{b.x + 222, b.y + 29, 112, 30}, 15, 700, false, muted, dtRight)
			} else if done {
				d.text(a.ui("剩余时间", "REMAINING"), box{b.x + 222, b.y + 10, 112, 16}, 10, 550, false, muted, dtRight)
				d.text(a.ui("已完成", "DONE"), box{b.x + 222, b.y + 29, 112, 30}, 16, 700, false, aqua, dtRight)
			} else {
				cdDigits := formatCountdownDigits(nextDailyDuration(h, now))
				d.text(a.ui("剩余时间", "REMAINING"), box{b.x + 222, b.y + 10, 112, 16}, 10, 550, false, muted, dtRight)
				d.displayText(cdDigits, box{b.x + 222, b.y + 27, 112, 34}, countdownFontSize(cdDigits), 700, dialWhite, dtRight)
			}

			// Square industrial edit-arrow button (no text)
			eBtn := dailyHabitEditBtn(slot)
			eBtn.x += offsetX
			a.drawSquareEditArrowBtn(eBtn, eBtn.inside(a.hoverX, a.hoverY))
		}
	}
	d.segment(496, footerLineY, panelRightEdge, footerLineY, line)
	d.text(a.ui("点击卡片打卡 · 右侧按钮编辑 · 下方 + 新增", "Click to check in · Arrow edits · + adds"), box{496, footerBtnY, 248, footerBtnH}, 11, 550, false, muted, dtLeft)
	pages := a.memos.pageCount()
	a.panelButton(previousKey, "left", "", a.memos.dailyPage > 0, false)
	d.text(fmt.Sprintf("%d / %d", a.memos.dailyPage+1, pages), box{788, footerBtnY, 64, footerBtnH}, 12, 650, true, ink, dtCenter)
	a.panelButton(nextKey, "right", "", a.memos.dailyPage+1 < pages, false)
}

func (a *application) memoMouseDown(x, y int) bool {
	if !a.memoMode {
		return false
	}
	// Countdown Timer dual-ring drag (inner r=76..107: Minutes, outer r=107..146: Seconds)
	if a.memos.subTab == memoTabTimer && !a.memos.timer.stopwatchMode && !a.memos.timer.running {
		dist := math.Hypot(float64(x-lensX), float64(y-lensY))
		if dist >= 76 && dist <= 146 {
			ring := 2
			if dist <= 107 {
				ring = 1
			}
			a.memos.draggingTimer = true
			a.memos.draggingTimerRing = ring
			a.memos.setTimerFromRingPoint(x, y, ring)
			a.redraw()
			return true
		}
		return false
	}
	// Daily Habit Editor draggable 24h dial & slot rail
	if a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen {
		dist := math.Hypot(float64(x-lensX), float64(y-lensY))
		if dist >= 68 && dist <= 146 {
			a.memos.draggingDial = true
			t := setTimeFromDialPoint(time.Now(), x, y)
			a.memos.habitDraft.hour = t.Hour()
			a.memos.habitDraft.minute = t.Minute()
			a.memos.setHabitDraftSlot(slotIndexForHour(t.Hour()), time.Now(), a.prefs.ReduceMotion)
			a.syncDailyTimeEdit(t.Hour(), t.Minute())
			a.redraw()
			return true
		}
		if memoComposeSliderBox.inside(x, y) {
			a.memos.draggingSlider = true
			a.updateDailySlotFromX(x)
			a.redraw()
			return true
		}
		return false
	}
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewDetail {
		_, cur := a.memos.currentItem()
		for slot := 0; slot < detailSlotCount; slot++ {
			if slot == detailSlotSnooze && cur != nil && cur.Done {
				continue
			}
			b := detailControlBox(slot)
			if b.w > 0 && b.inside(x, y) {
				a.memos.detailPressSlot = slot
				a.redraw()
				return true
			}
		}
		return false
	}
	if a.memos.subTab != memoTabEvents || a.memos.rightView != memoViewCompose || a.memos.catManageOpen || a.memos.calendarOpen {
		return false
	}
	dist := math.Hypot(float64(x-lensX), float64(y-lensY))
	if dist >= 68 && dist <= 146 {
		a.memos.draggingDial = true
		a.memos.draft.dueAt = setTimeFromDialPoint(a.memos.draft.dueAt, x, y)
		a.syncMemoTimeEdit(a.memos.draft.dueAt)
		a.redraw()
		return true
	}
	if memoComposeSliderBox.inside(x, y) {
		_, _, paged := a.memos.railWindow()
		if paged && (memoComposeCatPrevBtn.inside(x, y) || memoComposeCatNextBtn.inside(x, y)) {
			return false
		}
		a.memos.draggingSlider = true
		a.updateSliderFromX(x)
		a.redraw()
		return true
	}
	if memoComposeUrgKnob.inside(x, y) {
		a.memos.draggingKnob = 1
		a.memos.dragKnobStartY = y
		a.memos.dragKnobStartVal = a.memos.draft.urgency
		a.memos.dragKnobMoved = false
		cx := float64(memoComposeUrgKnob.x + memoComposeUrgKnob.w/2)
		cy := float64(memoComposeUrgKnob.y + 68)
		if math.Hypot(float64(x)-cx, float64(y)-cy) >= 14.0 {
			prev := float64(a.memos.draft.urgency) / float64(max(1, len(memoUrgencyLevels)-1))
			idx := int(math.Round(rotaryArcValue(x, y, cx, cy, prev) * float64(len(memoUrgencyLevels)-1)))
			if idx != a.memos.draft.urgency {
				a.memos.setDraftUrgency(idx, time.Now(), a.prefs.ReduceMotion)
				a.memos.dragKnobMoved = true
			}
		}
		a.redraw()
		return true
	}
	if memoComposeLeadKnob.inside(x, y) {
		a.memos.draggingKnob = 2
		a.memos.dragKnobStartY = y
		a.memos.dragKnobStartVal = a.memos.draft.leadIdx
		a.memos.dragKnobMoved = false
		cx := float64(memoComposeLeadKnob.x + memoComposeLeadKnob.w/2)
		cy := float64(memoComposeLeadKnob.y + 68)
		if math.Hypot(float64(x)-cx, float64(y)-cy) >= 14.0 {
			prev := float64(a.memos.draft.leadIdx) / float64(max(1, len(memoLeadPresets)-1))
			idx := int(math.Round(rotaryArcValue(x, y, cx, cy, prev) * float64(len(memoLeadPresets)-1)))
			if idx != a.memos.draft.leadIdx {
				a.memos.setDraftLead(idx, time.Now(), a.prefs.ReduceMotion)
				a.memos.dragKnobMoved = true
			}
		}
		a.redraw()
		return true
	}
	return false
}

func (a *application) memoMouseMove(x, y int) {
	if !a.memoMode {
		return
	}
	if !keyHeld(vkLButton) {
		a.memos.draggingDial = false
		a.memos.draggingSlider = false
		a.memos.draggingTimer = false
		a.memos.draggingTimerRing = 0
		a.memos.draggingKnob = 0
		a.memos.detailPressSlot = -1
		return
	}
	now := time.Now()
	if a.memos.draggingTimer && a.memos.subTab == memoTabTimer && !a.memos.timer.stopwatchMode && !a.memos.timer.running {
		ring := a.memos.draggingTimerRing
		if ring == 0 {
			ring = 2
		}
		a.memos.setTimerFromRingPoint(x, y, ring)
		a.redraw()
		return
	}
	if a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen {
		if a.memos.draggingDial {
			t := setTimeFromDialPoint(now, x, y)
			a.memos.habitDraft.hour = t.Hour()
			a.memos.habitDraft.minute = t.Minute()
			a.memos.setHabitDraftSlot(slotIndexForHour(t.Hour()), now, a.prefs.ReduceMotion)
			a.syncDailyTimeEdit(t.Hour(), t.Minute())
			a.redraw()
		} else if a.memos.draggingSlider {
			a.updateDailySlotFromX(x)
			a.redraw()
		}
		return
	}
	if a.memos.rightView != memoViewCompose {
		return
	}
	if a.memos.draggingDial {
		a.memos.draft.dueAt = setTimeFromDialPoint(a.memos.draft.dueAt, x, y)
		a.syncMemoTimeEdit(a.memos.draft.dueAt)
		a.redraw()
	} else if a.memos.draggingSlider {
		a.updateSliderFromX(x)
		a.redraw()
	} else if a.memos.draggingKnob == 1 {
		cx := float64(memoComposeUrgKnob.x + memoComposeUrgKnob.w/2)
		cy := float64(memoComposeUrgKnob.y + 68)
		prev := float64(a.memos.draft.urgency) / float64(max(1, len(memoUrgencyLevels)-1))
		idx := int(math.Round(rotaryArcValue(x, y, cx, cy, prev) * float64(len(memoUrgencyLevels)-1)))
		if idx != a.memos.draft.urgency {
			a.memos.dragKnobMoved = true
			a.memos.setDraftUrgency(idx, now, a.prefs.ReduceMotion)
		}
		a.redraw()
	} else if a.memos.draggingKnob == 2 {
		cx := float64(memoComposeLeadKnob.x + memoComposeLeadKnob.w/2)
		cy := float64(memoComposeLeadKnob.y + 68)
		prev := float64(a.memos.draft.leadIdx) / float64(max(1, len(memoLeadPresets)-1))
		idx := int(math.Round(rotaryArcValue(x, y, cx, cy, prev) * float64(len(memoLeadPresets)-1)))
		if idx != a.memos.draft.leadIdx {
			a.memos.dragKnobMoved = true
			a.memos.setDraftLead(idx, now, a.prefs.ReduceMotion)
		}
		a.redraw()
	}
}

func (a *application) updateSliderFromX(x int) {
	start, visCount, paged := a.memos.railWindow()
	if visCount < 1 {
		return
	}
	leftPad, rightPad := 4, 4
	if paged {
		leftPad, rightPad = 28, 28
	}
	sb := memoComposeSliderBox
	segW := float64(sb.w-leftPad-rightPad) / float64(visCount)
	slot := clamp(int(math.Floor(float64(x-(sb.x+leftPad))/segW)), 0, visCount-1)
	a.memos.setDraftType(start+slot, time.Now(), a.prefs.ReduceMotion)
}

func (a *application) updateDailySlotFromX(x int) {
	sb := memoComposeSliderBox
	segW := float64(sb.w-8) / float64(len(dailySlotLabels))
	idx := int(math.Floor(float64(x-(sb.x+4)) / segW))
	a.memos.setHabitDraftSlot(idx, time.Now(), a.prefs.ReduceMotion)
}

func (a *application) memoWheel(x, y, amount int) {
	now := time.Now()
	step := 1
	if amount < 0 {
		step = -1
	}
	minStep := step
	if keyboardActive(vkShift) {
		minStep = step * 5
	}
	if a.memos.subTab == memoTabTimer && !a.memos.timer.stopwatchMode && !a.memos.timer.running {
		if math.Hypot(float64(x-lensX), float64(y-lensY)) <= 148 || timerStepperBar.inside(x, y) {
			secStep := step
			if keyboardActive(vkControl) {
				secStep = step * 60
			} else if keyboardActive(vkShift) {
				secStep = step * 10
			}
			a.memos.adjustTimerSeconds(secStep)
			a.redraw()
			return
		}
		return
	}
	if a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen {
		if math.Hypot(float64(x-lensX), float64(y-lensY)) <= 148 || memoComposeTimeFrame.inside(x, y) {
			totalMin := ((a.memos.habitDraft.hour*60+a.memos.habitDraft.minute+minStep)%1440 + 1440) % 1440
			a.memos.habitDraft.hour = totalMin / 60
			a.memos.habitDraft.minute = totalMin % 60
			a.memos.setHabitDraftSlot(slotIndexForHour(a.memos.habitDraft.hour), now, a.prefs.ReduceMotion)
			a.syncDailyTimeEdit(a.memos.habitDraft.hour, a.memos.habitDraft.minute)
			a.redraw()
			return
		}
		if memoComposeSliderBox.inside(x, y) {
			a.memos.setHabitDraftSlot(a.memos.habitDraft.slotIdx-step, now, a.prefs.ReduceMotion)
			a.redraw()
			return
		}
		return
	}
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose {
		if math.Hypot(float64(x-lensX), float64(y-lensY)) <= 148 || memoComposeTimeFrame.inside(x, y) {
			a.memos.draft.dueAt = a.memos.draft.dueAt.Add(time.Duration(minStep) * time.Minute)
			a.syncMemoTimeEdit(a.memos.draft.dueAt)
			a.redraw()
			return
		}
		if memoComposeSliderBox.inside(x, y) {
			a.memos.setDraftType(a.memos.draft.typeIdx-step, now, a.prefs.ReduceMotion)
			a.redraw()
			return
		}
		if memoComposeUrgKnob.inside(x, y) {
			a.memos.setDraftUrgency(a.memos.draft.urgency+step, now, a.prefs.ReduceMotion)
			a.redraw()
			return
		}
		if memoComposeLeadKnob.inside(x, y) {
			a.memos.setDraftLead(a.memos.draft.leadIdx+step, now, a.prefs.ReduceMotion)
			a.redraw()
			return
		}
		return
	}
	switch a.memos.subTab {
	case memoTabWorld:
		if a.memos.worldAddOpen {
			if amount > 0 && a.memos.worldAddPage > 0 {
				a.memos.worldAddPage--
				a.memos.triggerListPage(-1, now, a.prefs.ReduceMotion)
				a.redraw()
			} else if amount < 0 && a.memos.worldAddPage+1 < a.memos.pageCount() {
				a.memos.worldAddPage++
				a.memos.triggerListPage(1, now, a.prefs.ReduceMotion)
				a.redraw()
			}
			return
		}
		if amount > 0 && a.memos.cityPage > 0 {
			a.memos.cityPage--
			a.memos.triggerListPage(-1, now, a.prefs.ReduceMotion)
			a.redraw()
		} else if amount < 0 && a.memos.cityPage+1 < a.memos.pageCount() {
			a.memos.cityPage++
			a.memos.triggerListPage(1, now, a.prefs.ReduceMotion)
			a.redraw()
		}
	case memoTabDaily:
		if amount > 0 && a.memos.dailyPage > 0 {
			a.memos.dailyPage--
			a.memos.triggerListPage(-1, now, a.prefs.ReduceMotion)
			a.redraw()
		} else if amount < 0 && a.memos.dailyPage+1 < a.memos.pageCount() {
			a.memos.dailyPage++
			a.memos.triggerListPage(1, now, a.prefs.ReduceMotion)
			a.redraw()
		}
	default:
		if a.memos.rightView != memoViewList {
			return
		}
		if amount > 0 && a.memos.page > 0 {
			a.memos.page--
			a.memos.selected = a.memos.page * memoPerPage
			a.memos.triggerListPage(-1, now, a.prefs.ReduceMotion)
			a.redraw()
		} else if amount < 0 && a.memos.page+1 < a.memos.pageCount() {
			a.memos.page++
			a.memos.selected = a.memos.page * memoPerPage
			a.memos.triggerListPage(1, now, a.prefs.ReduceMotion)
			a.redraw()
		}
	}
}

func (a *application) memoClick(x, y int) {
	now := time.Now()
	if a.memos.draggingDial || a.memos.draggingSlider || a.memos.draggingTimer {
		a.memos.draggingDial = false
		a.memos.draggingSlider = false
		a.memos.draggingTimer = false
		a.memos.draggingTimerRing = 0
		return
	}
	if a.memos.draggingKnob != 0 {
		knob := a.memos.draggingKnob
		moved := a.memos.dragKnobMoved
		a.memos.draggingKnob = 0
		a.memos.dragKnobMoved = false
		if !moved {
			if knob == 1 {
				a.memos.setDraftUrgency((a.memos.draft.urgency+1)%len(memoUrgencyLevels), now, a.prefs.ReduceMotion)
			} else if knob == 2 {
				a.memos.setDraftLead((a.memos.draft.leadIdx+1)%len(memoLeadPresets), now, a.prefs.ReduceMotion)
			}
			a.redraw()
		}
		return
	}
	hit := func(b box) bool { return b.inside(x, y) }

	// Left 4 module cards
	for i := range memoLeftTabs {
		if categoryItem(i, 0).onKey(x, y) {
			if a.workBusy() {
				a.blockedWork()
				return
			}
			if a.memos.subTab != i || a.memos.rightView != memoViewList || a.memos.worldAddOpen || a.memos.dailyEditOpen {
				a.memos.subTab = i
				a.memos.worldAddOpen = false
				a.memos.dailyEditOpen = false
				a.memos.editingHabitID = ""
				a.memos.setRightView(memoViewList, now, a.prefs.ReduceMotion)
				a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
				a.showFields()
				a.pickerMotion.selectCategory(now, i)
				a.redraw()
			}
			return
		}
	}

	// Circular "+" button below dial (Events -> Compose, World -> Add City, Daily -> Add Daily Habit)
	if a.memos.subTab != memoTabTimer {
		cx, cy := float64(lensX), float64(memoDialAddBtn.y+memoDialAddBtn.h/2)
		if math.Hypot(float64(x)-cx, float64(y)-cy) <= float64(memoDialAddBtn.w)/2.0+2 {
			switch a.memos.subTab {
			case memoTabWorld:
				a.memos.setWorldAddOpen(!a.memos.worldAddOpen, now, a.prefs.ReduceMotion)
				a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
				a.redraw()
			case memoTabDaily:
				if a.memos.dailyEditOpen {
					a.closeMemoSubView()
				} else {
					a.openDailyHabitEditor(nil)
				}
			default:
				if a.memos.rightView == memoViewCompose {
					a.closeMemoSubView()
				} else {
					a.openMemoComposer()
				}
			}
			return
		}
	} else {
		// Right-side Chronograph Mechanical Pushers (animated Start/Pause & flyback Reset/Lap)
		if timerStartPusher().onKey(x, y) {
			a.desk.timerAction(&a.memos, "timer", now, a.prefs.ReduceMotion)
			a.redraw()
			return
		}
		if timerResetPusher().onKey(x, y) {
			a.desk.timerAction(&a.memos, "reset", now, a.prefs.ReduceMotion)
			a.redraw()
			return
		}
	}

	// Dropdown filter handling (Events)
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewList && a.memos.filterDropdownOpen {
		for i := range memoFilterLabels {
			if hit(memoFilterOptionBox(i)) {
				a.memos.filterIdx = i
				a.memos.filterDropdownOpen = false
				a.memos.selected = 0
				a.memos.filter()
				a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
				a.redraw()
				return
			}
		}
		a.memos.filterDropdownOpen = false
		a.redraw()
		return
	}
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewList && hit(memoFilterBtn) {
		a.memos.filterDropdownOpen = !a.memos.filterDropdownOpen
		a.redraw()
		return
	}

	// Today's Daily Reminder Power Toggle
	if a.memos.subTab == memoTabDaily && !a.memos.dailyEditOpen && hit(memoDailyToggleBtn) {
		on := a.memos.toggleDailyEnabled(now, a.prefs.ReduceMotion)
		a.memos.save()
		if on {
			a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
			a.status = a.ui("已开启今日日常提醒 · 全息表盘已唤醒", "Today's daily reminders ON")
		} else {
			a.status = a.ui("已关闭今日日常提醒 · 明日将自动恢复", "Today's daily reminders OFF")
		}
		a.redraw()
		return
	}

	switch a.memos.subTab {
	case memoTabWorld:
		a.memos.ensureCitiesValid()
		if a.memos.worldAddOpen {
			if hit(memoDetailBackKey) {
				a.memos.setWorldAddOpen(false, now, a.prefs.ReduceMotion)
				a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
				a.redraw()
				return
			}
			avail := a.memos.availableCitiesToAdd()
			start := a.memos.worldAddPage * memoPerPage
			for slot := 0; slot < memoPerPage; slot++ {
				idx := start + slot
				if idx < len(avail) && hit(worldAddCardBox(slot)) {
					c := avail[idx]
					if a.memos.addWorldCity(c.ID) {
						a.memos.save()
						a.memos.setWorldAddOpen(false, now, a.prefs.ReduceMotion)
						a.memos.triggerCardFlash(memoTabWorld, a.memos.citySelected, now)
						a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
						a.status = fmt.Sprintf(a.ui("已添加城市「%s」", "Added city %s"), a.ui(c.NameZH, c.NameEN))
						a.redraw()
					}
					return
				}
			}
			if hit(previousKey) && a.memos.worldAddPage > 0 {
				a.memos.worldAddPage--
				a.memos.triggerListPage(-1, now, a.prefs.ReduceMotion)
				a.redraw()
			} else if hit(nextKey) && a.memos.worldAddPage+1 < a.memos.pageCount() {
				a.memos.worldAddPage++
				a.memos.triggerListPage(1, now, a.prefs.ReduceMotion)
				a.redraw()
			}
			return
		}
		start := a.memos.cityPage * memoPerPage
		for slot := 0; slot < memoPerPage; slot++ {
			idx := start + slot
			if idx >= len(a.memos.cities) {
				break
			}
			if len(a.memos.cities) > 1 && hit(worldCityDeleteBtn(slot)) {
				name := a.ui(a.memos.cities[idx].NameZH, a.memos.cities[idx].NameEN)
				if a.memos.removeWorldCity(idx) {
					a.memos.save()
					a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
					a.status = fmt.Sprintf(a.ui("已移除城市「%s」", "Removed city %s"), name)
					a.refreshDesk(now, true)
					a.redraw()
				}
				return
			}
			if hit(worldCityPrimaryBtn(slot)) {
				if a.memos.setPrimaryCity(idx) {
					a.memos.save()
					a.memos.triggerCardFlash(memoTabWorld, idx, now)
					a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
					name := a.ui(a.memos.cities[idx].NameZH, a.memos.cities[idx].NameEN)
					a.status = fmt.Sprintf(a.ui("主时钟已切换为「%s」", "Main clock set to %s"), name)
					a.refreshDesk(now, true)
					a.redraw()
				}
				return
			}
			if hit(memoCardBox(slot)) {
				a.memos.citySelected = idx
				a.memos.triggerCardFlash(memoTabWorld, idx, now)
				a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
				a.redraw()
				return
			}
		}
		if hit(previousKey) && a.memos.cityPage > 0 {
			a.memos.cityPage--
			a.memos.triggerListPage(-1, now, a.prefs.ReduceMotion)
			a.redraw()
		} else if hit(nextKey) && a.memos.cityPage+1 < a.memos.pageCount() {
			a.memos.cityPage++
			a.memos.triggerListPage(1, now, a.prefs.ReduceMotion)
			a.redraw()
		}
	case memoTabTimer:
		t := &a.memos.timer
		if hit(timerModeCountdown) && t.stopwatchMode {
			a.memos.setTimerMode(false, now, a.prefs.ReduceMotion)
			a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
			a.redraw()
			return
		}
		if hit(timerModeStopwatch) && !t.stopwatchMode {
			a.memos.setTimerMode(true, now, a.prefs.ReduceMotion)
			a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
			a.redraw()
			return
		}
		if !t.stopwatchMode && !t.running {
			for i, secs := range timerPresetsSec {
				if hit(timerPresetBox(i)) {
					a.memos.setTimerDurationSeconds(secs)
					a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
					a.redraw()
					return
				}
			}
			deltas := [6]int{-60, -10, -1, 1, 10, 60}
			for i, dSec := range deltas {
				if hit(timerAdjustBox(i)) {
					a.memos.adjustTimerSeconds(dSec)
					a.redraw()
					return
				}
			}
		}
	case memoTabDaily:
		if a.memos.dailyEditOpen {
			for i := 0; i < 4; i++ {
				if hit(memoComposeQuickPill(i)) {
					switch i {
					case 0:
						tm := ((a.memos.habitDraft.hour*60+a.memos.habitDraft.minute-1)%1440 + 1440) % 1440
						a.memos.habitDraft.hour, a.memos.habitDraft.minute = tm/60, tm%60
					case 1:
						tm := (a.memos.habitDraft.hour*60 + a.memos.habitDraft.minute + 1) % 1440
						a.memos.habitDraft.hour, a.memos.habitDraft.minute = tm/60, tm%60
					case 2:
						a.memos.habitDraft.hour, a.memos.habitDraft.minute = 9, 0
					case 3:
						a.memos.habitDraft.hour, a.memos.habitDraft.minute = 21, 0
					}
					a.memos.setHabitDraftSlot(slotIndexForHour(a.memos.habitDraft.hour), now, a.prefs.ReduceMotion)
					a.syncDailyTimeEdit(a.memos.habitDraft.hour, a.memos.habitDraft.minute)
					a.redraw()
					return
				}
			}
			if a.memos.editingHabitID != "" {
				switch {
				case hit(dailyEditCancelKey):
					a.closeMemoSubView()
					return
				case hit(dailyEditDelKey):
					if a.memos.deleteEditingHabit(now, a.prefs.ReduceMotion) {
						a.memos.save()
						a.syncEdit("")
						a.query = ""
						a.updateSearchCue()
						a.showFields()
						a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
						a.status = a.ui("已删除该日常提醒", "Deleted daily habit")
						a.redraw()
					}
					return
				case hit(dailyEditConfirmKey):
					a.confirmMemoComposer()
					return
				}
			} else {
				switch {
				case hit(memoComposeCancelKey):
					a.closeMemoSubView()
					return
				case hit(memoComposeConfirmKey):
					a.confirmMemoComposer()
					return
				}
			}
			switch {
			case hit(memoComposeTimeFrame):
				call(setFocus, a.memoTimeEdit)
			case hit(memoComposeTitleFrame):
				call(setFocus, a.edit)
			case hit(memoComposeSliderBox):
				a.updateDailySlotFromX(x)
				a.redraw()
			}
			return
		}
		start := a.memos.dailyPage * memoPerPage
		for slot := 0; slot < memoPerPage; slot++ {
			idx := start + slot
			if idx >= len(a.memos.habits) {
				break
			}
			// Check inline Edit button first
			if hit(dailyHabitEditBtn(slot)) {
				a.memos.dailySelected = idx
				a.openDailyHabitEditor(&a.memos.habits[idx])
				return
			}
			if hit(memoCardBox(slot)) {
				a.memos.dailySelected = idx
				a.memos.triggerCardFlash(memoTabDaily, idx, now)
				done, allDone, ok := a.memos.toggleDailyHabit(idx, now, a.prefs.ReduceMotion)
				if ok {
					a.memos.save()
					if allDone {
						a.status = a.ui("今日所有日常打卡已完成", "All daily habits complete")
						a.react(companionMemoDone, now)
					} else if done {
						a.status = a.ui("打卡成功！连续记录 +1", "Checked in! Streak +1")
						a.react(companionInserted, now)
					}
				}
				a.redraw()
				return
			}
		}
		if hit(previousKey) && a.memos.dailyPage > 0 {
			a.memos.dailyPage--
			a.memos.triggerListPage(-1, now, a.prefs.ReduceMotion)
			a.redraw()
		} else if hit(nextKey) && a.memos.dailyPage+1 < a.memos.pageCount() {
			a.memos.dailyPage++
			a.memos.triggerListPage(1, now, a.prefs.ReduceMotion)
			a.redraw()
		}
	default:
		switch a.memos.rightView {
		case memoViewDetail:
			_, curDet := a.memos.currentItem()
			curID := ""
			if curDet != nil {
				curID = curDet.ID
			}
			switch {
			case hit(memoDetailBackKey):
				a.closeMemoSubView()
			case hit(memoDetailEditKey), hit(memoDetailTitleKey):
				a.memos.triggerDetailPulse(detailSlotTitle, now, a.prefs.ReduceMotion)
				a.openMemoEventEditor(false)
			case hit(memoDetailTimeKey):
				a.memos.triggerDetailPulse(detailSlotTime, now, a.prefs.ReduceMotion)
				a.openMemoEventEditor(true)
			case hit(memoDetailTypeKey):
				if evType, ok := a.memos.cycleSelectedType(); ok {
					a.memos.save()
					a.memos.triggerDetailPulse(detailSlotType, now, a.prefs.ReduceMotion)
					a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
					a.status = fmt.Sprintf(a.ui("事件分类已切换为 [%s]", "Category set to [%s]"), a.uiCategory(evType))
					a.redraw()
				}
			case hit(memoDetailUrgKey):
				if curDet != nil {
					a.syncDetailColors(curDet, now)
				}
				if urg, ok := a.memos.cycleSelectedUrgency(); ok {
					a.memos.save()
					a.memos.filterKeepID(curID)
					if _, updated := a.memos.currentItem(); updated != nil {
						a.syncDetailColors(updated, now)
					}
					a.memos.triggerDetailPulse(detailSlotUrg, now, a.prefs.ReduceMotion)
					a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
					lv := memoUrgencyLevels[clamp(urg, 0, 3)]
					a.status = fmt.Sprintf(a.ui("紧急程度已调整为 %s · %s", "Priority set to %s · %s"), lv.code, a.ui(lv.zh, lv.en))
					a.redraw()
				}
			case hit(memoDetailLeadKey):
				if mins, ok := a.memos.cycleSelectedLead(); ok {
					a.memos.save()
					a.memos.triggerDetailPulse(detailSlotLead, now, a.prefs.ReduceMotion)
					a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
					if mins == 0 {
						a.status = a.ui("提醒策略已设为：准时提醒", "Reminder set to: On time")
					} else {
						a.status = fmt.Sprintf(a.ui("提醒策略已设为：提前 %d 分钟", "Reminder set to: %dm before"), mins)
					}
					a.redraw()
				}
			case hit(memoDetailDoneKey):
				a.toggleMemoDone()
			case hit(memoDetailSnoozeKey):
				if curDet != nil {
					a.syncDetailColors(curDet, now)
				}
				if a.memos.snoozeSelected(15*time.Minute, now) {
					a.memos.save()
					kept := a.memos.filterKeepID(curID)
					if kept {
						if _, updated := a.memos.currentItem(); updated != nil {
							a.syncDetailColors(updated, now)
						}
						a.memos.triggerDetailPulse(detailSlotSnooze, now, a.prefs.ReduceMotion)
						a.memos.triggerDetailPulse(detailSlotTime, now, a.prefs.ReduceMotion)
						a.memos.triggerDetailPulse(detailSlotProg, now, a.prefs.ReduceMotion)
						a.memos.triggerDetailFloat("+15分", "+15m", now, a.prefs.ReduceMotion)
					} else {
						a.memos.setRightView(memoViewList, now, a.prefs.ReduceMotion)
					}
					a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
					a.status = a.ui("已延期 15 分钟", "Snoozed by 15 minutes")
					a.redraw()
				}
			case hit(memoDetailDelKey):
				if a.memos.deleteSelected() {
					a.memos.save()
					a.memos.filter()
					a.status = a.ui("已删除选中事件", "Deleted selected event")
					a.closeMemoSubView()
				}
			}
		case memoViewCompose:
			// 1) Category Manager sub-panel
			if a.memos.catManageOpen {
				switch {
				case hit(memoCatDoneBtn), hit(memoComposeCancelKey):
					a.closeCategoryManager()
				case hit(memoCatSubmitBtn), hit(memoComposeConfirmKey):
					a.submitCategoryInput()
				case hit(memoCatInputFrame):
					call(setFocus, a.edit)
				case hit(memoCatPrevBtn) && a.memos.catManagePage > 0:
					a.memos.catManagePage--
					a.redraw()
				case hit(memoCatNextBtn):
					maxP := max(0, (len(a.memos.eventCategories())-1)/memoCatManagePerPage)
					if a.memos.catManagePage < maxP {
						a.memos.catManagePage++
						a.redraw()
					}
				default:
					start := a.memos.catManagePage * memoCatManagePerPage
					cats := a.memos.eventCategories()
					for slot := 0; slot < memoCatManagePerPage; slot++ {
						idx := start + slot
						if idx >= len(cats) {
							break
						}
						if hit(memoCatRenameBtn(slot)) {
							a.memos.catEditIdx = idx
							a.syncEdit(cats[idx])
							a.query = cats[idx]
							call(setFocus, a.edit)
							a.redraw()
							return
						}
						if len(cats) > 1 && hit(memoCatDeleteBtn(slot)) {
							if removed, ok := a.memos.removeEventCategory(idx); ok {
								a.memos.save()
								a.status = fmt.Sprintf(a.ui("已删除分类「%s」", "Removed category %s"), a.uiCategory(removed))
								a.syncEdit("")
								a.query = ""
								a.redraw()
							}
							return
						}
					}
				}
				return
			}
			// 2) Calendar Dropdown overlay
			if a.memos.calendarOpen {
				switch {
				case hit(memoCalPrevBtn):
					a.memos.shiftCalendarMonth(-1)
					a.redraw()
				case hit(memoCalNextBtn):
					a.memos.shiftCalendarMonth(1)
					a.redraw()
				case hit(memoCalTodayBtn):
					a.memos.setDraftDateKeepTime(now)
					a.syncMemoTimeEdit(a.memos.draft.dueAt)
					a.memos.calendarOpen = false
					a.positionSearchEdit()
					a.showFields()
					a.redraw()
				case hit(memoCalTomorrowBtn):
					a.memos.setDraftDateKeepTime(now.AddDate(0, 0, 1))
					a.syncMemoTimeEdit(a.memos.draft.dueAt)
					a.memos.calendarOpen = false
					a.positionSearchEdit()
					a.showFields()
					a.redraw()
				case hit(memoCalCloseBtn), hit(memoComposeCalBtn):
					a.memos.calendarOpen = false
					a.positionSearchEdit()
					a.showFields()
					a.redraw()
				case hit(memoCalDropBox):
					grid := calendarMonthDays(a.memos.calendarYear, a.memos.calendarMonth, a.memos.draft.dueAt.Location())
					for r := 0; r < 6; r++ {
						for c := 0; c < 7; c++ {
							if hit(memoCalCellBox(r, c)) {
								a.memos.setDraftDateKeepTime(grid[r*7+c])
								a.syncMemoTimeEdit(a.memos.draft.dueAt)
								a.memos.calendarOpen = false
								a.positionSearchEdit()
								a.showFields()
								a.redraw()
								return
							}
						}
					}
				default:
					// Click outside dismisses calendar cleanly
					a.memos.calendarOpen = false
					a.positionSearchEdit()
					a.showFields()
					a.redraw()
				}
				return
			}
			// 3) Standard Composer interactions
			if hit(memoComposeCalBtn) {
				a.memos.calendarOpen = true
				a.memos.calendarYear = a.memos.draft.dueAt.Year()
				a.memos.calendarMonth = a.memos.draft.dueAt.Month()
				a.showFields()
				a.redraw()
				return
			}
			if hit(memoComposeCatManageBtn) {
				a.openCategoryManager()
				return
			}
			start, visCount, paged := a.memos.railWindow()
			if paged && hit(memoComposeCatPrevBtn) && a.memos.catPage > 0 {
				a.memos.catPage--
				a.redraw()
				return
			}
			if paged && hit(memoComposeCatNextBtn) && start+visCount < len(a.memos.eventCategories()) {
				a.memos.catPage++
				a.redraw()
				return
			}
			switch {
			case hit(memoComposeCancelKey):
				a.closeMemoSubView()
			case hit(memoComposeConfirmKey):
				a.confirmMemoComposer()
			case hit(memoComposeTimeFrame):
				call(setFocus, a.memoTimeEdit)
			case hit(memoComposeTitleFrame):
				call(setFocus, a.edit)
			case hit(memoComposeSliderBox):
				a.updateSliderFromX(x)
				a.redraw()
			case hit(memoComposeUrgKnob):
				a.memos.setDraftUrgency((a.memos.draft.urgency+1)%len(memoUrgencyLevels), now, a.prefs.ReduceMotion)
				a.redraw()
			case hit(memoComposeLeadKnob):
				a.memos.setDraftLead((a.memos.draft.leadIdx+1)%len(memoLeadPresets), now, a.prefs.ReduceMotion)
				a.redraw()
			}
		default:
			start := a.memos.page * memoPerPage
			for slot := 0; slot < memoPerPage; slot++ {
				pos := start + slot
				if pos >= len(a.memos.filtered) {
					break
				}
				// Requirement 4: Explicit Detail button enters detail view
				if hit(memoEventDetailBtn(slot)) {
					a.memos.selected = pos
					a.memos.triggerCardFlash(memoTabEvents, pos, now)
					a.memos.setRightView(memoViewDetail, now, a.prefs.ReduceMotion)
					a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
					a.redraw()
					return
				}
				// Clicking card body ONLY selects & syncs central dial (no jump into detail)
				if hit(memoCardBox(slot)) {
					a.memos.selected = pos
					a.memos.triggerCardFlash(memoTabEvents, pos, now)
					a.pickerMotion.triggerDialSwitch(now, a.prefs.ReduceMotion)
					a.redraw()
					return
				}
			}
			if hit(previousKey) && a.memos.page > 0 {
				a.memos.page--
				a.memos.selected = a.memos.page * memoPerPage
				a.memos.triggerListPage(-1, now, a.prefs.ReduceMotion)
				a.redraw()
			} else if hit(nextKey) && a.memos.page+1 < a.memos.pageCount() {
				a.memos.page++
				a.memos.selected = a.memos.page * memoPerPage
				a.memos.triggerListPage(1, now, a.prefs.ReduceMotion)
				a.redraw()
			}
		}
	}
}

func (a *application) isMemoTarget(x, y int) bool {
	for i := range memoLeftTabs {
		if categoryItem(i, 0).onKey(x, y) {
			return true
		}
	}
	if a.memos.subTab != memoTabTimer && memoDialAddBtn.inside(x, y) {
		return true
	}
	if a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen {
		dist := math.Hypot(float64(x-lensX), float64(y-lensY))
		if dist >= 68 && dist <= 146 {
			return true
		}
		for i := 0; i < 4; i++ {
			if memoComposeQuickPill(i).inside(x, y) {
				return true
			}
		}
		for _, b := range []box{memoComposeTimeFrame, memoComposeTitleFrame, memoComposeSliderBox, memoComposeCancelKey, memoComposeConfirmKey, dailyEditCancelKey, dailyEditDelKey, dailyEditConfirmKey} {
			if b.inside(x, y) {
				return true
			}
		}
		return false
	}
	if a.memos.subTab == memoTabDaily && memoDailyToggleBtn.inside(x, y) {
		return true
	}
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose {
		if a.memos.catManageOpen {
			for _, b := range []box{memoCatDoneBtn, memoCatInputFrame, memoCatSubmitBtn, memoCatPrevBtn, memoCatNextBtn, memoComposeCancelKey, memoComposeConfirmKey} {
				if b.inside(x, y) {
					return true
				}
			}
			for slot := 0; slot < memoCatManagePerPage; slot++ {
				if memoCatRenameBtn(slot).inside(x, y) || memoCatDeleteBtn(slot).inside(x, y) {
					return true
				}
			}
			return false
		}
		if a.memos.calendarOpen {
			return memoCalDropBox.inside(x, y) || memoComposeCalBtn.inside(x, y)
		}
		dist := math.Hypot(float64(x-lensX), float64(y-lensY))
		if dist >= 68 && dist <= 146 {
			return true
		}
		for _, b := range []box{memoComposeTimeFrame, memoComposeCalBtn, memoComposeTitleFrame, memoComposeCatManageBtn, memoComposeSliderBox, memoComposeUrgKnob, memoComposeLeadKnob, memoComposeCancelKey, memoComposeConfirmKey} {
			if b.inside(x, y) {
				return true
			}
		}
		return false
	}
	if a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewDetail {
		for _, b := range []box{memoDetailBackKey, memoDetailEditKey, memoDetailTypeKey, memoDetailUrgKey, memoDetailTitleKey, memoDetailTimeKey, memoDetailLeadKey, memoDetailDoneKey, memoDetailSnoozeKey, memoDetailDelKey} {
			if b.inside(x, y) {
				return true
			}
		}
		return false
	}
	if a.memos.subTab == memoTabWorld && a.memos.worldAddOpen {
		if memoDetailBackKey.inside(x, y) {
			return true
		}
		for slot := 0; slot < memoPerPage; slot++ {
			if worldAddCardBox(slot).inside(x, y) {
				return true
			}
		}
		return previousKey.inside(x, y) || nextKey.inside(x, y)
	}
	if a.memos.subTab == memoTabEvents && memoFilterBtn.inside(x, y) {
		return true
	}
	if a.memos.subTab == memoTabEvents && a.memos.filterDropdownOpen {
		for i := range memoFilterLabels {
			if memoFilterOptionBox(i).inside(x, y) {
				return true
			}
		}
	}
	if a.memos.subTab == memoTabTimer {
		if timerStartPusher().onKey(x, y) || timerResetPusher().onKey(x, y) {
			return true
		}
		if !a.memos.timer.stopwatchMode && !a.memos.timer.running {
			dist := math.Hypot(float64(x-lensX), float64(y-lensY))
			if dist >= 76 && dist <= 146 {
				return true
			}
		}
		if timerModeCountdown.inside(x, y) || timerModeStopwatch.inside(x, y) {
			return true
		}
		for i := 0; i < 4; i++ {
			if timerPresetBox(i).inside(x, y) {
				return true
			}
		}
		for i := 0; i < 6; i++ {
			if timerAdjustBox(i).inside(x, y) {
				return true
			}
		}
		return false
	}
	for slot := 0; slot < memoPerPage; slot++ {
		if memoCardBox(slot).inside(x, y) {
			return true
		}
	}
	return previousKey.inside(x, y) || nextKey.inside(x, y)
}
