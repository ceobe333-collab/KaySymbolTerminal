package main

const hotkeyNoRepeat = 0x4000

var recordableKeys = func() []uint16 {
	keys := make([]uint16, 0, 90)
	for key := uint16(1); key < 256; key++ {
		if shortcutKeyName(key) != "" {
			keys = append(keys, key)
		}
	}
	return keys
}()

func (a *application) bindShortcut(binding shortcut) bool {
	if a.hotkeyID != 0 && a.prefs.Shortcut == binding {
		return true
	}
	newID := uintptr(1)
	if a.hotkeyID == newID {
		newID = 2
	}
	if call(registerHotKey, a.buddy, newID, uintptr(binding.Modifiers)|hotkeyNoRepeat, uintptr(binding.Key)) == 0 {
		return false
	}
	if a.hotkeyID != 0 {
		call(unregisterHotKey, a.buddy, a.hotkeyID)
	}
	a.hotkeyID = newID
	a.prefs.setHotkey(hotkeyToggle, binding)
	return true
}

func (a *application) startShortcutRecording() {
	a.startShortcutRecordingFor(hotkeyToggle)
}

func (a *application) startShortcutRecordingFor(actionID string) {
	if actionID == "" {
		actionID = hotkeyToggle
	}
	a.focusPanel()
	a.recording = call(getForegroundWindow) == a.panel
	a.recordingAction = actionID
	a.shortcutStatus = ""
	a.shortcutConflict = false
	for _, key := range recordableKeys {
		a.shortcutHeld[key] = keyHeld(uintptr(key))
	}
	a.redraw()
}

func (a *application) stopShortcutRecording() {
	a.recording = false
	a.recordingAction = ""
	a.shortcutConflict = false
}

func (a *application) captureShortcut(key uintptr) {
	switch key {
	case vkEscape:
		a.stopShortcutRecording()
		a.shortcutStatus = ""
		a.redraw()
		return
	case 0x08, 0x2E: // Backspace / Delete clears non-toggle bindings
		if a.recordingAction != "" && a.recordingAction != hotkeyToggle {
			a.prefs.clearHotkey(a.recordingAction)
			a.prefs.save()
			a.stopShortcutRecording()
			a.shortcutStatus = a.ui("已清空该快捷键。", "Shortcut cleared.")
			a.redraw()
			return
		}
		a.shortcutConflict = true
		a.shortcutStatus = a.ui("呼出 / 收起面板必须保留一个快捷键。", "Global open/close hotkey cannot be empty.")
		a.redraw()
		return
	case vkShift, vkControl, vkMenu, vkLWin, vkRWin,
		0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5:
		return
	}

	a.recordShortcut(shortcut{Key: uint16(key), Modifiers: shortcutModifiers(keyboardActive)})
}

// Registered system shortcuts can consume WM_KEYDOWN. Sample only while
// the visible shortcut field is recording in the foreground.
func (a *application) pollShortcut() {
	if !a.recording || call(getForegroundWindow) != a.panel {
		return
	}
	for _, key := range recordableKeys {
		down := keyHeld(uintptr(key))
		pressed := down && !a.shortcutHeld[key]
		a.shortcutHeld[key] = down
		if pressed {
			if key == 0x08 || key == 0x2E {
				a.captureShortcut(uintptr(key))
				return
			}
			a.recordShortcut(shortcut{Key: key, Modifiers: shortcutModifiers(keyHeld)})
			return
		}
	}
}

func keyHeld(key uintptr) bool {
	return call(getAsyncKeyState, key)&0x8000 != 0
}

func shortcutModifiers(active func(uintptr) bool) uint16 {
	var flags uint16
	for _, modifier := range []struct {
		key  uintptr
		flag uint16
	}{{vkControl, modControl}, {vkMenu, modAlt}, {vkShift, modShift}, {vkLWin, modWin}, {vkRWin, modWin}} {
		if active(modifier.key) {
			flags |= modifier.flag
		}
	}
	return flags
}

func (a *application) matchPanelAction(key uint16, modifiers uint16) string {
	for _, act := range hotkeyActions {
		if act.Global || act.Reserved {
			continue
		}
		if a.prefs.hotkeyFor(act.ID).matches(key, modifiers) {
			return act.ID
		}
	}
	return ""
}

func (a *application) recordShortcut(binding shortcut) {
	if binding.Key < uint16(len(a.shortcutHeld)) {
		a.shortcutHeld[binding.Key] = true
	}
	if !binding.valid() {
		a.shortcutConflict = true
		a.shortcutStatus = a.ui("请使用 Ctrl、Alt、Win 组合键，或选择功能键。", "Use Ctrl, Alt, or Win with another key, or choose a function key.")
		a.redraw()
		return
	}
	actionID := a.recordingAction
	if actionID == "" {
		actionID = hotkeyToggle
	}
	if conflictID := a.prefs.findHotkeyConflict(actionID, binding); conflictID != "" {
		name := conflictID
		if act, ok := hotkeyActionByID(conflictID); ok {
			name = a.ui(act.ZH, act.EN)
		}
		a.shortcutConflict = true
		a.shortcutStatus = a.ui("与「"+name+"」冲突，请换一个组合键。", "Conflicts with \""+name+"\". Choose another shortcut.")
		a.redraw()
		return
	}
	if actionID == hotkeyToggle {
		a.applyShortcut(binding)
		return
	}
	a.prefs.setHotkey(actionID, binding)
	a.prefs.save()
	a.stopShortcutRecording()
	a.shortcutStatus = a.ui("快捷键已保存。", "Shortcut saved.")
	a.redraw()
}

func (a *application) applyShortcut(binding shortcut) {
	if conflictID := a.prefs.findHotkeyConflict(hotkeyToggle, binding); conflictID != "" {
		name := conflictID
		if act, ok := hotkeyActionByID(conflictID); ok {
			name = a.ui(act.ZH, act.EN)
		}
		a.shortcutConflict = true
		a.shortcutStatus = a.ui("与「"+name+"」冲突。原快捷键仍可用。", "Conflicts with \""+name+"\". Current shortcut kept.")
		a.redraw()
		return
	}
	if a.bindShortcut(binding) {
		a.stopShortcutRecording()
		a.prefs.save()
		a.shortcutStatus = a.ui("快捷键已保存。", "Shortcut saved.")
	} else if a.hotkeyID != 0 {
		a.shortcutConflict = true
		a.shortcutStatus = a.ui("该组合键已被系统或其他应用占用。原快捷键仍可用。", "Shortcut is used by the system or another app. Current shortcut kept.")
	} else {
		a.shortcutConflict = true
		a.shortcutStatus = a.ui("该组合键不可用或已被占用，请换其他组合。", "Shortcut unavailable or in use. Try another combination.")
	}
	a.redraw()
}

func (a *application) resetAllShortcuts() {
	oldToggle := a.prefs.Shortcut
	a.prefs.resetAllHotkeys()
	if !a.bindShortcut(defaultShortcut) {
		a.prefs.setHotkey(hotkeyToggle, oldToggle)
		a.stopShortcutRecording()
		a.prefs.save()
		a.shortcutConflict = true
		a.shortcutStatus = a.ui("面板快捷键已重置；默认呼出键被占用，保留原键。", "Panel keys reset; default global shortcut is in use.")
		a.redraw()
		return
	}
	a.stopShortcutRecording()
	a.prefs.save()
	a.shortcutStatus = a.ui("全部快捷键已恢复默认。", "All shortcuts reset to default.")
	a.redraw()
}
