package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPreferenceUpgradeAndReopen(t *testing.T) {
	temp := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", temp)
	} else {
		t.Setenv("XDG_CONFIG_HOME", temp)
	}
	path := preferencePath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	old := []byte(`{"open_on_hover":true,"topmost":false,"positioned":true,"x":53,"y":72,"recent":["📚"]}`)
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	prefs := loadPreferences(false)
	if prefs.Language != "zh" || prefs.Shortcut != defaultShortcut ||
		!prefs.OpenOnHover || !prefs.FollowCursor || prefs.EdgeHide || prefs.Topmost || !prefs.Positioned || prefs.X != 53 ||
		len(prefs.History) != 1 || prefs.History[0] != "📚" {
		t.Fatalf("old preferences did not migrate: %+v", prefs)
	}
	prefs.Language = "en"
	prefs.EdgeHide = true
	prefs.FollowCursor = false
	prefs.Shortcut = shortcut{Modifiers: modControl | modShift, Key: 'Q'}
	prefs.save()
	reopened := loadPreferences(false)
	if reopened.Language != "en" || reopened.Shortcut != prefs.Shortcut ||
		!reopened.EdgeHide || reopened.FollowCursor || !reopened.Positioned || reopened.Y != 72 {
		t.Fatalf("preferences did not survive reopen: %+v", reopened)
	}
}

func TestConfigurableShortcutValidation(t *testing.T) {
	valid := []shortcut{
		defaultShortcut, {modAlt | modShift, 'K'}, {modControl | modShift, 'Q'},
		{modWin, 'B'}, {0, 0x77},
	}
	for _, choice := range valid {
		if !choice.valid() {
			t.Errorf("expected valid shortcut: %v", choice)
		}
	}
	invalid := []shortcut{{0, 'Q'}, {modShift, 'Q'}, {modControl, 0x7B}, {0x20, 'Q'}}
	for _, choice := range invalid {
		if choice.valid() {
			t.Errorf("expected invalid shortcut: %v", choice)
		}
	}
	if label := valid[2].String(); label != "Ctrl+Shift+Q" {
		t.Fatalf("unexpected shortcut label %q", label)
	}
}

func TestThemeAndDirectionMigration(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", t.TempDir())
	} else {
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	}
	path := preferencePath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"recent":["📚"],"language":"en","edge_hide":true,"follow_cursor":false}`), 0600); err != nil {
		t.Fatal(err)
	}
	p := loadPreferences(false)
	if p.Light || !p.Highlight || p.Source != mainland || p.Target != common {
		t.Fatalf("defaults: %+v", p)
	}
	p.Light, p.Highlight, p.Source, p.Target = true, true, taiwan, hongKong
	p.save()
	p = loadPreferences(false)
	if p.Light || !p.Highlight || p.Source != taiwan || p.Target != hongKong || p.FollowCursor || !p.EdgeHide || p.Language != "en" || len(p.History) != 1 || p.History[0] != "📚" {
		t.Fatalf("restored: %+v", p)
	}
	p.Source, p.Target = 99, 99
	p.save()
	p = loadPreferences(false)
	if p.Source != mainland || p.Target != common {
		t.Fatal("corrupt direction was accepted")
	}
}

func TestHotkeyMapMigrationAndConflicts(t *testing.T) {
	temp := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", temp)
	} else {
		t.Setenv("XDG_CONFIG_HOME", temp)
	}
	path := preferencePath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	// Legacy JSON without hotkeys or fullscreen_yield should migrate cleanly.
	legacy := []byte(`{"shortcut":{"modifiers":6,"key":81}}`)
	if err := os.WriteFile(path, legacy, 0600); err != nil {
		t.Fatal(err)
	}
	p := loadPreferences(false)
	if !p.FullscreenYield {
		t.Fatal("expected FullscreenYield default true after migration")
	}
	if p.hotkeyFor(hotkeyToggle) != (shortcut{Modifiers: modControl | modShift, Key: 'Q'}) {
		t.Fatalf("legacy global shortcut lost: %+v", p.hotkeyFor(hotkeyToggle))
	}
	if p.hotkeyFor(hotkeySwitchMode).valid() || p.hotkeyFor(hotkeyCopy).valid() || p.hotkeyFor(hotkeySettings).valid() {
		t.Fatalf("expected non-toggle shortcuts to default empty: %+v", p.Hotkeys)
	}
	if p.AlertChannel != alertChannelToast {
		t.Fatalf("expected default alert channel toast, got %q", p.AlertChannel)
	}
	custom := shortcut{Modifiers: modAlt | modShift, Key: 'M'}
	p.setHotkey(hotkeySwitchMode, custom)
	if conflict := p.findHotkeyConflict(hotkeyCopy, custom); conflict != hotkeySwitchMode {
		t.Fatalf("expected conflict with %s, got %q", hotkeySwitchMode, conflict)
	}
	if conflict := p.findHotkeyConflict(hotkeySwitchMode, custom); conflict != "" {
		t.Fatalf("self should not conflict, got %q", conflict)
	}
	if conflict := p.findHotkeyConflict(hotkeyCopy, shortcut{}); conflict != "" {
		t.Fatalf("empty shortcut should never conflict, got %q", conflict)
	}
	p.AlertChannel = alertChannelSystem
	p.FullscreenYield = false
	p.save()
	reopened := loadPreferences(false)
	if reopened.FullscreenYield || reopened.AlertChannel != alertChannelSystem {
		t.Fatalf("expected prefs to persist: fs=%v ch=%q", reopened.FullscreenYield, reopened.AlertChannel)
	}
	if reopened.hotkeyFor(hotkeySwitchMode) != custom {
		t.Fatalf("custom panel hotkey did not persist: %+v", reopened.hotkeyFor(hotkeySwitchMode))
	}
	reopened.clearHotkey(hotkeySwitchMode)
	if reopened.hotkeyFor(hotkeySwitchMode).valid() {
		t.Fatal("clearHotkey did not unbind panel shortcut")
	}
	reopened.resetAllHotkeys()
	if reopened.hotkeyFor(hotkeyToggle) != defaultShortcut || reopened.hotkeyFor(hotkeySwitchMode).valid() {
		t.Fatal("resetAllHotkeys should restore only toggle default and leave others empty")
	}
}

func TestLaunchSectionPreferenceAndMemory(t *testing.T) {
	temp := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", temp)
	} else {
		t.Setenv("XDG_CONFIG_HOME", temp)
	}
	p := loadPreferences(false)
	if p.LaunchSection != launchLast || p.LastSection != launchSymbol || p.shouldOpenMemo() {
		t.Fatalf("unexpected default launch prefs: %+v", p)
	}
	p.LastSection = launchMemo
	if !p.shouldOpenMemo() {
		t.Fatal("expected launchLast + LastSection=memo to open memo")
	}
	p.LaunchSection = launchSymbol
	if p.shouldOpenMemo() {
		t.Fatal("expected launchSymbol to always open symbol")
	}
	p.LaunchSection = launchMemo
	p.LastSection = launchSymbol
	if !p.shouldOpenMemo() {
		t.Fatal("expected launchMemo to always open memo")
	}
	p.LaunchSection = launchLast
	p.LastSection = launchMemo
	p.save()
	reopened := loadPreferences(false)
	if reopened.LaunchSection != launchLast || reopened.LastSection != launchMemo || !reopened.shouldOpenMemo() {
		t.Fatalf("launch prefs did not survive save/load: %+v", reopened)
	}
}


func TestEndfieldBaselineAndNavOrderPersistence(t *testing.T) {
	temp := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", temp)
	} else {
		t.Setenv("XDG_CONFIG_HOME", temp)
	}
	p := loadPreferences(false)
	if p.Theme != themeEndfield {
		t.Fatalf("expected default theme %q, got %q", themeEndfield, p.Theme)
	}
	if got := p.navOrder(); len(got) != 4 || got[0] != navSymbol || got[1] != navMemo || got[2] != navDeck || got[3] != navSlot {
		t.Fatalf("unexpected default nav order: %v", got)
	}
	// Move SLOT 01 left into pinned slot 2 (index 2) and test launchDeck persistence
	if !p.moveNavModule(3, -1) {
		t.Fatal("expected moveNavModule(3, -1) to succeed")
	}
	p.LaunchSection = launchDeck
	p.LastSection = launchDeck
	p.Theme = themeRhineLab
	p.save()

	reopened := loadPreferences(false)
	if reopened.Theme != themeRhineLab {
		t.Fatalf("expected persisted Rhine Lab theme %q, got %q", themeRhineLab, reopened.Theme)
	}
	if reopened.initialSection() != launchDeck {
		t.Fatalf("expected initialSection=%q, got %q", launchDeck, reopened.initialSection())
	}
	if got := reopened.navOrder(); len(got) != 4 || got[2] != navSlot || got[3] != navDeck {
		t.Fatalf("reordered nav order did not persist: %v", got)
	}
	// Corrupt nav order must normalize cleanly with all 4 unique modules
	reopened.NavOrder = []string{navDeck, "invalid", navDeck}
	reopened.save()
	cleaned := loadPreferences(false)
	if got := cleaned.navOrder(); len(got) != 4 || got[0] != navDeck {
		t.Fatalf("corrupt nav order failed to normalize: %v", got)
	}
}
