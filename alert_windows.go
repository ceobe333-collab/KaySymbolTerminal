package main

import (
	"encoding/binary"
	"math"
	"time"
	"unsafe"
)

const (
	alertClass  = "KaySymbolTerminal.Alert"
	alertWidth  = 364
	alertHeight = 112
)

const (
	alertKindMemoDue = iota
	alertKindMemoSoon
	alertKindTimerDone
	alertKindDailyDue
)

type alertNotice struct {
	kind     int
	title    string
	subtitle string
	badge    string
	eventID  string
	habitID  string
	shownAt  time.Time
	duration time.Duration
}

type alertToastState struct {
	window     uintptr
	buffer     *dib
	visible    bool
	hovering   bool
	hoverX     int
	hoverY     int
	scale      float64
	workRight  int
	workBottom int
	lastX      int
	lastY      int
	lastAlpha  uint8
	dismissAt  time.Time
	closing    bool
	notice     alertNotice
}

var (
	alertCloseBtn  = box{alertWidth - 32, 8, 24, 24}
	alertAction1   = box{16, 72, 114, 28}
	alertAction2   = box{138, 72, 104, 28}
	alertOpenBtn   = box{alertWidth - 104, 72, 88, 28}
)

// Package-level immutable PCM WAV buffers so PlaySoundW(SND_ASYNC|SND_MEMORY)
// can safely read them from the OS audio thread without GC relocation.
var (
	alertWavUrgent = buildDaDaWav([]float64{980, 980, 1020, 1020, 1180}, 0.78, 92, 58)
	alertWavGentle = buildDaDaWav([]float64{780, 860, 940}, 0.56, 112, 62)
)

// buildDaDaWav synthesizes a crisp percussive "哒哒哒哒哒" 5-beat (or 3-beat)
// tactile woodblock/terminal cue as a 22.05 kHz 16-bit mono RIFF WAVE slice.
func buildDaDaWav(freqs []float64, gain float64, stepMs, durMs int) []byte {
	const sampleRate = 22050
	if len(freqs) == 0 {
		return nil
	}
	stepSamples := sampleRate * stepMs / 1000
	durSamples := sampleRate * durMs / 1000
	tailSamples := sampleRate * 80 / 1000
	totalSamples := (len(freqs)-1)*stepSamples + durSamples + tailSamples

	dataSize := totalSamples * 2
	wav := make([]byte, 44+dataSize)
	copy(wav[0:4], "RIFF")
	binary.LittleEndian.PutUint32(wav[4:8], uint32(36+dataSize))
	copy(wav[8:12], "WAVE")
	copy(wav[12:16], "fmt ")
	binary.LittleEndian.PutUint32(wav[16:20], 16)
	binary.LittleEndian.PutUint16(wav[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(wav[22:24], 1) // Mono
	binary.LittleEndian.PutUint32(wav[24:28], sampleRate)
	binary.LittleEndian.PutUint32(wav[28:32], sampleRate*2)
	binary.LittleEndian.PutUint16(wav[32:34], 2)
	binary.LittleEndian.PutUint16(wav[34:36], 16)
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[40:44], uint32(dataSize))

	// Deterministic pseudo-random seed for crisp percussive "d-" onset transient
	var rng uint32 = 0x9E3779B9
	for idx, freq := range freqs {
		start := idx * stepSamples
		accent := 1.0
		if idx == 0 || idx == len(freqs)-1 {
			accent = 1.08
		}
		for i := 0; i < durSamples; i++ {
			pos := start + i
			if pos >= totalSamples {
				break
			}
			t := float64(i) / sampleRate
			// Sharp 2ms attack + crisp 21ms exponential decay = snappy "哒"
			env := math.Exp(-t / 0.021)
			if t < 0.0022 {
				env *= t / 0.0022
			}
			// Slight downward pitch chirp at onset for woodblock articulation
			fInst := freq * (1.0 + 0.14*math.Exp(-t/0.006))
			w := 2.0 * math.Pi * fInst * t
			body := math.Sin(w) + 0.34*math.Sin(2.0*w) + 0.12*math.Sin(3.0*w)
			// Crisp short click transient (first 3.5ms)
			click := 0.0
			if t < 0.0035 {
				rng = rng*1664525 + 1013904223
				n := (float64(rng&0xFFFF)/32768.0 - 1.0)
				click = n * 0.42 * (1.0 - t/0.0035)
			}
			sample := (body*0.72 + click) * env * gain * accent
			off := 44 + pos*2
			prev := float64(int16(binary.LittleEndian.Uint16(wav[off:off+2]))) / 32767.0
			sum := prev + sample
			if sum > 0.96 {
				sum = 0.96
			} else if sum < -0.96 {
				sum = -0.96
			}
			binary.LittleEndian.PutUint16(wav[off:off+2], uint16(int16(sum*32767.0)))
		}
	}
	return wav
}

func playReminderChime(urgent bool) {
	// First try synthesized in-memory "哒哒哒哒哒" WAV (SND_ASYNC|SND_NODEFAULT|SND_MEMORY = 0x7)
	wav := alertWavGentle
	if urgent {
		wav = alertWavUrgent
	}
	if playSoundW.Find() == nil && len(wav) > 44 {
		if call(playSoundW, uintptr(unsafe.Pointer(&wav[0])), 0, 0x00000007) != 0 {
			return
		}
	}
	// Fallback to Windows system notification alias / MessageBeep
	const flags = 0x00010003 // SND_ASYNC | SND_NODEFAULT | SND_ALIAS
	alias := "SystemNotification"
	if urgent {
		alias = "SystemExclamation"
	}
	if playSoundW.Find() == nil {
		if call(playSoundW, uintptr(unsafe.Pointer(textPointer(alias))), 0, flags) != 0 {
			return
		}
	}
	beepType := uintptr(0x00000040)
	if urgent {
		beepType = 0x00000030
	}
	call(messageBeep, beepType)
}

func (a *application) sendSystemTrayNotification(title, body string, urgent bool) {
	if a.buddy == 0 || a.tray.Window == 0 {
		return
	}
	note := a.tray
	// NIF_MESSAGE(1) | NIF_ICON(2) | NIF_TIP(4) | NIF_INFO(16) = 0x17
	note.Flags = 0x17
	note.InfoFlags = 0x01 // NIIF_INFO
	if urgent {
		note.InfoFlags = 0x02 // NIIF_WARNING
	}
	clear(note.Title[:])
	clear(note.Balloon[:])
	copy(note.Title[:len(note.Title)-1], utf16Text(title))
	copy(note.Balloon[:len(note.Balloon)-1], utf16Text(body))
	// NIM_MODIFY = 1 pushes directly into Windows 10/11 Notification Center
	call(shellNotify, 1, uintptr(unsafe.Pointer(&note)))
}

func (a *application) dispatchReminderAlert(notice alertNotice, now time.Time) {
	urgent := notice.kind == alertKindMemoDue || notice.kind == alertKindTimerDone
	if a.prefs.AlertChannel == alertChannelSystem {
		// Exclusive System Notification mode (Action Center + native system chime)
		sysTitle := a.ui("刻录终端 · 今日时刻提醒", "KayDeck · Moment Alert")
		if notice.kind == alertKindTimerDone {
			sysTitle = a.ui("刻录终端 · 倒计时结束", "KayDeck · Timer Complete")
		} else if notice.kind == alertKindDailyDue {
			sysTitle = a.ui("刻录终端 · 日常提醒", "KayDeck · Daily Reminder")
		}
		sysBody := notice.title
		if notice.subtitle != "" {
			sysBody = notice.title + " · " + notice.subtitle
		}
		a.sendSystemTrayNotification(sysTitle, sysBody, urgent)
		return
	}
	// Exclusive Program Floating Toast mode + synthesized "哒哒哒哒哒" audio cue
	playReminderChime(urgent)
	a.showAlertToast(notice, now)
}

func (a *application) ensureAlertWindow() bool {
	if a.alert.window != 0 && call(isWindow, a.alert.window) != 0 {
		return true
	}
	exStyle := uintptr(wsExToolWindow | wsExNoActivate | wsExTopmost | wsExLayered)
	a.alert.window = a.create(alertClass, a.ui("小刻提醒", "Kay Alert"), exStyle, wsPopup, 0, 0)
	return a.alert.window != 0
}

func (a *application) releaseAlertWindow() {
	a.alert.buffer.release()
	a.alert.buffer = nil
	if a.alert.window != 0 && call(isWindow, a.alert.window) != 0 {
		call(destroyWindow, a.alert.window)
	}
	a.alert.window = 0
	a.alert.visible = false
}

func (a *application) showAlertToast(notice alertNotice, now time.Time) {
	if !a.ensureAlertWindow() {
		return
	}
	if notice.duration <= 0 {
		notice.duration = 12 * time.Second
	}
	notice.shownAt = now
	a.alert.notice = notice
	a.alert.visible = true
	a.alert.closing = false
	a.alert.dismissAt = now.Add(notice.duration)
	a.alert.hovering = false
	a.alert.hoverX, a.alert.hoverY = -1, -1

	// Anchor to bottom-right of the monitor hosting Kay (or primary monitor)
	monitor := windowMonitor(a.buddy)
	if monitor == 0 {
		monitor = monitorForPoint(cursorPosition())
	}
	area := workArea(monitor)
	scale := float64(max(96, monitorDPI(monitor))) / 96.0
	a.alert.scale = scale
	a.alert.workRight = int(area.Right)
	a.alert.workBottom = int(area.Bottom)

	w := int(math.Round(alertWidth * scale))
	h := int(math.Round(alertHeight * scale))
	margin := int(math.Round(16 * scale))
	targetX := a.alert.workRight - w - margin
	targetY := a.alert.workBottom - h - margin
	startX := targetX + int(math.Round(44*scale))
	if a.prefs.ReduceMotion {
		startX = targetX
	}

	// Apply Endfield chamfered corner region
	cut := int32(math.Round(12 * scale))
	pts := []point{
		{0, cut}, {cut, 0}, {int32(w - int(cut)), 0}, {int32(w), cut},
		{int32(w), int32(h - int(cut))}, {int32(w - int(cut)), int32(h)}, {cut, int32(h)}, {0, int32(h - int(cut))}, {0, cut},
	}
	rgn := call(createPolygonRgn, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)), 1)
	if call(setWindowRgn, a.alert.window, rgn, 1) == 0 {
		call(deleteObject, rgn)
	}

	a.alert.lastX, a.alert.lastY = startX, targetY
	a.alert.lastAlpha = 248
	call(setWindowPos, a.alert.window, signed(-1), signed(startX), signed(targetY), uintptr(w), uintptr(h), swpNoActivate)
	alpha := byte(248)
	if !a.prefs.ReduceMotion {
		alpha = 20
	}
	a.alert.lastAlpha = alpha
	call(setLayeredAlpha, a.alert.window, 0, uintptr(alpha), 2)
	call(showWindow, a.alert.window, swShowNoActivate)
	call(invalidateRect, a.alert.window, 0, 0)
}

func (a *application) dismissAlertToast(now time.Time) {
	if !a.alert.visible {
		return
	}
	if a.prefs.ReduceMotion {
		a.alert.visible = false
		a.alert.closing = false
		if a.alert.window != 0 {
			call(showWindow, a.alert.window, swHide)
		}
		return
	}
	if !a.alert.closing {
		a.alert.closing = true
		a.alert.dismissAt = now
	}
}

func (a *application) advanceAlertToast(now time.Time) {
	al := &a.alert
	if !al.visible || al.window == 0 {
		return
	}
	if !al.closing {
		if al.hovering {
			// Pause auto-dismiss while user inspects or clicks the alert toast
			if al.dismissAt.Sub(now) < 3*time.Second {
				al.dismissAt = now.Add(3 * time.Second)
			}
		} else if !now.Before(al.dismissAt) {
			a.dismissAlertToast(now)
			if !al.visible {
				return
			}
		}
	}

	scale := max(1.0, al.scale)
	w := int(math.Round(alertWidth * scale))
	h := int(math.Round(alertHeight * scale))
	margin := int(math.Round(16 * scale))
	targetX := al.workRight - w - margin
	targetY := al.workBottom - h - margin

	var x int
	var alpha uint8
	if al.closing {
		p := uiProgress(now, al.dismissAt, 0, 200*time.Millisecond)
		if p >= 1 {
			al.visible = false
			al.closing = false
			call(showWindow, al.window, swHide)
			return
		}
		e := uiEase(p)
		x = targetX + int(math.Round(36*scale*e))
		alpha = uint8(math.Round(248 * (1 - e)))
	} else {
		p := 1.0
		if !a.prefs.ReduceMotion {
			p = uiEase(uiProgress(now, al.notice.shownAt, 0, 240*time.Millisecond))
		}
		x = targetX + int(math.Round(44*scale*(1-p)))
		alpha = uint8(math.Round(248 * p))
	}

	if x != al.lastX || targetY != al.lastY {
		al.lastX, al.lastY = x, targetY
		call(setWindowPos, al.window, signed(-1), signed(x), signed(targetY), uintptr(w), uintptr(h), swpNoActivate)
	}
	if alpha != al.lastAlpha {
		al.lastAlpha = alpha
		call(setLayeredAlpha, al.window, 0, uintptr(alpha), 2)
	}
	call(invalidateRect, al.window, 0, 0)
}

func alertProcedure(window, msg, w, l uintptr) uintptr {
	a := app
	switch msg {
	case wmMouseActivate:
		return 3 // MA_NOACTIVATE: never steal focus from games, editors, or fullscreen apps
	case wmEraseBackground:
		return 1
	case wmPaint:
		a.paintAlertToast(window)
		return 0
	case wmMouseMove:
		pt := messagePoint(l)
		scale := max(1.0, a.alert.scale)
		a.alert.hovering = true
		a.alert.hoverX = int(math.Round(float64(pt.X) / scale))
		a.alert.hoverY = int(math.Round(float64(pt.Y) / scale))
		call(setCursor, a.hand)
		call(invalidateRect, window, 0, 0)
		return 0
	case wmLButtonUp:
		pt := messagePoint(l)
		scale := max(1.0, a.alert.scale)
		lx := int(math.Round(float64(pt.X) / scale))
		ly := int(math.Round(float64(pt.Y) / scale))
		a.handleAlertClick(lx, ly)
		return 0
	}
	return call(defWindow, window, msg, w, l)
}

func (a *application) handleAlertClick(x, y int) {
	now := time.Now()
	n := a.alert.notice
	if alertCloseBtn.inside(x, y) {
		a.dismissAlertToast(now)
		return
	}
	if alertAction1.inside(x, y) {
		switch n.kind {
		case alertKindMemoDue, alertKindMemoSoon:
			for i := range a.memos.items {
				if a.memos.items[i].ID == n.eventID {
					a.memos.items[i].Done = true
					a.memos.items[i].CompletedAt = now
					a.memos.save()
					a.memos.filter()
					a.status = a.ui("事项已完成 · 小刻为你点赞！", "Event completed · Kay celebrates!")
					a.react(companionMemoDone, now)
					break
				}
			}
		case alertKindTimerDone:
			a.memos.startRestartTimer(now, a.prefs.ReduceMotion)
			a.status = a.ui("已重新启动专注倒计时", "Timer restarted")
		case alertKindDailyDue:
			for i := range a.memos.habits {
				if a.memos.habits[i].ID == n.habitID {
					if a.memos.habits[i].LastDone != now.Format("2006-01-02") {
						_, allDone, _ := a.memos.toggleDailyHabit(i, now, a.prefs.ReduceMotion)
						a.memos.save()
						if allDone {
							a.react(companionMemoDone, now)
						} else {
							a.react(companionInserted, now)
						}
					}
					break
				}
			}
		}
		a.dismissAlertToast(now)
		if a.opened {
			a.redraw()
		}
		return
	}
	if alertAction2.inside(x, y) {
		switch n.kind {
		case alertKindMemoDue, alertKindMemoSoon:
			for i := range a.memos.items {
				if a.memos.items[i].ID == n.eventID {
					baseT := a.memos.items[i].DueAt
					if baseT.Before(now) {
						baseT = now
					}
					a.memos.items[i].DueAt = baseT.Add(5 * time.Minute)
					a.memos.items[i].DueReminded = false
					a.memos.items[i].PreReminded = false
					a.memos.save()
					a.memos.filter()
					a.status = a.ui("已延后 5 分钟提醒", "Snoozed by 5 minutes")
					break
				}
			}
		default:
			// Dismiss
		}
		a.dismissAlertToast(now)
		if a.opened {
			a.redraw()
		}
		return
	}
	// Clicking Open button or card body opens the panel directly to the relevant tab!
	a.dismissAlertToast(now)
	if !a.opened {
		a.openPanel(true, false)
	}
	a.settings = false
	a.standby = false
	a.converting = false
	a.deckMode = false
	a.navDrawerMode = navDrawerClosed
	a.navDrawerTween.jump(0)
	a.memoMode = true
	a.memos.worldAddOpen = false
	a.memos.dailyEditOpen = false
	a.memos.rightView = memoViewList
	switch n.kind {
	case alertKindTimerDone:
		a.memos.subTab = memoTabTimer
	case alertKindDailyDue:
		a.memos.subTab = memoTabDaily
	default:
		a.memos.subTab = memoTabEvents
		a.memos.filter()
		for pos, rawIdx := range a.memos.filtered {
			if a.memos.items[rawIdx].ID == n.eventID {
				a.memos.selected = pos
				a.memos.page = pos / memoPerPage
				a.memos.setRightView(memoViewDetail, now, a.prefs.ReduceMotion)
				break
			}
		}
	}
	a.pickerMotion.categoryScroll.jump(0)
	a.pickerMotion.selectCategory(now, a.memos.subTab)
	a.pickerMotion.triggerModeSwitch(now, a.prefs.ReduceMotion)
	a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
	a.positionSearchEdit()
	a.showFields()
	a.focusPanel()
	a.redraw()
}

func (a *application) paintAlertToast(window uintptr) {
	var ps paintStruct
	surface := call(beginPaint, window, uintptr(unsafe.Pointer(&ps)))
	defer call(endPaint, window, uintptr(unsafe.Pointer(&ps)))
	if surface == 0 || a.draw == nil {
		return
	}
	now := time.Now()
	al := &a.alert
	scale := max(1.0, al.scale)
	w := int(math.Round(alertWidth * scale))
	h := int(math.Round(alertHeight * scale))
	if al.buffer == nil || al.buffer.width != w || al.buffer.height != h {
		al.buffer.release()
		al.buffer = newDIB(w, h)
		if al.buffer == nil {
			return
		}
	}
	// Update hover outside detection
	pt := cursorPosition()
	if !windowBounds(window).contains(pt) {
		al.hovering = false
		al.hoverX, al.hoverY = -1, -1
	}

	// Temporarily bind drawing context to alert DIB
	d := a.draw
	savedDC, savedScale, savedTarget, savedQueue := d.dc, d.scale, d.target, d.queueText
	d.dc = al.buffer.dc
	d.scale = scale
	d.target = al.buffer
	d.queueText = false
	defer func() {
		d.dc, d.scale, d.target, d.queueText = savedDC, savedScale, savedTarget, savedQueue
	}()

	n := al.notice
	accent := rgb(245, 96, 68)
	switch n.kind {
	case alertKindMemoSoon:
		accent = aqua
	case alertKindDailyDue:
		accent = amber
	case alertKindTimerDone:
		accent = hotAmber
	}
	pulse := 0.5 + 0.5*math.Sin(now.Sub(n.shownAt).Seconds()*7.5)
	if a.prefs.ReduceMotion {
		pulse = 1
	}
	borderCol := tint(brightLine, accent, 0.55+0.45*pulse)

	// Background & Endfield tactical frame
	d.fill(box{0, 0, alertWidth, alertHeight}, base)
	d.border(box{1, 1, alertWidth - 2, alertHeight - 2}, sidebar, borderCol)
	d.fill(box{1, 1, 5, alertHeight - 2}, tint(accent, hotAmber, 0.25*pulse))
	d.fill(box{alertWidth - 46, 1, 45, 3}, accent)
	d.fill(box{6, 1, alertWidth - 54, 28}, field)
	d.segment(6, 29, alertWidth-2, 29, quietLine)

	// Top header badge & clock stamp
	d.icon("bell", 14, 7, accent)
	d.text(n.badge, box{34, 4, 210, 22}, 11, 700, true, accent, dtLeft)
	d.text(now.Format("15:04"), box{alertWidth - 96, 4, 58, 22}, 11, 700, true, muted, dtRight)

	// Close button
	cFill, cStroke, cInk := field, quietLine, muted
	if alertCloseBtn.inside(al.hoverX, al.hoverY) {
		redC := urgentRed()
		cFill, cStroke, cInk = tint(field, redC, .82), redC, rgb(255, 255, 255)
	}
	d.border(alertCloseBtn, cFill, cStroke)
	d.text("×", alertCloseBtn, 14, 700, true, cInk, dtCenter)

	// Main title & subtitle
	d.text(n.title, box{16, 34, alertWidth - 32, 22}, 15, 750, false, dialWhite, dtLeft)
	d.text(n.subtitle, box{16, 54, alertWidth - 32, 16}, 11, 550, false, muted, dtLeft)

	// Bottom inline action buttons
	drawBtn := func(b box, lbl string, primary bool) {
		hov := b.inside(al.hoverX, al.hoverY)
		bf, bs, bi := field, line, ink
		if primary {
			bf, bs, bi = goldTile, hotAmber, goldInk
			if hov {
				bf, bs, bi = hotAmber, faceplate, terminalInk
			}
		} else if hov {
			bf, bs, bi = tint(field, aqua, .22), aqua, dialWhite
		}
		d.border(b, bf, bs)
		d.text(lbl, b, 12, 700, false, bi, dtCenter)
	}
	switch n.kind {
	case alertKindMemoDue, alertKindMemoSoon:
		drawBtn(alertAction1, a.ui("✓ 标记完成", "✓ Complete"), true)
		drawBtn(alertAction2, a.ui("延 5 分钟", "+5 min"), false)
	case alertKindTimerDone:
		drawBtn(alertAction1, a.ui("↻ 再计一次", "↻ Restart"), true)
		drawBtn(alertAction2, a.ui("知道了", "Dismiss"), false)
	case alertKindDailyDue:
		drawBtn(alertAction1, a.ui("✓ 立即打卡", "✓ Check in"), true)
		drawBtn(alertAction2, a.ui("知道了", "Dismiss"), false)
	}
	drawBtn(alertOpenBtn, a.ui("查看面板", "Open"), false)

	// Bottom auto-dismiss remaining bar
	if !al.closing && n.duration > 0 {
		rem := clamp01(al.dismissAt.Sub(now).Seconds() / n.duration.Seconds())
		barW := alertWidth - 10
		d.fill(box{6, alertHeight - 4, barW, 3}, quietLine)
		d.fill(box{6, alertHeight - 4, max(2, int(math.Round(float64(barW)*rem))), 3}, accent)
	}

	call(gdiFlush)
	call(bitBlt, surface, 0, 0, uintptr(w), uintptr(h), al.buffer.dc, 0, 0, srccopy)
}
