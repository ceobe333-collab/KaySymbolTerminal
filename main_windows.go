package main

import (
	"errors"
	"image"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const (
	appName     = "刻录终端"
	appNameEN   = "KayDeck Terminal"
	appVersion  = "3.6.0"
	iconAsset   = "APP"
	buddyClass  = "KaySymbolTerminal.Buddy"
	panelClass  = "KaySymbolTerminal.Panel"
	buddyWidth  = 150
	buddyHeight = 187
)

type application struct {
	settingsPage, keysScope                                int
	dayArt                                                 dayCompanion
	converting                                             bool
	convert                                                converterState
	module, buddy, panel, edit, oldEdit, memoTimeEdit, icon, arrow, hand uintptr
	changingMemoTime                                                     bool
	memoEditsState                                                       int
	taskbarMsg                                             uintptr
	hotkeyID                                               uintptr
	tray                                                   trayIcon
	prefs                                                  preferences
	catalog                                                *catalog
	draw                                                   *drawing
	poses                                                  [poseCount]*image.RGBA
	companion                                              companionState
	companionRenderer                                      companionRenderer
	dock                                                   companionDock
	edgeArt                                                edgeArt
	edgeDrawn                                              dockFrame
	companionClock                                         companionClock
	buddyDIB                                               *dib
	buddyClockKey                                          string
	buddyDPI                                               int
	started                                                time.Time
	quit, startupEnabled                                   bool

	opened, preview, settings, standby, memoMode, deckMode, composing, changingEdit, recording bool
	navDrawerMode, navDrawerSlotIdx                                                          int
	navDrawerTween                                                                           panelTween
	clickFlashBox                                                                            box
	clickFlashAt                                                                             time.Time
	switchTweens                                                                             map[string]panelTween
	memos                                                                    memoStore
	alert                                                                    alertToastState
	lyric                                                                    lyricOverlayState
	tape                                                                     tapeDeckState
	synth                                                                    synthState
	themeTrans                                                               themeTransitionState
	panelTrans                                                               panelTransitionState
	category, query, status, shortcutStatus                       string
	results                                                       []int
	selected, page, hoverX, hoverY                                int
	panelScale                                                    float64
	panelPointer                                                  point
	panelTilt                                                     panelTilt
	pickerMotion                                                  pickerMotion
	panelAnimating, pointerPending                                bool
	lastAmbient       time.Time
	lastEditRect      box
	lastMemoTimeRect  box
	editNeedsRedraw   bool
	headerTimer       bool
	wheel, categoryWheelDelta                                     int
	target, lastTarget                                            destination
	pending                                                       *insertion
	inputSerial                                                   uint32
	recovery                                                      []string
	resumeKeys                                                    []deferredKey
	replayScheduled                                               bool
	resumeUntil, historySave                                      time.Time
	shortcutHeld                                                  [256]bool
	recordingAction                                               string
	shortcutConflict                                              bool
	lastTopmostCheck                                              time.Time
	fullscreenPaused, manualTopOverride                           bool

	inside, pickerHover, inhibitHover, dragging, pressed bool
	pointerStart, windowStart                            point
	hoverSince, outsideSince                             time.Time
}

var app *application

func main() {
	runtime.LockOSThread()
	if setDpiAwareness.Find() == nil {
		call(setDpiAwareness, signed(-4))
	}
	mutex, _, last := createMutex.Call(0, 0, uintptr(unsafe.Pointer(textPointer("Local\\KaySymbolTerminal-4359"))))
	if mutex != 0 {
		defer call(closeHandle, mutex)
	}
	if last == syscall.Errno(183) {
		if running := call(findWindow, uintptr(unsafe.Pointer(textPointer(buddyClass))), 0); running != 0 {
			call(postMessage, running, wmReopen, 0, 0)
		}
		return
	}
	var animations uint32 = 1
	call(systemParameters, 0x1042, 0, uintptr(unsafe.Pointer(&animations)), 0)
	app = &application{
		prefs: loadPreferences(animations == 0), memos: loadMemos(), started: time.Now(), category: "recent",
		selected: -1, hoverX: -1, hoverY: -1, panelScale: 1,
	}
	applyPaletteByID(app.prefs.Theme)
	app.tape = newTapeDeckState(app.prefs.Theme)
	app.synth = newSynthState()
	app.synth.applyThemeProfile(app.prefs.Theme)
	catalog, err := loadCatalog()
	if err != nil {
		tell(0, app.title(), app.ui("加载符号库失败。", "Could not load the symbol catalog.")+"\n"+err.Error())
		return
	}
	poses, err := loadCompanionPoses()
	if err != nil {
		tell(0, app.title(), app.ui("加载桌面伙伴失败。", "Could not load the desktop companion.")+"\n"+err.Error())
		return
	}
	app.dayArt, err = loadDayCompanion()
	if err != nil {
		tell(0, app.title(), err.Error())
		return
	}
	edge, err := loadEdgeArt()
	if err != nil {
		tell(0, app.title(), app.ui("加载贴边素材失败。", "Could not load the edge artwork.")+"\n"+err.Error())
		return
	}
	app.catalog, app.poses, app.edgeArt, app.draw = catalog, poses, edge, newDrawing()
	if dayMode {
		app.draw.prepareDial()
	}
	if err := app.initialize(); err != nil {
		tell(0, app.title(), err.Error())
		app.release()
		return
	}
	defer app.release()

	var msg message
	for int32(call(getMessage, uintptr(unsafe.Pointer(&msg)), 0, 0, 0)) > 0 {
		if app.panelShortcut(msg) || app.orderPickerKey(msg) {
			continue
		}
		call(translateMessage, uintptr(unsafe.Pointer(&msg)))
		call(dispatchMessage, uintptr(unsafe.Pointer(&msg)))
	}
}

func (a *application) initialize() error {
	a.module = call(getModule, 0)
	a.icon = call(loadImage, a.module, uintptr(unsafe.Pointer(textPointer(iconAsset))), 1, 0, 0, 0x0040|0x8000)
	if a.icon == 0 {
		a.icon = call(loadImage, 0, 32512, 1, 0, 0, 0x0040|0x8000)
	}
	a.arrow = call(loadCursor, 0, 32512)
	a.hand = call(loadCursor, 0, 32649)
	if !a.register(buddyClass, syscall.NewCallback(buddyProcedure)) ||
		!a.register(panelClass, syscall.NewCallback(panelProcedure)) ||
		!a.register(alertClass, syscall.NewCallback(alertProcedure)) ||
		!a.register(lyricClass, syscall.NewCallback(lyricProcedure)) {
		return errors.New(a.ui("创建 Windows 窗口类失败", "Could not register the Windows window classes."))
	}
	a.buddy = a.create(buddyClass, a.title(), a.buddyExStyle(), wsPopup, 0, 0)
	if a.buddy == 0 {
		return errors.New(a.ui("创建桌面伙伴失败", "Could not create the desktop companion."))
	}
	a.taskbarMsg = call(registerWindowMsg, uintptr(unsafe.Pointer(textPointer("TaskbarCreated"))))
	a.tray = trayIcon{
		Size: uint32(unsafe.Sizeof(trayIcon{})), Window: a.buddy,
		ID: 1, Flags: 7, Callback: wmTray, Icon: a.icon,
	}
	copy(a.tray.Tip[:], utf16Text(a.title()))
	a.addTray()
	a.bindShortcut(a.prefs.Shortcut)

	a.positionBuddy()
	a.updateBuddy(time.Now())
	call(showWindow, a.buddy, swShowNoActivate)
	a.companionClock.start(a.buddy)
	call(setTimer, a.buddy, 1, 30, 0)
	return nil
}

func (a *application) register(name string, callback uintptr) bool {
	class := windowClass{
		Size: uint32(unsafe.Sizeof(windowClass{})), Callback: callback, Instance: a.module,
		Cursor: a.arrow, Icon: a.icon, SmallIcon: a.icon, ClassName: textPointer(name),
	}
	return call(registerClass, uintptr(unsafe.Pointer(&class))) != 0
}

func (a *application) create(class, title string, exStyle, style, parent, id uintptr) uintptr {
	return call(createWindow, exStyle, uintptr(unsafe.Pointer(textPointer(class))), uintptr(unsafe.Pointer(textPointer(title))),
		style, 0, 0, 1, 1, parent, id, a.module, 0)
}

var searchProcedure = syscall.NewCallback(editProcedure)

func (a *application) createPanel() bool {
	a.panel = a.create(panelClass, a.panelTitle(), a.panelExStyle(), wsPopup|wsClipChildren, 0, 0)
	if a.panel == 0 {
		return false
	}
	if dragAcceptFiles.Find() == nil {
		call(dragAcceptFiles, a.panel, 1)
	}
	a.edit = a.create("EDIT", "", 0, wsChild|wsVisible|esAutoHScroll, a.panel, 10)
	if a.edit == 0 {
		a.releaseAlertWindow()
	a.destroyPanel()
		return false
	}
	a.oldEdit = call(setWindowLong, a.edit, signed(-4), searchProcedure)
	call(sendMessage, a.edit, 0x00C5, 96, 0)
	a.memoTimeEdit = a.create("EDIT", "", 0, wsChild|esAutoHScroll, a.panel, 11)
	if a.memoTimeEdit != 0 {
		call(sendMessage, a.memoTimeEdit, 0x00C5, 32, 0)
	}
	a.updateSearchCue()
	return true
}

func (a *application) destroyPanel() {
	if a.panel != 0 {
		call(destroyWindow, a.panel)
		a.panel, a.edit, a.oldEdit, a.memoTimeEdit = 0, 0, 0, 0
		a.lastEditRect, a.lastMemoTimeRect, a.editNeedsRedraw = box{}, box{}, false
		a.convert.input, a.convert.output, a.convert.prevInput = 0, 0, 0
		a.convert.ime = false
		a.convert.queuedCopy = false
	}
}

func (a *application) addTray() {
	a.tray.Icon = a.notificationIcon()
	call(shellNotify, 0, uintptr(unsafe.Pointer(&a.tray)))
}

func (a *application) notificationIcon() uintptr {
	const smallIconWidth, smallIconHeight = 49, 50
	width, height := call(getSystemMetrics, smallIconWidth), call(getSystemMetrics, smallIconHeight)
	if getSystemMetricsDPI.Find() == nil && getSystemDPI.Find() == nil {
		dpi := call(getSystemDPI)
		width = call(getSystemMetricsDPI, smallIconWidth, dpi)
		height = call(getSystemMetricsDPI, smallIconHeight, dpi)
	}
	icon := call(loadImage, a.module, uintptr(unsafe.Pointer(textPointer(iconAsset))), 1,
		max(16, width), max(16, height), 0x8000)
	if icon == 0 {
		return a.icon
	}
	return icon
}

func (a *application) shouldBeTopmost() bool {
	if !a.prefs.Topmost {
		return false
	}
	if a.prefs.FullscreenYield && a.fullscreenPaused && !a.manualTopOverride {
		return false
	}
	return true
}

func (a *application) zOrder() uintptr {
	if a.shouldBeTopmost() {
		return signed(-1)
	}
	return signed(-2)
}

func (a *application) buddyExStyle() uintptr {
	style := uintptr(wsExToolWindow | wsExNoActivate | wsExLayered)
	if a.shouldBeTopmost() {
		style |= wsExTopmost
	}
	return style
}

func (a *application) panelExStyle() uintptr {
	style := uintptr(wsExToolWindow | wsExLayered)
	if a.shouldBeTopmost() {
		style |= wsExTopmost
	}
	return style
}

func (a *application) enforceTopmost(force bool) {
	want := a.shouldBeTopmost()
	order := signed(-2)
	if want {
		order = signed(-1)
	}
	if a.buddy != 0 && (force || isWindowTopmost(a.buddy) != want) {
		call(setWindowPos, a.buddy, order, 0, 0, 0, 0, swpNoActivate|swpNoMove|swpNoSize)
	}
	if a.opened && a.panel != 0 && (force || isWindowTopmost(a.panel) != want) {
		call(setWindowPos, a.panel, order, 0, 0, 0, 0, swpNoActivate|swpNoMove|swpNoSize)
	}
	if a.lyric.visible && a.lyric.window != 0 && (force || isWindowTopmost(a.lyric.window) != want) {
		call(setWindowPos, a.lyric.window, order, 0, 0, 0, 0, swpNoActivate|swpNoMove|swpNoSize)
	}
}

func (a *application) showTrayMenu() {
	menu := call(createPopupMenu)
	if menu == 0 {
		a.showSettings()
		return
	}
	defer call(destroyMenu, menu)
	add := func(flags uintptr, id uintptr, label string) {
		call(appendMenu, menu, flags, id, uintptr(unsafe.Pointer(textPointer(label))))
	}
	openLabel := a.ui("打开符号面板", "Open panel")
	if a.opened {
		openLabel = a.ui("收起符号面板", "Close panel")
	}
	add(mfString, idTrayOpen, openLabel)
	add(mfString, idTrayReTop, a.ui("重新置顶", "Restore on top"))
	fsFlags := uintptr(mfString)
	if a.prefs.FullscreenYield {
		fsFlags |= mfChecked
	}
	add(fsFlags, idTrayFullscreen, a.ui("全屏自动避让", "Yield to fullscreen"))
	add(mfString, idTraySettings, a.ui("设置", "Settings"))
	call(appendMenu, menu, mfSeparator, 0, 0)
	add(mfString, idTrayQuit, a.ui("退出程序", "Quit"))
	pt := cursorPosition()
	call(setForegroundWindow, a.buddy)
	cmd := call(trackPopupMenu, menu, tpmRightButton|tpmNonotify|tpmReturnCmd, signed(int(pt.X)), signed(int(pt.Y)), 0, a.buddy, 0)
	call(postMessage, a.buddy, 0, 0, 0)
	switch cmd {
	case idTrayOpen:
		a.togglePanel()
	case idTrayReTop:
		a.prefs.Topmost = true
		a.manualTopOverride = true
		a.prefs.save()
		a.enforceTopmost(true)
	case idTrayFullscreen:
		a.prefs.FullscreenYield = !a.prefs.FullscreenYield
		a.manualTopOverride = false
		a.prefs.save()
		a.enforceTopmost(true)
	case idTraySettings:
		a.showSettings()
	case idTrayQuit:
		call(postMessage, a.buddy, wmClose, 0, 0)
	}
}

func (a *application) release() {
	a.companionClock.close()
	a.stopInsertion()
	if !a.historySave.IsZero() {
		a.prefs.save()
	}
	if a.buddy != 0 {
		call(killTimer, a.buddy, 1)
		if a.hotkeyID != 0 {
			call(unregisterHotKey, a.buddy, a.hotkeyID)
		}
		call(shellNotify, 2, uintptr(unsafe.Pointer(&a.tray)))
	}
	a.releaseLyricWindow()
	a.destroyPanel()
	if a.buddy != 0 && call(isWindow, a.buddy) != 0 {
		call(destroyWindow, a.buddy)
	}
	a.stopTapeAudio()
	a.buddyDIB.release()
	a.draw.dispose()
}

func buddyProcedure(window, msg, w, l uintptr) uintptr {
	a := app
	if msg == a.taskbarMsg && msg != 0 {
		a.addTray()
		a.enforceTopmost(true)
		return 0
	}
	switch msg {
	case wmMouseActivate:
		return 3 // MA_NOACTIVATE, so the caret in the other app stays available.
	case wmEraseBackground:
		return 1
	case wmTimer:
		if w == insertionTimer {
			a.processInsertion(time.Now())
		} else if w == headerTimerID {
			now := time.Now()
			a.syncHeaderTimer(now)
			if a.opened {
				if a.draw != nil {
					a.draw.dirty = true
				}
				a.requestFrame()
			}
		} else {
			a.tick(time.Now())
		}
		return 0
	case wmBuddyFrame:
		if !a.quit {
			now := time.Now()
			a.updateBuddy(now)
			a.advanceAlertToast(now)
			a.advancePanel(now)
			a.updateLyricOverlay(now)
		}
		a.companionClock.queued.Store(false)
		return 0
	case wmInsertion:
		a.processInsertion(time.Now())
		return 0
	case wmPickerReplay:
		a.replayPickerKey()
		return 0
	case wmEndHandoff:
		if a.pending != nil {
			a.failInsertion(a.pending, false, time.Now())
		}
		return 0
	case wmHotkey:
		if w == a.hotkeyID {
			if a.recording {
				a.applyShortcut(a.prefs.Shortcut)
			} else {
				a.usePanelShortcut()
			}
		}
		return 0
	case wmReopen:
		a.togglePanel()
		return 0
	case wmTray:
		switch l {
		case wmLButtonUp:
			if a.opened {
				a.hidePanel()
			} else {
				a.openPanel(true, true)
			}
		case wmRButtonUp:
			a.showTrayMenu()
		}
		return 0
	case wmLButtonDown:
		a.pointerStart = cursorPosition()
		bounds := windowBounds(a.buddy)
		a.windowStart = point{bounds.Left, bounds.Top}
		a.pressed = true
		if !a.dock.parked() {
			a.dock.holdIdle = false
			a.companion.press(time.Now())
		}
		call(setCapture, window)
		return 0
	case wmMouseMove:
		a.moveBuddy()
		return 0
	case wmLButtonUp:
		if a.pressed {
			dragged := a.dragging
			a.pressed, a.dragging = false, false
			call(releaseCapture)
			if dragged {
				bounds := windowBounds(a.buddy)
				a.prefs.Positioned, a.prefs.X, a.prefs.Y = true, int(bounds.Left), int(bounds.Top)
				a.prefs.save()
				if a.opened {
					a.layoutPanel()
				}
				a.enforceTopmost(true)
			} else if a.dock.parked() {
				a.dock.reveal(time.Now(), false)
				a.inhibitHover = true
				a.companion.reaction = 0
			} else if a.opened && a.preview {
				a.focusPanel()
			} else {
				a.togglePanel()
			}
		}
		return 0
	case wmCaptureChanged, wmCancelMode:
		a.dragging, a.pressed = false, false
	case wmRButtonUp:
		a.showSettings()
		return 0
	case wmActivateApp:
		a.enforceTopmost(false)
		return 0
	case wmDPIChanged:
		if !a.dragging {
			a.dock = companionDock{}
			a.positionBuddy()
			if a.opened {
				a.layoutPanel()
			}
			a.enforceTopmost(true)
		}
		return 0
	case wmDisplayChange:
		a.dock = companionDock{}
		a.positionBuddy()
		if a.opened {
			a.layoutPanel()
		}
		if a.tray.Window != 0 {
			a.tray.Icon = a.notificationIcon()
			call(shellNotify, 1, uintptr(unsafe.Pointer(&a.tray)))
		}
		a.enforceTopmost(true)
		return 0
	case wmClose:
		a.quit = true
		call(postQuit, 0)
		return 0
	case wmDestroy:
		call(postQuit, 0)
		return 0
	}
	return call(defWindow, window, msg, w, l)
}

func (a *application) positionBuddy() {
	if a.buddy == 0 {
		return
	}
	where := cursorPosition()
	if a.prefs.Positioned {
		where = point{int32(a.prefs.X + buddyWidth/2), int32(a.prefs.Y + buddyHeight/2)}
	}
	area := workArea(monitorForPoint(where))
	a.buddyDPI = monitorDPI(monitorForPoint(where))
	width, height := a.buddyPixels()
	x := int(area.Right) - width - 16
	y := int(area.Bottom) - height - 30
	if a.prefs.Positioned {
		x = clamp(a.prefs.X, int(area.Left), int(area.Right)-width)
		y = clamp(a.prefs.Y, int(area.Top), int(area.Bottom)-height)
	}
	call(setWindowPos, a.buddy, a.zOrder(), signed(x), signed(y), uintptr(width), uintptr(height), swpNoActivate)
	a.updateLyricOverlay(time.Now())
}

func (a *application) buddyPixels() (int, int) {
	return buddyWidth * max(a.buddyDPI, 96) / 96, buddyHeight * max(a.buddyDPI, 96) / 96
}

func (a *application) moveBuddy() {
	if !a.pressed {
		return
	}
	where := cursorPosition()
	dx, dy := int(where.X-a.pointerStart.X), int(where.Y-a.pointerStart.Y)
	dragThreshold := max(5, 5*max(a.buddyDPI, 96)/96)
	if !a.dragging && (absolute(dx) >= dragThreshold || absolute(dy) >= dragThreshold) {
		a.dragging = true
		a.dock.reveal(time.Now(), true)
		a.companion.lastDrag, a.companion.pressedAt = time.Time{}, time.Time{}
		if a.preview {
			a.hidePanel()
		}
	}
	if !a.dragging {
		return
	}
	monitor := monitorForPoint(where)
	a.buddyDPI = monitorDPI(monitor)
	width, height := a.buddyPixels()
	area := workArea(monitor)
	x := clamp(int(a.windowStart.X)+dx, int(area.Left), int(area.Right)-width)
	y := clamp(int(a.windowStart.Y)+dy, int(area.Top), int(area.Bottom)-height)
	before := windowBounds(a.buddy)
	dpiScale := float64(max(a.buddyDPI, 96)) / 96
	a.companion.drag(float64(x-int(before.Left))/dpiScale, float64(y-int(before.Top))/dpiScale, time.Now())
	call(setWindowPos, a.buddy, a.zOrder(), signed(x), signed(y), uintptr(width), uintptr(height), swpNoActivate)
}

func (a *application) layoutPanel() {
	anchor := windowBounds(a.buddy)
	monitor := windowMonitor(a.buddy)
	area := workArea(monitor)
	a.panelScale = min(float64(monitorDPI(monitor))/96,
		float64(area.Right-area.Left-10)/panelWidth, float64(area.Bottom-area.Top-10)/panelHeight)
	a.draw.resize(a.panelScale)
	d := a.draw
	width, height := d.px(panelWidth), d.px(panelHeight)
	x, y := panelPosition(box{int(area.Left), int(area.Top), int(area.Right - area.Left), int(area.Bottom - area.Top)},
		box{int(anchor.Left), int(anchor.Top), int(anchor.Right - anchor.Left), int(anchor.Bottom - anchor.Top)},
		width, height, d.px(8))
	call(setWindowPos, a.panel, a.zOrder(), signed(x), signed(y), uintptr(width), uintptr(height), swpNoActivate)

	points := panelContour()
	for i, p := range points {
		points[i] = point{int32(d.px(int(p.X))), int32(d.px(int(p.Y)))}
	}
	region := call(createPolygonRgn, uintptr(unsafe.Pointer(&points[0])), uintptr(len(points)), 1)
	if call(setWindowRgn, a.panel, region, 1) == 0 {
		call(deleteObject, region)
	}
	a.panelTilt = panelTilt{}
	if a.followsPointer() {
		a.panelTilt = a.pickerMotion.pointerTilt(time.Now())
	}
	a.positionSearchEdit()
	call(sendMessage, a.edit, wmSetFont, d.font(16, 400, false), 1)
	if a.memoTimeEdit != 0 {
		call(sendMessage, a.memoTimeEdit, wmSetFont, d.font(15, 600, true), 1)
	}
	a.formatEditors(true)
}

func (a *application) tick(now time.Time) {
	if a.quit {
		return
	}
	if a.pending == nil && !a.historySave.IsZero() && !now.Before(a.historySave) {
		a.prefs.save()
		a.historySave = time.Time{}
	}
	if len(a.resumeKeys) != 0 && !now.Before(a.resumeUntil) {
		a.resumeKeys = nil
	}
	if !a.opened {
		a.captureDestination(call(getForegroundWindow), false)
	}
	if a.lastTopmostCheck.IsZero() || now.Sub(a.lastTopmostCheck) >= time.Second {
		a.lastTopmostCheck = now
		fs := isForegroundFullscreen(a.buddy, a.panel)
		if !fs {
			a.manualTopOverride = false
		}
		changed := fs != a.fullscreenPaused
		a.fullscreenPaused = fs
		a.enforceTopmost(changed)
	}
	a.advanceConversion(now)
	a.pollMemoReminders(now)
	a.pollShortcut()
	position := cursorPosition()
	buddyBounds := windowBounds(a.buddy)
	overBuddy := buddyBounds.contains(position) && a.buddyHit(position, buddyBounds)
	if overBuddy != a.inside {
		a.inside = overBuddy
		a.hoverSince = now
	}
	if !overBuddy {
		a.inhibitHover = false
	}
	a.updateDock(now, position, buddyBounds, overBuddy)
	if a.prefs.OpenOnHover && !a.dock.parked() && !a.dock.holdIdle && !a.opened && overBuddy && !a.inhibitHover &&
		!a.pressed && !a.dragging && a.pending == nil && now.Sub(a.hoverSince) >= 270*time.Millisecond {
		a.openPanel(false, false)
	}

	a.pickerHover = a.opened && windowBounds(a.panel).contains(position)
	if a.opened {
		overPanel := a.pickerHover
		if overPanel {
			call(screenToClient, a.panel, uintptr(unsafe.Pointer(&position)))
			a.trackPanelPointer(position, now)
		} else {
			a.trackPanelPointer(point{-1, -1}, now)
		}
		if a.preview {
			if overPanel || overBuddy {
				a.outsideSince = time.Time{}
			} else if a.outsideSince.IsZero() {
				a.outsideSince = now
			} else if now.Sub(a.outsideSince) >= 430*time.Millisecond {
				a.hidePanel()
			}
		}
	}
}

func (a *application) advancePanel(now time.Time) {
	if a.memos.timer.running {
		a.stepMemoTimer(now)
	}
	a.stepTapeDeck(now)
	if !a.opened {
		return
	}
	running := a.panelTrans.active || a.navDrawerTween.active(now) || a.clickFlashActive(now) || a.switchTweensActive(now) ||
		a.tapeDeckAnimating(now) || a.memos.animating(now, a.prefs.ReduceMotion) || a.converting && now.Sub(a.convert.copied) < tileFlashDuration || a.pickerMotion.pointerX.active(now) || a.pickerMotion.pointerY.active(now) ||
		a.pickerMotion.tilesAnimating(now, a.prefs.ReduceMotion) ||
		!a.prefs.ReduceMotion && a.pickerMotion.active(now)
	a.syncHeaderTimer(now)
	ambientTick := !a.prefs.ReduceMotion && !a.settings && !a.standby && now.Sub(a.lastAmbient) >= 48*time.Millisecond
	if running || a.panelAnimating || a.pointerPending || ambientTick {
		a.pointerPending = false
		a.requestFrame()
	}
	a.panelAnimating = running
}

func (a *application) usePanelShortcut() {
	if !a.opened {
		a.openPanel(true, false)
	} else if a.pending == nil && call(getForegroundWindow) != a.panel {
		a.focusPanel()
	} else {
		a.hidePanel()
		return
	}
	if a.opened && a.prefs.EdgeHide {
		a.dock.showForPanel(time.Now())
	}
}

func (a *application) togglePanel() {
	if a.opened {
		a.hidePanel()
	} else {
		a.openPanel(true, false)
	}
}

func (a *application) showSettings() {
	if a.pending != nil {
		return
	}
	if !a.opened {
		a.openPanel(true, false)
	}
	if a.opened {
		a.changeSettings(true)
		a.focusPanel()
	}
}

func (a *application) openPanel(activate, fromTray bool) {
	if !a.createPanel() {
		a.inhibitHover = true
		tell(a.buddy, a.title(), a.ui("创建符号面板失败", "Could not open the symbol panel."))
		return
	}
	a.target = destination{}
	a.captureDestination(call(getForegroundWindow), fromTray)
	initSec := a.prefs.initialSection()
	openMemo := initSec == launchMemo
	openDeck := initSec == launchDeck
	a.opened, a.preview, a.settings, a.standby, a.converting, a.memoMode, a.deckMode = true, !activate, false, false, false, openMemo, openDeck
	a.navDrawerMode = navDrawerClosed
	a.navDrawerTween.jump(0)
	a.panelTrans.active = false
	a.memos.rightView = memoViewList
	a.memos.resetDetailMotion()
	a.memos.worldAddOpen = false
	a.memos.dailyEditOpen = false
	a.memos.editingHabitID = ""
	a.memos.editingEventID = ""
	a.memos.calendarOpen = false
	a.memos.catManageOpen = false
	a.memos.catEditIdx = -1
	a.memos.rightSlide.jump(1)
	a.memos.filterDropdownOpen = false
	a.memos.filter()
	a.hoverX, a.hoverY = -1, -1
	a.panelPointer, a.panelTilt = point{-1, -1}, panelTilt{}
	a.outsideSince = time.Time{}
	a.status = ""
	a.category, a.query = "recent", ""
	a.wheel, a.categoryWheelDelta = 0, 0
	a.syncEdit("")
	a.updateSearchCue()
	now := time.Now()
	a.pickerMotion.begin(now)
	a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, true)
	a.layoutPanel()
	a.refresh(false)
	if a.memoMode {
		a.pickerMotion.categoryScroll.jump(0)
		a.pickerMotion.rail.jump(float64(a.memos.subTab))
	}
	if a.converting {
		if !a.createEditors() {
			a.converting = false
			a.status = a.ui("无法创建文字输入框", "Could not create editor")
		} else {
			a.restartPanel(time.Now())
		}
	}
	a.showFields()
	call(setLayeredAlpha, a.panel, 0, 255, 2)
	showMode := uintptr(swShowNoActivate)
	if activate {
		showMode = swShow
	}
	call(showWindow, a.panel, showMode)
	a.redraw()
	if activate {
		a.activatePicker()
	}
	call(updateWindow, a.panel)
	a.enforceTopmost(true)
}

func (a *application) focusPanel() {
	if a.pending == nil {
		a.captureDestination(call(getForegroundWindow), false)
	}
	a.activatePicker()
}

func (a *application) activatePicker() {
	call(setForegroundWindow, a.panel)
	if call(getForegroundWindow) == a.panel {
		a.preview = false
		call(setFocus, a.fieldFocus())
		if !a.settings && !a.converting {
			a.schedulePickerReplay()
		}
	}
	a.redraw()
}

func (a *application) hidePanel() {
	if a.opened {
		if !a.settings && !a.standby && !a.converting {
			sec := launchSymbol
			if a.memoMode {
				sec = launchMemo
			} else if a.deckMode {
				sec = launchDeck
			}
			if a.prefs.LastSection != sec {
				a.prefs.LastSection = sec
				a.prefs.save()
			}
		}
		a.opened = false
		a.inhibitHover = true
		a.preview, a.standby, a.memoMode, a.deckMode, a.composing, a.recording = false, false, false, false, false, false
	a.navDrawerMode = navDrawerClosed
	a.navDrawerTween.jump(0)
	a.panelTrans.active = false
		a.memos.rightView = memoViewList
		a.memos.worldAddOpen = false
		a.memos.dailyEditOpen = false
		a.memos.editingHabitID = ""
		a.memos.editingEventID = ""
		a.memos.calendarOpen = false
		a.memos.catManageOpen = false
		a.memos.catEditIdx = -1
		a.memos.filterDropdownOpen = false
		if a.pending != nil {
			a.preserveOutput(a.pending.glyphs, a.ui("面板已收起", "Picker closed"), time.Now())
		}
		a.stopInsertion()
		a.resumeKeys = nil
		a.panelAnimating, a.pointerPending = false, false
		a.destroyPanel()
		a.dock.closePanel(time.Now())
		a.enforceTopmost(false)
	}
}

func clamp(value, low, high int) int {
	return min(max(value, low), max(low, high))
}

func absolute(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
