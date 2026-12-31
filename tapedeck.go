package main

import (
	"math"
	"math/rand/v2"
	"time"
)

const (
	tapePhaseIdle = iota
	tapePhaseRackTake   // Deck already empty: chosen cassette rises UP out of rack -> Loading
	tapePhaseEjecting   // Deck has a cassette: old rises UP out of deck; if swapping, new also rises UP out of rack
	tapePhaseLoading    // New drops DOWN into deck; if swapping, old drops DOWN into rack
	tapePhaseReturning  // Pure eject: old drops DOWN into rack -> Idle (ejected=true)
	tapePhaseLockBounce // Mechanical seat bounce + lock SFX + theme switch
)

const (
	playModeSeq     = iota // ALL   : Sequential loop across playlist
	playModeSingle         // 1·REP : Single-track repeat
	playModeShuffle        // SHUF  : Fisher-Yates shuffle queue
	playModeOnce           // ONCE  : Stop cleanly after current track ends
	playModeCount
)

const (
	tapeRackSlotCount       = 6
	tapeActiveSlotCount     = 2 // 01 Endfield Industrial & 02 Rhine Lab Access OS active; 03..06 upcoming
	tapeRackTakeDuration    = 150 * time.Millisecond
	tapeEjectDuration       = 170 * time.Millisecond
	tapeLoadDuration        = 210 * time.Millisecond
	tapeReturnDuration      = 180 * time.Millisecond
	tapeLockBounceDuration  = 110 * time.Millisecond
	tapeRackPullDuration    = 200 * time.Millisecond
	tapeViewToggleDuration  = 220 * time.Millisecond
	themeTransitionDuration = 480 * time.Millisecond
	tapeScrubHoldDelay      = 260 * time.Millisecond
	tapeScrubStepInterval   = 150 * time.Millisecond
	tapeScrubStepMs         = 5000
)

type tapeTrack struct {
	ID         string
	Title      string
	Album      string
	Artist     string
	FileSlug   string
	InstSlug   string // Non-empty for dual-stem tracks supporting live VOCAL / INST switching
	CustomPath string // Non-empty for user-imported local songs
	CustomID   string
	DurSec     int
}

func (t tapeTrack) hasDualStem() bool {
	return t.InstSlug != ""
}

func (t tapeTrack) isCustom() bool {
	return t.CustomPath != ""
}

type tapeCartridge struct {
	ThemeID string
	Index   string
	Code    string
	NameZH  string
	NameEN  string
	SubZH   string
	SubEN   string
	Side    string
	Tracks  []tapeTrack
}

type tapePreviewCart struct {
	Index  string
	Code   string
	NameZH string
	NameEN string
	RefZH  string
	RefEN  string
	SubZH  string
	SubEN  string
	Stamp  string
}

var tapeCartridges = [2]tapeCartridge{
	{
		ThemeID: themeEndfield,
		Index:   "01",
		Code:    "END-01",
		NameZH:  "终末地 · 工业机能",
		NameEN:  "Endfield Industrial",
		SubZH:   "哑光黑钢 · 琥珀",
		SubEN:   "MATTE STEEL · AMBER",
		Side:    "A",
		Tracks: []tapeTrack{
			{ID: "protocol_flow", Title: "Protocol Flow", Album: "Zeroth Directive OST Vol.1", Artist: "METAL SCAR RADIO", FileSlug: "protocol_flow", DurSec: 168},
			{ID: "initial_process", Title: "Initial Process", Album: "Zeroth Directive OST Vol.1", Artist: "METAL SCAR RADIO", FileSlug: "initial_process", DurSec: 142},
			{ID: "protocolized_resonance", Title: "Protocolized Resonance", Album: "Zeroth Directive OST Vol.1", Artist: "METAL SCAR RADIO", FileSlug: "protocolized_resonance", DurSec: 194},
		},
	},
	{
		ThemeID: themeRhineLab,
		Index:   "02",
		Code:    "RL-02",
		NameZH:  "莱茵生命 · 访问",
		NameEN:  "Rhine Lab Access OS",
		SubZH:   "暖白亚克力 · 橙标",
		SubEN:   "FROSTED LAB · ORANGE",
		Side:    "B",
		Tracks: []tapeTrack{
			{ID: "make_a_little_room", Title: "Make a Little Room", Album: "Rhine Lab Late-Shift EP", Artist: "Original / Suno · Dual-Stem", FileSlug: "make_a_little_room", InstSlug: "make_a_little_room_inst", DurSec: 248},
			{ID: "just_another_inch_higher", Title: "Just Another Inch Higher", Album: "Rhine Lab Vintage EP", Artist: "Monster Siren Records", FileSlug: "just_another_inch_higher", DurSec: 204},
			{ID: "rhine_lab_llc", Title: "Rhine Lab.LLC", Album: "Lone Trail OST", Artist: "Erik Castro / MSR", FileSlug: "rhine_lab_llc", DurSec: 77},
			{ID: "ad_astra", Title: "Ad astra", Album: "Lone Trail OST", Artist: "Steven Grove / MSR", FileSlug: "ad_astra", DurSec: 218},
		},
	},
}

var tapePreviewCarts = [4]tapePreviewCart{
	{
		Index:  "03",
		Code:   "DQR-03",
		NameZH: "祀的画",
		NameEN: "Si's Painting",
		RefZH:  "丹青渡",
		RefEN:  "Ink & Celadon",
		SubZH:  "水墨青绿 · 朱砂印",
		SubEN:  "CELADON INK · SEAL",
		Stamp:  "祀",
	},
	{
		Index:  "04",
		Code:   "CLS-04",
		NameZH: "可露希尔",
		NameEN: "Closure",
		RefZH:  "卫戍协议：规程",
		RefEN:  "Stronghold TV",
		SubZH:  "霓虹紫黑 · 小电视",
		SubEN:  "NEON CRT · CLOSURE",
		Stamp:  "TV",
	},
	{
		Index:  "05",
		Code:   "SRC-05",
		NameZH: "叙拉古人",
		NameEN: "Il Siracusano",
		RefZH:  "叙拉古人 · 揭幕者",
		RefEN:  "Siracusa Noir",
		SubZH:  "暗酒红 · 鎏金面具",
		SubEN:  "CRIMSON · GILDED",
		Stamp:  "◆",
	},
	{
		Index:  "06",
		Code:   "KZM-06",
		NameZH: "卡西米尔",
		NameEN: "Kazimierz",
		RefZH:  "长夜临光",
		RefEN:  "Near Light",
		SubZH:  "曜石黑金 · 霓虹耀光",
		SubEN:  "OBSIDIAN GOLD · NEON",
		Stamp:  "✦",
	},
}

// Single-source-of-truth geometry for Deck Studio Stage 01 (Tape Deck + Vertical Hover-Accordion Archive Rack)
// Canvas below 3-segment switch bar: x=16..888 (872px), y=128..504 (376px).
var (
	// Left: Hero Sculptural Tape Deck (554x376)
	tapeDeckBox       = box{16, 128, 554, 376}
	tapeOledBox       = box{30, 140, 526, 36} // Includes clickable/draggable bottom seek progress rail
	tapeLeftFlankBox  = box{30, 184, 78, 180}
	tapeGainBox       = box{36, 198, 66, 98}
	tapePwrBtn        = box{36, 304, 66, 24}
	tapeRunBtn        = box{36, 334, 66, 24}
	tapeBayBox        = box{118, 184, 350, 180} // Hosts 268x160 true-proportion (1.675:1) cassette
	tapeRightFlankBox = box{478, 184, 78, 180}
	tapeLockBtn       = box{484, 192, 66, 56}
	tapeLoopBtn       = box{484, 254, 66, 50}
	tapeSideBtn       = box{484, 310, 66, 48}

	// Standard 5-Key Physical Transport: [◄◄ Prev/Rew] [►/❚❚ Play/Pause] [►► Next/FF] [● Rec] [⏏ Eject]
	tapeTransportWell = box{30, 378, 256, 46}
	tapePrevBtn       = box{32, 380, 48, 42}
	tapePlayBtn       = box{82, 380, 52, 42}
	tapeNextBtn       = box{136, 380, 48, 42}
	tapeRecBtn        = box{186, 380, 52, 42}
	tapeEjectBtn      = box{240, 380, 44, 42}
	tapeRewBtn        = box{296, 378, 58, 46}  // Dedicated -10s / Hold Rewind
	tapeTrackBtn      = box{360, 378, 66, 46}  // Pure numeric "01/04" playlist jump (no duplicate title!)
	tapeFfBtn         = box{432, 378, 58, 46}  // Dedicated +10s / Hold Fast-Forward
	tapeMuteBtn       = box{498, 378, 58, 46}

	tapeAudioStripBox = box{30, 438, 526, 52}
	tapeStemSlideBox  = box{38, 446, 368, 36}  // Mechanical horizontal slide switch: INST ◀━━[|||]━━▶ VOCAL
	tapeFolderBtn     = box{422, 448, 124, 32} // "+ 添加歌曲" (Right-click opens tapes/ folder)

	// Right: Restored v3.2.1 Vertical Hover-Accordion Archive Rack (304x376)
	tapeRackBox      = box{584, 128, 304, 376}
	tapeRackInnerBox = box{586, 160, 300, 338} // Strict clip & accordion layout interior
)

func tapeIndexForTheme(id string) int {
	if id == themeRhineLab {
		return 1
	}
	return 0
}

type tapeDeckState struct {
	loadedIdx     int
	ejected       bool
	trackIdx      [2]int
	playing       bool
	muted         bool
	volume        float64 // 0.0..1.0 controlled by interactive GAIN fader
	playMode      int     // playModeSeq / playModeSingle / playModeShuffle / playModeOnce
	draggingGain   bool
	draggingSeek   bool
	draggingStem   bool
	stemDragPos    float64 // 0..1 live drag position while dragging mechanical stem slider
	stemSlideTween panelTween
	gainChangedAt  time.Time

	hasAudioFile bool
	audioPath    string
	audioOpen    bool
	audioPaused  bool
	audioPosMs   int
	audioLenMs   int
	pausedPosMs  int
	lastPollAt   time.Time

	scrubDir      int // -1 rewind, 0 none, +1 fast-forward
	scrubDownAt   time.Time
	scrubLastStep time.Time
	scrubActive   bool

	shuffleOrder []int
	shufflePos   int
	playHistory  []int
	trackScroll  int
	customLib    tapesLibrary

	lyrics     lyricSheet
	lyricsPath string

	audioNoteZH string
	audioNoteEN string
	rackNoteZH  string
	rackNoteEN  string
	rackNoteAt  time.Time

	sideB        bool // false = SIDE A (Theme & Custom Tracks), true = SIDE B (Recorded Synth Loops)
	vocalOn      bool // false = INST (focus instrumental stem), true = VOCAL (full mix)
	recording    bool // true while ● REC is capturing synth performance to SIDE B
	recStartedAt time.Time
	stage        int        // 0=Tape+Rack, 1=TE Synth, 2=Beat+Tracks
	stageSlide   panelTween // Smooth gliding indicator across the 3-segment top switcher

	phase        int
	phaseAt      time.Time
	ejectingIdx  int
	takingIdx    int
	takingPull   float64
	pendingIdx   int
	returningIdx int
	reelAngle    float64
	tapePos      float64 // 0..1 true playback progress
	lastReelAt   time.Time

	hoveredRack int
	rackPull    [tapeRackSlotCount]panelTween
}

func newTapeDeckState(themeID string) tapeDeckState {
	return tapeDeckState{
		loadedIdx:    tapeIndexForTheme(themeID),
		ejectingIdx:  -1,
		takingIdx:    -1,
		pendingIdx:   -1,
		returningIdx: -1,
		hoveredRack:  -1,
		tapePos:      0.0,
		volume:       0.65,
		playMode:     playModeSeq,
		customLib:    loadTapesLibrary(),
	}
}

func (s *tapeDeckState) currentCart() tapeCartridge {
	return tapeCartridges[clamp(s.loadedIdx, 0, len(tapeCartridges)-1)]
}

// tracksForCart returns all built-in tracks plus user-imported tracks for cartIdx.
func (s *tapeDeckState) tracksForCart(cartIdx int) []tapeTrack {
	idx := clamp(cartIdx, 0, len(tapeCartridges)-1)
	cart := tapeCartridges[idx]
	custom := s.customLib.tracksForTheme(cart.ThemeID)
	out := make([]tapeTrack, 0, len(cart.Tracks)+len(custom))
	out = append(out, cart.Tracks...)
	out = append(out, custom...)
	return out
}

func (s *tapeDeckState) currentTrackIndex() int {
	idx := clamp(s.loadedIdx, 0, len(tapeCartridges)-1)
	tracks := s.tracksForCart(idx)
	if len(tracks) == 0 {
		return 0
	}
	ti := clamp(s.trackIdx[idx], 0, len(tracks)-1)
	s.trackIdx[idx] = ti
	return ti
}

func (s *tapeDeckState) currentTrack() tapeTrack {
	idx := clamp(s.loadedIdx, 0, len(tapeCartridges)-1)
	tracks := s.tracksForCart(idx)
	if len(tracks) == 0 {
		return tapeTrack{Title: "No Track", DurSec: 180}
	}
	return tracks[s.currentTrackIndex()]
}

func (s *tapeDeckState) activeTrackSlug() string {
	tr := s.currentTrack()
	if tr.hasDualStem() && !s.vocalOn {
		return tr.InstSlug
	}
	return tr.FileSlug
}

func (s *tapeDeckState) setVocal(on bool, now time.Time, reduced bool) bool {
	if !s.currentTrack().hasDualStem() {
		return false
	}
	s.vocalOn = on
	target := 0.0
	if on {
		target = 1.0
	}
	if reduced {
		s.stemSlideTween.jump(target)
	} else {
		s.stemSlideTween.move(now, target, 145*time.Millisecond)
	}
	return true
}

func (s *tapeDeckState) toggleVocal() bool {
	return s.setVocal(!s.vocalOn, time.Now(), true)
}

func (s *tapeDeckState) stemSliderPos(now time.Time, reduced bool) float64 {
	if s.draggingStem {
		return clamp01(s.stemDragPos)
	}
	if reduced {
		if s.vocalOn {
			return 1.0
		}
		return 0.0
	}
	return clamp01(s.stemSlideTween.at(now))
}

func (s *tapeDeckState) resetTrackPosition() {
	s.tapePos = 0
	s.audioPosMs = 0
	s.pausedPosMs = 0
	s.audioLenMs = 0
	s.audioPaused = false
}

func (s *tapeDeckState) selectTrack(ti int) tapeTrack {
	idx := clamp(s.loadedIdx, 0, len(tapeCartridges)-1)
	tracks := s.tracksForCart(idx)
	if len(tracks) == 0 {
		return tapeTrack{}
	}
	prev := s.currentTrackIndex()
	ti = ((ti % len(tracks)) + len(tracks)) % len(tracks)
	if ti != prev {
		s.playHistory = append(s.playHistory, prev)
		if len(s.playHistory) > 32 {
			s.playHistory = s.playHistory[len(s.playHistory)-32:]
		}
	}
	s.trackIdx[idx] = ti
	s.resetTrackPosition()
	return tracks[ti]
}

func (s *tapeDeckState) rebuildShuffle(n, current int) {
	if n <= 0 {
		s.shuffleOrder = nil
		s.shufflePos = 0
		return
	}
	order := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if i != current {
			order = append(order, i)
		}
	}
	for i := len(order) - 1; i > 0; i-- {
		j := rand.IntN(i + 1)
		order[i], order[j] = order[j], order[i]
	}
	s.shuffleOrder = append([]int{clamp(current, 0, n-1)}, order...)
	s.shufflePos = 0
}

// advanceTrack moves forward (+1) or backward (-1) honoring shuffle order and history.
// Optional playableFn lets sequential/shuffle modes skip tracks without local audio when available.
func (s *tapeDeckState) advanceTrack(delta int, playableFn func(tapeTrack) bool) (tapeTrack, bool) {
	idx := clamp(s.loadedIdx, 0, len(tapeCartridges)-1)
	tracks := s.tracksForCart(idx)
	n := len(tracks)
	if n == 0 {
		return tapeTrack{}, false
	}
	cur := s.currentTrackIndex()

	if delta < 0 && len(s.playHistory) > 0 {
		prev := s.playHistory[len(s.playHistory)-1]
		s.playHistory = s.playHistory[:len(s.playHistory)-1]
		if prev >= 0 && prev < n {
			s.trackIdx[idx] = prev
			s.resetTrackPosition()
			return tracks[prev], true
		}
	}

	if s.playMode == playModeShuffle && delta > 0 && n > 1 {
		if len(s.shuffleOrder) != n {
			s.rebuildShuffle(n, cur)
		}
		for tries := 0; tries < n; tries++ {
			s.shufflePos++
			if s.shufflePos >= len(s.shuffleOrder) {
				s.rebuildShuffle(n, cur)
				if len(s.shuffleOrder) > 1 {
					s.shufflePos = 1
				}
			}
			cand := s.shuffleOrder[clamp(s.shufflePos, 0, len(s.shuffleOrder)-1)]
			if playableFn == nil || playableFn(tracks[cand]) {
				return s.selectTrack(cand), true
			}
		}
	}

	step := 1
	if delta < 0 {
		step = -1
	}
	for tries := 1; tries <= n; tries++ {
		cand := ((cur+step*tries)%n + n) % n
		if playableFn == nil || playableFn(tracks[cand]) {
			return s.selectTrack(cand), true
		}
	}
	// Fallback: even if none have local audio, still allow stepping through track slots manually
	cand := ((cur+step)%n + n) % n
	return s.selectTrack(cand), true
}

func (s *tapeDeckState) cycleTrack(delta int) tapeTrack {
	tr, _ := s.advanceTrack(delta, nil)
	return tr
}

func (s *tapeDeckState) cyclePlayMode() int {
	s.playMode = (s.playMode + 1) % playModeCount
	if s.playMode == playModeShuffle {
		tracks := s.tracksForCart(s.loadedIdx)
		s.rebuildShuffle(len(tracks), s.currentTrackIndex())
	}
	return s.playMode
}

func (s *tapeDeckState) playModeLabel(zh bool) string {
	switch s.playMode {
	case playModeSingle:
		if zh {
			return "单曲"
		}
		return "1·REP"
	case playModeShuffle:
		if zh {
			return "随机"
		}
		return "SHUF"
	case playModeOnce:
		if zh {
			return "播完停"
		}
		return "ONCE"
	default:
		if zh {
			return "顺序"
		}
		return "ALL"
	}
}

func (s *tapeDeckState) effectiveLenMs() int {
	if s.audioLenMs > 0 {
		return s.audioLenMs
	}
	return max(1000, s.currentTrack().DurSec*1000)
}

func (s *tapeDeckState) currentPosMs() int {
	if s.audioPosMs > 0 {
		return s.audioPosMs
	}
	if s.pausedPosMs > 0 {
		return s.pausedPosMs
	}
	return int(math.Round(clamp01(s.tapePos) * float64(s.effectiveLenMs())))
}

func (s *tapeDeckState) setVolume(v float64, now time.Time) {
	v = clamp01(v)
	s.volume = v
	s.gainChangedAt = now
	if v <= 0.005 {
		s.volume = 0
		s.muted = true
	} else {
		s.muted = false
	}
}

func (s *tapeDeckState) setVolumeFromY(y int, now time.Time) {
	top := float64(tapeGainBox.y + 8)
	bot := float64(tapeGainBox.y + tapeGainBox.h - 8)
	v := clamp01((bot - float64(y)) / max(1.0, bot-top))
	s.setVolume(v, now)
}

func (s *tapeDeckState) audioEnabled() bool {
	return !s.muted && s.volume > 0.005
}

func (s *tapeDeckState) toggleMute(now time.Time) {
	if s.audioEnabled() {
		s.muted = true
	} else {
		s.muted = false
		if s.volume <= 0.005 {
			s.volume = 0.65
		}
	}
	s.gainChangedAt = now
}

func (s *tapeDeckState) toggleSide() {
	s.sideB = !s.sideB
	s.trackScroll = 0
}

func (s *tapeDeckState) setStage(next int, now time.Time, reduced bool) bool {
	next = clamp(next, deckStageTape, deckStageBeat)
	if s.stage == next {
		return false
	}
	s.stage = next
	if reduced {
		s.stageSlide.jump(float64(next))
	} else {
		s.stageSlide.move(now, float64(next), 185*time.Millisecond)
	}
	return true
}

func (s *tapeDeckState) clearRackHover(now time.Time, reduced bool) {
	s.hoveredRack = -1
	for i := range s.rackPull {
		if reduced {
			s.rackPull[i].jump(0)
		} else {
			s.rackPull[i].move(now, 0, tapeRackPullDuration)
		}
	}
}

func (s *tapeDeckState) rackVisibleSlots() []int {
	out := make([]int, 0, tapeRackSlotCount)
	for i := 0; i < tapeRackSlotCount; i++ {
		switch s.phase {
		case tapePhaseRackTake:
		case tapePhaseEjecting:
			if i == s.ejectingIdx {
				continue
			}
		case tapePhaseLoading:
			if i == s.pendingIdx {
				continue
			}
		case tapePhaseReturning:
		default:
			if !s.ejected && i == s.loadedIdx {
				continue
			}
		}
		out = append(out, i)
	}
	return out
}

func (s *tapeDeckState) rackLayoutBoxes(now time.Time, reduced bool) ([]int, []box) {
	slots := s.rackVisibleSlots()
	n := len(slots)
	if n == 0 {
		return nil, nil
	}
	const (
		innerTop = 162
		innerH   = 334
		baseX    = 608
		baseW    = 256
	)
	restSpine, minSpine, frontH, gapRest, gapExp := 54.0, 38.0, 158.0, 8.0, 5.0
	if n == 5 {
		restSpine, minSpine, frontH, gapRest, gapExp = 52.0, 36.0, 156.0, 8.0, 5.0
	} else if n >= 6 {
		restSpine, minSpine, frontH, gapRest, gapExp = 44.0, 30.0, 152.0, 6.0, 4.0
	}

	pulls := make([]float64, n)
	pullSum := 0.0
	for i, slot := range slots {
		var p float64
		if (s.phase == tapePhaseEjecting || s.phase == tapePhaseRackTake) && slot == s.takingIdx {
			p = s.takingPull
		} else {
			p = s.rackPullLevel(slot, now, reduced)
		}
		pulls[i] = p
		pullSum += p
	}
	pullBlend := clamp01(pullSum)
	curSpine := mix(restSpine, minSpine, pullBlend)
	curGap := int(math.Round(mix(gapRest, gapExp, pullBlend)))

	deltaH := frontH - curSpine
	rawExtra := 0.0
	for i := 0; i < n; i++ {
		rawExtra += pulls[i] * deltaH
	}

	availExtra := float64(innerH-(n-1)*curGap) - float64(n)*curSpine
	if availExtra < 0 {
		availExtra = 0
	}
	scaleExtra := 1.0
	if rawExtra > availExtra && rawExtra > 0.001 {
		scaleExtra = availExtra / rawExtra
	}

	heights := make([]int, n)
	totalH := (n - 1) * curGap
	maxIdx := 0
	for i := 0; i < n; i++ {
		h := int(math.Round(curSpine + pulls[i]*deltaH*scaleExtra))
		heights[i] = h
		totalH += h
		if h > heights[maxIdx] {
			maxIdx = i
		}
	}
	if totalH > innerH {
		overflow := totalH - innerH
		heights[maxIdx] = max(24, heights[maxIdx]-overflow)
		totalH -= overflow
	}

	startY := innerTop + max(0, (innerH-totalH)/2)
	boxes := make([]box, n)
	curY := startY
	for i := 0; i < n; i++ {
		boxes[i] = box{baseX, curY, baseW, heights[i]}
		curY += heights[i] + curGap
	}
	return slots, boxes
}

func (s *tapeDeckState) rackHitSlot(x, y int, now time.Time, reduced bool) int {
	if s.stage != deckStageTape || s.phase != tapePhaseIdle {
		return -1
	}
	slots, boxes := s.rackLayoutBoxes(now, reduced)
	for i, b := range boxes {
		if b.inside(x, y) {
			return slots[i]
		}
	}
	return -1
}

func (s *tapeDeckState) updateRackHover(x, y int, now time.Time, reduced bool) bool {
	next := s.rackHitSlot(x, y, now, reduced)
	if next == s.hoveredRack {
		return false
	}
	s.hoveredRack = next
	for i := range s.rackPull {
		target := 0.0
		if i == next {
			target = 1.0
		}
		if reduced {
			s.rackPull[i].jump(target)
		} else {
			s.rackPull[i].move(now, target, tapeRackPullDuration)
		}
	}
	return true
}

func (s *tapeDeckState) rackPullLevel(slot int, now time.Time, reduced bool) float64 {
	if slot < 0 || slot >= tapeRackSlotCount {
		return 0
	}
	if reduced {
		if s.hoveredRack == slot {
			return 1
		}
		return 0
	}
	return clamp01(s.rackPull[slot].at(now))
}

func (s *tapeDeckState) switchLoadedThemeReset(newIdx int) {
	changedTheme := s.loadedIdx != newIdx
	s.loadedIdx = newIdx
	s.ejected = false
	if changedTheme {
		// Per user specification: switching to a new theme switches to its default track (index 0)
		s.trackIdx[newIdx] = 0
		s.sideB = false
		s.trackScroll = 0
		s.playHistory = nil
		s.shuffleOrder = nil
		s.resetTrackPosition()
	}
}

func (s *tapeDeckState) requestLoad(idx int, now time.Time, reduced bool) (instantThemeID string, started bool) {
	if idx < 0 || idx >= tapeActiveSlotCount {
		return "", false
	}
	if !s.ejected && s.phase == tapePhaseIdle && s.loadedIdx == idx {
		return "", false
	}
	if reduced {
		s.clearRackHover(now, true)
		s.switchLoadedThemeReset(idx)
		s.phase = tapePhaseIdle
		s.ejectingIdx = -1
		s.takingIdx = -1
		s.pendingIdx = -1
		s.returningIdx = -1
		return tapeCartridges[idx].ThemeID, true
	}

	s.takingPull = s.rackPullLevel(idx, now, false)
	s.hoveredRack = -1
	for i := range s.rackPull {
		if i == idx {
			s.rackPull[i].jump(s.takingPull)
		} else {
			s.rackPull[i].move(now, 0, tapeRackPullDuration)
		}
	}

	s.takingIdx = idx
	s.pendingIdx = idx
	s.returningIdx = -1
	if !s.ejected && s.loadedIdx != idx {
		s.ejectingIdx = s.loadedIdx
		s.phase = tapePhaseEjecting
		s.phaseAt = now
	} else {
		s.ejectingIdx = -1
		s.phase = tapePhaseRackTake
		s.phaseAt = now
	}
	return "", true
}

func (s *tapeDeckState) requestEject(now time.Time, reduced bool) bool {
	if s.ejected || s.phase != tapePhaseIdle {
		return false
	}
	s.playing = false
	s.audioPaused = false
	s.pendingIdx = -1
	s.takingIdx = -1
	s.returningIdx = -1
	s.clearRackHover(now, reduced)
	if reduced {
		s.ejected = true
		s.ejectingIdx = -1
		s.phase = tapePhaseIdle
		return true
	}
	s.ejectingIdx = s.loadedIdx
	s.phase = tapePhaseEjecting
	s.phaseAt = now
	return true
}

func (s *tapeDeckState) step(now time.Time, reduced bool) (lockedThemeID string, locked bool) {
	if !s.lastReelAt.IsZero() && !reduced {
		dt := now.Sub(s.lastReelAt).Seconds()
		if dt > 0 && dt < 0.25 {
			speed := 0.0
			if s.scrubActive && s.scrubDir != 0 {
				speed = float64(s.scrubDir) * 520.0
			} else if s.playing && !s.ejected && s.phase == tapePhaseIdle {
				speed = 112.0
				// Only advance tapePos smoothly between MCI polls when no real file is open
				if !s.audioOpen {
					dur := float64(max(30, s.currentTrack().DurSec))
					s.tapePos = clamp01(s.tapePos + dt/dur)
				}
			} else if s.phase == tapePhaseLoading || s.phase == tapePhaseLockBounce {
				speed = 440.0
			}
			if speed != 0 {
				s.reelAngle = math.Mod(s.reelAngle+speed*dt+3600.0, 360.0)
			}
		}
	}
	s.lastReelAt = now

	if s.phase == tapePhaseIdle {
		return "", false
	}
	if reduced {
		if s.pendingIdx >= 0 {
			s.switchLoadedThemeReset(s.pendingIdx)
			s.pendingIdx = -1
			s.ejectingIdx = -1
			s.takingIdx = -1
			s.returningIdx = -1
			s.phase = tapePhaseIdle
			return tapeCartridges[s.loadedIdx].ThemeID, true
		}
		s.ejected = true
		s.ejectingIdx = -1
		s.takingIdx = -1
		s.returningIdx = -1
		s.phase = tapePhaseIdle
		return "", false
	}

	switch s.phase {
	case tapePhaseRackTake:
		if now.Sub(s.phaseAt) >= tapeRackTakeDuration {
			if s.takingIdx >= 0 && s.takingIdx < tapeRackSlotCount {
				s.rackPull[s.takingIdx].jump(0)
			}
			s.takingIdx = -1
			s.takingPull = 0
			s.phase = tapePhaseLoading
			s.phaseAt = now
		}
	case tapePhaseEjecting:
		if now.Sub(s.phaseAt) >= tapeEjectDuration {
			oldIdx := s.ejectingIdx
			if s.takingIdx >= 0 && s.takingIdx < tapeRackSlotCount {
				s.rackPull[s.takingIdx].jump(0)
			}
			s.ejectingIdx = -1
			s.takingIdx = -1
			s.takingPull = 0
			s.ejected = true
			s.returningIdx = oldIdx
			if s.pendingIdx >= 0 {
				s.phase = tapePhaseLoading
				s.phaseAt = now
			} else {
				s.phase = tapePhaseReturning
				s.phaseAt = now
			}
		}
	case tapePhaseLoading:
		if now.Sub(s.phaseAt) >= tapeLoadDuration {
			if s.pendingIdx >= 0 {
				s.switchLoadedThemeReset(s.pendingIdx)
				s.pendingIdx = -1
			}
			s.returningIdx = -1
			s.phase = tapePhaseLockBounce
			s.phaseAt = now
			return tapeCartridges[s.loadedIdx].ThemeID, true
		}
	case tapePhaseReturning:
		if now.Sub(s.phaseAt) >= tapeReturnDuration {
			s.returningIdx = -1
			s.phase = tapePhaseIdle
		}
	case tapePhaseLockBounce:
		if now.Sub(s.phaseAt) >= tapeLockBounceDuration {
			s.phase = tapePhaseIdle
		}
	}
	return "", false
}

func (s *tapeDeckState) animating(now time.Time, reduced bool, visible bool) bool {
	if s.phase != tapePhaseIdle || s.scrubDir != 0 {
		return true
	}
	if !visible {
		return false
	}
	if s.draggingGain || s.draggingSeek || s.draggingStem {
		return true
	}
	if !reduced {
		if s.stageSlide.active(now) || s.stemSlideTween.active(now) {
			return true
		}
		if s.recording {
			return true
		}
		for i := range s.rackPull {
			if s.rackPull[i].active(now) {
				return true
			}
		}
		if s.playing && !s.ejected {
			return true
		}
	}
	return false
}
