package main

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	handoffKeyboardCallback = syscall.NewCallback(handoffKeyboard)
	handoffMouseCallback    = syscall.NewCallback(handoffMouse)
)

type lowLevelKey struct {
	key, scan, flags, timestamp uint32
	extra                       uintptr
}

type deferredKey struct {
	key, scan uint16
	extended  bool
	modifiers uint16
}

// The hooks exist only during an outstanding foreground handoff. Keep keys
// intended for the picker out of the temporarily active target. Never persist
// these events, and let system shortcuts pass through.
func handoffKeyboard(code, message uintptr, data *lowLevelKey) uintptr {
	if r := app.pending; code == 0 && r != nil && data != nil {
		if data.extra == r.outputTag && r.outputTag != 0 {
			r.outputSeen = time.Now()
		} else if !r.interrupted && data.key < uint32(len(r.suppressed)) {
			if message == wmKeyUp && r.suppressed[data.key] {
				r.suppressed[data.key] = false
				return 1
			}
			foreground := call(getForegroundWindow)
			if message == wmKeyDown && (foreground == r.target.window || foreground == app.panel || foreground == 0) {
				key := uint16(data.key)
				mods := shortcutModifiers(keyHeld)
				if (shortcut{Modifiers: mods, Key: key}) != app.prefs.Shortcut && pickerKey(key, mods) {
					if !r.suppressed[key] || key != vkReturn {
						if len(r.keys) == 96 {
							// End a stalled handoff before the buffer can grow further.
							call(postMessage, app.buddy, wmEndHandoff, 0, 0)
							return 1
						}
						r.keys = append(r.keys, deferredKey{key, uint16(data.scan), data.flags&1 != 0, mods})
					}
					r.suppressed[key] = true
					return 1
				}
			}
		}
	}
	return call(callNextHook, 0, code, message, uintptr(unsafe.Pointer(data)))
}

func pickerKey(key, modifiers uint16) bool {
	if modifiers&(modWin|modAlt) != 0 {
		return false
	}
	if modifiers&modControl != 0 {
		switch key {
		case 'A', 'C', 'V', 'X', 'Z', 'Y', vkReturn, vkLeft, vkRight, vkHome, vkEnd, 0x08, 0x2E:
			return true
		}
		return false
	}
	switch key {
	case vkReturn, vkEscape, vkTab, vkLeft, vkRight, vkUp, vkDown, vkPrior, vkNext, vkHome, vkEnd, 0x08, 0x2D, 0x2E:
		return true
	}
	return key == 0x20 || key >= '0' && key <= '9' || key >= 'A' && key <= 'Z' ||
		key >= 0x60 && key <= 0x6F || key >= 0xBA && key <= 0xE2
}

// Mouse clicks outside the picker are explicit focus choices, including when
// the user clicks a different field of the same target application.
func handoffMouse(code, message uintptr, position *point) uintptr {
	if r := app.pending; code == 0 && r != nil && position != nil {
		switch message {
		case wmLButtonDown, 0x0204, 0x0207, 0x020B:
			top := rootWindowAt(*position)
			if top != app.panel && top != app.buddy {
				r.interrupted = true
				call(postMessage, app.buddy, wmInsertion, 0, 0)
			}
		}
	}
	return call(callNextHook, 0, code, message, uintptr(unsafe.Pointer(position)))
}

// A live key can arrive after the foreground switch but before the older
// picker keys have replayed. Merge it before TranslateMessage posts its text.
func (a *application) orderPickerKey(msg message) bool {
	if len(a.resumeKeys) == 0 || !a.opened || a.settings || a.converting || a.composing || msg.Message != wmKeyDown ||
		(msg.Window != a.panel && msg.Window != a.edit) || call(getForegroundWindow) != a.panel ||
		!time.Now().Before(a.resumeUntil) || len(a.resumeKeys) >= 96 {
		return false
	}
	key := uint16(msg.WParam)
	mods := shortcutModifiers(keyboardActive)
	if !pickerKey(key, mods) {
		return false
	}
	if key != vkReturn || msg.LParam&(1<<30) == 0 {
		a.resumeKeys = append(a.resumeKeys, deferredKey{key, uint16(msg.LParam>>16) & 0xff, msg.LParam&(1<<24) != 0, mods})
	}
	a.schedulePickerReplay()
	return true
}

func (a *application) keepPickerKeys(keys []deferredKey, now time.Time) {
	if len(keys) == 0 {
		return
	}
	a.resumeKeys = append(a.resumeKeys, keys...)
	a.resumeUntil = now.Add(3 * time.Second)
}

func (a *application) schedulePickerReplay() {
	if !a.replayScheduled && len(a.resumeKeys) != 0 {
		a.replayScheduled = call(postMessage, a.buddy, wmPickerReplay, 0, 0) != 0
	}
}

func (a *application) replayPickerKey() {
	a.replayScheduled = false
	if a.pending != nil || len(a.resumeKeys) == 0 || call(getForegroundWindow) != a.panel || a.settings || a.converting {
		return
	}
	if !time.Now().Before(a.resumeUntil) {
		a.resumeKeys = nil
		return
	}
	focus := call(getFocus)
	if focus != a.panel && focus != a.edit {
		return
	}
	key := a.resumeKeys[0]
	a.resumeKeys = a.resumeKeys[1:]
	var before [256]byte
	if call(getKeyboardState, uintptr(unsafe.Pointer(&before[0]))) != 0 {
		state := before
		for _, mod := range []struct {
			generic, left, right uintptr
			flag                 uint16
		}{{vkShift, 0xA0, 0xA1, modShift}, {vkControl, 0xA2, 0xA3, modControl}} {
			state[mod.generic], state[mod.left], state[mod.right] = 0, 0, 0
			if key.modifiers&mod.flag != 0 {
				state[mod.generic], state[mod.left] = 0x80, 0x80
			}
		}
		call(setKeyboardState, uintptr(unsafe.Pointer(&state[0])))
		// Translate on this GUI thread for the actual edit or list window. Any
		// posted WM_CHAR runs before the next buffered key is translated.
		msg := message{Window: focus, Message: wmKeyDown, WParam: uintptr(key.key), LParam: uintptr(key.scan)<<16 | 1}
		if key.extended {
			msg.LParam |= 1 << 24
		}
		call(translateMessage, uintptr(unsafe.Pointer(&msg)))
		call(dispatchMessage, uintptr(unsafe.Pointer(&msg)))
		call(setKeyboardState, uintptr(unsafe.Pointer(&before[0])))
	}
	a.schedulePickerReplay()
}
