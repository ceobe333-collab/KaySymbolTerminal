package main

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	deskClass = "KayDeckPreview4.Surface"
	deskOpen  = 1211 + iota
	deskReset
	deskQuiet
	deskLyrics
	deskPinned
	deskAll
)

type desktopHost struct {
	workDrag, wasMoving bool
	switchAt, pulseAt   time.Time
	pulseID             string
	lastRoute           int
	lastTool            string
	previousHover       string
	hoverAt             time.Time
	shell               surfaceState
	index               chan indexedEntries
	deskController
	board                                           uintptr
	scene                                           deskScene
	buffers                                         []*dib
	graphics                                        *drawing
	expanded, switching, hideAll, placing, barYield bool
	w, h                                            int
	hover, press, key                               string
	seek                                            deskHit
	seekX                                           int
	checked                                         time.Time
	trackID                                         string
	available                                       bool
	editFromDesk                                    bool
	snackUntil, patUntil                            time.Time
	quietCount                                      int
	quietLast                                       string
}

func (h *desktopHost) visible() uintptr {
	return h.board
}
func (h *desktopHost) clear() {
	for _, b := range h.buffers {
		b.release()
	}
	h.scene = nil
	h.buffers = nil
	h.hover = ""
	h.press = ""
	h.key = ""
	h.seek = deskHit{}
}
func (h *desktopHost) dispose() {
	h.clear()
	if h.board != 0 {
		call(destroyWindow, h.board)
	}
	if h.graphics != nil {
		h.graphics.dispose()
	}
	h.graphics = nil
	h.board = 0

}
func (a *application) createDesktop() error {
	if !a.register(deskClass, syscall.NewCallback(desktopProcedure)) {
		return errors.New("无法注册桌面窗口 / Desktop registration failed")
	}
	h := &a.desk
	h.graphics = &drawing{family: a.draw.family, latinFamily: a.draw.latinFamily, displayFamily: a.draw.displayFamily, scale: 1, brushes: map[color]uintptr{}, pens: map[color]uintptr{}, fonts: map[fontKey]uintptr{}}
	h.board = a.create(deskClass, a.title()+" / "+a.ui("交互桌面", "Desktop"), 0, wsPopup|wsClipChildren|0x00020000|0x00080000, 0, 0)
	if h.board == 0 {
		return errors.New("无法创建工作台 / Cannot create workbench")
	}
	if dragAcceptFiles.Find() == nil {
		call(dragAcceptFiles, h.board, 1)

	}
	h.page = -1
	h.tab = 0
	// Only backed media goes in the working tape. Never ship a dummy playlist.
	originals := tapeCartridges[0].Tracks
	tapeCartridges[0].Tracks = nil
	for _, tr := range originals {
		if a.trackPlayable(themeEndfield, tr) {
			tapeCartridges[0].Tracks = append(tapeCartridges[0].Tracks, tr)
		}
	}
	a.findPlayable()
	h.shell.registered = call(registerHotKey, a.buddy, shellHotkey, hotkeyNoRepeat|3, 'D') != 0
	h.shell.windowed = a.prefs.FitWorkArea
	a.showSurface()
	return nil
}
func (a *application) findPlayable() {
	h := &a.desk
	h.trackID = ""
	if a.tape.audioOpen || a.tape.playing {
		return
	}
	c := a.tape.currentCart()
	if a.trackPlayable(c.ThemeID, a.tape.currentTrack()) {
		return
	}
	for i, tr := range a.tape.tracksForCart(a.tape.loadedIdx) {
		if a.trackPlayable(c.ThemeID, tr) {
			a.tape.selectTrack(i)
			break
		}
	}
}
func (a *application) allowBuddy() bool { return false }
func (a *application) applyBuddyMode()  { a.updateLyricOverlay(time.Now()) }
func (a *application) arrangeDesk(expand, activate bool) {
	h := &a.desk
	if h.placing || h.board == 0 || a.quit {
		return
	}
	h.placing = true
	defer func() { h.placing = false }()
	if !expand {
		h.expanded = false
		h.clear()
		call(showWindow, h.board, swHide)
		return
	}
	mon := windowMonitor(h.board)
	if activate {
		mon = monitorForPoint(cursorPosition())
	}
	area := workArea(mon)
	if expand && !h.shell.windowed {
		if screen, ok := monitorArea(mon); ok {
			area = screen
		}
	}
	width, height := int(area.Right-area.Left), int(area.Bottom-area.Top)
	if width < 1 || height < 1 {
		return
	}
	scale := float64(max(96, monitorDPI(mon))) / 96
	x, y := int(area.Left), int(area.Top)
	h.expanded = true
	h.clear()
	scale = min(scale, float64(width)/1070, float64(height)/610)
	h.w = int(math.Round(float64(width) / scale))
	h.h = int(math.Round(float64(height) / scale))
	h.graphics.resize(scale)
	win := h.board
	if call(isIconic, win) != 0 {
		call(showWindow, win, 9)
	}
	call(setWindowPos, win, 0, signed(x), signed(y), uintptr(width), uintptr(height), swpNoActivate)
	if expand {
		a.positionBuddy()
		a.fitWork()
	}
	a.refreshDesk(time.Now(), true)
	call(showWindow, win, swShowNoActivate)
	call(invalidateRect, win, 0, 0)
	if expand && activate {
		call(setForegroundWindow, win)
		call(setFocus, win)
	}
	call(updateWindow, win)
}
func (a *application) refreshDesk(now time.Time, force bool) {
	h := &a.desk
	if h.graphics == nil || h.w == 0 || a.quit {
		return
	}
	win := h.visible()
	if !h.expanded || h.switching {
		return
	}
	if !force {
		if h.hideAll || call(isWindowVisible, win) == 0 || call(isIconic, win) != 0 {
			return
		}
		if h.expanded && a.prefs.FullscreenYield && a.fullscreenPaused && call(getForegroundWindow) != h.board {
			return
		}
		if now.Sub(h.checked) < 250*time.Millisecond {
			return
		}
		if !a.opened && !a.memos.timer.running && !a.tape.playing && now.Unix() == h.checked.Unix() {
			return
		}
	}
	if h.quietCount > 0 && !h.hideAll && !h.barYield && !(a.prefs.FullscreenYield && a.fullscreenPaused) {
		h.flash(now, strconv.Itoa(h.quietCount)+a.ui(" 条静默提醒 · ", " silent alerts · ")+h.quietLast)
		h.quietCount = 0
		h.quietLast = ""
	}
	h.checked = now
	m := h.snapshotView(&a.memos, a.prefs, now, !h.expanded)
	if a.hotkeyID == 0 && m.notice == "" {
		m.notice = a.ui("快捷键被占用，请在设置中改键", "Shortcut unavailable · open Settings")
	}
	if h.expanded {
		m.shell = &h.shell
		if m.hasLyrics && a.tape.lyrics.valid() && (a.tape.playing || a.tape.audioPaused) {
			m.lyricLine, _ = a.tape.lyrics.lineAt(a.tape.currentPosMs())
		}
		h.shell.tool = a.workID()
		if h.lastRoute != h.shell.route || h.lastTool != h.shell.tool {
			h.lastRoute = h.shell.route
			h.lastTool = h.shell.tool
			h.switchAt = now
			call(invalidateRect, h.board, 0, 0)
		}
		h.shell.motion = surfaceMotion{start: h.switchAt, hoverAt: h.hoverAt, before: h.previousHover, flash: h.pulseID, flashAt: h.pulseAt}
		h.wasMoving = h.shell.motion.moving(now, a.prefs.ReduceMotion)
		if h.wasMoving {
			a.companionClock.fps.Store(60)
		}
	}
	m.bar = !h.expanded
	m.w, m.h = h.w, h.h
	m.small = false
	m.hover, m.press, m.key = h.hover, h.press, h.key
	t := &a.tape
	tr := t.currentTrack()
	id := tr.ID + "|" + tr.CustomPath
	if h.trackID != id {
		h.trackID = id
		h.available = a.trackPlayable(t.currentCart().ThemeID, tr)
	}
	m.hasTrack = h.available || t.audioOpen
	m.track, m.artist = tr.Title, tr.Artist
	m.playing, m.ejected = t.playing, t.ejected
	m.pos, m.lenMS = t.currentPosMs(), t.effectiveLenMs()
	if h.seek.id != "" {
		m.pos = h.seekPosition(m.lenMS)
	}
	if !m.hasTrack && tr.isCustom() {
		m.notice = a.ui("音频路径失效，请重新导入", "Missing audio · import again")
	}
	if h.expanded && deskSize(m.w, m.h) == 2 && m.tab == 0 {
		m.tab = 1
	}
	next := deskUI(m)
	if len(next) != len(h.scene) {
		for _, b := range h.buffers {
			b.release()
		}
		h.buffers = make([]*dib, len(next))
		h.scene = nil
		call(invalidateRect, win, 0, 0)
	}
	d := h.graphics
	for i, layer := range next {
		var old deskLayer
		if i < len(h.scene) {
			old = h.scene[i]
		}
		if h.buffers[i] != nil && layer.bounds == old.bounds && slices.Equal(old.paint, layer.paint) {
			continue
		}
		if old.bounds != layer.bounds {
			if h.buffers[i] != nil {
				h.buffers[i].release()
				h.buffers[i] = nil
			}
			if old.bounds.w > 0 {
				r := d.rect(old.bounds)
				call(invalidateRect, win, uintptr(unsafe.Pointer(&r)), 0)
			}
		}
		if h.buffers[i] == nil {
			h.buffers[i] = newDIB(d.px(layer.bounds.w), d.px(layer.bounds.h))
			if h.buffers[i] == nil {
				continue
			}
		}
		d.target = h.buffers[i]
		d.dc = d.target.dc
		drawDeskLayer(d, layer)
		d.target = nil
		d.dc = 0
		r := d.rect(layer.bounds)
		if !a.inWork() {
			r.Right++
			r.Bottom++
		}
		call(invalidateRect, win, uintptr(unsafe.Pointer(&r)), 0)
	}
	h.scene = next
}
func drawDeskLayer(d *drawing, layer deskLayer) {
	wasDirect := false
	for _, p := range layer.paint {
		direct := p.kind != 'r' && p.kind != 't'
		if direct && !wasDirect {
			d.flushAA()
		}
		wasDirect = direct
		b := p.b
		x, y := float64(b.x), float64(b.y)
		switch p.kind {
		case 'r':
			d.fill(b, p.c)
		case 'l':
			d.aaSegment(x, y, float64(b.w), float64(b.h), p.amount, p.c, 1)
		case 'o':
			if d.projection == nil {
				d.projection = buildProjectionSurface(1.112)
			}
			d.scaledSurface(d.projection, b, 255)
		case 'c':
			d.aaFillCircle(x, y, float64(b.w), p.c, 1)
		case 'a':
			r := float64(b.w)
			width := float64(b.h)
			if p.amount >= 1 {
				d.aaFillRing(x, y, r+width*.5, r-width*.5, p.c, 1)
			} else if p.amount > 0 {
				d.aaEllipseArc(x, y, r, r, -90, -90+p.amount*360, width, p.c, 1)
			}
		case 't':
			if p.font > 23 {
				d.displayText(p.txt, b, p.font, p.weight, p.c, uintptr(p.side))
			} else {
				d.text(p.txt, b, p.font, p.weight, false, p.c, uintptr(p.side))
			}
		}
	}
	call(gdiFlush)
}
func (a *application) paintDesk(window uintptr) {
	var ps paintStruct
	dc := call(beginPaint, window, uintptr(unsafe.Pointer(&ps)))
	defer call(endPaint, window, uintptr(unsafe.Pointer(&ps)))
	h := &a.desk
	d := h.graphics
	if d == nil || dc == 0 || window != h.visible() {
		return
	}
	if a.inWork() && window == h.board {
		v := a.view
		if int(ps.Rect.Left) >= v.x && int(ps.Rect.Top) >= v.y && int(ps.Rect.Right) <= v.x+v.w && int(ps.Rect.Bottom) <= v.y+v.h {
			a.paintPanelInto(dc)
			return
		}
	}
	call(fillRect, dc, uintptr(unsafe.Pointer(&ps.Rect)), d.brush(kVoid))
	for i, layer := range h.scene {
		b := h.buffers[i]
		if b == nil {
			continue
		}
		x, y := d.px(layer.bounds.x), d.px(layer.bounds.y)
		if x >= int(ps.Rect.Right) || y >= int(ps.Rect.Bottom) || x+b.width <= int(ps.Rect.Left) || y+b.height <= int(ps.Rect.Top) {
			continue
		}
		call(bitBlt, dc, signed(x), signed(y), uintptr(b.width), uintptr(b.height), b.dc, 0, 0, 0xcc0020)
	}
	if a.inWork() && window == h.board {
		v := a.view
		if int(ps.Rect.Left) < v.x+v.w && int(ps.Rect.Right) > v.x && int(ps.Rect.Top) < v.y+v.h && int(ps.Rect.Bottom) > v.y {
			a.paintPanelInto(dc)
		}
	}
}
func (h *desktopHost) seekPosition(ms int) int {
	return int(clamp01(float64(h.seekX-h.seek.b.x)/float64(max(h.seek.b.w, 1))) * float64(ms))
}
func (a *application) deskAction(id string) {
	now := time.Now()
	h := &a.desk
	if id == "" || a.quit {
		return
	}
	if a.workBusy() && id != "fit" {
		a.blockedWork()
		return
	}
	h.pulseAt = now
	h.pulseID = id
	defer func() { a.refreshDesk(time.Now(), true) }()
	if tool := fullToolFor(id); tool != "" && h.expanded {
		if a.inWork() && a.workID() == tool {
			return
		}
		a.deskModule(tool)
		return
	}
	if a.inWork() && id != "fit" {
		a.hidePanel()
	}
	if a.surfaceCmd(id) {
		return
	}
	if isTaskID(id) {
		h.goTo(&a.memos, strings.TrimPrefix(id, "item/"))

		return
	}
	if strings.HasPrefix(id, "page") {
		h.page, _ = strconv.Atoi(id[4:])
		return
	}
	if strings.HasPrefix(id, "tab") {
		h.tab, _ = strconv.Atoi(id[3:])
		return
	}
	if strings.HasPrefix(id, "preset") || id == "timer" || id == "reset" {
		h.timerAction(&a.memos, id, now, a.prefs.ReduceMotion)
		if a.opened {
			a.redraw()
		}
		return
	}
	switch id {
	case "todo", "archive":
		h.done = id == "archive"
		h.page = -1
		h.selected = ""
	case "later", "done":
		if a.opened {
			a.hidePanel()
		}
		if h.mutate(&a.memos, id, now) {
			a.memos.save()
			h.page = -1
			if id == "later" {
				h.flash(now, a.ui("已推迟 15 分钟", "Delayed by 15 minutes"))
			} else if h.done {
				h.flash(now, a.ui("已恢复到待办", "Restored to tasks"))
			} else {
				h.flash(now, a.ui("已完成，可从「已完成」恢复", "Done · restore from Done"))
				a.react(companionMemoDone, now)
			}
			if a.opened {
				a.redraw()
			}
		}
	case "folder":
		a.openLocalTapesDir()
	case "import":
		a.promptAddCustomTracks()
	case "play":
		if a.tape.phase != tapePhaseIdle {
			return
		}
		a.toggleTapePlayPause(now)
		if !a.tape.audioOpen && !a.tape.playing {
			h.trackID = ""
			h.flash(now, a.ui("无法播放，请核对文件与格式", "Check the file or audio format"))
		}
	case "prev":
		a.tapePrevTrackAction()
	case "next":
		a.tapeNextTrackAction()
	case "lyrics":
		a.lyricMenu()
	}
}
func (a *application) deskModule(id string) {
	h := &a.desk
	if a.workBusy() {
		a.blockedWork()
		return
	}
	h.switching = true
	defer func() {
		h.switching = false
		if a.inWork() {
			a.activatePicker()
		}
		a.refreshWork()
	}()
	if a.opened {
		a.hidePanel()
	}
	tab := memoTabEvents
	switch id {
	case "world":
		tab = memoTabWorld
	case "daily":
		tab = memoTabDaily
	case "chrono":
		tab = memoTabTimer
	}
	launch := launchMemo
	switch id {
	case "symbols", "convert", "settings":
		launch = launchSymbol
	case "studio", "deck", "library":
		launch = launchDeck
		stage := deckStageTape
		if id == "studio" {
			stage = deckStageSynth
		} else if id == "library" {
			stage = deckStageBeat
			a.tape.sideB = false
		}
		a.tape.setStage(stage, time.Now(), true)
	}
	if launch == launchMemo {
		a.memos.subTab = tab
	}
	a.forceSection = launch
	a.openPanel(true, false)
	a.forceSection = ""
	if !a.opened {
		return
	}
	switch id {
	case "new":
		a.memos.filterIdx = 0
		a.memos.filter()
		h.editFromDesk = true
		a.openMemoComposer()
	case "edit":
		a.memos.filterIdx = 0
		if a.memos.filterKeepID(h.selected) {
			h.editFromDesk = true
			a.openMemoEventEditor(false)
		}
	case "events":
		if h.selected != "" {
			a.memos.filterIdx = 0
			a.memos.filterKeepID(h.selected)
		}
	case "convert":
		a.activateNavModule(navSlot, time.Now())
	case "settings":
		a.changeSettings(true)
	}
}
func (a *application) lyricMenu() {
	menu := call(createPopupMenu)
	if menu == 0 {
		return
	}
	defer call(destroyMenu, menu)
	add := func(command uintptr, label string, check bool) {
		flags := uintptr(0)
		if check {
			flags = mfChecked
		}
		call(appendMenu, menu, flags, command, uintptr(unsafe.Pointer(textPointer(label))))
	}

	add(deskLyrics, a.ui("显示播放器歌词", "Show lyrics"), !a.prefs.HideBuddyLyrics)
	add(deskPinned, a.ui("在全屏中显示歌词", "Show lyrics in full screen"), a.prefs.FixedLyrics)
	a.trackDeskMenu(menu)
}
func (a *application) trackDeskMenu(menu uintptr) {
	pt := cursorPosition()
	win := a.desk.visible()
	if call(isWindowVisible, win) == 0 {
		win = a.buddy
	}
	call(setForegroundWindow, win)
	cmd := call(trackPopupMenu, menu, tpmRightButton|tpmNonotify|tpmReturnCmd, signed(int(pt.X)), signed(int(pt.Y)), 0, win, 0)
	call(postMessage, win, 0, 0, 0)
	if cmd == idTraySettings {
		a.showSettings()
		return
	}
	a.handleDeskMenu(cmd)
}
func (a *application) handleDeskMenu(cmd uintptr) {
	now := time.Now()
	h := &a.desk
	switch cmd {
	case idTrayQuit:
		call(postMessage, a.buddy, wmClose, 0, 0)
		return
	case deskOpen:
		a.showSurface()
		return
	case deskQuiet:
		a.prefs.ReduceMotion = !a.prefs.ReduceMotion
		a.redraw()
	case deskAll:
		if a.workBusy() {
			a.blockedWork()
			return
		}
		if h.hideAll {
			a.showSurface()
		} else {
			if a.opened {
				a.hidePanel()
			}
			h.hideAll = true

			a.dismissAlertToast(now)
			a.arrangeDesk(false, false)
			a.updateLyricOverlay(now)
		}
	case deskReset:
		if a.workBusy() {
			a.blockedWork()
			return
		}
		h.shell.windowed = false
		a.prefs.FitWorkArea = false
		h.shell.folders = nil
		h.shell.source = 0
		h.shell.query = ""
		h.shell.sheet = 0
		if h.hideAll && a.opened {
			call(showWindow, a.panel, swShowNoActivate)
		}
		h.hideAll = false

		h.tab = 0

		a.positionBuddy()
		a.showSurface()
	case deskLyrics:
		a.prefs.HideBuddyLyrics = !a.prefs.HideBuddyLyrics
		a.updateLyricOverlay(now)
	case deskPinned:
		a.prefs.FixedLyrics = !a.prefs.FixedLyrics
		a.prefs.HideBuddyLyrics = false
		a.updateLyricOverlay(now)
	default:
		return
	}
	a.prefs.save()
	a.refreshDesk(now, true)
}
func (a *application) showDesktopMenu() {
	menu := call(createPopupMenu)
	if menu == 0 {
		return
	}
	defer call(destroyMenu, menu)
	a.addDeskEntries(menu)
	call(appendMenu, menu, mfString, idTraySettings, uintptr(unsafe.Pointer(textPointer(a.ui("设置", "Settings")))))
	call(appendMenu, menu, mfString, idTrayQuit, uintptr(unsafe.Pointer(textPointer(a.ui("退出程序", "Quit")))))
	a.trackDeskMenu(menu)
}
func (a *application) addDeskEntries(menu uintptr) {
	add := func(id uintptr, label string, check bool) {
		flags := uintptr(mfString)
		if check {
			flags = mfChecked
		}
		call(appendMenu, menu, flags, id, uintptr(unsafe.Pointer(textPointer(label))))
	}
	add(deskOpen, a.ui("打开全屏桌面", "Open KayDeck desktop"), false)
	add(deskQuiet, a.ui("减弱动效", "Reduce motion"), a.prefs.ReduceMotion)
	if a.desk.hideAll {
		add(deskAll, a.ui("恢复全部", "Show all"), false)
	} else {
		add(deskAll, a.ui("隐藏全部", "Hide all"), false)
	}
	add(deskReset, a.ui("恢复默认位置", "Reset positions"), false)
	call(appendMenu, menu, mfSeparator, 0, 0)
}
func desktopProcedure(window, msg, w, l uintptr) uintptr {
	a := app
	h := &a.desk
	if msg == wmPaint {
		a.paintDesk(window)
		return 0
	}
	if msg == wmEraseBackground {
		return 1
	}
	if window != h.visible() || h.graphics == nil || window == 0 {
		return call(defWindow, window, msg, w, l)
	}
	if a.routeWorkMessage(msg, w, l) {
		return panelProcedure(window, msg, w, l)
	}
	switch msg {
	case wmClose:
		if a.inWork() {
			a.workBackAction()
			return 0
		}
		if h.expanded {
			a.leaveSurface()
		} else {
			a.deskAction("hide")
		}
		return 0
	case wmMouseActivate:
		if !h.expanded {
			return 3
		}
	case wmDropFiles:
		a.handleDropFiles(w)
		a.refreshDesk(time.Now(), true)
		return 0
	case wmDPIChanged, wmDisplayChange:
		a.arrangeDesk(h.expanded, false)
		return 0
	case wmRButtonUp:
		if a.inWork() && a.workBusy() {
			return 0
		}
		a.showDesktopMenu()
		return 0
	case wmChar:
		if a.surfaceKey(msg, w, l) {
			return 0
		}
	case wmKeyDown:
		if a.surfaceKey(msg, w, l) {
			return 0
		}
		if w == vkEscape {
			a.deskAction("collapse")
			return 0
		}
		if w == vkTab {
			h.key = deskStep(h.scene.targets(), h.key, keyboardActive(vkShift))
			a.refreshDesk(time.Now(), true)
			return 0
		}
		if w == vkReturn || w == 0x20 {
			if l&(1<<30) == 0 {
				for _, v := range h.scene.targets() {
					if v.id == h.key && h.key != "seek" {
						a.deskAction(h.key)
						break
					}
				}
			}
			return 0
		}
		if (w == vkLeft || w == vkRight) && h.key == "seek" {
			delta := 5000
			if w == vkLeft {
				delta = -5000
			}
			a.seekTapeByDeltaMs(delta)
			a.refreshDesk(time.Now(), true)
			return 0
		}
	case wmMouseWheel:
		if h.expanded && h.shell.route <= 1 && len(h.scene) > 1 {
			pt := cursorPosition()
			call(screenToClient, window, uintptr(unsafe.Pointer(&pt)))
			if h.scene[1].bounds.inside(int(float64(pt.X)/h.graphics.scale), int(float64(pt.Y)/h.graphics.scale)) {
				if int16(hi(w)) > 0 {
					a.deskAction("prevSheet")
				} else {
					a.deskAction("nextSheet")
				}
				return 0
			}
		}
		if h.expanded && a.tape.audioOpen {
			p := cursorPosition()
			call(screenToClient, window, uintptr(unsafe.Pointer(&p)))
			fx, fy := int(float64(p.X)/h.graphics.scale), int(float64(p.Y)/h.graphics.scale)
			if v := h.scene.hitAt(fx, fy); v.id == "seek" {
				a.seekTapeByDeltaMs(int(int16(hi(w))) * 5000 / 120)
				a.refreshDesk(time.Now(), true)
				return 0
			}
		}
	case wmCaptureChanged, wmCancelMode:
		if h.press != "" {
			h.press = ""
			h.seek = deskHit{}
			a.refreshDesk(time.Now(), true)
		}
	case 0x02a3:
		if h.hover != "" {
			h.previousHover = h.hover
			h.hoverAt = time.Now()
			h.hover = ""
			a.refreshDesk(time.Now(), true)
		}
	case wmLButtonDown, wmMouseMove, wmLButtonUp:
		p := messagePoint(l)
		x, y := int(float64(p.X)/h.graphics.scale), int(float64(p.Y)/h.graphics.scale)
		v := h.scene.hitAt(x, y)
		if msg == wmMouseMove {
			if h.hover == "" && v.id != "" {
				info := struct {
					size, flags uint32
					window      uintptr
					ms          uint32
				}{flags: 2, window: window}
				info.size = uint32(unsafe.Sizeof(info))
				call(proc(user32, "TrackMouseEvent"), uintptr(unsafe.Pointer(&info)))
			}
			if v.id != "" {
				call(setCursor, a.hand)
			}
			if h.seek.id != "" {
				h.seekX = x
				a.refreshDesk(time.Now(), true)
			} else if h.hover != v.id {
				h.previousHover = h.hover
				h.hoverAt = time.Now()
				h.hover = v.id
				a.refreshDesk(time.Now(), true)
			}
		} else if msg == wmLButtonDown {
			if h.expanded && v.id != "search" {
				h.shell.searching = false
			}
			h.key = ""
			h.press = v.id
			if v.id == "seek" {
				h.seek = v
				h.seekX = x
			}
			if v.id != "" {
				call(setCapture, window)
			}
			a.refreshDesk(time.Now(), true)
		} else {
			down := h.press
			h.press = ""
			if down == "seek" {
				h.seekX = x
				ms := h.seekPosition(a.tape.effectiveLenMs())
				h.seek = deskHit{}
				a.seekTapeToMs(ms)
			}
			if down != "" {
				call(releaseCapture)
			}
			if v.id == down && down != "" && down != "seek" {
				a.deskAction(down)
			} else {
				a.refreshDesk(time.Now(), true)
			}
		}
		return 0
	}
	return call(defWindow, window, msg, w, l)
}

func (a *application) dialogParent() uintptr {
	if a.opened && a.panel != 0 {
		return a.panel
	}
	return a.desk.visible()
}
func (a *application) playFailed() {
	a.stopTapeAudio()
	a.tape.playing = false
	a.tape.audioNoteZH = "无法播放，请检查文件或解码器"
	a.tape.audioNoteEN = "Cannot play · check file or decoder"
	a.desk.flash(time.Now(), a.ui(a.tape.audioNoteZH, a.tape.audioNoteEN))
	a.updateLyricOverlay(time.Now())
}
func (a *application) checkYield(changed bool) {
	h := &a.desk
	h.barYield = a.prefs.FullscreenYield && a.fullscreenPaused
	if changed {
		a.applyBuddyMode()
	}
}

// Active gestures still use the shared 60 Hz clock. Hidden and static states can
// wait longer. Elapsed timer time is never derived from the presentation rate.
func (a *application) idlePacing() {
	hz, ms := 60, uintptr(33)
	if (!a.opened || a.desk.hideAll) && !a.alert.visible && a.tape.phase == tapePhaseIdle {
		hz, ms = 5, 190
		if a.tape.playing || a.lyric.visible || a.synth.seqRunning {
			hz, ms = 20, 80
		}
	}
	if a.desk.expanded && a.desk.shell.motion.moving(time.Now(), a.prefs.ReduceMotion) {
		hz = 60
	}
	if a.inWork() && (call(isIconic, a.desk.board) != 0 || a.fullscreenPaused) && !a.tape.playing && !a.alert.visible {
		hz = 5
	}
	a.companionClock.fps.Store(int32(hz))
	if a.pulseInterval != ms {
		a.pulseInterval = ms
		call(setTimer, a.buddy, 1, ms, 0)
	}
}
