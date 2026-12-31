package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const (
	tapeSFXClick = iota
	tapeSFXLock
	tapeSFXEject
)

type themeTransitionState struct {
	active     bool
	toTheme    string
	started    time.Time
	originX    int
	originY    int
	fromPixels []uint32
	fromW      int
	fromH      int
}

var (
	tapeWavLock  = buildTapeMechanicalWav(tapeSFXLock)
	tapeWavEject = buildTapeMechanicalWav(tapeSFXEject)
	tapeWavClick = buildTapeMechanicalWav(tapeSFXClick)
)

// buildTapeMechanicalWav synthesizes tactile mechanical cassette sounds
// (clack-whir lock, spring eject pop, micro button click) in memory.
func buildTapeMechanicalWav(kind int) []byte {
	const sampleRate = 22050
	durMs := 95
	if kind == tapeSFXLock {
		durMs = 210
	} else if kind == tapeSFXEject {
		durMs = 155
	}
	totalSamples := sampleRate * durMs / 1000
	dataSize := totalSamples * 2
	wav := make([]byte, 44+dataSize)
	copy(wav[0:4], "RIFF")
	binary.LittleEndian.PutUint32(wav[4:8], uint32(36+dataSize))
	copy(wav[8:12], "WAVE")
	copy(wav[12:16], "fmt ")
	binary.LittleEndian.PutUint32(wav[16:20], 16)
	binary.LittleEndian.PutUint16(wav[20:22], 1)
	binary.LittleEndian.PutUint16(wav[22:24], 1)
	binary.LittleEndian.PutUint32(wav[24:28], sampleRate)
	binary.LittleEndian.PutUint32(wav[28:32], sampleRate*2)
	binary.LittleEndian.PutUint16(wav[32:34], 2)
	binary.LittleEndian.PutUint16(wav[34:36], 16)
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[40:44], uint32(dataSize))

	var rng uint32 = 0x51A7C3D1
	nextNoise := func() float64 {
		rng = rng*1664525 + 1013904223
		return float64(rng&0xFFFF)/32768.0 - 1.0
	}

	for i := 0; i < totalSamples; i++ {
		t := float64(i) / sampleRate
		s := 0.0
		switch kind {
		case tapeSFXLock:
			if t < 0.028 {
				env := math.Exp(-t / 0.008)
				s += (0.58*math.Sin(2*math.Pi*(220-70*t/0.028)*t) + 0.36*nextNoise()) * env
			}
			if t >= 0.036 && t < 0.068 {
				dt := t - 0.036
				env := math.Exp(-dt / 0.0065)
				s += (0.64*math.Sin(2*math.Pi*1480*dt) + 0.32*math.Sin(2*math.Pi*2450*dt) + 0.38*nextNoise()*math.Exp(-dt/0.0025)) * env
			}
			if t >= 0.060 {
				dt := t - 0.060
				fadeIn := min(1.0, dt/0.022)
				fadeOut := math.Exp(-max(0, dt-0.055) / 0.045)
				f := 290.0 + 170.0*(1.0-math.Exp(-dt/0.045))
				s += (0.16*math.Sin(2*math.Pi*f*dt) + 0.08*math.Sin(2*math.Pi*2.0*f*dt)) * fadeIn * fadeOut
			}
			s *= 0.72
		case tapeSFXEject:
			if t < 0.026 {
				env := math.Exp(-t / 0.006)
				s += (0.52*math.Sin(2*math.Pi*1120*t) + 0.42*nextNoise()) * env
			}
			if t >= 0.018 && t < 0.145 {
				dt := t - 0.018
				env := math.Exp(-dt / 0.034)
				f := 320.0 + 260.0*dt/0.12
				s += (0.28*math.Sin(2*math.Pi*f*dt) + 0.14*nextNoise()*math.Exp(-dt/0.024)) * env
			}
			s *= 0.66
		default:
			if t < 0.022 {
				env := math.Exp(-t / 0.0045)
				s += (0.48*math.Sin(2*math.Pi*1620*t) + 0.25*nextNoise()*math.Exp(-t/0.002)) * env * 0.55
			}
		}
		if s > 0.95 {
			s = 0.95
		} else if s < -0.95 {
			s = -0.95
		}
		binary.LittleEndian.PutUint16(wav[44+i*2:46+i*2], uint16(int16(s*32767.0)))
	}
	return wav
}

func playTapeSFX(kind int) {
	if playSoundW.Find() != nil {
		return
	}
	var wav []byte
	switch kind {
	case tapeSFXLock:
		wav = tapeWavLock
	case tapeSFXEject:
		wav = tapeWavEject
	default:
		wav = tapeWavClick
	}
	if len(wav) > 44 {
		call(playSoundW, uintptr(unsafe.Pointer(&wav[0])), 0, 0x00000007)
	}
}

func mciCmd(cmd string) bool {
	if mciSendStringW.Find() != nil {
		return false
	}
	return call(mciSendStringW, uintptr(unsafe.Pointer(textPointer(cmd))), 0, 0, 0) == 0
}

func mciQuery(cmd string) string {
	if mciSendStringW.Find() != nil {
		return ""
	}
	var buf [128]uint16
	if call(mciSendStringW, uintptr(unsafe.Pointer(textPointer(cmd))), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0) != 0 {
		return ""
	}
	return strings.TrimSpace(syscall.UTF16ToString(buf[:]))
}

func (a *application) mciPositionMs() int {
	if !a.tape.audioOpen {
		return -1
	}
	raw := mciQuery("status kay_tape_bgm position")
	if raw == "" {
		return -1
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return -1
	}
	return v
}

func (a *application) mciLengthMs() int {
	if !a.tape.audioOpen {
		return 0
	}
	raw := mciQuery("status kay_tape_bgm length")
	if raw == "" {
		return 0
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0
	}
	return v
}

func (a *application) mciMode() string {
	if !a.tape.audioOpen {
		return ""
	}
	return strings.ToLower(mciQuery("status kay_tape_bgm mode"))
}

func probeAudioDurationSec(path string) int {
	if mciSendStringW.Find() != nil || path == "" {
		return 0
	}
	escaped := strings.ReplaceAll(path, `"`, "")
	opened := mciCmd(fmt.Sprintf(`open "%s" type mpegvideo alias kay_probe`, escaped)) ||
		mciCmd(fmt.Sprintf(`open "%s" alias kay_probe`, escaped))
	if !opened {
		return 0
	}
	defer mciCmd("close kay_probe")
	mciCmd("set kay_probe time format milliseconds")
	raw := mciQuery("status kay_probe length")
	ms, err := strconv.Atoi(raw)
	if err != nil || ms <= 0 {
		return 0
	}
	return max(1, (ms+500)/1000)
}

func findLocalTapeAudio(themeID, slug string) string {
	if slug == "" && themeID == "" {
		return ""
	}
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "tapes"))
	}
	if cwd, err := os.Getwd(); err == nil {
		dirs = append(dirs, filepath.Join(cwd, "tapes"))
	}
	if cfg, err := os.UserConfigDir(); err == nil {
		dirs = append(dirs, filepath.Join(cfg, previewDir, "tapes"))
	}
	var names []string
	if slug != "" {
		names = append(names, slug)
	}
	if themeID != "" && slug == "" {
		names = append(names, themeID)
	}
	exts := []string{".mp3", ".wav", ".wma", ".m4a"}
	for _, dir := range dirs {
		for _, base := range names {
			for _, ext := range exts {
				p := filepath.Join(dir, base+ext)
				if info, err := os.Stat(p); err == nil && !info.IsDir() {
					return p
				}
			}
		}
	}
	return ""
}

func (a *application) resolveTrackAudioPath(themeID string, tr tapeTrack, vocalOn bool) string {
	if tr.isCustom() {
		if info, err := os.Stat(tr.CustomPath); err == nil && !info.IsDir() {
			return tr.CustomPath
		}
		return ""
	}
	slug := tr.FileSlug
	if tr.hasDualStem() && !vocalOn {
		slug = tr.InstSlug
	}
	p := findLocalTapeAudio(themeID, slug)
	if p == "" && slug != tr.FileSlug {
		p = findLocalTapeAudio(themeID, tr.FileSlug)
	}
	return p
}

func (a *application) trackPlayable(themeID string, tr tapeTrack) bool {
	return a.resolveTrackAudioPath(themeID, tr, a.tape.vocalOn) != ""
}

func (a *application) stopTapeAudio() {
	if a.tape.audioOpen {
		mciCmd("stop kay_tape_bgm")
		mciCmd("close kay_tape_bgm")
		a.tape.audioOpen = false
	}
	a.tape.audioPaused = false
	a.tape.audioPath = ""
	a.tape.hasAudioFile = false
}

// pauseTapeAudio cleanly pauses MCI WITHOUT closing the handle, preserving exact millisecond position.
func (a *application) pauseTapeAudio() {
	if a.tape.audioOpen {
		if pos := a.mciPositionMs(); pos >= 0 {
			a.tape.audioPosMs = pos
			a.tape.pausedPosMs = pos
			if lenMs := a.tape.effectiveLenMs(); lenMs > 0 {
				a.tape.tapePos = clamp01(float64(pos) / float64(lenMs))
			}
		}
		if mciCmd("pause kay_tape_bgm") {
			a.tape.audioPaused = true
		} else {
			mciCmd("stop kay_tape_bgm")
			a.tape.audioPaused = true
		}
	}
	a.tape.playing = false
	a.updateLyricOverlay(time.Now())
}

func (a *application) syncTapeLyrics(audioPath string) {
	if audioPath == "" {
		a.tape.lyrics = lyricSheet{}
		a.tape.lyricsPath = ""
		return
	}
	if a.tape.lyricsPath != "" && a.tape.audioPath == audioPath {
		return
	}
	sheet, lp := loadLRCForAudio(audioPath)
	a.tape.lyrics = sheet
	a.tape.lyricsPath = lp
}

func (a *application) syncTapeAudioPlayback() {
	a.syncTapeAudioPlaybackAt(-1)
}

func (a *application) syncTapeAudioPlaybackAt(seekMs int) {
	if a.tape.ejected {
		a.stopTapeAudio()
		a.tape.playing = false
		a.updateLyricOverlay(time.Now())
		return
	}
	if !a.tape.playing {
		a.pauseTapeAudio()
		return
	}
	cart := a.tape.currentCart()
	tr := a.tape.currentTrack()
	path := a.resolveTrackAudioPath(cart.ThemeID, tr, a.tape.vocalOn)
	if path == "" {
		a.stopTapeAudio()
		a.tape.hasAudioFile = false
		// Never leave playing=true on a silent missing file, preventing accidental auto-play on later theme switch!
		a.tape.playing = false
		if tr.isCustom() {
			a.tape.audioNoteZH = fmt.Sprintf("本地文件已失效 · %s", tr.Title)
			a.tape.audioNoteEN = fmt.Sprintf("Missing file · %s", tr.Title)
		} else {
			a.tape.audioNoteZH = fmt.Sprintf("未检测到音频 · 点「+ 添加歌曲」或将 %s.mp3 放入 tapes/", tr.FileSlug)
			a.tape.audioNoteEN = fmt.Sprintf("No audio file · click + Add Songs or place %s.mp3 in tapes/", tr.FileSlug)
		}
		a.updateLyricOverlay(time.Now())
		return
	}
	a.tape.hasAudioFile = true
	stemTagZH, stemTagEN := "", ""
	if tr.hasDualStem() {
		if a.tape.vocalOn {
			stemTagZH, stemTagEN = " · 人声版", " · VOCAL"
		} else {
			stemTagZH, stemTagEN = " · 伴奏版", " · INST"
		}
	}
	a.tape.audioNoteZH = fmt.Sprintf("正在播放 · %s%s", tr.Title, stemTagZH)
	a.tape.audioNoteEN = fmt.Sprintf("Now playing · %s%s", tr.Title, stemTagEN)

	// Case 1: Same file already open!
	if a.tape.audioOpen && a.tape.audioPath == path {
		a.applyTapeAudioVolume()
		if seekMs >= 0 {
			lenMs := a.tape.effectiveLenMs()
			seekMs = clamp(seekMs, 0, max(0, lenMs-200))
			if !mciCmd(fmt.Sprintf("play kay_tape_bgm from %d", seekMs)) {
				mciCmd(fmt.Sprintf("seek kay_tape_bgm to %d", seekMs))
				mciCmd("play kay_tape_bgm")
			}
			a.tape.audioPaused = false
			a.tape.audioPosMs = seekMs
			a.tape.pausedPosMs = seekMs
			a.tape.tapePos = clamp01(float64(seekMs) / float64(max(1, lenMs)))
		} else if a.tape.audioPaused {
			// True Resume from exact paused position!
			if !mciCmd("resume kay_tape_bgm") {
				from := max(0, a.tape.pausedPosMs)
				if !mciCmd(fmt.Sprintf("play kay_tape_bgm from %d", from)) {
					a.playFailed()
					return
				}
			}
			a.tape.audioPaused = false
		}
		a.syncTapeLyrics(path)
		a.updateLyricOverlay(time.Now())
		return
	}

	// Case 2: Open new audio file & start from seekMs (or preserved pausedPosMs if resuming!)
	startMs := seekMs
	if startMs < 0 {
		startMs = max(0, a.tape.pausedPosMs)
	}
	a.stopTapeAudio()
	escaped := strings.ReplaceAll(path, `"`, "")
	if mciCmd(fmt.Sprintf(`open "%s" type mpegvideo alias kay_tape_bgm`, escaped)) ||
		mciCmd(fmt.Sprintf(`open "%s" alias kay_tape_bgm`, escaped)) {
		a.tape.audioOpen = true
		a.tape.hasAudioFile = true
		a.tape.audioPaused = false
		a.tape.audioPath = path
		mciCmd("set kay_tape_bgm time format milliseconds")
		if lenMs := a.mciLengthMs(); lenMs > 0 {
			a.tape.audioLenMs = lenMs
		} else {
			a.tape.audioLenMs = max(1000, tr.DurSec*1000)
		}
		a.applyTapeAudioVolume()
		startMs = clamp(startMs, 0, max(0, a.tape.audioLenMs-200))
		if !mciCmd(fmt.Sprintf("play kay_tape_bgm from %d", startMs)) && !mciCmd("play kay_tape_bgm") {
			a.playFailed()
			return
		}
		a.tape.audioPosMs = startMs
		a.tape.pausedPosMs = startMs
		a.tape.tapePos = clamp01(float64(startMs) / float64(max(1, a.tape.audioLenMs)))
		a.tape.lyricsPath = ""
		a.syncTapeLyrics(path)
	} else {
		a.playFailed()
	}
	a.updateLyricOverlay(time.Now())
}

func (a *application) toggleTapePlayPause(now time.Time) {
	if a.tape.phase != tapePhaseIdle {
		return
	}
	if !a.tape.playing && len(a.tape.tracksForCart(a.tape.loadedIdx)) == 0 {
		a.promptAddCustomTracks()
		return
	}
	if a.tape.ejected {
		a.tape.playing = true
		a.requestTapeLoad(a.tape.loadedIdx, now)
		return
	}
	if a.tape.playing {
		a.pauseTapeAudio()
	} else {
		a.tape.playing = true
		a.syncTapeAudioPlayback()
	}
	a.redraw()
}

func (a *application) seekTapeToMs(targetMs int) {
	lenMs := a.tape.effectiveLenMs()
	targetMs = clamp(targetMs, 0, max(0, lenMs-200))
	a.tape.audioPosMs = targetMs
	a.tape.pausedPosMs = targetMs
	a.tape.tapePos = clamp01(float64(targetMs) / float64(max(1, lenMs)))
	if a.tape.audioOpen {
		if a.tape.playing {
			if !mciCmd(fmt.Sprintf("play kay_tape_bgm from %d", targetMs)) {
				mciCmd(fmt.Sprintf("seek kay_tape_bgm to %d", targetMs))
				mciCmd("play kay_tape_bgm")
			}
			a.tape.audioPaused = false
		} else {
			mciCmd(fmt.Sprintf("seek kay_tape_bgm to %d", targetMs))
			a.tape.audioPaused = true
		}
	}
	a.updateLyricOverlay(time.Now())
}

func (a *application) seekTapeByDeltaMs(deltaMs int) {
	cur := a.tape.currentPosMs()
	if a.tape.audioOpen && a.tape.playing {
		if p := a.mciPositionMs(); p >= 0 {
			cur = p
		}
	}
	a.seekTapeToMs(cur + deltaMs)
}

func (a *application) seekTapeFromOledX(x int) {
	frac := clamp01(float64(x-(tapeOledBox.x+6)) / float64(max(1, tapeOledBox.w-12)))
	a.seekTapeToMs(int(math.Round(frac * float64(a.tape.effectiveLenMs()))))
}

// tapePrevTrackAction implements standard media-player Prev:
// if played > 3 seconds, restart current track from 0; else go to previous track.
func (a *application) tapePrevTrackAction() {
	if a.tape.currentPosMs() > 3000 && a.tape.hasAudioFile {
		a.seekTapeToMs(0)
		return
	}
	cart := a.tape.currentCart()
	wasPlaying := a.tape.playing
	a.stopTapeAudio()
	a.tape.advanceTrack(-1, func(tr tapeTrack) bool {
		return a.trackPlayable(cart.ThemeID, tr)
	})
	if wasPlaying {
		a.tape.playing = true
		a.syncTapeAudioPlaybackAt(0)
	} else {
		a.tape.playing = false
		a.updateLyricOverlay(time.Now())
	}
}

func (a *application) tapeNextTrackAction() {
	cart := a.tape.currentCart()
	wasPlaying := a.tape.playing
	a.stopTapeAudio()
	a.tape.advanceTrack(1, func(tr tapeTrack) bool {
		return a.trackPlayable(cart.ThemeID, tr)
	})
	if wasPlaying {
		a.tape.playing = true
		a.syncTapeAudioPlaybackAt(0)
	} else {
		a.tape.playing = false
		a.updateLyricOverlay(time.Now())
	}
}

func (a *application) onTapeTrackEnded(now time.Time) {
	cart := a.tape.currentCart()
	switch a.tape.playMode {
	case playModeSingle:
		a.seekTapeToMs(0)
		if !a.tape.playing {
			a.tape.playing = true
			a.syncTapeAudioPlaybackAt(0)
		}
	case playModeOnce:
		a.tape.playing = false
		a.tape.audioPaused = true
		a.tape.resetTrackPosition()
		mciCmd("seek kay_tape_bgm to start")
		a.updateLyricOverlay(now)
	default: // playModeSeq & playModeShuffle
		a.stopTapeAudio()
		a.tape.advanceTrack(1, func(tr tapeTrack) bool {
			return a.trackPlayable(cart.ThemeID, tr)
		})
		a.tape.playing = true
		a.syncTapeAudioPlaybackAt(0)
	}
	if a.opened {
		a.redraw()
	}
}

func (a *application) setTapeVocalStem(on bool, now time.Time) {
	tr := a.tape.currentTrack()
	if !tr.hasDualStem() {
		return
	}
	changed := a.tape.vocalOn != on
	posMs := a.tape.currentPosMs()
	if a.tape.audioOpen && a.tape.playing {
		if p := a.mciPositionMs(); p >= 0 {
			posMs = p
		}
	}
	a.tape.setVocal(on, now, a.prefs.ReduceMotion)
	if !changed {
		return
	}
	a.tape.pausedPosMs = posMs
	a.tape.audioPosMs = posMs
	if a.tape.playing && !a.tape.ejected {
		a.syncTapeAudioPlaybackAt(posMs)
	} else {
		a.stopTapeAudio()
		a.tape.pausedPosMs = posMs
		a.tape.audioPosMs = posMs
	}
	if a.tape.vocalOn {
		a.status = a.ui("已切至人声完整版 (VOCAL)", "Switched to Full Vocal Mix (VOCAL)")
	} else {
		a.status = a.ui("已切至伴奏专注版 (INST) · 适合办公或在 02 合成台叠弹", "Switched to Instrumental Focus (INST) · great for jamming")
	}
	a.updateLyricOverlay(now)
}

func (a *application) toggleTapeVocalStem() {
	a.setTapeVocalStem(!a.tape.vocalOn, time.Now())
}

func (a *application) applyTapeAudioVolume() {
	if !a.tape.audioOpen {
		return
	}
	vol := int(math.Round(clamp01(a.tape.volume) * 1000.0))
	if !a.tape.audioEnabled() {
		vol = 0
	}
	mciCmd(fmt.Sprintf("setaudio kay_tape_bgm volume to %d", vol))
}

func (a *application) tapeDeckAnimating(now time.Time) bool {
	if a.themeTrans.active {
		if now.Sub(a.themeTrans.started) >= themeTransitionDuration {
			a.themeTrans.active = false
			a.themeTrans.fromPixels = nil
		} else {
			return true
		}
	}
	visible := a.opened && a.deckMode && !a.settings
	bgAudio := visible && ((a.tape.playing && !a.tape.ejected) || (a.synth.seqRunning && a.synth.enabled))
	return a.tape.animating(now, a.prefs.ReduceMotion, visible) || (visible && a.synth.animating(now, a.prefs.ReduceMotion)) || (bgAudio && !a.prefs.ReduceMotion)
}

func (a *application) stepTapeDeck(now time.Time) {
	if a.themeTrans.active && now.Sub(a.themeTrans.started) >= themeTransitionDuration {
		a.themeTrans.active = false
		a.themeTrans.fromPixels = nil
	}
	// Hold-to-Rewind / Hold-to-Fast-Forward continuous scrubbing
	if a.tape.scrubDir != 0 {
		if !keyHeld(vkLButton) {
			a.tape.scrubDir = 0
			a.tape.scrubActive = false
		} else if now.Sub(a.tape.scrubDownAt) >= tapeScrubHoldDelay {
			if !a.tape.scrubActive {
				a.tape.scrubActive = true
				a.tape.scrubLastStep = now
				a.seekTapeByDeltaMs(a.tape.scrubDir * tapeScrubStepMs)
				playTapeSFX(tapeSFXClick)
			} else if now.Sub(a.tape.scrubLastStep) >= tapeScrubStepInterval {
				a.tape.scrubLastStep = now
				a.seekTapeByDeltaMs(a.tape.scrubDir * tapeScrubStepMs)
			}
		}
	}

	// Real MCI playback position, length & natural end-of-track polling
	if a.tape.playing && !a.tape.ejected && a.tape.audioOpen && !a.tape.draggingSeek {
		if a.tape.lastPollAt.IsZero() || now.Sub(a.tape.lastPollAt) >= 160*time.Millisecond {
			a.tape.lastPollAt = now
			if lenMs := a.mciLengthMs(); lenMs > 0 {
				a.tape.audioLenMs = lenMs
			}
			posMs := a.mciPositionMs()
			mode := a.mciMode()
			if posMs >= 0 {
				a.tape.audioPosMs = posMs
				a.tape.pausedPosMs = posMs
				if a.tape.audioLenMs > 0 {
					a.tape.tapePos = clamp01(float64(posMs) / float64(a.tape.audioLenMs))
				}
			}
			if mode == "stopped" || (a.tape.audioLenMs > 1500 && posMs >= a.tape.audioLenMs-180) {
				a.onTapeTrackEnded(now)
			}
		}
	}

	if adv, st := a.synth.stepSequencer(now); adv && a.opened && a.deckMode && !a.settings {
		if a.synth.patterns[a.synth.seqPat][3][st] == 2 {
			playSynthPreviewTone(a.synth.themeID, synthVoiceDrum, 0, a.synth.knobs, a.synth.volume*0.45)
		}
	}
	if fired := a.synth.stepRecLoop(now); len(fired) > 0 && a.opened && a.deckMode && !a.settings {
		ev := fired[len(fired)-1]
		a.synth.lastNoteName = ev.Label
		a.synth.lastNoteAt = now
		playSynthPreviewTone(a.synth.themeID, ev.Voice, ev.Semi, a.synth.knobs, a.synth.volume*0.82)
	}

	lockedTheme, locked := a.tape.step(now, a.prefs.ReduceMotion)
	if locked && lockedTheme != "" {
		playTapeSFX(tapeSFXLock)
		a.commitThemeWithTransition(lockedTheme, now)
		// Per user choice: switch to new theme's default track (already reset in switchLoadedThemeReset).
		// Only auto-start playback if the deck was actively playing before the swap!
		if a.tape.playing {
			a.stopTapeAudio()
			a.syncTapeAudioPlaybackAt(a.tape.pausedPosMs)
		} else {
			a.stopTapeAudio()
			a.updateLyricOverlay(now)
		}
		return
	}
}

// ==============================================================================
// Native Windows Multi-Select File Picker & WM_DROPFILES Custom Track Import
// ==============================================================================
type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

func (a *application) promptAddCustomTracks() {
	if getOpenFileNameW.Find() != nil {
		a.openLocalTapesDir()
		return
	}
	const bufLen = 32768
	buf := make([]uint16, bufLen)
	filter := utf16.Encode([]rune("Audio Files (*.mp3;*.wav;*.m4a;*.wma)\x00*.mp3;*.wav;*.m4a;*.wma\x00All Files (*.*)\x00*.*\x00\x00"))
	title := textPointer(a.ui("选择本地音频（支持多选）", "Select local songs to add to current tape (multi-select)"))

	ofn := openFileNameW{
		lStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
		hwndOwner:   a.dialogParent(),
		lpstrFilter: &filter[0],
		lpstrFile:   &buf[0],
		nMaxFile:    bufLen,
		lpstrTitle:  title,
		flags:       0x00080000 | 0x00000200 | 0x00001000 | 0x00000800 | 0x00000008, // EXPLORER | ALLOWMULTISELECT | FILEMUSTEXIST | PATHMUSTEXIST | NOCHANGEDIR
	}
	if call(getOpenFileNameW, uintptr(unsafe.Pointer(&ofn))) == 0 {
		return
	}
	paths := parseMultiSelectUTF16(buf)
	a.importCustomTrackPaths(paths)
}

func parseMultiSelectUTF16(buf []uint16) []string {
	var parts []string
	start := 0
	for i := 0; i < len(buf); i++ {
		if buf[i] == 0 {
			if i == start {
				break
			}
			parts = append(parts, syscall.UTF16ToString(buf[start:i]))
			start = i + 1
		}
	}
	if len(parts) == 0 {
		return nil
	}
	if len(parts) == 1 {
		return parts
	}
	dir := parts[0]
	out := make([]string, 0, len(parts)-1)
	for _, name := range parts[1:] {
		out = append(out, filepath.Join(dir, name))
	}
	return out
}

func (a *application) handleDropFiles(hDrop uintptr) {
	if hDrop == 0 || dragQueryFileW.Find() != nil {
		return
	}
	defer call(dragFinish, hDrop)
	count := int(call(dragQueryFileW, hDrop, ^uintptr(0), 0, 0))
	if count <= 0 {
		return
	}
	var paths []string
	var buf [1024]uint16
	for i := 0; i < count; i++ {
		n := call(dragQueryFileW, hDrop, uintptr(i), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n == 0 {
			continue
		}
		p := syscall.UTF16ToString(buf[:n])
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			if entries, err := os.ReadDir(p); err == nil {
				for _, e := range entries {
					if !e.IsDir() {
						cand := filepath.Join(p, e.Name())
						if isSupportedAudioExt(cand) {
							paths = append(paths, cand)
						}
					}
				}
			}
		} else {
			paths = append(paths, p)
		}
	}
	if len(paths) > 0 {
		a.importCustomTrackPaths(paths)
	}
}

func (a *application) importCustomTrackPaths(paths []string) {
	if len(paths) == 0 {
		return
	}
	cart := a.tape.currentCart()
	added := a.tape.customLib.addFiles(cart.ThemeID, paths, probeAudioDurationSec)
	if added > 0 {
		a.findPlayable()
		a.desk.flash(time.Now(), fmt.Sprintf(a.ui("已导入 %d 首音频", "Imported %d tracks"), added))
		playTapeSFX(tapeSFXLock)
		a.status = fmt.Sprintf(a.ui("已加入 %d 首歌曲至「%s」歌单", "Added %d song(s) to %s playlist"), added, cart.NameZH)
		// Scroll playlist smoothly so newly added tracks are visible if on Stage 03
		tracks := a.tape.tracksForCart(a.tape.loadedIdx)
		if len(tracks) > 4 {
			a.tape.trackScroll = len(tracks) - 4
		}
	} else {
		a.desk.flash(time.Now(), a.ui("文件已存在或格式不支持", "Duplicate or unsupported file"))
		a.status = a.ui("未发现可导入的新音频（支持 MP3 / WAV / M4A / WMA）", "No new audio tracks imported (supports MP3 / WAV / M4A / WMA)")
	}
	a.redraw()
}

func (a *application) requestTapeLoad(idx int, now time.Time) {
	instantID, started := a.tape.requestLoad(idx, now, a.prefs.ReduceMotion)
	if !started {
		return
	}
	if a.tape.playing {
		a.stopTapeAudio()
	}
	if instantID != "" {
		playTapeSFX(tapeSFXLock)
		a.commitThemeWithTransition(instantID, now)
		if a.tape.playing {
			a.syncTapeAudioPlayback()
		}
	} else {
		if a.tape.phase == tapePhaseEjecting {
			playTapeSFX(tapeSFXEject)
		} else {
			playTapeSFX(tapeSFXClick)
		}
	}
	a.redraw()
}

func (a *application) commitThemeWithTransition(id string, now time.Time) {
	if id != themeEndfield {
		return
	}
	sameTheme := a.prefs.Theme == id && activeTheme.id == id
	if sameTheme {
		return
	}

	// Capture previous theme pixels (including crisp labels) before swapping palette.
	if !sameTheme && !a.prefs.ReduceMotion && a.opened && a.draw != nil && a.draw.buffer != nil {
		src := a.draw.buffer.pixels32()
		if len(src) > 0 {
			if cap(a.themeTrans.fromPixels) < len(src) {
				a.themeTrans.fromPixels = make([]uint32, len(src))
			} else {
				a.themeTrans.fromPixels = a.themeTrans.fromPixels[:len(src)]
			}
			copy(a.themeTrans.fromPixels, src)
			a.themeTrans.fromW = a.draw.buffer.width
			a.themeTrans.fromH = a.draw.buffer.height
			a.themeTrans.active = true
			a.themeTrans.toTheme = id
			a.themeTrans.started = now
			a.themeTrans.originX = tapeBayBox.x + tapeBayBox.w/2
			a.themeTrans.originY = tapeBayBox.y + tapeBayBox.h/2
		}
	} else if a.prefs.ReduceMotion {
		a.themeTrans.active = false
		a.themeTrans.fromPixels = nil
	}

	a.prefs.Theme = id
	a.prefs.save()
	applyPaletteByID(id)
	// Theme selection never edits the shared synth state.
	a.draw.releaseThemeSurfaces()
	if dayMode {
		a.draw.prepareDial()
	}
	a.editNeedsRedraw = true
	if a.edit != 0 {
		call(invalidateRect, a.edit, 0, 1)
	}
	if a.memoTimeEdit != 0 {
		call(invalidateRect, a.memoTimeEdit, 0, 1)
	}
	// Note: Desktop companion theme-switch linkage is intentionally paused in v3.1.0
	// pending future per-theme multi-character support (e.g., Muelsyse / Sui).
	a.redraw()
}

// ============================================================
// Display Page Interaction Handlers (State A & State B)
// ============================================================

func formatTapeClock(pos float64, durSec int) string {
	cur := int(math.Round(clamp01(pos) * float64(max(1, durSec))))
	return fmt.Sprintf("%02d:%02d", cur/60, cur%60)
}

// Element 04 ("键程与锁定") & Teenage Engineering OP-1/TP-7 physical buttons.
func (a *application) paintTransportPianoKey(b box, kind string, locked bool) {
	d := a.draw
	hov := b.inside(a.hoverX, a.hoverY)
	var fill, fg, topHi, botSh color
	if locked {
		if kind == "rec" {
			fill, fg, topHi, botSh = rgb(204, 46, 42), rgb(255, 240, 236), rgb(246, 98, 90), rgb(134, 24, 22)
		} else if dayMode {
			fill, fg, topHi, botSh = rgb(232, 86, 36), rgb(255, 255, 255), rgb(252, 134, 88), rgb(176, 56, 18)
		} else {
			fill, fg, topHi, botSh = amber, rgb(20, 23, 26), hotAmber, rgb(168, 122, 28)
		}
	} else {
		if dayMode {
			fill, fg, topHi, botSh = rgb(242, 240, 234), rgb(24, 27, 30), rgb(255, 255, 253), rgb(198, 196, 188)
			if hov {
				fill = rgb(252, 251, 248)
			}
		} else {
			fill, fg, topHi, botSh = rgb(44, 50, 58), rgb(232, 238, 242), rgb(66, 74, 84), rgb(22, 26, 31)
			if hov {
				fill, fg = rgb(58, 66, 76), rgb(255, 255, 255)
			}
		}
	}

	// Physical lock or live press depression (2px travel)
	keyB := b
	if locked || (hov && d.pressing && !a.prefs.ReduceMotion) {
		keyB.y += 2
		keyB.h -= 2
	}
	d.fill(keyB, fill)
	d.segment(keyB.x, keyB.y, keyB.x+keyB.w-1, keyB.y, topHi)
	d.segment(keyB.x, keyB.y+keyB.h-1, keyB.x+keyB.w-1, keyB.y+keyB.h-1, botSh)

	cx := float64(keyB.x) + float64(keyB.w)*0.5
	cy := float64(keyB.y) + float64(keyB.h)*0.5
	d.flushAA()
	switch kind {
	case "prev":
		d.aaFillRoundedRect(cx-6.2, cy-5.2, 2.2, 10.4, 0.5, fg, 1)
		d.aaFillPolygon([]pointF{
			{cx + 5.6, cy - 5.4},
			{cx - 2.6, cy},
			{cx + 5.6, cy + 5.4},
		}, fg, 1)
	case "play":
		d.aaFillPolygon([]pointF{
			{cx - 4.4, cy - 6.0},
			{cx + 6.4, cy},
			{cx - 4.4, cy + 6.0},
		}, fg, 1)
	case "pause":
		d.aaFillRoundedRect(cx-4.6, cy-5.4, 3.2, 10.8, 0.6, fg, 1)
		d.aaFillRoundedRect(cx+1.4, cy-5.4, 3.2, 10.8, 0.6, fg, 1)
	case "next":
		d.aaFillPolygon([]pointF{
			{cx - 5.6, cy - 5.4},
			{cx + 2.6, cy},
			{cx - 5.6, cy + 5.4},
		}, fg, 1)
		d.aaFillRoundedRect(cx+4.0, cy-5.2, 2.2, 10.4, 0.5, fg, 1)
	case "rec":
		recDot := rgb(228, 66, 58)
		if locked {
			recDot = rgb(255, 240, 236)
		}
		d.aaFillCircle(cx, cy, 4.8, recDot, 1)
	case "eject":
		d.aaFillPolygon([]pointF{
			{cx, cy - 5.8},
			{cx + 5.8, cy + 1.0},
			{cx - 5.8, cy + 1.0},
		}, fg, 1)
		d.aaFillRoundedRect(cx-5.6, cy+3.0, 11.2, 2.4, 0.5, fg, 1)
	}
}

// paintFullCassetteBody draws a high-detail BASF LH super SM × Element-01/02 cassette shell:
//   - Top archival paper label with black square Side badge (A/B), bold index (01/02), and vibrant bottom spine bar
//   - Middle stadium-shaped pill viewing window with ASYMMETRIC magnetic tape spool thickness + live % readout
//   - Bottom trapezoidal magnetic head bridge with guide holes & corner screws
func (a *application) paintFullCassetteBody(b box, idx int, reelAngle, tapePos float64, showWave, waveActive bool) {
	d := a.draw
	cart := tapeCartridges[clamp(idx, 0, len(tapeCartridges)-1)]
	isRhine := cart.ThemeID == themeRhineLab

	var shellFill, shellStroke, labelBg, labelInk, subInk, spineCol, winFill, winStroke color
	if isRhine {
		shellFill = rgb(248, 246, 240)
		shellStroke = rgb(72, 76, 80)
		labelBg = rgb(252, 250, 244)
		labelInk = rgb(22, 25, 28)
		subInk = rgb(94, 100, 106)
		spineCol = rgb(226, 86, 18)
		winFill = rgb(28, 31, 35)
		winStroke = rgb(44, 48, 52)
	} else {
		shellFill = rgb(36, 40, 47)
		shellStroke = rgb(96, 106, 118)
		labelBg = rgb(244, 240, 230)
		labelInk = rgb(24, 27, 30)
		subInk = rgb(96, 100, 104)
		spineCol = rgb(245, 190, 68)
		winFill = rgb(18, 21, 26)
		winStroke = rgb(72, 80, 90)
	}

	d.border(b, shellFill, shellStroke)
	// Four corner cassette screws
	sc := rgb(138, 144, 150)
	for _, pt := range [4][2]int{{5, 5}, {b.w - 8, 5}, {5, b.h - 8}, {b.w - 8, b.h - 8}} {
		d.fill(box{b.x + pt[0], b.y + pt[1], 3, 3}, sc)
	}

	// 1) Top Paper Label Sticker (Element 01: 纸签与盒脊 + Theme Corporate Logo)
	lblH := max(32, b.h*34/100)
	lbl := box{b.x + 10, b.y + 7, b.w - 20, lblH}
	d.border(lbl, labelBg, rgb(206, 202, 192))
	// Vibrant bottom spine stripe along the label footer
	d.fill(box{lbl.x, lbl.y + lbl.h - 5, lbl.w, 5}, spineCol)
	// Subtle BASF drafting rule inside label
	d.segment(lbl.x+34, lbl.y+lbl.h-9, lbl.x+lbl.w-36, lbl.y+lbl.h-9, rgb(212, 208, 198))
	// Left Theme Logo badge (Endfield square corporate emblem / Rhine Lab 2.2:1 wide infinity emblem)
	logoW := 22
	if isRhine {
		logoW = 30
	}
	logoBox := box{lbl.x + 6, lbl.y + 6, logoW, 22}
	d.fill(logoBox, rgb(22, 25, 28))
	a.drawThemeLogo(logoBox, idx, rgb(252, 252, 250), spineCol, rgb(22, 25, 28))
	textX := lbl.x + 11 + logoW
	// Theme label title + sub-tag + right bold index number ("01" / "02")
	if lbl.h >= 42 {
		d.text(a.ui(cart.NameZH, cart.NameEN), box{textX, lbl.y + 4, lbl.w - (11 + logoW) - 34, 19}, 12, 750, false, labelInk, dtLeft)
		d.text(cart.Code+" · "+a.ui(cart.SubZH, cart.SubEN), box{textX, lbl.y + 23, lbl.w - (11 + logoW) - 34, 14}, 9, 600, true, subInk, dtLeft)
		d.displayText(cart.Index, box{lbl.x + lbl.w - 34, lbl.y + 4, 28, 28}, 20, 800, labelInk, dtRight)
	} else {
		d.text(a.ui(cart.NameZH, cart.NameEN), box{textX, lbl.y + 5, lbl.w - (11 + logoW) - 32, 20}, 11, 750, false, labelInk, dtLeft)
		d.displayText(cart.Index, box{lbl.x + lbl.w - 32, lbl.y + 3, 26, 22}, 17, 800, labelInk, dtRight)
	}

	// 2) Middle Stadium-Shaped Viewing Window with authentic tighter spindle spacing
	winY := lbl.y + lbl.h + 7
	winH := max(34, b.h*32/100)
	winW := max(118, b.w*68/100)
	winX := b.x + (b.w-winW)/2
	rad := float64(winH) * 0.5
	d.flushAA()
	d.aaFillRoundedRect(float64(winX-1), float64(winY-1), float64(winW+2), float64(winH+2), rad+1, winStroke, 1)
	d.aaFillRoundedRect(float64(winX), float64(winY), float64(winW), float64(winH), rad, winFill, 1)

	// Asymmetric magnetic tape spool coils (shorter authentic spindle distance!)
	pos := clamp01(tapePos)
	cy := float64(winY) + rad
	cxL := float64(winX) + rad + 2.0
	cxR := float64(winX+winW) - rad - 2.0
	hubR := max(8.5, rad*0.44)
	maxCoil := max(hubR+2, rad-3.2)
	leftCoilR := mix(maxCoil, hubR+2.5, pos)
	rightCoilR := mix(hubR+2.5, maxCoil, pos)

	// Ferric magnetic tape mass (warm dark brown like Element 02 & BASF LH super)
	tapeMassCol := rgb(84, 65, 52)
	tapeRimCol := rgb(106, 84, 68)
	d.aaFillCircle(cxL, cy, leftCoilR, tapeMassCol, 0.96)
	d.aaEllipseArc(cxL, cy, leftCoilR, leftCoilR, 0, 360, 1.0, tapeRimCol, 0.85)
	d.aaFillCircle(cxR, cy, rightCoilR, tapeMassCol, 0.96)
	d.aaEllipseArc(cxR, cy, rightCoilR, rightCoilR, 0, 360, 1.0, tapeRimCol, 0.85)

	// Spinning theme-specific reel hubs
	for _, cx := range []float64{cxL, cxR} {
		if isRhine {
			d.aaFillCircle(cx, cy, hubR, rgb(246, 245, 240), 1)
			d.aaEllipseArc(cx, cy, hubR, hubR, 0, 360, 1.2, rgb(24, 27, 30), 0.95)
			radA := reelAngle * math.Pi / 180.0
			d.aaDot(cx+(hubR*0.64)*math.Cos(radA), cy+(hubR*0.64)*math.Sin(radA), 2.0, spineCol, 0.98)
			d.aaFillCircle(cx, cy, hubR*0.42, rgb(24, 27, 30), 1)
		} else {
			d.aaFillCircle(cx, cy, hubR, rgb(236, 238, 234), 1)
			for k := 0; k < 6; k++ {
				ang := (reelAngle + float64(k)*60.0) * math.Pi / 180.0
				cs, sn := math.Cos(ang), math.Sin(ang)
				d.aaSegment(cx+hubR*0.44*cs, cy+hubR*0.44*sn, cx+hubR*0.92*cs, cy+hubR*0.92*sn, 1.5, rgb(32, 36, 42), 0.95)
			}
			d.aaFillCircle(cx, cy, hubR*0.46, rgb(22, 25, 30), 1)
		}
	}

	// Center audio waveform equalizer inside the viewing window (replaces percentage text)
	if showWave {
		const numBars = 7
		const barW = 3
		const barGap = 4
		totalW := numBars*barW + (numBars-1)*barGap
		startX := winX + (winW-totalW)/2
		midY := winY + winH/2
		maxHalf := max(6, winH/2-8)
		tSec := time.Since(appStart).Seconds()
		reduced := a.prefs.ReduceMotion
		for i := 0; i < numBars; i++ {
			distCenter := math.Abs(float64(i) - float64(numBars-1)*0.5)
			envelope := 1.0 - 0.14*distCenter
			halfH := 2
			if waveActive {
				if reduced {
					halfH = max(3, int(math.Round(float64(maxHalf)*(0.45+0.35*envelope)*float64(1+(i%2))/2.0)))
				} else {
					w1 := 0.5 + 0.5*math.Sin(tSec*6.2+float64(i)*0.95)
					w2 := 0.5 + 0.5*math.Sin(tSec*10.4-float64(i)*1.35)
					amp := (0.58*w1 + 0.42*w2) * envelope
					halfH = 3 + int(math.Round(amp*float64(maxHalf-3)))
				}
			}
			var barCol color
			if !waveActive {
				barCol = rgb(78, 86, 94)
			} else if isRhine {
				if distCenter < 1.2 {
					barCol = rgb(226, 86, 18)
				} else if distCenter < 2.2 {
					barCol = rhineLimeBright
				} else {
					barCol = rgb(236, 240, 238)
				}
			} else {
				if distCenter < 1.2 {
					barCol = rgb(255, 214, 96)
				} else if distCenter < 2.2 {
					barCol = amber
				} else {
					barCol = aqua
				}
			}
			d.fill(box{startX + i*(barW+barGap), midY - halfH, barW, halfH * 2}, barCol)
		}
	}

	// 3) Bottom Trapezoidal Magnetic Head Bridge (authentic compact cassette silhouette)
	brY := winY + winH + 6
	brH := b.y + b.h - 2 - brY
	if brH >= 12 {
		trW := b.w * 56 / 100
		trX := b.x + (b.w-trW)/2
		d.flushAA()
		bridgeFill := tint(shellFill, shellStroke, .24)
		d.aaFillPolygon([]pointF{
			{float64(trX + 8), float64(brY)},
			{float64(trX + trW - 8), float64(brY)},
			{float64(trX + trW), float64(b.y + b.h - 2)},
			{float64(trX), float64(b.y + b.h - 2)},
		}, bridgeFill, 1)
		// Capstan & alignment pin holes
		pinY := float64(brY) + float64(brH)*0.55
		d.aaFillCircle(float64(trX+26), pinY, 3.0, winFill, 1)
		d.aaFillCircle(float64(trX+trW-26), pinY, 3.0, winFill, 1)
		d.aaFillRoundedRect(float64(b.x+b.w/2-18), pinY-2.2, 36, 4.4, 1.5, winFill, 0.9)
	}
}

// Only END-01 has a visual identity in this build.
func (a *application) drawThemeLogo(b box, slot int, fg, accent, bg color) {
	d := a.draw
	cx := float64(b.x) + float64(b.w)*0.5
	cy := float64(b.y) + float64(b.h)*0.5
	r := float64(min(b.w, b.h)) * 0.42
	if r < 3.0 {
		return
	}
	d.flushAA()
	switch slot {
	case 0:
		// Endfield Industries corporate mark: bold sheared twin parallelogram blades + precision notch
		d.aaFillPolygon([]pointF{
			{cx - r*0.88, cy + r*0.72},
			{cx - r*0.26, cy - r*0.78},
			{cx + r*0.26, cy - r*0.78},
			{cx - r*0.36, cy + r*0.72},
		}, accent, 1)
		d.aaFillPolygon([]pointF{
			{cx - r*0.02, cy + r*0.72},
			{cx + r*0.42, cy - r*0.34},
			{cx + r*0.90, cy - r*0.34},
			{cx + r*0.46, cy + r*0.72},
		}, fg, 1)
		// Industrial core accent pip in upper-right
		d.aaFillPolygon([]pointF{
			{cx + r*0.50, cy - r*0.78},
			{cx + r*0.92, cy - r*0.78},
			{cx + r*0.78, cy - r*0.46},
			{cx + r*0.36, cy - r*0.46},
		}, accent, 1)

	}
}

func (a *application) paintPrefCardFrame(b box, title, desc string) {
	d := a.draw
	d.keyFace(b, sidebar, line)
	d.fill(box{b.x, b.y, 4, b.h}, amber)
	d.text(title, box{b.x + 16, b.y + 10, 240, 22}, 15, 700, false, ink, dtLeft)
	d.text(desc, box{b.x + 16, b.y + 34, 240, 18}, 11, 500, false, muted, dtLeft)
}

// paintSegmentedOption renders an Element-03 ("SIDE A + B" high-contrast orange/black) toggle segment.
func (a *application) paintSegmentedOption(b box, prefix, label string, active bool) {
	d := a.draw
	hov := b.inside(a.hoverX, a.hoverY)
	fill := rgb(32, 36, 42)
	fg := rgb(216, 222, 226)
	if dayMode {
		fill, fg = rgb(246, 245, 241), rgb(52, 58, 64)
		if hov && !active {
			fill, fg = rgb(255, 255, 253), rgb(20, 23, 26)
		}
	} else if hov && !active {
		fill, fg = rgb(48, 54, 62), rgb(255, 255, 255)
	}
	if active {
		if dayMode {
			fill, fg = rgb(24, 27, 30), rgb(252, 252, 250)
		} else {
			fill, fg = amber, rgb(20, 23, 26)
		}
	}
	if hov && d.pressing && !a.prefs.ReduceMotion {
		b.y += 2
		b.h -= 2
	}
	d.fill(b, fill)
	txt := label
	if prefix != "" {
		txt = prefix + "  " + label
	}
	d.text(txt, b, 13, 700, false, fg, dtCenter)
}

func boolF(v bool) float64 {
	if v {
		return 1.0
	}
	return 0.0
}

// ============================================================
// Full-Panel Theme-Specific Dynamic Switch Transitions
// ============================================================

func packPixelBGRA(r, g, b uint8) uint32 {
	return uint32(b) | uint32(g)<<8 | uint32(r)<<16 | 0xFF000000
}

func blendPixel32(dst uint32, r, g, b uint8, alpha float64) uint32 {
	if alpha <= 0 {
		return dst
	}
	if alpha >= 1 {
		return packPixelBGRA(r, g, b)
	}
	db := float64(dst & 255)
	dg := float64((dst >> 8) & 255)
	dr := float64((dst >> 16) & 255)
	inv := 1.0 - alpha
	nb := uint8(db*inv + float64(b)*alpha + 0.5)
	ng := uint8(dg*inv + float64(g)*alpha + 0.5)
	nr := uint8(dr*inv + float64(r)*alpha + 0.5)
	return packPixelBGRA(nr, ng, nb)
}

func (a *application) compositeThemeTransition(now time.Time) {
	tr := &a.themeTrans
	if !tr.active || a.draw == nil || a.draw.buffer == nil {
		return
	}
	p := uiProgress(now, tr.started, 0, themeTransitionDuration)
	if p >= 1 {
		tr.active = false
		tr.fromPixels = nil
		return
	}
	dst := a.draw.buffer.pixels32()
	w, h := a.draw.buffer.width, a.draw.buffer.height
	if w != tr.fromW || h != tr.fromH || len(dst) != len(tr.fromPixels) {
		tr.active = false
		tr.fromPixels = nil
		return
	}
	src := tr.fromPixels
	scale := max(1.0, a.panelScale)
	e := uiEase(p)

	if tr.toTheme == themeRhineLab {
		// Optical Aperture Iris ("PERMISSION AUTHORIZED" expanding circle)
		cx := float64(tr.originX) * scale
		cy := float64(tr.originY) * scale
		maxR := max(
			max(math.Hypot(cx, cy), math.Hypot(float64(w)-cx, cy)),
			max(math.Hypot(cx, float64(h)-cy), math.Hypot(float64(w)-cx, float64(h)-cy)),
		) + 18.0*scale
		curR := maxR * e
		ringW := 2.0 * scale
		innerRim := 4.4 * scale
		fadeOut := clamp01((1.0 - p) / 0.18)

		for y := 0; y < h; y++ {
			dy := float64(y) + 0.5 - cy
			dySq := dy * dy
			rowOff := y * w
			for x := 0; x < w; x++ {
				dx := float64(x) + 0.5 - cx
				dist := math.Sqrt(dx*dx + dySq)
				if dist > curR+ringW {
					dst[rowOff+x] = src[rowOff+x]
				} else if dist >= curR-ringW {
					cov := clamp01(1.0 - math.Abs(dist-curR)/max(1.0, ringW))
					basePx := src[rowOff+x]
					if dist < curR {
						basePx = dst[rowOff+x]
					}
					dst[rowOff+x] = blendPixel32(basePx, 24, 27, 30, cov*0.95*fadeOut)
				} else if dist >= curR-innerRim {
					cov := clamp01(1.0 - (curR-ringW-dist)/max(1.0, innerRim-ringW))
					dst[rowOff+x] = blendPixel32(dst[rowOff+x], 255, 255, 253, cov*0.85*fadeOut)
				}
			}
		}

		if curR > 16*scale && fadeOut > 0.05 {
			dotR := 4.5 * scale
			for _, baseAng := range [2]float64{-68.0, 112.0} {
				ang := (baseAng + p*145.0) * math.Pi / 180.0
				ox := cx + curR*math.Cos(ang)
				oy := cy + curR*math.Sin(ang)
				x0 := max(0, int(ox-dotR-2))
				x1 := min(w-1, int(ox+dotR+2))
				y0 := max(0, int(oy-dotR-2))
				y1 := min(h-1, int(oy+dotR+2))
				for py := y0; py <= y1; py++ {
					rowOff := py * w
					for px := x0; px <= x1; px++ {
						dDot := math.Hypot(float64(px)+0.5-ox, float64(py)+0.5-oy)
						if dDot < dotR+1.0 {
							cov := clamp01(dotR + 0.5 - dDot)
							dst[rowOff+px] = blendPixel32(dst[rowOff+px], 226, 86, 18, cov*fadeOut)
						}
					}
				}
			}
		}
		return
	}

	// To Endfield: 12-degree slanted Tactical Industrial Shutter wipe
	const slope = 0.212
	maxSpan := float64(w) + slope*float64(h) + 32.0*scale
	blade := -16.0*scale + maxSpan*e
	bladeW := 3.2 * scale
	trailW := 16.0 * scale
	fadeOut := clamp01((1.0 - p) / 0.16)

	for y := 0; y < h; y++ {
		frontX := blade - slope*float64(y)
		rowOff := y * w
		glitchShift := 0
		if (y/max(1, int(2*scale)))%2 == 0 {
			glitchShift = int(math.Round(2.5 * scale))
		}
		for x := 0; x < w; x++ {
			diff := float64(x) - frontX
			if diff > bladeW {
				dst[rowOff+x] = src[rowOff+x]
			} else if diff >= 0 {
				cov := clamp01(1.0 - diff/max(1.0, bladeW))
				sx := clamp(x+glitchShift, 0, w-1)
				dst[rowOff+x] = blendPixel32(src[rowOff+sx], 255, 214, 88, cov*0.96*fadeOut)
			} else if diff > -trailW {
				u := 1.0 - (-diff)/max(1.0, trailW)
				dst[rowOff+x] = blendPixel32(dst[rowOff+x], 245, 190, 68, u*u*0.42*fadeOut)
			}
		}
	}
}
