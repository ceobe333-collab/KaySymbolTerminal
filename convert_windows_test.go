package main

import (
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Exercise actual Edit and Rich Edit controls under Windows. Never activate
// the panel or change the desktop clipboard, hotkeys or startup registration.
func TestNativeEditorRoundTrip(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t.Setenv("APPDATA", t.TempDir())
	previous := app
	a := &application{module: call(getModule, 0), draw: newDrawing(), panelScale: 1, prefs: loadPreferences(true), category: "recent", selected: -1}
	app = a
	defer func() { a.opened = false; a.draw.dispose(); applyPalette(false); app = previous }()
	cb := syscall.NewCallback(panelProcedure)
	if !a.register(panelClass, cb) {
		t.Fatal("panel class could not be registered")
	}
	defer call(proc(user32, "UnregisterClassW"), uintptr(unsafe.Pointer(textPointer(panelClass))), a.module)
	if !a.createPanel() {
		t.Fatal("no panel")
	}
	defer a.destroyPanel()
	a.opened = true
	a.prefs.FollowCursor = true
	a.panelTilt = panelTilt{.00002, .00003}
	a.pickerMotion.holdPointer(a.panelTilt)
	a.switchPanel(true)
	if a.panelTilt != (panelTilt{}) || a.pickerMotion.pointerTilt(time.Now()) != (panelTilt{}) || a.followsPointer() {
		t.Fatal("converter kept the tilt")
	}
	a.trackPanelPointer(point{850, 88}, time.Now())
	if a.pickerMotion.pointerTilt(time.Now().Add(time.Second)) != (panelTilt{}) {
		t.Fatal("converter resumed tracking")
	}
	c := &a.convert
	if !a.converting || !c.rich {
		t.Fatal("Rich Edit is unavailable")
	}
	await := func(want string) {
		t.Helper()
		until := time.Now().Add(4 * time.Second)
		for c.busy && time.Now().Before(until) {
			a.advanceConversion(time.Now())
			time.Sleep(time.Millisecond)
		}
		if c.busy || c.failure || c.formatFailed || c.result.text != want {
			t.Fatalf("conversion: %+v", c)
		}
		if got := normalizeLines(windowText(c.output)); got != want {
			t.Fatalf("Rich Edit readback %q, want %q", got, want)
		}
	}
	// EM_REPLACESEL, like typing and undo, raises EN_CHANGE on a multiline edit.
	insert := func(s string) {
		call(sendMessage, c.input, emSetSel, 0, signed(-1))
		call(sendMessage, c.input, 0xc2, 1, uintptr(unsafe.Pointer(textPointer(windowsLines(s)))))
	}
	insert("小刻🍯 软件+鼠标 和内存！\n{C:\\work} 1\t2\n💫这里")
	a.setPair(direction{mainland, taiwan})
	want := "小刻🍯 軟體+滑鼠 和記憶體！\n{C:\\work} 1\t2\n💫這裡"
	await(want)
	a.conversionClick(highlightKey.x+20, highlightKey.y+10)
	await(want)
	a.switchPanel(false)
	if !a.followsPointer() {
		t.Fatal("did not resume symbol tracking")
	}
	a.changeSettings(true)
	if a.followsPointer() {
		t.Fatal("tracking inside settings")
	}
	for i := range settingsSections {
		key := categoryItem(i, 0)
		a.panelClick(key.x+key.w/2, key.y+key.h/2, false)
		if a.settingsPage != i || a.pickerMotion.rail.target != float64(i) {
			t.Fatal("wrong settings section", i)
		}
	}
	a.panelClick(exitKey.x+1, exitKey.y+1, false)
	if a.settingsPage != aboutPage || !a.settings {
		t.Fatal("hidden controls leaked")
	}
	a.prefs.FollowCursor = false
	a.changeSettings(false)
	if a.followsPointer() {
		t.Fatal("disabled tracking resumed")
	}
	a.switchPanel(true)
	await(want)
	a.swapText()
	await("小刻🍯 软件+鼠标 和内存！\n{C:\\work} 1\t2\n💫这里")
	insert("軟體")
	a.advanceConversion(time.Now().Add(time.Second))
	insert("滑鼠")
	await("鼠标")
	a.conversionClick(clearTextKey.x+20, clearTextKey.y+10)
	await("")
}
