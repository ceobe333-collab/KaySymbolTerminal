package main

import (
	"fmt"
	"math"
	"time"
)

// Top-bar navigation module identifiers (user-reorderable; first 3 pinned on header, rest in expand drawer).
const (
	navSymbol = "symbol"
	navMemo   = "memo"
	navDeck   = "deck"
	navSlot   = "slot"
)

type navModuleSpec struct {
	ID        string
	ZH, EN    string
	Icon      string
	ExpandedW int
}

var navModuleCatalog = [4]navModuleSpec{
	{ID: navSymbol, ZH: "符号", EN: "Symbols", Icon: "glyph", ExpandedW: 88},
	{ID: navMemo, ZH: "备忘录", EN: "Memos", Icon: "memo", ExpandedW: 108},
	{ID: navDeck, ZH: "刻录台", EN: "Deck", Icon: "deck", ExpandedW: 104},
	{ID: navSlot, ZH: "SLOT 01", EN: "SLOT 01", Icon: "slot", ExpandedW: 100},
}

// Secondary tool entries listed directly in the SLOT / Expand dropdown (no intermediate standby page).
const (
	slotToolConvert   = "convert"
	slotToolCompanion = "companion_menu"
	slotToolFocus     = "focus_timer"
	slotToolPlugin    = "plugin_slot"
)

type slotToolSpec struct {
	ID             string
	Icon           string
	ZH, EN         string
	TagZH, TagEN   string
	Ready          bool
}

var slotSecondaryTools = [4]slotToolSpec{
	{ID: slotToolConvert, Icon: "swap", ZH: "简繁文字转换", EN: "Script Converter", TagZH: "直达", TagEN: "OPEN", Ready: true},
	{ID: slotToolCompanion, Icon: "slot", ZH: "桌宠互动菜单", EN: "Companion Menu", TagZH: "P4", TagEN: "P4", Ready: false},
	{ID: slotToolFocus, Icon: "bell", ZH: "专注番茄钟", EN: "Focus Timer", TagZH: "P4", TagEN: "P4", Ready: false},
	{ID: slotToolPlugin, Icon: "document", ZH: "扩展插件槽", EN: "Module Slot", TagZH: "P4", TagEN: "P4", Ready: false},
}

// rotaryArcValue maps pointer (x, y) around knob center (cx, cy) onto a 270-degree
// clockwise arc starting at 135 deg (bottom-left = 0.0) through 270 deg (top = 0.5)
// to 405 deg / 45 deg (bottom-right = 1.0), with center dead-zone protection and
// hysteresis clamping across the bottom 90-degree gap so values never wrap accidentally.
func rotaryArcValue(x, y int, cx, cy, prev float64) float64 {
	dx := float64(x) - cx
	dy := float64(y) - cy
	if math.Hypot(dx, dy) < 4.5 {
		return clamp01(prev)
	}
	deg := math.Atan2(dy, dx) * 180.0 / math.Pi
	if deg < 0 {
		deg += 360.0
	}
	// Relative clockwise angle from 135 deg (bottom-left): [0..270] is active sweep, (270..360) is bottom gap
	rel := math.Mod(deg-135.0+360.0, 360.0)
	if rel <= 270.0 {
		return clamp01(rel / 270.0)
	}
	// Bottom 90-degree dead-zone (270..360, midpoint 315 = straight down)
	if prev >= 0.55 && rel < 330.0 {
		return 1.0
	}
	if prev <= 0.45 && rel > 300.0 {
		return 0.0
	}
	if rel < 315.0 {
		return 1.0
	}
	return 0.0
}

func synthKnobCenter(i int) (float64, float64) {
	cell := synthKnobCellBox(i)
	return float64(cell.x) + float64(cell.w)*0.5, float64(cell.y) + 74.0
}

func defaultNavOrder() []string {
	return []string{navSymbol, navMemo, navDeck, navSlot}
}

func navModuleByID(id string) (navModuleSpec, bool) {
	for _, m := range navModuleCatalog {
		if m.ID == id {
			return m, true
		}
	}
	return navModuleSpec{}, false
}

// normalizeNavOrder returns a deduplicated 4-element slice containing every valid top-bar module.
func normalizeNavOrder(raw []string) []string {
	out := make([]string, 0, len(navModuleCatalog))
	seen := make(map[string]bool, len(navModuleCatalog))
	for _, id := range raw {
		if _, ok := navModuleByID(id); ok && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, m := range navModuleCatalog {
		if !seen[m.ID] {
			seen[m.ID] = true
			out = append(out, m.ID)
		}
	}
	return out
}

// ==============================================================================
// 3-Stage Deck Studio Single-Source-of-Truth Geometry (x=16..888, y=82..504)
// ==============================================================================
const (
	deckStageTape  = iota // 01: Hero Tape Deck + v3.2.1 Hover-Accordion Archive Rack
	deckStageSynth        // 02: Spacious Teenage Engineering Simplified Instrument
	deckStageBeat         // 03: Beginner Beat Maker + Side A/B Track Library
)

const (
	synthVoiceLead = iota
	synthVoiceBass
	synthVoicePad
	synthVoiceDrum
)

const (
	synthKnobCount   = 4
	synthSeqSteps    = 16
	synthSeqTracks   = 4
	synthSeqPatterns = 4
	synthStripKeys   = 12
	synthDrumPads    = 8
)

var (
	// Top 3-Segment Hardware Selector Rail + Independent Dual-Engine Quick Controls (y=82..118, h=36)
	deckSegRailBox    = box{16, 82, 594, 36}
	deckQuickTapePill = box{622, 82, 130, 36}
	deckQuickBeatPill = box{758, 82, 130, 36}

	// Stage 02: Spacious Teenage Engineering Simplified Synthesizer (x=16..888, y=128..504, 872x376)
	synthOledBox     = box{16, 128, 300, 124}
	synthRecBtn      = box{16, 258, 84, 30}
	synthLoopBtn     = box{106, 258, 66, 30}
	synthSaveBtn     = box{178, 258, 66, 30}
	synthClearRecBtn = box{250, 258, 66, 30}
	synthScaleBtn    = box{335, 300, 106, 34}
	synthJamBtn    = box{447, 300, 108, 34}
	synthStripBtn  = box{561, 300, 98, 34}
	synthOctDown   = box{665, 300, 24, 34}
	synthOctRead   = box{691, 300, 30, 34}
	synthOctUp     = box{723, 300, 24, 34}
	synthVolBar    = box{754, 300, 134, 34}
	synthKeybedBox = box{16, 346, 872, 158}

	// Stage 03: Left Beginner Beat Maker (502x376) + Right A/B Track Library (358x376)
	beatPanelBox     = box{16, 128, 502, 376}
	deckSeqPlayBtn   = box{28, 140, 102, 34}
	deckSeqBpmDown   = box{138, 140, 28, 34}
	deckSeqBpmRead   = box{168, 140, 62, 34}
	deckSeqBpmUp     = box{232, 140, 28, 34}
	deckSeqClearBtn  = box{452, 140, 54, 34}
	deckSeqCommitBtn = box{28, 452, 236, 36}

	trackPanelBox    = box{530, 128, 358, 376}
	deckSideABtn     = box{542, 140, 164, 34}
	deckSideBBtn     = box{712, 140, 164, 34}
	deckDropZoneHint = box{542, 434, 334, 56}
)

func deckSegBtnBox(idx int) box {
	return box{19 + idx*197, 85, 194, 30}
}

// Stage 02 Helpers
func synthKnobCellBox(i int) box {
	return box{328 + i*142, 128, 134, 160}
}

func synthVoiceBtn(v int) box {
	return box{16 + v*79, 300, 74, 34}
}

// Classic OP-1 10 spacious natural keys (82x142) + 7 recessed sharp keys inside 872x158 keybed.
func synthWhiteKeyBox(i int) box {
	return box{24 + i*86, 354, 82, 142}
}

var synthSharpAnchors = [7]int{0, 1, 3, 4, 5, 7, 8}

func synthBlackKeyBox(i int) box {
	leftW := synthWhiteKeyBox(synthSharpAnchors[i])
	return box{leftW.x + leftW.w - 22, 354, 48, 82}
}

// Simplified Strip Mode: 12 wide equal-width scale-locked keys (68x142) — zero black keys!
func synthStripKeyBox(i int) box {
	return box{22 + i*72, 354, 68, 142}
}

// Drum Mode: 2x4 spacious TE EP-133 industrial percussion pads (208x66).
func synthDrumPadBox(i int) box {
	col := i % 4
	row := i / 4
	return box{24 + col*216, 356 + row*74, 208, 66}
}

// Stage 03 Helpers
func deckSeqPatternBtn(pat int) box {
	return box{272 + pat*44, 140, 40, 34}
}

func deckSeqTrackLabelBox(tr int) box {
	return box{28, 188 + tr*62, 62, 54}
}

func deckSeqStepBox(track, step int) box {
	group := step / 4
	x := 98 + step*24 + group*6
	y := 188 + track*62
	return box{x, y, 22, 54}
}

func deckTrackRowBox(row int) box {
	return box{542, 188 + row*60, 326, 52}
}

func deckTrackMoveUpBtn(row int) box {
	r := deckTrackRowBox(row)
	return box{r.x + r.w - 50, r.y + 14, 20, 24}
}

func deckTrackRemoveBtn(row int) box {
	r := deckTrackRowBox(row)
	return box{r.x + r.w - 26, r.y + 14, 20, 24}
}

func sideBExportBtn(row int) box {
	r := deckTrackRowBox(row)
	return box{r.x + r.w - 76, r.y + 13, 44, 26}
}

func sideBDeleteBtn(row int) box {
	r := deckTrackRowBox(row)
	return box{r.x + r.w - 28, r.y + 13, 22, 26}
}

// Musical mapping for Endfield Industrial (D Dorian: D, E, F, G, A, B, C)
var (
	synthWhiteSemis = [10]int{0, 2, 4, 5, 7, 9, 11, 12, 14, 16}
	synthBlackSemis = [7]int{1, 3, 6, 8, 10, 13, 15}

	synthWhiteLabels = [10]string{"C", "D", "E", "F", "G", "A", "B", "C", "D", "E"}
	synthWhiteKeysPC = [10]string{"Z", "X", "C", "V", "B", "N", "M", ",", ".", "/"}
	synthBlackKeysPC = [7]string{"S", "D", "G", "H", "J", "L", ";"}

	endfieldScaleSemis = [12]int{2, 4, 5, 7, 9, 11, 12, 14, 16, 17, 19, 21} // D Dorian: D3..A4
	endfieldScaleNames = [12]string{"D3", "E3", "F3", "G3", "A3", "B3", "C4", "D4", "E4", "F4", "G4", "A4"}
	rhineScaleSemis    = [12]int{5, 7, 9, 11, 12, 14, 16, 17, 19, 21, 23, 24} // F Lydian: F3..C5 ("Just Another Inch Higher")
	rhineScaleNames    = [12]string{"F3", "G3", "A3", "B3", "C4", "D4", "E4", "F4", "G4", "A4", "B4", "C5"}
	rhineJamSemis      = [12]int{7, 9, 10, 12, 14, 15, 17, 19, 21, 22, 24, 26} // G Minor / Bb Major: G3..D5 ("Make a Little Room")
	rhineJamNames      = [12]string{"G3", "A3", "Bb3", "C4", "D4", "Eb4", "F4", "G4", "A4", "Bb4", "C5", "D5"}
	endfieldStripPC    = [12]string{"Z", "X", "C", "V", "B", "N", "M", ",", ".", "/", "Q", "W"}

	endfieldDrumNames = [8]struct{ ZH, Code, Sub string }{
		{"底鼓", "KICK", "强劲脉冲"},
		{"重低音", "SUB", "808 下潜"},
		{"工业拍", "CLAP", "金属瞬态"},
		{"钢板敲", "METAL", "FM 泛音"},
		{"闭镲", "C-HAT", "细碎节拍"},
		{"开镲", "O-HAT", "扫频延伸"},
		{"继电器", "RELAY", "机械滴答"},
		{"协议音", "PING", "终端提示"},
	}

	rhineDrumNames = [8]struct{ ZH, Code, Sub string }{
		{"暖底鼓", "KICK", "CR-78 复古"},
		{"模拟低音", "SUB", "暖木低频"},
		{"木质边击", "RIM", "实验室节拍"},
		{"复古军鼓", "SNARE", "柔和沙声"},
		{"柔和闭镲", "C-HAT", "轻盈摇摆"},
		{"沙锤", "SHAKE", "胶片律动"},
		{"电钢钟", "CHIME", "星际提示"},
		{"磁带噪", "TAPE", "开盘质感"},
	}

	endfieldKnobSpecs = [4]struct {
		Short, ZH, EN, HintZH, HintEN string
		Default                       float64
	}{
		{"PROTO", "金属泛音", "PROTOCOL", "增加电子锐度", "Metallic FM edge", 0.56},
		{"GRIT", "工业颗粒", "GRIT", "增加过载质感", "Industrial drive", 0.34},
		{"FILTER", "音色明暗", "FILTER", "调亮或调闷音色", "Bright / muffled", 0.72},
		{"SPACE", "空间回响", "SPACE", "延展尾音空间", "Air & decay tail", 0.42},
	}

	rhineKnobSpecs = [4]struct {
		Short, ZH, EN, HintZH, HintEN string
		Default                       float64
	}{
		{"WARMTH", "模拟暖度", "WARMTH", "复古电钢合唱", "Analog BBD chorus", 0.64},
		{"DRIFT", "磁带漂移", "DRIFT", "微抖晃胶片感", "Tape wow & flutter", 0.42},
		{"FILTER", "复古滤波", "FILTER", "12dB 暖色低通", "Warm analog tone", 0.68},
		{"SPACE", "星际混响", "SPACE", "板式空间余韵", "Vintage plate tail", 0.54},
	}

	synthVoiceSpecs = [4]struct{ Key, ZH, EN string }{
		{"1", "主音", "LEAD"},
		{"2", "低音", "BASS"},
		{"3", "氛围", "PAD"},
		{"4", "鼓点", "DRUM"},
	}

	rhineVoiceSpecs = [4]struct{ Key, ZH, EN string }{
		{"1", "电钢", "EP"},
		{"2", "模拟低音", "BASS"},
		{"3", "弦乐铺底", "STR"},
		{"4", "复古鼓机", "DRUM"},
	}
)

type synthThemeBank struct {
	knobs    [synthKnobCount]float64
	seqBPM   int
	seqPat   int
	patterns [synthSeqPatterns][synthSeqTracks][synthSeqSteps]uint8
}

func isNoteInThemeScale(themeID string, semi int) bool {
	_ = themeID
	// Both D Dorian (D E F G A B C) and F Lydian (F G A B C D E) use the natural diatonic pitch classes!
	pc := ((semi % 12) + 12) % 12
	switch pc {
	case 0, 2, 4, 5, 7, 9, 11:
		return true
	}
	return false
}

func isNoteInEndfieldScale(semi int) bool {
	return isNoteInThemeScale(themeEndfield, semi)
}

type synthState struct {
	themeID    string
	banks      [2]synthThemeBank
	enabled    bool
	volume     float64 // 0..1 independent synth master volume
	voice      int     // 0=LEAD, 1=BASS, 2=PAD, 3=DRUM
	scaleLock  bool
	jamSync    bool // Rhine Lab accompaniment sync: Gm/Bb · 120 BPM ("Make a Little Room")
	octave     int // -1, 0, +1
	stripMode  bool
	knobs      [synthKnobCount]float64
	dragKnob   int
	dragVol    bool

	lastKnobIdx int
	lastKnobAt  time.Time

	lastNoteName string
	lastNoteSemi int
	lastNoteAt   time.Time
	keyFlashAt   [17]time.Time

	seqRunning bool
	seqBPM     int
	seqPat     int
	seqStep    int
	seqLastAt  time.Time
	patterns   [synthSeqPatterns][synthSeqTracks][synthSeqSteps]uint8

	// Real-time Synth Sampler / Looper / Overdub State
	recActive     bool
	recStartedAt  time.Time
	recEvents     []synthRecEvent
	recLooping    bool
	recLoopStart  time.Time
	recLoopDurMs  int
	recLastTickMs int

	sideBTracks []sideBLoop
	sideBIdx    int
	sideBScroll int
}

func defaultRhineBank() synthThemeBank {
	b := synthThemeBank{seqBPM: 98, seqPat: 0}
	for i := range b.knobs {
		b.knobs[i] = rhineKnobSpecs[i].Default
	}
	// Pattern A: 98 BPM Vintage Lab Rhodes & CR-78 Swing ("Just Another Inch Higher" feel)
	for _, st := range []int{0, 6, 10, 14} {
		b.patterns[0][0][st] = 1
	}
	b.patterns[0][0][0] = 2
	for _, st := range []int{0, 7, 8, 14} {
		b.patterns[0][1][st] = 1
	}
	b.patterns[0][1][0] = 2
	b.patterns[0][2][0] = 2
	b.patterns[0][2][8] = 1
	for _, st := range []int{0, 8, 10} {
		b.patterns[0][3][st] = 2
	}
	for _, st := range []int{4, 12, 15} {
		b.patterns[0][3][st] = 1
	}
	// Pattern B: Orbital Stargaze (floating F Lydian chords)
	for _, st := range []int{0, 4, 11} {
		b.patterns[1][0][st] = 1
	}
	b.patterns[1][1][0] = 2
	b.patterns[1][1][12] = 1
	b.patterns[1][2][0] = 2
	b.patterns[1][2][8] = 2
	for _, st := range []int{0, 6, 12} {
		b.patterns[1][3][st] = 1
	}
	// Pattern C: Access OS Telemetry Pop
	for _, st := range []int{0, 3, 6, 9, 12} {
		b.patterns[2][0][st] = 1
	}
	b.patterns[2][0][0] = 2
	for _, st := range []int{0, 4, 8, 12} {
		b.patterns[2][1][st] = 1
		b.patterns[2][3][st] = 2
	}
	b.patterns[2][3][2] = 1
	b.patterns[2][3][10] = 1
	// Pattern D: 120 BPM Soul-Funk Motown Pocket ("Make a Little Room" Jam Sync)
	for _, st := range []int{0, 3, 6, 8, 11, 14} {
		b.patterns[3][0][st] = 1
	}
	b.patterns[3][0][0] = 2
	for _, st := range []int{0, 6, 8, 10, 14} {
		b.patterns[3][1][st] = 1
	}
	b.patterns[3][1][0] = 2
	b.patterns[3][2][0] = 2
	b.patterns[3][2][8] = 1
	for _, st := range []int{0, 4, 8, 12} {
		b.patterns[3][3][st] = 2
	}
	for _, st := range []int{2, 6, 10, 14} {
		b.patterns[3][3][st] = 1
	}
	return b
}

func newSynthState() synthState {
	s := synthState{
		themeID:     themeEndfield,
		enabled:     true,
		volume:      0.72,
		voice:       synthVoiceLead,
		scaleLock:   true,
		octave:      0,
		dragKnob:    -1,
		lastKnobIdx: -1,
		seqBPM:       120,
		recLoopDurMs: 4000,
	}
	for i := range s.knobs {
		s.knobs[i] = endfieldKnobSpecs[i].Default
	}
	// Pattern A: Endfield 120 BPM Industrial Pulse
	for _, st := range []int{0, 3, 6, 10, 12, 14} {
		s.patterns[0][0][st] = 1
	}
	s.patterns[0][0][0] = 2
	for _, st := range []int{0, 2, 4, 8, 10, 12} {
		s.patterns[0][1][st] = 1
	}
	s.patterns[0][1][0] = 2
	s.patterns[0][2][0] = 2
	s.patterns[0][2][8] = 1
	for _, st := range []int{0, 4, 8, 12} {
		s.patterns[0][3][st] = 2
	}
	for _, st := range []int{2, 6, 10, 14, 15} {
		s.patterns[0][3][st] = 1
	}
	// Pattern B: Minimal Wasteland Walk
	for _, st := range []int{0, 6, 12} {
		s.patterns[1][0][st] = 1
	}
	for _, st := range []int{0, 8} {
		s.patterns[1][1][st] = 2
		s.patterns[1][2][st] = 1
	}
	for _, st := range []int{0, 4, 10, 12} {
		s.patterns[1][3][st] = 1
	}
	// Pattern C: Driving Syncopated Protocol
	for _, st := range []int{0, 2, 6, 8, 11, 14} {
		s.patterns[2][0][st] = 1
	}
	s.patterns[2][0][8] = 2
	for _, st := range []int{0, 3, 8, 11} {
		s.patterns[2][1][st] = 2
	}
	for _, st := range []int{0, 4, 8, 12} {
		s.patterns[2][3][st] = 2
	}
	s.patterns[2][3][6] = 1
	s.patterns[2][3][14] = 1
	s.banks[0] = synthThemeBank{knobs: s.knobs, seqBPM: s.seqBPM, seqPat: s.seqPat, patterns: s.patterns}
	s.banks[1] = defaultRhineBank()
	saved := loadSynthRecordings()
	if len(saved) > 0 {
		s.sideBTracks = saved
	} else {
		s.sideBTracks = []sideBLoop{
			{
				ID:      "rec_init",
				Title:   "END-01 工业脉冲草稿 #1",
				ThemeID: themeEndfield,
				DurSec:  8,
				BPM:     120,
				Pattern: 0,
				Knobs:   s.knobs,
				Grid:    s.patterns[0],
				HasGrid: true,
			},
		}
	}
	return s
}

func (s *synthState) toggleRec(now time.Time) bool {
	if s.recActive {
		s.recActive = false
		if len(s.recEvents) > 0 {
			el := int(now.Sub(s.recStartedAt).Milliseconds())
			if el < 2000 {
				el = 2000
			}
			if el > 16000 {
				el = 16000
			}
			if !s.recLooping {
				s.recLoopDurMs = el
			}
		}
		return false
	}
	s.recActive = true
	if s.recLooping && s.recLoopDurMs >= 1000 {
		// Overdub onto running loop!
		s.recStartedAt = s.recLoopStart
	} else {
		s.recEvents = nil
		s.recStartedAt = now
		s.recLoopDurMs = 4000
	}
	return true
}

func (s *synthState) recordNoteEvent(voice, semi int, label string, now time.Time) {
	if !s.recActive {
		return
	}
	var offsetMs int
	if s.recLooping && s.recLoopDurMs >= 1000 {
		offsetMs = int(now.Sub(s.recLoopStart).Milliseconds()) % s.recLoopDurMs
	} else {
		offsetMs = int(now.Sub(s.recStartedAt).Milliseconds())
		if offsetMs > 16000 {
			s.toggleRec(now)
			return
		}
		if offsetMs+500 > s.recLoopDurMs {
			s.recLoopDurMs = min(16000, offsetMs+600)
		}
	}
	if len(s.recEvents) < 256 {
		s.recEvents = append(s.recEvents, synthRecEvent{
			OffsetMs: max(0, offsetMs),
			Voice:    voice,
			Semi:     semi,
			Label:    label,
		})
	}
}

func (s *synthState) toggleRecLoop(now time.Time) bool {
	if s.recLooping {
		s.recLooping = false
		return false
	}
	if len(s.recEvents) == 0 && !s.recActive {
		return false
	}
	if s.recActive {
		s.toggleRec(now)
	}
	if s.recLoopDurMs < 1500 {
		s.recLoopDurMs = 4000
	}
	s.recLooping = true
	s.recLoopStart = now
	s.recLastTickMs = -1
	return true
}

func (s *synthState) clearRecording() {
	s.recActive = false
	s.recLooping = false
	s.recEvents = nil
	s.recLoopDurMs = 4000
	s.recLastTickMs = -1
}

// stepRecLoop advances the live overdub loop clock and returns events triggered in this frame.
func (s *synthState) stepRecLoop(now time.Time) []synthRecEvent {
	if !s.recLooping || !s.enabled || len(s.recEvents) == 0 || s.recLoopDurMs < 500 {
		return nil
	}
	el := int(now.Sub(s.recLoopStart).Milliseconds())
	if el < 0 {
		return nil
	}
	cur := el % s.recLoopDurMs
	prev := s.recLastTickMs
	s.recLastTickMs = cur
	if prev < 0 {
		// First tick: trigger events right at 0..cur
		var fired []synthRecEvent
		for _, ev := range s.recEvents {
			if ev.OffsetMs <= cur {
				fired = append(fired, ev)
			}
		}
		return fired
	}
	var fired []synthRecEvent
	for _, ev := range s.recEvents {
		if prev <= cur {
			if ev.OffsetMs > prev && ev.OffsetMs <= cur {
				fired = append(fired, ev)
			}
		} else {
			// Wrapped across loop boundary
			if ev.OffsetMs > prev || ev.OffsetMs <= cur {
				fired = append(fired, ev)
			}
		}
	}
	return fired
}

func (s *synthState) deleteSideBRecording(idx int) bool {
	if idx < 0 || idx >= len(s.sideBTracks) {
		return false
	}
	s.sideBTracks = append(s.sideBTracks[:idx], s.sideBTracks[idx+1:]...)
	if s.sideBIdx >= len(s.sideBTracks) {
		s.sideBIdx = max(0, len(s.sideBTracks)-1)
	}
	s.sideBScroll = clamp(s.sideBScroll, 0, max(0, len(s.sideBTracks)-4))
	saveSynthRecordings(s.sideBTracks)
	return true
}

func (s *synthState) isRhine() bool {
	return s.themeID == themeRhineLab
}

func (s *synthState) bankIdx() int {
	if s.isRhine() {
		return 1
	}
	return 0
}

func (s *synthState) applyThemeProfile(themeID string) {
	if themeID != themeRhineLab {
		themeID = themeEndfield
	}
	if s.themeID == themeID {
		return
	}
	// Snapshot current theme's custom tweaks before switching
	oldIdx := s.bankIdx()
	s.banks[oldIdx] = synthThemeBank{knobs: s.knobs, seqBPM: s.seqBPM, seqPat: s.seqPat, patterns: s.patterns}
	s.themeID = themeID
	newIdx := s.bankIdx()
	b := s.banks[newIdx]
	s.knobs = b.knobs
	s.seqBPM = b.seqBPM
	s.seqPat = b.seqPat
	s.patterns = b.patterns
	s.lastNoteName = ""
	s.lastKnobIdx = -1
}

func (s *synthState) knobSpec(i int) (short, zh, en, hintZH, hintEN string, def float64) {
	i = clamp(i, 0, synthKnobCount-1)
	if s.isRhine() {
		k := rhineKnobSpecs[i]
		return k.Short, k.ZH, k.EN, k.HintZH, k.HintEN, k.Default
	}
	k := endfieldKnobSpecs[i]
	return k.Short, k.ZH, k.EN, k.HintZH, k.HintEN, k.Default
}

func (s *synthState) voiceSpec(v int) (key, zh, en string) {
	v = clamp(v, 0, 3)
	if s.isRhine() {
		sp := rhineVoiceSpecs[v]
		return sp.Key, sp.ZH, sp.EN
	}
	sp := synthVoiceSpecs[v]
	return sp.Key, sp.ZH, sp.EN
}

func (s *synthState) drumSpec(i int) (zh, code, sub string) {
	i = clamp(i, 0, synthDrumPads-1)
	if s.isRhine() {
		dm := rhineDrumNames[i]
		return dm.ZH, dm.Code, dm.Sub
	}
	dm := endfieldDrumNames[i]
	return dm.ZH, dm.Code, dm.Sub
}

func (s *synthState) inScale(semi int) bool {
	pc := ((semi % 12) + 12) % 12
	if s.isRhine() && s.jamSync {
		// G Minor / Bb Major: C(0), D(2), Eb(3), F(5), G(7), A(9), Bb(10)
		switch pc {
		case 0, 2, 3, 5, 7, 9, 10:
			return true
		}
		return false
	}
	return isNoteInThemeScale(s.themeID, semi)
}

func (s *synthState) toggleJamSync() bool {
	if !s.isRhine() {
		return false
	}
	s.jamSync = !s.jamSync
	if s.jamSync {
		s.seqBPM = 120
		s.seqPat = 3 // Pattern D: Motown Soul-Funk Pocket
	} else {
		s.seqBPM = 98
		s.seqPat = 0
	}
	return true
}

func (s *synthState) stripNote(i int) (semi int, name string) {
	i = clamp(i, 0, synthStripKeys-1)
	if s.isRhine() {
		if s.jamSync {
			return rhineJamSemis[i], rhineJamNames[i]
		}
		return rhineScaleSemis[i], rhineScaleNames[i]
	}
	return endfieldScaleSemis[i], endfieldScaleNames[i]
}

func (s *synthState) scaleLabel(zh bool) string {
	if s.isRhine() {
		if s.jamSync {
			if zh {
				return "防跑调 · Gm"
			}
			return "Gm / Bb"
		}
		if zh {
			return "防跑调 · F调"
		}
		return "F LYDIAN"
	}
	if zh {
		return "防跑调 · D调"
	}
	return "D DORIAN"
}

func (s *synthState) setKnob(idx int, v float64, now time.Time) {
	if idx < 0 || idx >= synthKnobCount {
		return
	}
	s.knobs[idx] = clamp01(v)
	s.lastKnobIdx = idx
	s.lastKnobAt = now
}

func (s *synthState) resetKnob(idx int, now time.Time) {
	if idx < 0 || idx >= synthKnobCount {
		return
	}
	_, _, _, _, _, def := s.knobSpec(idx)
	s.setKnob(idx, def, now)
}

func (s *synthState) setVolumeFromX(x int) {
	f := clamp01(float64(x-(synthVolBar.x+38)) / float64(max(1, synthVolBar.w-46)))
	s.volume = f
}

func (s *synthState) triggerKey(slot int, semi int, label string, now time.Time) {
	if slot >= 0 && slot < len(s.keyFlashAt) {
		s.keyFlashAt[slot] = now
	}
	s.lastNoteSemi = semi + s.octave*12
	s.lastNoteName = label
	s.lastNoteAt = now
}

func (s *synthState) toggleSeqStep(track, step int, accentOnly bool) {
	if track < 0 || track >= synthSeqTracks || step < 0 || step >= synthSeqSteps {
		return
	}
	cur := s.patterns[s.seqPat][track][step]
	if accentOnly {
		if cur == 2 {
			s.patterns[s.seqPat][track][step] = 1
		} else {
			s.patterns[s.seqPat][track][step] = 2
		}
		return
	}
	if cur == 0 {
		s.patterns[s.seqPat][track][step] = 1
	} else {
		s.patterns[s.seqPat][track][step] = 0
	}
}

func (s *synthState) clearPattern() {
	s.patterns[s.seqPat] = [synthSeqTracks][synthSeqSteps]uint8{}
}

func (s *synthState) addSideBRecording() sideBLoop {
	n := len(s.sideBTracks) + 1
	prefix := "END-01"
	if s.isRhine() {
		prefix = "RL-02"
	}
	title := fmt.Sprintf("%s 节拍 #%02d · %c", prefix, n, 'A'+s.seqPat)
	durSec := max(4, int(math.Round(60.0/float64(clamp(s.seqBPM, 60, 180))*8.0)))
	var evCopy []synthRecEvent
	if len(s.recEvents) > 0 {
		evCopy = make([]synthRecEvent, len(s.recEvents))
		copy(evCopy, s.recEvents)
		title = fmt.Sprintf("%s 采样 #%02d (%d音)", prefix, n, len(evCopy))
		if d := (s.recLoopDurMs + 500) / 1000; d > durSec {
			durSec = d
		}
	}
	item := sideBLoop{
		ID:      fmt.Sprintf("rec_%d_%d", time.Now().UnixNano(), n),
		Title:   title,
		ThemeID: s.themeID,
		DurSec:  durSec,
		BPM:     s.seqBPM,
		Pattern: s.seqPat,
		Knobs:   s.knobs,
		Grid:    s.patterns[s.seqPat],
		HasGrid: true,
		Events:  evCopy,
	}
	s.sideBTracks = append([]sideBLoop{item}, s.sideBTracks...)
	s.sideBIdx = 0
	s.sideBScroll = 0
	saveSynthRecordings(s.sideBTracks)
	return item
}

func (s *synthState) stepSequencer(now time.Time) (advanced bool, step int) {
	if !s.seqRunning || !s.enabled {
		s.seqLastAt = now
		return false, s.seqStep
	}
	bpm := clamp(s.seqBPM, 60, 180)
	stepDur := time.Duration(float64(time.Minute) / float64(bpm) / 4.0)
	if s.seqLastAt.IsZero() {
		s.seqLastAt = now
		return true, s.seqStep
	}
	if now.Sub(s.seqLastAt) >= stepDur {
		s.seqLastAt = now
		s.seqStep = (s.seqStep + 1) % synthSeqSteps
		return true, s.seqStep
	}
	return false, s.seqStep
}

func (s *synthState) animating(now time.Time, reduced bool) bool {
	if s.dragKnob >= 0 || s.dragVol {
		return true
	}
	if (s.seqRunning || s.recActive || s.recLooping) && s.enabled {
		return true
	}
	if !reduced {
		if !s.lastNoteAt.IsZero() && now.Sub(s.lastNoteAt) < 420*time.Millisecond {
			return true
		}
		if !s.lastKnobAt.IsZero() && now.Sub(s.lastKnobAt) < 1500*time.Millisecond {
			return true
		}
	}
	return false
}

// hitKeybed resolves hits inside Stage 02 synthKeybedBox across Classic, Strip, and Drum modes.
func (s *synthState) hitKeybed(x, y int) (slot int, semi int, label string, lockedOut bool) {
	if !synthKeybedBox.inside(x, y) {
		return -1, 0, "", false
	}
	if s.voice == synthVoiceDrum {
		for i := 0; i < synthDrumPads; i++ {
			if synthDrumPadBox(i).inside(x, y) {
				_, code, _ := s.drumSpec(i)
				return i, i, code, false
			}
		}
		return -1, 0, "", false
	}
	if s.stripMode {
		for i := 0; i < synthStripKeys; i++ {
			if synthStripKeyBox(i).inside(x, y) {
				sm, nm := s.stripNote(i)
				return i, sm, nm, false
			}
		}
		return -1, 0, "", false
	}
	// Classic OP-1 keybed: check upper recessed sharp keys FIRST!
	for i := 0; i < 7; i++ {
		if synthBlackKeyBox(i).inside(x, y) {
			sm := synthBlackSemis[i]
			locked := s.scaleLock && !s.inScale(sm)
			nm := fmt.Sprintf("%s#", synthWhiteLabels[synthSharpAnchors[i]])
			if s.isRhine() && s.jamSync {
				if sm%12 == 3 {
					nm = "Eb"
				} else if sm%12 == 10 {
					nm = "Bb"
				}
			}
			return 10 + i, sm, nm, locked
		}
	}
	for i := 0; i < 10; i++ {
		if synthWhiteKeyBox(i).inside(x, y) {
			sm := synthWhiteSemis[i]
			locked := s.scaleLock && !s.inScale(sm)
			oct := 3 + sm/12 + s.octave
			return i, sm, fmt.Sprintf("%s%d", synthWhiteLabels[i], oct), locked
		}
	}
	return -1, 0, "", false
}

// deckStudioControlBoxes returns all non-overlapping hit boxes for the active stage (0/1/2).
func deckStudioControlBoxes(stage int, voice int, stripMode bool) []box {
	list := []box{
		deckSegBtnBox(0), deckSegBtnBox(1), deckSegBtnBox(2),
		deckQuickTapePill, deckQuickBeatPill,
	}
	switch stage {
	case deckStageTape:
		list = append(list,
			tapeOledBox, tapeGainBox, tapePwrBtn, tapeRunBtn, tapeBayBox,
			tapeLockBtn, tapeLoopBtn, tapeSideBtn,
			tapePrevBtn, tapePlayBtn, tapeNextBtn, tapeRecBtn, tapeEjectBtn,
			tapeRewBtn, tapeTrackBtn, tapeFfBtn, tapeMuteBtn, tapeStemSlideBox, tapeFolderBtn,
		)
	case deckStageSynth:
		list = append(list,
			synthOledBox,
			synthRecBtn, synthLoopBtn, synthSaveBtn, synthClearRecBtn,
			synthKnobCellBox(0), synthKnobCellBox(1), synthKnobCellBox(2), synthKnobCellBox(3),
			synthVoiceBtn(0), synthVoiceBtn(1), synthVoiceBtn(2), synthVoiceBtn(3),
			synthScaleBtn, synthJamBtn, synthStripBtn, synthOctDown, synthOctRead, synthOctUp, synthVolBar,
		)
		if voice == synthVoiceDrum {
			for i := 0; i < synthDrumPads; i++ {
				list = append(list, synthDrumPadBox(i))
			}
		} else if stripMode {
			for i := 0; i < synthStripKeys; i++ {
				list = append(list, synthStripKeyBox(i))
			}
		} else {
			for i := 0; i < 10; i++ {
				list = append(list, synthWhiteKeyBox(i))
			}
		}
	case deckStageBeat:
		list = append(list,
			deckSeqPlayBtn, deckSeqBpmDown, deckSeqBpmRead, deckSeqBpmUp, deckSeqClearBtn,
			deckSeqCommitBtn, deckSideABtn, deckSideBBtn, deckDropZoneHint,
		)
		for p := 0; p < synthSeqPatterns; p++ {
			list = append(list, deckSeqPatternBtn(p))
		}
		for tr := 0; tr < synthSeqTracks; tr++ {
			list = append(list, deckSeqTrackLabelBox(tr))
			for st := 0; st < synthSeqSteps; st++ {
				list = append(list, deckSeqStepBox(tr, st))
			}
		}
		for r := 0; r < 4; r++ {
			list = append(list, deckTrackRowBox(r))
		}
	}
	return list
}

func synthFreqForSemi(semi int) float64 {
	midi := 48 + semi
	return 440.0 * math.Pow(2.0, float64(midi-69)/12.0)
}
