package main

import (
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	msimg32  = syscall.NewLazyDLL("msimg32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	shcore   = syscall.NewLazyDLL("shcore.dll")
	winmm    = syscall.NewLazyDLL("winmm.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
)

func proc(dll *syscall.LazyDLL, name string) *syscall.LazyProc {
	return dll.NewProc(name)
}

//go:uintptrescapes
func call(p *syscall.LazyProc, args ...uintptr) uintptr {
	result, _, _ := p.Call(args...)
	return result
}

func textPointer(value string) *uint16 {
	data, _ := syscall.UTF16PtrFromString(value)
	return data
}

func signed(value int) uintptr { return uintptr(int64(value)) }
func lo(value uintptr) uint16  { return uint16(value) }
func hi(value uintptr) uint16  { return uint16(value >> 16) }

const (
	wmDestroy         = 0x0002
	wmActivate        = 0x0006
	wmSetFocus        = 0x0007
	wmKillFocus       = 0x0008
	wmPaint           = 0x000F
	wmClose           = 0x0010
	wmEraseBackground = 0x0014
	wmMouseActivate   = 0x0021
	wmActivateApp     = 0x001C
	wmCancelMode      = 0x001F
	wmWindowPosChanging = 0x0046
	gwlExStyle        = -20
	mfString          = 0x0000
	mfChecked         = 0x0008
	mfSeparator       = 0x0800
	tpmRightButton    = 0x0002
	tpmNonotify       = 0x0080
	tpmReturnCmd      = 0x0100
	idTrayOpen        = 1001
	idTrayReTop       = 1002
	idTrayFullscreen  = 1003
	idTraySettings    = 1004
	idTrayQuit        = 1005
	wmSetFont         = 0x0030
	wmDisplayChange   = 0x007E
	wmKeyDown         = 0x0100
	wmKeyUp           = 0x0101
	wmChar            = 0x0102
	wmSysKeyDown      = 0x0104
	wmIMEStart        = 0x010D
	wmIMEEnd          = 0x010E
	wmCommand         = 0x0111
	wmTimer           = 0x0113
	wmColorEdit       = 0x0133
	wmMouseMove       = 0x0200
	wmLButtonDown     = 0x0201
	wmLButtonUp       = 0x0202
	wmRButtonUp       = 0x0205
	wmMouseWheel      = 0x020A
	wmCaptureChanged  = 0x0215
	wmDropFiles       = 0x0233
	wmHotkey          = 0x0312
	wmDPIChanged      = 0x02E0
	wmTray            = 0x8001
	wmReopen          = 0x8002
	wmInsertion       = 0x8003
	wmEndHandoff      = 0x8004
	wmPickerReplay    = 0x8005
	wmBuddyFrame      = 0x8006

	wsPopup          = 0x80000000
	wsChild          = 0x40000000
	wsVisible        = 0x10000000
	wsClipChildren   = 0x02000000
	esAutoHScroll    = 0x0080
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExLayered      = 0x00080000
	wsExNoActivate   = 0x08000000
	swpNoSize        = 0x0001
	swpNoMove        = 0x0002
	swpNoZOrder      = 0x0004
	swpNoActivate    = 0x0010
	swpNoCopyBits    = 0x0100
	rdwInvalidate    = 0x0001
	rdwErase         = 0x0004
	rdwUpdateNow     = 0x0100
	rdwFrame         = 0x0400
	swHide           = 0
	swShowNoActivate = 4
	swShow           = 5

	vkLButton = 0x01
	vkRButton = 0x02
	vkTab     = 0x09
	vkReturn  = 0x0D
	vkShift   = 0x10
	vkControl = 0x11
	vkMenu    = 0x12
	vkEscape  = 0x1B
	vkPrior   = 0x21
	vkNext    = 0x22
	vkEnd     = 0x23
	vkHome    = 0x24
	vkLeft    = 0x25
	vkUp      = 0x26
	vkRight   = 0x27
	vkDown    = 0x28
	vkLWin    = 0x5B
	vkRWin    = 0x5C

	transparent  = 1
	dtLeft       = 0
	dtCenter     = 1
	dtRight      = 2
	dtVCenter    = 4
	dtWordBreak  = 16
	dtSingleLine = 32
	dtNoPrefix   = 0x800
	dtEllipsis   = 0x8000
	srccopy      = 0x00CC0020
)

var (
	// Windowing, message dispatch and focus.
	registerClass       = proc(user32, "RegisterClassExW")
	updateWindow        = proc(user32, "UpdateWindow")
	createWindow        = proc(user32, "CreateWindowExW")
	defWindow           = proc(user32, "DefWindowProcW")
	callWindow          = proc(user32, "CallWindowProcW")
	setWindowLong       = proc(user32, "SetWindowLongPtrW")
	destroyWindow       = proc(user32, "DestroyWindow")
	findWindow          = proc(user32, "FindWindowW")
	setForegroundWindow = proc(user32, "SetForegroundWindow")
	getForegroundWindow = proc(user32, "GetForegroundWindow")
	allowForeground     = proc(user32, "AllowSetForegroundWindow")
	getWindowThread     = proc(user32, "GetWindowThreadProcessId")
	getGUIThreadInfo    = proc(user32, "GetGUIThreadInfo")
	getClassName        = proc(user32, "GetClassNameW")
	getWindowLong       = proc(user32, "GetWindowLongPtrW")
	isWindow            = proc(user32, "IsWindow")
	isWindowUnicode     = proc(user32, "IsWindowUnicode")
	isWindowEnabled     = proc(user32, "IsWindowEnabled")
	isWindowVisible     = proc(user32, "IsWindowVisible")
	getAncestor         = proc(user32, "GetAncestor")
	windowFromPoint     = proc(user32, "WindowFromPoint")
	isIconic            = proc(user32, "IsIconic")

	getWindowRect = proc(user32, "GetWindowRect")

	screenToClient      = proc(user32, "ScreenToClient")
	setWindowPos        = proc(user32, "SetWindowPos")
	showWindow          = proc(user32, "ShowWindow")
	setWindowRgn        = proc(user32, "SetWindowRgn")
	setFocus            = proc(user32, "SetFocus")
	getFocus            = proc(user32, "GetFocus")
	setWindowsHook      = proc(user32, "SetWindowsHookExW")
	unhookWindows       = proc(user32, "UnhookWindowsHookEx")
	callNextHook        = proc(user32, "CallNextHookEx")
	getMessage          = proc(user32, "GetMessageW")
	translateMessage    = proc(user32, "TranslateMessage")
	dispatchMessage     = proc(user32, "DispatchMessageW")
	postMessage         = proc(user32, "PostMessageW")
	postQuit            = proc(user32, "PostQuitMessage")
	sendMessage         = proc(user32, "SendMessageW")
	sendMessageTimeout  = proc(user32, "SendMessageTimeoutW")
	sendInput           = proc(user32, "SendInput")
	getKeyState         = proc(user32, "GetKeyState")
	getKeyboardState    = proc(user32, "GetKeyboardState")
	setKeyboardState    = proc(user32, "SetKeyboardState")
	getAsyncKeyState    = proc(user32, "GetAsyncKeyState")
	getCursorPos        = proc(user32, "GetCursorPos")
	loadCursor          = proc(user32, "LoadCursorW")
	setCursor           = proc(user32, "SetCursor")
	setCapture          = proc(user32, "SetCapture")
	releaseCapture      = proc(user32, "ReleaseCapture")
	setTimer            = proc(user32, "SetTimer")
	killTimer           = proc(user32, "KillTimer")
	registerHotKey      = proc(user32, "RegisterHotKey")
	unregisterHotKey    = proc(user32, "UnregisterHotKey")
	registerWindowMsg   = proc(user32, "RegisterWindowMessageW")
	messageBoxW         = proc(user32, "MessageBoxW")
	systemParameters    = proc(user32, "SystemParametersInfoW")
	getSystemMetrics    = proc(user32, "GetSystemMetrics")
	getSystemMetricsDPI = proc(user32, "GetSystemMetricsForDpi")
	getSystemDPI        = proc(user32, "GetDpiForSystem")
	monitorFromWindow   = proc(user32, "MonitorFromWindow")
	monitorFromPoint    = proc(user32, "MonitorFromPoint")
	getMonitorInfo      = proc(user32, "GetMonitorInfoW")
	getDpiForMonitor    = proc(shcore, "GetDpiForMonitor")
	setDpiAwareness     = proc(user32, "SetProcessDpiAwarenessContext")
	setWindowText       = proc(user32, "SetWindowTextW")
	getWindowText       = proc(user32, "GetWindowTextW")
	getWindowTextLength = proc(user32, "GetWindowTextLengthW")

	// Drawing.
	getDC           = proc(user32, "GetDC")
	releaseDC       = proc(user32, "ReleaseDC")
	beginPaint      = proc(user32, "BeginPaint")
	endPaint        = proc(user32, "EndPaint")
	invalidateRect  = proc(user32, "InvalidateRect")
	redrawWindow    = proc(user32, "RedrawWindow")
	getClientRect   = proc(user32, "GetClientRect")
	fillRect        = proc(user32, "FillRect")
	drawText        = proc(user32, "DrawTextW")
	updateLayered   = proc(user32, "UpdateLayeredWindow")
	setLayeredAlpha = proc(user32, "SetLayeredWindowAttributes")
	createDC        = proc(gdi32, "CreateCompatibleDC")
	deleteDC        = proc(gdi32, "DeleteDC")

	createDIB        = proc(gdi32, "CreateDIBSection")
	deleteObject     = proc(gdi32, "DeleteObject")
	selectObject     = proc(gdi32, "SelectObject")
	getStockObject   = proc(gdi32, "GetStockObject")
	createSolidBrush = proc(gdi32, "CreateSolidBrush")
	createPen        = proc(gdi32, "CreatePen")
	createFont       = proc(gdi32, "CreateFontW")
	createPolygonRgn = proc(gdi32, "CreatePolygonRgn")
	polygon          = proc(gdi32, "Polygon")
	polyline         = proc(gdi32, "Polyline")
	saveDC           = proc(gdi32, "SaveDC")
	restoreDC        = proc(gdi32, "RestoreDC")
	gdiFlush         = proc(gdi32, "GdiFlush")
	intersectClip    = proc(gdi32, "IntersectClipRect")
	moveTo           = proc(gdi32, "MoveToEx")
	lineTo           = proc(gdi32, "LineTo")
	ellipse          = proc(gdi32, "Ellipse")
	setTextColor     = proc(gdi32, "SetTextColor")
	setBackground    = proc(gdi32, "SetBkColor")
	setBkMode        = proc(gdi32, "SetBkMode")
	bitBlt           = proc(gdi32, "BitBlt")
	alphaBlend       = proc(msimg32, "AlphaBlend")
	addFontMemory     = proc(gdi32, "AddFontMemResourceEx")
	addFontResourceEx = proc(gdi32, "AddFontResourceExW")

	// Clipboard, tray and process.
	openClipboard    = proc(user32, "OpenClipboard")
	emptyClipboard   = proc(user32, "EmptyClipboard")
	closeClipboard   = proc(user32, "CloseClipboard")
	setClipboardData = proc(user32, "SetClipboardData")
	globalAlloc      = proc(kernel32, "GlobalAlloc")
	globalLock       = proc(kernel32, "GlobalLock")
	globalUnlock     = proc(kernel32, "GlobalUnlock")
	globalFree       = proc(kernel32, "GlobalFree")
	getModule        = proc(kernel32, "GetModuleHandleW")
	getCurrentPID    = proc(kernel32, "GetCurrentProcessId")
	createMutex      = proc(kernel32, "CreateMutexW")
	closeHandle      = proc(kernel32, "CloseHandle")
	loadImage        = proc(user32, "LoadImageW")
	shellNotify      = proc(shell32, "Shell_NotifyIconW")
	createPopupMenu  = proc(user32, "CreatePopupMenu")
	appendMenu       = proc(user32, "AppendMenuW")
	trackPopupMenu   = proc(user32, "TrackPopupMenu")
	destroyMenu      = proc(user32, "DestroyMenu")
	messageBeep      = proc(user32, "MessageBeep")
	playSoundW       = proc(winmm, "PlaySoundW")
	mciSendStringW   = proc(winmm, "mciSendStringW")
	getOpenFileNameW      = proc(comdlg32, "GetOpenFileNameW")
	getSaveFileNameW      = proc(comdlg32, "GetSaveFileNameW")
	getTextExtentPoint32W = proc(gdi32, "GetTextExtentPoint32W")
	dragAcceptFiles  = proc(shell32, "DragAcceptFiles")
	dragQueryFileW   = proc(shell32, "DragQueryFileW")
	dragFinish       = proc(shell32, "DragFinish")
)

type point struct{ X, Y int32 }
type nativeSize struct{ Width, Height int32 }
type winRect struct{ Left, Top, Right, Bottom int32 }

func (r winRect) contains(p point) bool {
	return p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom
}

type windowClass struct {
	Size, Style                   uint32
	Callback                      uintptr
	ClassExtra, WindowExtra       int32
	Instance, Icon, Cursor, Brush uintptr
	MenuName, ClassName           *uint16
	SmallIcon                     uintptr
}

type message struct {
	Window         uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Point          point
	Private        uint32
}

type paintStruct struct {
	DC              uintptr
	Erase           int32
	Rect            winRect
	Restore, Update int32
	Reserved        [32]byte
}

type monitorInfo struct {
	Size       uint32
	Area, Work winRect
	Flags      uint32
}

type guiThreadInfo struct {
	Size, Flags                                        uint32
	Active, Focus, Capture, MenuOwner, MoveSize, Caret uintptr
	CaretRect                                          winRect
}

type trayIcon struct {
	Size                uint32
	Window              uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Balloon             [256]uint16
	Version             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

type keyboardInput struct {
	Kind        uint32
	_           uint32
	Key, Scan   uint16
	Flags, Time uint32
	_           uint32
	Extra       uintptr
	_           uint64
}

func utf16Text(value string) []uint16 {
	return append(utf16.Encode([]rune(value)), 0)
}

func tell(owner uintptr, title, message string) {
	call(messageBoxW, owner, uintptr(unsafe.Pointer(textPointer(message))), uintptr(unsafe.Pointer(textPointer(title))), 0x40)
}

func windowText(window uintptr) string {
	length := min(512, int(call(getWindowTextLength, window)))
	buffer := make([]uint16, length+1)
	n := call(getWindowText, window, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	return syscall.UTF16ToString(buffer[:n])
}

func keyboardActive(key uintptr) bool {
	return call(getKeyState, key)&0x8000 != 0
}

func heldModifiers() bool {
	for _, key := range []uintptr{vkControl, vkShift, vkMenu, vkLWin, vkRWin} {
		if call(getAsyncKeyState, key)&0x8000 != 0 {
			return true
		}
	}
	return false
}

func rootWindowAt(position point) uintptr {
	packed := uintptr(uint64(uint32(position.X)) | uint64(uint32(position.Y))<<32)
	return call(getAncestor, call(windowFromPoint, packed), 2)
}

func cursorPosition() point {
	var location point
	call(getCursorPos, uintptr(unsafe.Pointer(&location)))
	return location
}

func windowBounds(window uintptr) winRect {
	var bounds winRect
	call(getWindowRect, window, uintptr(unsafe.Pointer(&bounds)))
	return bounds
}

func monitorForPoint(location point) uintptr {
	return call(monitorFromPoint, uintptr(uint64(uint32(location.X))|uint64(uint32(location.Y))<<32), 2)
}

func workArea(monitor uintptr) winRect {
	var info monitorInfo
	info.Size = uint32(unsafe.Sizeof(info))
	if call(getMonitorInfo, monitor, uintptr(unsafe.Pointer(&info))) == 0 {
		return winRect{0, 0, 1280, 720}
	}
	return info.Work
}

func monitorDPI(monitor uintptr) int {
	var x, y uint32
	if getDpiForMonitor.Find() == nil && call(getDpiForMonitor, monitor, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y))) == 0 && x > 0 {
		return int(x)
	}
	return 96
}

func windowMonitor(window uintptr) uintptr {
	return call(monitorFromWindow, window, 2)
}

func writeClipboard(owner uintptr, value string) bool {
	units := utf16Text(value)
	memory := call(globalAlloc, 0x0002, uintptr(len(units)*2))
	if memory == 0 {
		return false
	}
	destination := call(globalLock, memory)
	if destination == 0 {
		call(globalFree, memory)
		return false
	}
	// GlobalLock returns the address of memory allocated by Windows.
	locked := *(*unsafe.Pointer)(unsafe.Pointer(&destination))
	copy(unsafe.Slice((*uint16)(locked), len(units)), units)
	call(globalUnlock, memory)
	if call(openClipboard, owner) == 0 {
		call(globalFree, memory)
		return false
	}
	defer call(closeClipboard)
	if call(emptyClipboard) == 0 || call(setClipboardData, 13, memory) == 0 {
		call(globalFree, memory)
		return false
	}
	return true
}

func sendUnicode(glyph string, tag uintptr) (count, total int) {
	units := utf16.Encode([]rune(glyph))
	events := make([]keyboardInput, 0, len(units)*2)
	for _, unit := range units {
		events = append(events,
			keyboardInput{Kind: 1, Scan: unit, Flags: 4},
			keyboardInput{Kind: 1, Scan: unit, Flags: 4 | 2},
		)
	}
	if len(events) != 0 {
		events[len(events)-1].Extra = tag
	}
	return sendKeyboard(events), len(events)
}

func sendKeyboard(events []keyboardInput) int {
	if len(events) == 0 {
		return 0
	}
	count := call(sendInput, uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(events[0]))
	runtime.KeepAlive(events)
	return int(count)
}

func isWindowTopmost(window uintptr) bool {
	if window == 0 || call(isWindow, window) == 0 {
		return false
	}
	return call(getWindowLong, window, signed(gwlExStyle))&wsExTopmost != 0
}

func monitorArea(monitor uintptr) (winRect, bool) {
	var info monitorInfo
	info.Size = uint32(unsafe.Sizeof(info))
	if call(getMonitorInfo, monitor, uintptr(unsafe.Pointer(&info))) == 0 {
		return winRect{}, false
	}
	return info.Area, true
}

func isForegroundFullscreen(buddy, panel uintptr) bool {
	fg := call(getForegroundWindow)
	if fg == 0 || fg == buddy || fg == panel || call(isWindowVisible, fg) == 0 || call(isIconic, fg) != 0 {
		return false
	}
	if isShellSurface(fg) || windowClassName(fg) == "windows.ui.core.corewindow" {
		return false
	}
	fgMon := windowMonitor(fg)
	if fgMon == 0 || fgMon != windowMonitor(buddy) {
		return false
	}
	area, ok := monitorArea(fgMon)
	if !ok {
		return false
	}
	bounds := windowBounds(fg)
	return bounds.Left <= area.Left && bounds.Top <= area.Top && bounds.Right >= area.Right && bounds.Bottom >= area.Bottom
}
