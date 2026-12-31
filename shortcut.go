package main

import (
	"fmt"
	"strings"
)

const (
	modAlt     = 0x0001
	modControl = 0x0002
	modShift   = 0x0004
	modWin     = 0x0008
	modAll     = modAlt | modControl | modShift | modWin
)

const (
	hotkeyScopeGlobal  = "global"
	hotkeyScopeSymbol  = "symbol"
	hotkeyScopeMemo    = "memo"
	hotkeyScopeConvert = "convert"
)

var hotkeyScopes = [4]struct{ key, zh, en string }{
	{hotkeyScopeGlobal, "全局", "Global"},
	{hotkeyScopeSymbol, "符号面板", "Symbols"},
	{hotkeyScopeMemo, "备忘/计时", "Memos"},
	{hotkeyScopeConvert, "转换/扩展", "Convert"},
}

const (
	hotkeyToggle      = "toggle"
	hotkeySwitchMode  = "switch_mode"
	hotkeySettings    = "settings"
	hotkeyCopy        = "copy"
	hotkeySymbolPrev  = "symbol_prev"
	hotkeySymbolNext  = "symbol_next"
	hotkeyMemoNew     = "memo_new"
	hotkeyTimerToggle = "timer_toggle"
	hotkeyTimerReset  = "timer_reset"
	hotkeyDailyCheck  = "daily_check"
	hotkeyScriptTC    = "script_tc"
	hotkeyScriptHK    = "script_hk"
	hotkeyScriptTW    = "script_tw"
	hotkeyScriptCN    = "script_cn"
	hotkeyBuddyAction = "buddy_action"
)

type shortcut struct {
	Modifiers uint16 `json:"modifiers"`
	Key       uint16 `json:"key"`
}

type hotkeyAction struct {
	ID       string
	Scope    string
	ZH, EN   string
	Global   bool
	Reserved bool
	Default  shortcut
}

var defaultShortcut = shortcut{Modifiers: modControl | modAlt, Key: 0x20}

var hotkeyActions = []hotkeyAction{
	// Global scope (only hotkeyToggle keeps a default binding)
	{ID: hotkeyToggle, Scope: hotkeyScopeGlobal, ZH: "呼出 / 收起面板", EN: "Open / close panel", Global: true, Default: defaultShortcut},
	{ID: hotkeySwitchMode, Scope: hotkeyScopeGlobal, ZH: "切换符号 / 备忘", EN: "Switch Symbols / Memos"},
	{ID: hotkeySettings, Scope: hotkeyScopeGlobal, ZH: "打开 / 返回设置", EN: "Settings / back"},

	// Symbol panel scope
	{ID: hotkeyCopy, Scope: hotkeyScopeSymbol, ZH: "复制当前符号", EN: "Copy selected symbol"},
	{ID: hotkeySymbolPrev, Scope: hotkeyScopeSymbol, ZH: "上一页（预留）", EN: "Previous page (slot)", Reserved: true},
	{ID: hotkeySymbolNext, Scope: hotkeyScopeSymbol, ZH: "下一页（预留）", EN: "Next page (slot)", Reserved: true},

	// Memo / Timer scope (reserved slots ready for future wiring)
	{ID: hotkeyMemoNew, Scope: hotkeyScopeMemo, ZH: "新建备忘事件（预留）", EN: "New memo event (slot)", Reserved: true},
	{ID: hotkeyTimerToggle, Scope: hotkeyScopeMemo, ZH: "计时开始 / 暂停（预留）", EN: "Timer start / pause (slot)", Reserved: true},
	{ID: hotkeyTimerReset, Scope: hotkeyScopeMemo, ZH: "计时复位 / 计次（预留）", EN: "Timer reset / lap (slot)", Reserved: true},
	{ID: hotkeyDailyCheck, Scope: hotkeyScopeMemo, ZH: "日常一键打卡（预留）", EN: "Daily check-in (slot)", Reserved: true},

	// Convert / Extension scope
	{ID: hotkeyScriptTC, Scope: hotkeyScopeConvert, ZH: "目标：通用繁体", EN: "Output: TC"},
	{ID: hotkeyScriptHK, Scope: hotkeyScopeConvert, ZH: "目标：香港繁体", EN: "Output: HK"},
	{ID: hotkeyScriptTW, Scope: hotkeyScopeConvert, ZH: "目标：台湾繁体", EN: "Output: TW"},
	{ID: hotkeyScriptCN, Scope: hotkeyScopeConvert, ZH: "目标：大陆简体", EN: "Output: CN"},
	{ID: hotkeyBuddyAction, Scope: hotkeyScopeConvert, ZH: "桌宠互动触发（预留）", EN: "Companion interaction (slot)", Reserved: true},
}

func hotkeyActionsForScope(scope string) []hotkeyAction {
	out := make([]hotkeyAction, 0, 5)
	for _, act := range hotkeyActions {
		if act.Scope == scope {
			out = append(out, act)
		}
	}
	return out
}

func defaultHotkeys() map[string]shortcut {
	m := make(map[string]shortcut, len(hotkeyActions))
	for _, act := range hotkeyActions {
		m[act.ID] = act.Default
	}
	return m
}

func hotkeyActionByID(id string) (hotkeyAction, bool) {
	for _, act := range hotkeyActions {
		if act.ID == id {
			return act, true
		}
	}
	return hotkeyAction{}, false
}

func (s shortcut) valid() bool {
	if s.Modifiers & ^uint16(modAll) != 0 || shortcutKeyName(s.Key) == "" {
		return false
	}
	return s.Modifiers&(modAlt|modControl|modWin) != 0 || s.Key >= 0x70 && s.Key <= 0x87
}

func (s shortcut) matches(key uint16, modifiers uint16) bool {
	return s.valid() && s.Key == key && s.Modifiers == modifiers
}

func (s shortcut) String() string {
	if !s.valid() {
		return ""
	}
	parts := make([]string, 0, 5)
	for _, modifier := range []struct {
		flag uint16
		name string
	}{{modControl, "Ctrl"}, {modAlt, "Alt"}, {modShift, "Shift"}, {modWin, "Win"}} {
		if s.Modifiers&modifier.flag != 0 {
			parts = append(parts, modifier.name)
		}
	}
	return strings.Join(append(parts, shortcutKeyName(s.Key)), "+")
}

func hotkeyDisplayString(s shortcut, zh bool) string {
	if txt := s.String(); txt != "" {
		return txt
	}
	if zh {
		return "未设置"
	}
	return "Unset"
}

var shortcutKeyNames = map[uint16]string{
	0x08: "Backspace", 0x09: "Tab", 0x0D: "Enter", 0x20: "Space",
	0x21: "PgUp", 0x22: "PgDn", 0x23: "End", 0x24: "Home",
	0x25: "Left", 0x26: "Up", 0x27: "Right", 0x28: "Down", 0x2D: "Insert", 0x2E: "Delete",
	0x6A: "Num*", 0x6B: "Num+", 0x6D: "Num-", 0x6E: "Num.", 0x6F: "Num/",
	0xBA: ";", 0xBB: "=", 0xBC: ",", 0xBD: "-", 0xBE: ".", 0xBF: "/", 0xC0: "`",
	0xDB: "[", 0xDC: "\\", 0xDD: "]", 0xDE: "'",
}

func shortcutKeyName(key uint16) string {
	switch {
	case key >= 'A' && key <= 'Z', key >= '0' && key <= '9':
		return string(rune(key))
	case key >= 0x60 && key <= 0x69:
		return fmt.Sprintf("Num%d", key-0x60)
	case key >= 0x70 && key <= 0x87 && key != 0x7B:
		return fmt.Sprintf("F%d", key-0x6F)
	default:
		return shortcutKeyNames[key]
	}
}
