package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
)

const (
	launchLast          = "last"
	launchSymbol        = "symbol"
	launchMemo          = "memo"
	launchDeck          = "deck"
	alertChannelToast   = "toast"
	alertChannelSystem  = "system"
	currentHotkeySchema = 2
)

type preferences struct {
	FitWorkArea     bool                `json:"fit_work_area,omitempty"`
	BuddyMode       int                 `json:"buddy_mode,omitempty"`
	BarLeft         bool                `json:"bar_left,omitempty"`
	FixedLyrics     bool                `json:"fixed_lyrics,omitempty"`
	RegionTerms     bool                `json:"regional_terms"`
	Light           bool                `json:"light_theme,omitempty"`
	Highlight       bool                `json:"highlight_conversions"`
	Source          variant             `json:"source_variant"`
	Target          variant             `json:"target_variant"`
	OpenOnHover     bool                `json:"open_on_hover"`
	EdgeHide        bool                `json:"edge_hide"`
	Topmost         bool                `json:"topmost"`
	FullscreenYield bool                `json:"fullscreen_yield"`
	FollowCursor    bool                `json:"follow_cursor"`
	ReduceMotion    bool                `json:"reduce_motion"`
	HideBuddyLyrics bool                `json:"hide_buddy_lyrics,omitempty"`
	Language        string              `json:"language"`
	Theme           string              `json:"theme,omitempty"`
	NavOrder        []string            `json:"nav_order,omitempty"`
	LaunchSection   string              `json:"launch_section,omitempty"`
	LastSection     string              `json:"last_section,omitempty"`
	AlertChannel    string              `json:"alert_channel,omitempty"`
	HotkeySchema    int                 `json:"hotkey_schema,omitempty"`
	Shortcut        shortcut            `json:"shortcut"`
	Hotkeys         map[string]shortcut `json:"hotkeys,omitempty"`
	Positioned      bool                `json:"positioned"`
	X               int                 `json:"x"`
	Y               int                 `json:"y"`
	History         []string            `json:"recent"`
}

func preferencePath() string {
	if path, err := os.UserConfigDir(); err == nil {
		return filepath.Join(path, previewDir, "preferences.json")
	}
	return ""
}

func loadPreferences(reduceMotion bool) preferences {
	defaults := preferences{
		RegionTerms: true, Highlight: true, Source: mainland, Target: common,
		Topmost: false, FullscreenYield: true, FollowCursor: true, ReduceMotion: reduceMotion,
		Language: "zh", Theme: themeEndfield, NavOrder: defaultNavOrder(), LaunchSection: launchLast, LastSection: launchSymbol, AlertChannel: alertChannelToast, HotkeySchema: currentHotkeySchema, Shortcut: defaultShortcut, Hotkeys: defaultHotkeys(),
	}
	data, err := os.ReadFile(preferencePath())
	if err != nil {
		return defaults
	}
	result := defaults
	result.Hotkeys = nil
	if json.Unmarshal(data, &result) != nil {
		return defaults
	}
	if result.BuddyMode < 0 || result.BuddyMode > 2 {
		result.BuddyMode = 0
	}
	result.Light = false // P0 retains only the default Endfield theme.
	if result.Language != "en" {
		result.Language = "zh"
	}
	result.Theme = resolvedTheme(result.Theme)
	result.NavOrder = normalizeNavOrder(result.NavOrder)
	if result.LaunchSection != launchSymbol && result.LaunchSection != launchMemo && result.LaunchSection != launchDeck {
		result.LaunchSection = launchLast
	}
	if result.LastSection != launchMemo && result.LastSection != launchDeck {
		result.LastSection = launchSymbol
	}
	if result.AlertChannel != alertChannelSystem {
		result.AlertChannel = alertChannelToast
	}
	if !result.Source.valid() || !result.Target.valid() || result.Source == result.Target {
		result.Source, result.Target = mainland, common
	}
	if !result.Shortcut.valid() {
		result.Shortcut = defaultShortcut
	}
	normalized := defaultHotkeys()
	if result.Hotkeys != nil && result.HotkeySchema >= currentHotkeySchema {
		for _, act := range hotkeyActions {
			if b, ok := result.Hotkeys[act.ID]; ok && b.valid() {
				normalized[act.ID] = b
			}
		}
		if b, ok := result.Hotkeys[hotkeyToggle]; ok && b.valid() {
			result.Shortcut = b
		} else {
			normalized[hotkeyToggle] = result.Shortcut
		}
	} else if result.Hotkeys != nil {
		// One-time migration to v2.6.0: preserve custom global toggle key, clear others to unset.
		if b, ok := result.Hotkeys[hotkeyToggle]; ok && b.valid() {
			result.Shortcut = b
		}
		normalized[hotkeyToggle] = result.Shortcut
	} else {
		normalized[hotkeyToggle] = result.Shortcut
	}
	result.HotkeySchema = currentHotkeySchema
	result.Hotkeys = normalized
	if len(result.History) > 24 {
		result.History = result.History[:24]
	}
	return result
}

func (p preferences) initialSection() string {
	switch p.LaunchSection {
	case launchSymbol, launchMemo, launchDeck:
		return p.LaunchSection
	default:
		if p.LastSection == launchMemo || p.LastSection == launchDeck {
			return p.LastSection
		}
		return launchSymbol
	}
}

func (p preferences) shouldOpenMemo() bool {
	return p.initialSection() == launchMemo
}

func (p *preferences) navOrder() []string {
	return normalizeNavOrder(p.NavOrder)
}

func (p *preferences) moveNavModule(idx, delta int) bool {
	order := normalizeNavOrder(p.NavOrder)
	next := idx + delta
	if idx < 0 || idx >= len(order) || next < 0 || next >= len(order) || idx == next {
		return false
	}
	order[idx], order[next] = order[next], order[idx]
	p.NavOrder = order
	return true
}

func (p *preferences) hotkeyFor(id string) shortcut {
	if id == hotkeyToggle {
		if p.Shortcut.valid() {
			return p.Shortcut
		}
		return defaultShortcut
	}
	if p.Hotkeys != nil {
		if b, ok := p.Hotkeys[id]; ok && b.valid() {
			return b
		}
	}
	return shortcut{}
}

func (p *preferences) setHotkey(id string, binding shortcut) {
	if p.Hotkeys == nil {
		p.Hotkeys = defaultHotkeys()
	}
	p.Hotkeys[id] = binding
	p.HotkeySchema = currentHotkeySchema
	if id == hotkeyToggle {
		p.Shortcut = binding
	}
}

func (p *preferences) clearHotkey(id string) {
	if id == hotkeyToggle {
		return
	}
	if p.Hotkeys == nil {
		p.Hotkeys = defaultHotkeys()
	}
	p.Hotkeys[id] = shortcut{}
	p.HotkeySchema = currentHotkeySchema
}

func (p *preferences) findHotkeyConflict(id string, binding shortcut) string {
	if !binding.valid() {
		return ""
	}
	for _, act := range hotkeyActions {
		if act.ID == id {
			continue
		}
		existing := p.hotkeyFor(act.ID)
		if existing.valid() && existing == binding {
			return act.ID
		}
	}
	return ""
}

func (p *preferences) resetAllHotkeys() {
	p.Hotkeys = defaultHotkeys()
	p.Shortcut = defaultShortcut
	p.HotkeySchema = currentHotkeySchema
}

func (p *preferences) save() {
	p.Theme = resolvedTheme(p.Theme)
	path := preferencePath()
	if p.Hotkeys != nil {
		p.Hotkeys[hotkeyToggle] = p.Shortcut
	}
	saveDocument(path, p)
}

func (p *preferences) remember(glyphs ...string) {
	for _, glyph := range glyphs {
		p.History = slices.DeleteFunc(p.History, func(value string) bool { return value == glyph })
		p.History = append([]string{glyph}, p.History...)
		if len(p.History) > 24 {
			p.History = p.History[:24]
		}
	}
}
