package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
	"unsafe"
)

// ==============================================================================
// Theme-Adaptive In-Memory Synth Preview Audio (Zero-Dependency PlaySoundW)
//   - Endfield (END-01): Industrial FM / Detuned Saw / Wavefolder / Metal Perc
//   - Rhine Lab (RL-02): Vintage Rhodes EP / Juno BBD Chorus / Tape Wow-Flutter / CR-78
// Plays completely independently alongside MCI tape playback!
// ==============================================================================
var lastSynthWav []byte

func playSynthPreviewTone(themeID string, voice, semi int, knobs [synthKnobCount]float64, vol float64) {
	if playSoundW.Find() != nil || vol <= 0.01 {
		return
	}
	isRhine := themeID == themeRhineLab
	const sr = 22050
	durMs := 280
	if voice == synthVoicePad {
		durMs = 460
	} else if voice == synthVoiceDrum {
		durMs = 200
	} else if isRhine && voice == synthVoiceLead {
		durMs = 360 // Rhodes EP warm bell decay
	}
	total := sr * durMs / 1000
	dataSize := total * 2
	wav := make([]byte, 44+dataSize)
	copy(wav[0:4], "RIFF")
	binary.LittleEndian.PutUint32(wav[4:8], uint32(36+dataSize))
	copy(wav[8:12], "WAVE")
	copy(wav[12:16], "fmt ")
	binary.LittleEndian.PutUint32(wav[16:20], 16)
	binary.LittleEndian.PutUint16(wav[20:22], 1)
	binary.LittleEndian.PutUint16(wav[22:24], 1)
	binary.LittleEndian.PutUint32(wav[24:28], sr)
	binary.LittleEndian.PutUint32(wav[28:32], sr*2)
	binary.LittleEndian.PutUint16(wav[32:34], 2)
	binary.LittleEndian.PutUint16(wav[34:36], 16)
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[40:44], uint32(dataSize))

	k0 := knobs[0] // Endfield: PROTO | Rhine: WARMTH (BBD Chorus)
	k1 := knobs[1] // Endfield: GRIT  | Rhine: DRIFT  (Tape Wow & Flutter)
	filt := knobs[2]
	space := knobs[3]
	freq := synthFreqForSemi(semi)
	if voice == synthVoiceBass {
		freq *= 0.5
	}

	var rng uint32 = 0x7E31A9B5 ^ uint32(semi*7919+voice*131)
	if isRhine {
		rng ^= 0x3C91F02A
	}
	nextNoise := func() float64 {
		rng = rng*1664525 + 1013904223
		return float64(rng&0xFFFF)/32768.0 - 1.0
	}

	lp := 0.0
	alpha := 0.08 + 0.72*clamp01(filt)
	if isRhine {
		// Warmer, silkier 12dB analog filter curve for Rhine Lab
		alpha = 0.06 + 0.56*clamp01(filt)
	}
	gain := 0.62 * clamp01(vol)
	phase := 0.0
	phaseChorus := 0.0

	for i := 0; i < total; i++ {
		t := float64(i) / sr
		var s float64

		if isRhine {
			// Vintage Tape Wow & Flutter LFO pitch drift
			wow := 1.0 + (0.008*k1)*math.Sin(2*math.Pi*4.6*t) + (0.003*k1)*math.Sin(2*math.Pi*11.3*t)
			instF := freq * wow
			phase += 2 * math.Pi * instF / sr
			phaseChorus += 2 * math.Pi * (instF * (1.0 + 0.0055*k0)) / sr

			switch voice {
			case synthVoiceDrum:
				pad := semi % synthDrumPads
				switch pad {
				case 0, 1: // CR-78 Warm Analog Kick / Soft Sub
					f0, fEnd := 124.0, 48.0
					if pad == 1 {
						f0, fEnd = 82.0, 38.0
					}
					f := fEnd + (f0-fEnd)*math.Exp(-t/0.028)
					env := math.Exp(-t / (0.085 + 0.07*space))
					s = math.Sin(2*math.Pi*f*t) * env
				case 2: // Wooden Lab Rimshot
					env := math.Exp(-t / 0.024)
					s = (0.62*math.Sin(2*math.Pi*520*t) + 0.38*math.Sin(2*math.Pi*1240*t) + 0.18*nextNoise()) * env
				case 3: // Soft Vintage Analog Snare
					env := math.Exp(-t / (0.062 + 0.05*space))
					s = (0.46*math.Sin(2*math.Pi*195*t)*math.Exp(-t/0.032) + 0.54*nextNoise()) * env
				case 4, 5: // Gentle Closed Hat / Tape Shaker
					dec := 0.026
					if pad == 5 {
						dec = 0.078
					}
					env := min(1.0, t/0.006) * math.Exp(-t/dec)
					s = nextNoise() * env * 0.58
				case 6: // Rhodes Orbital Chime
					env := math.Exp(-t / (0.11 + 0.09*space))
					s = (0.65*math.Sin(2*math.Pi*1046.5*t) + 0.35*math.Sin(2*math.Pi*2093.0*t)*math.Exp(-t/0.045)) * env
				default: // Warm Open-Reel Tape Crackle/Hiss Burst
					env := min(1.0, t/0.025) * math.Exp(-t/0.11)
					s = (0.45*nextNoise() + 0.28*math.Sin(2*math.Pi*330*t)) * env
				}
			case synthVoiceBass: // Warm Moog Triangle + Soft Saw
				env := min(1.0, t/0.008) * math.Exp(-t/(0.15+0.12*space))
				tri := (2.0 / math.Pi) * math.Asin(math.Sin(phase))
				sub := math.Sin(phase)
				ch := math.Sin(phaseChorus)
				s = (0.55*tri + 0.30*sub + 0.15*ch*k0) * env
			case synthVoicePad: // Solina Vintage Analog Strings
				att := min(1.0, t/0.095)
				rel := math.Exp(-max(0, t-0.16) / (0.17 + 0.15*space))
				s = (0.40*math.Sin(phase) +
					0.34*math.Sin(phaseChorus) +
					0.26*math.Sin(phase*2.0+0.6*k0)*0.65) * att * rel
			default: // Vintage Rhodes Electric Piano (Warm Sine + Bell Tine FM + BBD Chorus)
				env := min(1.0, t/0.005) * math.Exp(-t/(0.15+0.15*space))
				tineEnv := math.Exp(-t / 0.032)
				tine := math.Sin(phase*4.0) * tineEnv * (0.28 + 0.36*filt)
				body := math.Sin(phase + 0.45*tineEnv*math.Sin(phase*2.0))
				chorus := math.Sin(phaseChorus) * (0.32 + 0.48*k0)
				s = (0.62*body + 0.38*chorus + 0.24*tine) * env
			}
			// Gentle analog tape saturation (warm even-harmonic rounding)
			lp += alpha * (s - lp)
			out := math.Tanh(lp * (1.05 + 0.85*k0))
			if k1 > 0.08 {
				out += 0.014 * k1 * nextNoise() // whisper-quiet vintage tape hiss
			}
			out *= gain
			if out > 0.94 {
				out = 0.94
			} else if out < -0.94 {
				out = -0.94
			}
			binary.LittleEndian.PutUint16(wav[44+i*2:46+i*2], uint16(int16(out*32767.0)))
			continue
		}

		// Endfield Industrial Engine
		switch voice {
		case synthVoiceDrum:
			pad := semi % synthDrumPads
			switch pad {
			case 0, 1:
				f0, fEnd := 155.0, 44.0
				if pad == 1 {
					f0, fEnd = 92.0, 36.0
				}
				f := fEnd + (f0-fEnd)*math.Exp(-t/0.022)
				env := math.Exp(-t / (0.075 + 0.08*space))
				s = math.Sin(2*math.Pi*f*t) * env
				if t < 0.008 {
					s += 0.35 * nextNoise() * math.Exp(-t/0.003)
				}
			case 2, 3:
				env := math.Exp(-t / (0.048 + 0.06*space))
				fm := math.Sin(2*math.Pi*(420+260*k0)*t + (2.4+3.0*k0)*math.Sin(2*math.Pi*1180*t))
				s = (0.55*fm + 0.45*nextNoise()) * env
			case 4, 5:
				dec := 0.022
				if pad == 5 {
					dec = 0.095
				}
				env := math.Exp(-t / dec)
				s = nextNoise() * env * 0.72
			default:
				env := math.Exp(-t / (0.055 + 0.07*space))
				f := 960.0 + float64(pad-6)*420.0
				s = (0.65*math.Sin(2*math.Pi*f*t) + 0.35*math.Sin(2*math.Pi*f*1.5*t)) * env
			}
		case synthVoiceBass:
			env := min(1.0, t/0.006) * math.Exp(-t/(0.12+0.12*space))
			sub := math.Sin(2 * math.Pi * freq * t)
			sq := 1.0
			if math.Sin(2*math.Pi*freq*t) < 0 {
				sq = -1.0
			}
			s = (0.65*sub + 0.35*sq*(0.3+0.7*k0)) * env
		case synthVoicePad:
			att := min(1.0, t/0.075)
			rel := math.Exp(-max(0, t-0.14) / (0.14 + 0.14*space))
			s = (0.42*math.Sin(2*math.Pi*freq*t) +
				0.34*math.Sin(2*math.Pi*(freq*1.004)*t) +
				0.24*math.Sin(2*math.Pi*(freq*1.5)*t+k0*math.Sin(2*math.Pi*freq*2*t))) * att * rel
		default:
			env := min(1.0, t/0.004) * math.Exp(-t/(0.085+0.12*space))
			p1 := math.Mod(freq*t, 1.0)*2 - 1
			p2 := math.Mod(freq*1.005*t, 1.0)*2 - 1
			fm := math.Sin(2*math.Pi*freq*t + (1.2+2.8*k0)*math.Exp(-t/0.04)*math.Sin(2*math.Pi*freq*2.0*t))
			s = (0.44*(p1+p2)*0.5 + 0.56*fm) * env
		}
		lp += alpha * (s - lp)
		out := lp
		if k1 > 0.02 {
			out = math.Tanh(out * (1.0 + k1*3.4))
		}
		out *= gain
		if out > 0.94 {
			out = 0.94
		} else if out < -0.94 {
			out = -0.94
		}
		binary.LittleEndian.PutUint16(wav[44+i*2:46+i*2], uint16(int16(out*32767.0)))
	}
	lastSynthWav = wav
	call(playSoundW, uintptr(unsafe.Pointer(&lastSynthWav[0])), 0, 0x00000007)
}

func (a *application) openLocalTapesDir() {
	dir := ""
	if cfg, err := os.UserConfigDir(); err == nil {
		dir = filepath.Join(cfg, "KayDeckTerminal", "tapes")
		_ = os.MkdirAll(dir, 0700)
	}
	if dir != "" {
		call(proc(shell32, "ShellExecuteW"), a.panel,
			uintptr(unsafe.Pointer(textPointer("open"))),
			uintptr(unsafe.Pointer(textPointer(dir))), 0, 0, 1)
		a.status = a.ui("已打开 tapes/ 音频目录 · 放入 .mp3/.wav 即可播放", "Opened tapes/ folder · drop .mp3/.wav tracks to play")
	}
}

// ==============================================================================
// Deck Studio Interaction (Mouse Down / Move / Click / Right-Click / Wheel / Key)
// ==============================================================================
func (a *application) deckStudioMouseDown(x, y int) bool {
	if !a.opened || !a.deckMode || a.settings {
		return false
	}
	now := time.Now()
	switch a.tape.stage {
	case deckStageTape:
		if tapeGainBox.inside(x, y) {
			a.tape.draggingGain = true
			a.tape.setVolumeFromY(y, now)
			a.applyTapeAudioVolume()
			a.redraw()
			return true
		}
		if tapeOledBox.inside(x, y) && !a.tape.ejected {
			a.tape.draggingSeek = true
			a.seekTapeFromOledX(x)
			a.redraw()
			return true
		}
		if (tapePrevBtn.inside(x, y) || tapeRewBtn.inside(x, y)) && !a.tape.ejected {
			a.tape.scrubDir = -1
			a.tape.scrubDownAt = now
			a.tape.scrubActive = false
			a.redraw()
			return true
		}
		if (tapeNextBtn.inside(x, y) || tapeFfBtn.inside(x, y)) && !a.tape.ejected {
			a.tape.scrubDir = 1
			a.tape.scrubDownAt = now
			a.tape.scrubActive = false
			a.redraw()
			return true
		}
		if tapeStemSlideBox.inside(x, y) && a.tape.currentTrack().hasDualStem() {
			a.tape.draggingStem = true
			a.tape.stemDragPos = clamp01(float64(x-(tapeStemSlideBox.x+92)) / float64(max(1, tapeStemSlideBox.w-184)))
			a.redraw()
			return true
		}
	case deckStageSynth:
		if synthVolBar.inside(x, y) {
			a.synth.dragVol = true
			a.synth.setVolumeFromX(x)
			a.redraw()
			return true
		}
		for i := 0; i < synthKnobCount; i++ {
			if synthKnobCellBox(i).inside(x, y) {
				cx, cy := synthKnobCenter(i)
				a.synth.dragKnob = i
				a.synth.setKnob(i, rotaryArcValue(x, y, cx, cy, a.synth.knobs[i]), now)
				a.redraw()
				return true
			}
		}
		if slot, semi, label, locked := a.synth.hitKeybed(x, y); slot >= 0 {
			if locked {
				a.status = fmt.Sprintf(a.ui("防跑调已开启 (%s) · 点「防跑调」可切自由半音", "Scale Lock ON (%s) · toggle Scale Lock for chromatic"), a.synth.scaleLabel(false))
				playTapeSFX(tapeSFXClick)
			} else {
				a.synth.triggerKey(slot, semi, label, now)
				realSemi := semi
				if a.synth.voice != synthVoiceDrum {
					realSemi = semi + a.synth.octave*12
				}
				a.synth.recordNoteEvent(a.synth.voice, realSemi, label, now)
				if a.synth.enabled {
					playSynthPreviewTone(a.synth.themeID, a.synth.voice, realSemi, a.synth.knobs, a.synth.volume)
				}
			}
			a.redraw()
			return true
		}
	}
	return false
}

func (a *application) deckStudioMouseMove(x, y int) {
	if a.tape.draggingGain {
		if !keyHeld(vkLButton) {
			a.tape.draggingGain = false
			a.redraw()
			return
		}
		a.tape.setVolumeFromY(y, time.Now())
		a.applyTapeAudioVolume()
		a.redraw()
		return
	}
	if a.tape.draggingSeek {
		if !keyHeld(vkLButton) {
			a.tape.draggingSeek = false
			a.redraw()
			return
		}
		a.seekTapeFromOledX(x)
		a.redraw()
		return
	}
	if a.tape.draggingStem {
		if !keyHeld(vkLButton) {
			a.tape.draggingStem = false
			a.setTapeVocalStem(a.tape.stemDragPos >= 0.5, time.Now())
			a.redraw()
			return
		}
		a.tape.stemDragPos = clamp01(float64(x-(tapeStemSlideBox.x+92)) / float64(max(1, tapeStemSlideBox.w-184)))
		a.redraw()
		return
	}
	if a.synth.dragVol {
		if !keyHeld(vkLButton) {
			a.synth.dragVol = false
			a.redraw()
			return
		}
		a.synth.setVolumeFromX(x)
		a.redraw()
		return
	}
	if a.synth.dragKnob >= 0 {
		if !keyHeld(vkLButton) {
			a.synth.dragKnob = -1
			a.redraw()
			return
		}
		i := a.synth.dragKnob
		cx, cy := synthKnobCenter(i)
		a.synth.setKnob(i, rotaryArcValue(x, y, cx, cy, a.synth.knobs[i]), time.Now())
		a.redraw()
	}
}

func (a *application) deckStudioWheel(x, y, amount int) bool {
	if !a.opened || !a.deckMode || a.settings {
		return false
	}
	now := time.Now()
	delta := 0.04
	if amount < 0 {
		delta = -0.04
	}
	switch a.tape.stage {
	case deckStageTape:
		if tapeGainBox.inside(x, y) || tapeLeftFlankBox.inside(x, y) {
			a.tape.setVolume(a.tape.volume+delta, now)
			a.applyTapeAudioVolume()
			a.redraw()
			return true
		}
		if tapeOledBox.inside(x, y) && !a.tape.ejected {
			dMs := tapeScrubStepMs
			if amount < 0 {
				dMs = -tapeScrubStepMs
			}
			a.seekTapeByDeltaMs(dMs)
			a.redraw()
			return true
		}
	case deckStageSynth:
		if synthVolBar.inside(x, y) {
			a.synth.volume = clamp01(a.synth.volume + delta)
			a.redraw()
			return true
		}
		for i := 0; i < synthKnobCount; i++ {
			if synthKnobCellBox(i).inside(x, y) {
				a.synth.setKnob(i, a.synth.knobs[i]+delta, now)
				a.redraw()
				return true
			}
		}
	case deckStageBeat:
		if deckSeqBpmRead.inside(x, y) {
			step := 2
			if amount < 0 {
				step = -2
			}
			a.synth.seqBPM = clamp(a.synth.seqBPM+step, 60, 180)
			a.redraw()
			return true
		}
		if trackPanelBox.inside(x, y) {
			if !a.tape.sideB {
				tracks := a.tape.tracksForCart(a.tape.loadedIdx)
				maxScroll := max(0, len(tracks)-4)
				if maxScroll > 0 {
					if amount < 0 {
						a.tape.trackScroll = clamp(a.tape.trackScroll+1, 0, maxScroll)
					} else {
						a.tape.trackScroll = clamp(a.tape.trackScroll-1, 0, maxScroll)
					}
					a.redraw()
					return true
				}
			} else {
				maxScroll := max(0, len(a.synth.sideBTracks)-4)
				if maxScroll > 0 {
					if amount < 0 {
						a.synth.sideBScroll = clamp(a.synth.sideBScroll+1, 0, maxScroll)
					} else {
						a.synth.sideBScroll = clamp(a.synth.sideBScroll-1, 0, maxScroll)
					}
					a.redraw()
					return true
				}
			}
		}
	}
	return false
}

func (a *application) deckStudioRightClick(x, y int) bool {
	if !a.opened || !a.deckMode || a.settings {
		return false
	}
	now := time.Now()
	switch a.tape.stage {
	case deckStageTape:
		if tapeFolderBtn.inside(x, y) {
			playTapeSFX(tapeSFXClick)
			a.openLocalTapesDir()
			a.redraw()
			return true
		}
	case deckStageSynth:
		for i := 0; i < synthKnobCount; i++ {
			if synthKnobCellBox(i).inside(x, y) {
				a.synth.resetKnob(i, now)
				playTapeSFX(tapeSFXClick)
				a.redraw()
				return true
			}
		}
	case deckStageBeat:
		if deckDropZoneHint.inside(x, y) {
			playTapeSFX(tapeSFXClick)
			a.openLocalTapesDir()
			a.redraw()
			return true
		}
		for tr := 0; tr < synthSeqTracks; tr++ {
			for st := 0; st < synthSeqSteps; st++ {
				if deckSeqStepBox(tr, st).inside(x, y) {
					a.synth.toggleSeqStep(tr, st, true)
					playTapeSFX(tapeSFXClick)
					a.redraw()
					return true
				}
			}
		}
	}
	return false
}

func (a *application) deckStudioClick(x, y int) bool {
	if a.tape.draggingGain {
		a.tape.draggingGain = false
		a.redraw()
		return true
	}
	if a.tape.draggingSeek {
		a.tape.draggingSeek = false
		a.redraw()
		return true
	}
	if a.tape.draggingStem {
		a.tape.draggingStem = false
		// Decide target from final pointer position (clicking left side -> INST, right side -> VOCAL)
		midX := tapeStemSlideBox.x + tapeStemSlideBox.w/2
		wantVocal := x >= midX
		if math.Abs(float64(x-midX)) < 16 {
			wantVocal = !a.tape.vocalOn
		}
		playTapeSFX(tapeSFXClick)
		a.setTapeVocalStem(wantVocal, time.Now())
		a.redraw()
		return true
	}
	if a.tape.scrubDir != 0 {
		dir := a.tape.scrubDir
		wasScrub := a.tape.scrubActive
		a.tape.scrubDir = 0
		a.tape.scrubActive = false
		if !wasScrub {
			playTapeSFX(tapeSFXClick)
			if tapeRewBtn.inside(x, y) {
				a.seekTapeByDeltaMs(-10000)
			} else if tapeFfBtn.inside(x, y) {
				a.seekTapeByDeltaMs(10000)
			} else if dir < 0 {
				a.tapePrevTrackAction()
			} else {
				a.tapeNextTrackAction()
			}
		}
		a.redraw()
		return true
	}
	if a.synth.dragVol {
		a.synth.dragVol = false
		a.redraw()
		return true
	}
	if a.synth.dragKnob >= 0 {
		a.synth.dragKnob = -1
		a.redraw()
		return true
	}
	if !a.opened || !a.deckMode || a.settings {
		return false
	}
	now := time.Now()

	// 1. Top 3-Segment Hardware Selector + Quick Dual-Engine Controls
	for i := 0; i < 3; i++ {
		if deckSegBtnBox(i).inside(x, y) {
			if a.tape.stage != i {
				dir := 1
				if i < a.tape.stage {
					dir = -1
				}
				a.beginPanelTransition(box{16, 126, 872, 380}, dir, now)
				a.tape.setStage(i, now, a.prefs.ReduceMotion)
				if i != deckStageTape {
					a.tape.clearRackHover(now, a.prefs.ReduceMotion)
				}
				a.triggerClickFlash(deckSegBtnBox(i), now)
				playTapeSFX(tapeSFXClick)
				a.redraw()
			}
			return true
		}
	}
	if deckQuickTapePill.inside(x, y) {
		a.triggerClickFlash(deckQuickTapePill, now)
		playTapeSFX(tapeSFXClick)
		a.toggleTapePlayPause(now)
		return true
	}
	if deckQuickBeatPill.inside(x, y) {
		a.triggerClickFlash(deckQuickBeatPill, now)
		if !a.synth.enabled {
			a.synth.enabled = true
		}
		a.synth.seqRunning = !a.synth.seqRunning
		a.synth.seqLastAt = now
		playTapeSFX(tapeSFXClick)
		a.redraw()
		return true
	}

	// 2. Stage-Specific Clicks
	switch a.tape.stage {
	case deckStageTape:
		if slot := a.tape.rackHitSlot(x, y, now, a.prefs.ReduceMotion); slot >= 0 {
			if slot < tapeActiveSlotCount {
				a.tape.rackNoteZH, a.tape.rackNoteEN = "", ""
				a.requestTapeLoad(slot, now)
			} else {
				rt := rackThemeForSlot(slot)
				a.tape.rackNoteZH = fmt.Sprintf("「%s」主题磁带造型已就绪，将于后续版本实装", rt.titleZH)
				a.tape.rackNoteEN = fmt.Sprintf("«%s» theme cassette styled — coming in a future update", rt.titleEN)
				a.tape.rackNoteAt = now
				playTapeSFX(tapeSFXClick)
				a.redraw()
			}
			return true
		}
		switch {
		case tapePrevBtn.inside(x, y):
			playTapeSFX(tapeSFXClick)
			a.tapePrevTrackAction()
			a.redraw()
			return true
		case tapePlayBtn.inside(x, y), tapeRunBtn.inside(x, y):
			playTapeSFX(tapeSFXClick)
			a.toggleTapePlayPause(now)
			return true
		case tapeNextBtn.inside(x, y):
			playTapeSFX(tapeSFXClick)
			a.tapeNextTrackAction()
			a.redraw()
			return true
		case tapeRecBtn.inside(x, y):
			if a.tape.ejected {
				a.requestTapeLoad(a.tape.loadedIdx, now)
				return true
			}
			a.tape.recording = !a.tape.recording
			if a.tape.recording {
				a.tape.recStartedAt = now
				a.tape.sideB = true
				a.status = a.ui("● 正在刻录至 B 面 · 可切换「02 合成演奏台」弹奏，再按 ● 完成写入", "● REC to SIDE B · play in Stage 02 Synth, press ● again to save")
			} else {
				item := a.synth.addSideBRecording()
				a.status = fmt.Sprintf(a.ui("已刻录写入 B 面：%s", "Saved to SIDE B: %s"), item.Title)
			}
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case tapeEjectBtn.inside(x, y), tapeLockBtn.inside(x, y):
			if a.tape.ejected {
				a.requestTapeLoad(a.tape.loadedIdx, now)
			} else if a.tape.requestEject(now, a.prefs.ReduceMotion) {
				a.tape.recording = false
				playTapeSFX(tapeSFXEject)
				a.stopTapeAudio()
				a.updateLyricOverlay(now)
				a.redraw()
			}
			return true
		case tapeTrackBtn.inside(x, y):
			// Open Stage 03 Playlist directly for clean song browsing & management
			a.beginPanelTransition(box{16, 126, 872, 380}, 1, now)
			a.tape.setStage(deckStageBeat, now, a.prefs.ReduceMotion)
			a.tape.clearRackHover(now, a.prefs.ReduceMotion)
			a.triggerClickFlash(tapeTrackBtn, now)
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case tapeMuteBtn.inside(x, y), tapePwrBtn.inside(x, y):
			a.tape.toggleMute(now)
			playTapeSFX(tapeSFXClick)
			a.applyTapeAudioVolume()
			a.redraw()
			return true
		case tapeLoopBtn.inside(x, y):
			a.tape.cyclePlayMode()
			playTapeSFX(tapeSFXClick)
			a.status = fmt.Sprintf(a.ui("播放顺序已切换为：%s", "Playback order: %s"), a.tape.playModeLabel(a.prefs.Language != "en"))
			a.redraw()
			return true
		case tapeSideBtn.inside(x, y):
			a.tape.toggleSide()
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case tapeRewBtn.inside(x, y):
			playTapeSFX(tapeSFXClick)
			a.seekTapeByDeltaMs(-10000)
			a.redraw()
			return true
		case tapeFfBtn.inside(x, y):
			playTapeSFX(tapeSFXClick)
			a.seekTapeByDeltaMs(10000)
			a.redraw()
			return true
		case tapeStemSlideBox.inside(x, y) && a.tape.currentTrack().hasDualStem():
			playTapeSFX(tapeSFXClick)
			a.setTapeVocalStem(x >= tapeStemSlideBox.x+tapeStemSlideBox.w/2, now)
			a.redraw()
			return true
		case tapeFolderBtn.inside(x, y):
			a.triggerClickFlash(tapeFolderBtn, now)
			playTapeSFX(tapeSFXClick)
			a.promptAddCustomTracks()
			return true
		case tapeBayBox.inside(x, y):
			if a.tape.ejected {
				a.requestTapeLoad(a.tape.loadedIdx, now)
				return true
			}
		}

	case deckStageSynth:
		if synthKeybedBox.inside(x, y) {
			return true
		}
		for v := 0; v < 4; v++ {
			if synthVoiceBtn(v).inside(x, y) {
				a.synth.voice = v
				a.triggerClickFlash(synthVoiceBtn(v), now)
				playTapeSFX(tapeSFXClick)
				a.redraw()
				return true
			}
		}
		switch {
		case synthRecBtn.inside(x, y):
			a.triggerClickFlash(synthRecBtn, now)
			playTapeSFX(tapeSFXClick)
			if a.synth.toggleRec(now) {
				a.status = a.ui("● 采样录音中 · 弹奏下方琴键或打击垫（支持循环叠录）", "● Recording sampler · play keys or drum pads (overdub ready)")
			} else {
				a.status = fmt.Sprintf(a.ui("采样已停止 · 已捕获 %d 个音符事件，可点「循环」试听或「保存」入库", "Recording stopped · %d note(s) captured, click Loop or Save"), len(a.synth.recEvents))
			}
			a.redraw()
			return true
		case synthLoopBtn.inside(x, y):
			a.triggerClickFlash(synthLoopBtn, now)
			playTapeSFX(tapeSFXClick)
			if a.synth.toggleRecLoop(now) {
				a.status = a.ui("⟳ 正在循环回放采样 · 再次按「● 录音」可叠录第二轨", "⟳ Looping recorded take · press ● Rec again to overdub")
			} else if len(a.synth.recEvents) == 0 {
				a.status = a.ui("暂无采样录音 · 先点击「● 录音」弹奏一段旋律或鼓点", "No take yet · click ● Rec and play a phrase first")
			} else {
				a.status = a.ui("已停止采样循环", "Sampler loop stopped")
			}
			a.redraw()
			return true
		case synthSaveBtn.inside(x, y):
			a.triggerClickFlash(synthSaveBtn, now)
			if a.synth.recActive {
				a.synth.toggleRec(now)
			}
			item := a.synth.addSideBRecording()
			a.tape.sideB = true
			playTapeSFX(tapeSFXLock)
			a.status = fmt.Sprintf(a.ui("已保存至「03 节拍与曲库 · SIDE B」：%s（支持试听与导出 MP3）", "Saved to Stage 03 SIDE B: %s (preview & MP3 export ready)"), item.Title)
			a.redraw()
			return true
		case synthClearRecBtn.inside(x, y):
			a.triggerClickFlash(synthClearRecBtn, now)
			playTapeSFX(tapeSFXClick)
			a.synth.clearRecording()
			a.status = a.ui("已清空当前临时采样缓冲", "Cleared current sampler buffer")
			a.redraw()
			return true
		case synthScaleBtn.inside(x, y):
			a.synth.scaleLock = !a.synth.scaleLock
			a.triggerClickFlash(synthScaleBtn, now)
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case synthJamBtn.inside(x, y):
			a.triggerClickFlash(synthJamBtn, now)
			playTapeSFX(tapeSFXClick)
			if a.synth.toggleJamSync() {
				if a.synth.jamSync {
					a.status = a.ui("已开启伴奏同步 (Gm/B♭ · 120 BPM) · 琴键与 Make a Little Room 完全合拍", "Jam Sync ON (Gm/Bb · 120 BPM) · keys tuned to Make a Little Room")
				} else {
					a.status = a.ui("已恢复莱茵默认调式 (F Lydian · 98 BPM)", "Restored Rhine Lab default scale (F Lydian · 98 BPM)")
				}
			} else {
				a.status = a.ui("切换至「02 莱茵生命」磁带可启用 Make a Little Room 伴奏同步", "Load 02 Rhine Lab tape to unlock Make a Little Room Jam Sync")
			}
			a.redraw()
			return true
		case synthStripBtn.inside(x, y):
			a.synth.stripMode = !a.synth.stripMode
			if a.synth.voice == synthVoiceDrum {
				a.synth.voice = synthVoiceLead
			}
			a.triggerClickFlash(synthStripBtn, now)
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case synthOctDown.inside(x, y):
			a.synth.octave = clamp(a.synth.octave-1, -1, 1)
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case synthOctUp.inside(x, y):
			a.synth.octave = clamp(a.synth.octave+1, -1, 1)
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		}

	case deckStageBeat:
		switch {
		case deckSeqPlayBtn.inside(x, y):
			a.synth.seqRunning = !a.synth.seqRunning
			a.synth.seqLastAt = now
			a.triggerClickFlash(deckSeqPlayBtn, now)
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case deckSeqBpmDown.inside(x, y):
			a.synth.seqBPM = clamp(a.synth.seqBPM-5, 60, 180)
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case deckSeqBpmUp.inside(x, y):
			a.synth.seqBPM = clamp(a.synth.seqBPM+5, 60, 180)
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case deckSeqClearBtn.inside(x, y):
			a.synth.clearPattern()
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case deckSeqCommitBtn.inside(x, y):
			item := a.synth.addSideBRecording()
			a.tape.sideB = true
			a.triggerClickFlash(deckSeqCommitBtn, now)
			a.status = fmt.Sprintf(a.ui("已将当前节拍刻录至 B 面：%s", "Committed beat to SIDE B: %s"), item.Title)
			playTapeSFX(tapeSFXLock)
			a.redraw()
			return true
		case deckSideABtn.inside(x, y):
			a.tape.sideB = false
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case deckSideBBtn.inside(x, y):
			a.tape.sideB = true
			playTapeSFX(tapeSFXClick)
			a.redraw()
			return true
		case deckDropZoneHint.inside(x, y):
			a.triggerClickFlash(deckDropZoneHint, now)
			playTapeSFX(tapeSFXClick)
			a.promptAddCustomTracks()
			return true
		}
		for p := 0; p < synthSeqPatterns; p++ {
			if deckSeqPatternBtn(p).inside(x, y) {
				a.synth.seqPat = p
				playTapeSFX(tapeSFXClick)
				a.redraw()
				return true
			}
		}
		for tr := 0; tr < synthSeqTracks; tr++ {
			for st := 0; st < synthSeqSteps; st++ {
				if deckSeqStepBox(tr, st).inside(x, y) {
					a.synth.toggleSeqStep(tr, st, false)
					playTapeSFX(tapeSFXClick)
					a.redraw()
					return true
				}
			}
		}
		if !a.tape.sideB {
			cart := a.tape.currentCart()
			tracks := a.tape.tracksForCart(a.tape.loadedIdx)
			maxScroll := max(0, len(tracks)-4)
			a.tape.trackScroll = clamp(a.tape.trackScroll, 0, maxScroll)
			curTI := a.tape.currentTrackIndex()
			for row := 0; row < 4 && a.tape.trackScroll+row < len(tracks); row++ {
				i := a.tape.trackScroll + row
				tr := tracks[i]
				r := deckTrackRowBox(row)
				if !r.inside(x, y) {
					continue
				}
				if tr.isCustom() && deckTrackMoveUpBtn(row).inside(x, y) {
					if a.tape.customLib.moveUp(cart.ThemeID, tr.CustomID) {
						playTapeSFX(tapeSFXClick)
						a.redraw()
					}
					return true
				}
				if tr.isCustom() && deckTrackRemoveBtn(row).inside(x, y) {
					if curTI == i {
						a.stopTapeAudio()
						a.tape.playing = false
					}
					a.tape.customLib.remove(cart.ThemeID, tr.CustomID)
					a.tape.currentTrackIndex()
					a.tape.trackScroll = clamp(a.tape.trackScroll, 0, max(0, len(a.tape.tracksForCart(a.tape.loadedIdx))-4))
					playTapeSFX(tapeSFXClick)
					a.updateLyricOverlay(now)
					a.redraw()
					return true
				}
				if curTI == i && tr.hasDualStem() && x >= r.x+r.w-96 {
					playTapeSFX(tapeSFXClick)
					a.toggleTapeVocalStem()
					a.redraw()
					return true
				}
				playTapeSFX(tapeSFXClick)
				if curTI == i {
					// Clicking the already selected row cleanly toggles play/pause (true resume!)
					a.toggleTapePlayPause(now)
				} else {
					a.stopTapeAudio()
					a.tape.selectTrack(i)
					a.tape.playing = true
					if a.tape.ejected {
						a.requestTapeLoad(a.tape.loadedIdx, now)
					} else {
						a.syncTapeAudioPlaybackAt(0)
					}
				}
				a.redraw()
				return true
			}
		} else {
			maxScroll := max(0, len(a.synth.sideBTracks)-4)
			a.synth.sideBScroll = clamp(a.synth.sideBScroll, 0, maxScroll)
			for row := 0; row < 4 && a.synth.sideBScroll+row < len(a.synth.sideBTracks); row++ {
				i := a.synth.sideBScroll + row
				r := deckTrackRowBox(row)
				if !r.inside(x, y) {
					continue
				}
				lp := a.synth.sideBTracks[i]
				if sideBExportBtn(row).inside(x, y) {
					a.triggerClickFlash(sideBExportBtn(row), now)
					playTapeSFX(tapeSFXClick)
					a.promptExportSideBLoop(lp)
					return true
				}
				if sideBDeleteBtn(row).inside(x, y) {
					playTapeSFX(tapeSFXClick)
					if a.synth.deleteSideBRecording(i) {
						a.status = fmt.Sprintf(a.ui("已删除刻录曲目：%s", "Deleted recording: %s"), lp.Title)
					}
					a.redraw()
					return true
				}
				// Clicking the row loads its pattern/BPM and plays an instant real stereo DSP preview!
				a.synth.sideBIdx = i
				a.synth.seqPat = clamp(lp.Pattern, 0, synthSeqPatterns-1)
				a.synth.seqBPM = clamp(lp.BPM, 60, 180)
				if lp.HasGrid {
					a.synth.patterns[a.synth.seqPat] = lp.Grid
				}
				a.playSideBLoopPreview(lp)
				a.status = fmt.Sprintf(a.ui("正在试听刻录：%s · 点击右侧 [MP3] 可导出音频文件", "Previewing: %s · click [MP3] to export"), lp.Title)
				a.redraw()
				return true
			}
		}
	}
	return false
}

// deckStudioKeyDown maps PC keyboard keys (Z..M , . / + S D G H J L ; + 1..4 + Space) to the active synth engine.
func (a *application) deckStudioKeyDown(key uintptr) bool {
	if !a.deckMode || a.settings {
		return false
	}
	now := time.Now()
	if key == 0x20 {
		a.synth.seqRunning = !a.synth.seqRunning
		a.synth.seqLastAt = now
		playTapeSFX(tapeSFXClick)
		a.redraw()
		return true
	}
	if key >= '1' && key <= '4' {
		a.synth.voice = int(key - '1')
		playTapeSFX(tapeSFXClick)
		a.redraw()
		return true
	}
	if a.synth.voice == synthVoiceDrum {
		drumKeys := [8]uintptr{'Z', 'X', 'C', 'V', 'A', 'S', 'D', 'F'}
		for i, k := range drumKeys {
			if key == k {
				_, code, _ := a.synth.drumSpec(i)
				a.synth.triggerKey(i, i, code, now)
				a.synth.recordNoteEvent(synthVoiceDrum, i, code, now)
				if a.synth.enabled {
					playSynthPreviewTone(a.synth.themeID, synthVoiceDrum, i, a.synth.knobs, a.synth.volume)
				}
				a.redraw()
				return true
			}
		}
		return false
	}
	if a.synth.stripMode {
		stripKeys := [12]uintptr{'Z', 'X', 'C', 'V', 'B', 'N', 'M', 0xBC, 0xBE, 0xBF, 'Q', 'W'}
		for i, k := range stripKeys {
			if key == k {
				sm, nm := a.synth.stripNote(i)
				a.synth.triggerKey(i, sm, nm, now)
				a.synth.recordNoteEvent(a.synth.voice, sm+a.synth.octave*12, nm, now)
				if a.synth.enabled {
					playSynthPreviewTone(a.synth.themeID, a.synth.voice, sm+a.synth.octave*12, a.synth.knobs, a.synth.volume)
				}
				a.redraw()
				return true
			}
		}
		return false
	}
	whiteKeys := [10]uintptr{'Z', 'X', 'C', 'V', 'B', 'N', 'M', 0xBC, 0xBE, 0xBF}
	for i, k := range whiteKeys {
		if key == k {
			sm := synthWhiteSemis[i]
			if a.synth.scaleLock && !a.synth.inScale(sm) {
				playTapeSFX(tapeSFXClick)
				a.redraw()
				return true
			}
			oct := 3 + sm/12 + a.synth.octave
			lbl := fmt.Sprintf("%s%d", synthWhiteLabels[i], oct)
			a.synth.triggerKey(i, sm, lbl, now)
			a.synth.recordNoteEvent(a.synth.voice, sm+a.synth.octave*12, lbl, now)
			if a.synth.enabled {
				playSynthPreviewTone(a.synth.themeID, a.synth.voice, sm+a.synth.octave*12, a.synth.knobs, a.synth.volume)
			}
			a.redraw()
			return true
		}
	}
	blackKeys := [7]uintptr{'S', 'D', 'G', 'H', 'J', 'L', 0xBA}
	for i, k := range blackKeys {
		if key == k {
			sm := synthBlackSemis[i]
			if a.synth.scaleLock && !a.synth.inScale(sm) {
				playTapeSFX(tapeSFXClick)
				a.redraw()
				return true
			}
			lbl := fmt.Sprintf("%s#", synthWhiteLabels[synthSharpAnchors[i]])
			a.synth.triggerKey(10+i, sm, lbl, now)
			a.synth.recordNoteEvent(a.synth.voice, sm+a.synth.octave*12, lbl, now)
			if a.synth.enabled {
				playSynthPreviewTone(a.synth.themeID, a.synth.voice, sm+a.synth.octave*12, a.synth.knobs, a.synth.volume)
			}
			a.redraw()
			return true
		}
	}
	return false
}

// ==============================================================================
// 3-Stage Deck Studio Renderer (Endfield Industrial <-> Rhine Lab Access OS)
// ==============================================================================
func (a *application) paintDeckStudio(now time.Time) {
	a.paintDeckStudioTopBar(now)
	switch a.tape.stage {
	case deckStageTape:
		a.paintStage1TapeUnit(now)
		a.paintStage1HoverArchiveRack(now)
	case deckStageSynth:
		a.paintStage2SynthInstrument(now)
	case deckStageBeat:
		a.paintStage3BeatAndTracks(now)
	}
}

func (a *application) paintDeckStudioTopBar(now time.Time) {
	d := a.draw

	// 1. Tactile 3-Segment Hardware Selector Rail with Gliding Active Carriage
	railBg, railStroke := rgb(15, 18, 22), rgb(64, 72, 82)
	segBg, segStroke, segHovBg := rgb(27, 31, 37), rgb(44, 50, 58), rgb(40, 46, 54)
	carFill, carStroke, carHi, carInk := amber, hotAmber, hotAmber, terminalInk
	if dayMode {
		railBg, railStroke = rgb(232, 231, 225), rgb(156, 160, 162)
		segBg, segStroke, segHovBg = rgb(248, 247, 243), rgb(210, 210, 204), rgb(255, 255, 253)
		carFill, carStroke, carHi, carInk = rgb(24, 27, 30), rgb(24, 27, 30), amber, rgb(252, 252, 250)
	}

	d.border(deckSegRailBox, railBg, railStroke)
	segs := [3]struct{ idx, zh, en string }{
		{"01", "磁带与档案", "TAPE DECK"},
		{"02", "合成演奏台", "SYNTH"},
		{"03", "节拍与曲库", "BEAT & LIST"},
	}
	slidePos := float64(a.tape.stage)
	if !a.prefs.ReduceMotion {
		slidePos = a.tape.stageSlide.at(now)
	}
	for i := 0; i < 3; i++ {
		b := deckSegBtnBox(i)
		hov := b.inside(a.hoverX, a.hoverY)
		fill, stroke := segBg, segStroke
		if hov && a.tape.stage != i {
			fill, stroke = segHovBg, brightLine
			if d.pressing && !a.prefs.ReduceMotion {
				b.y += 2
				b.h -= 2
				stroke = amber
			}
		}
		d.border(b, fill, stroke)
	}
	pillX := 19 + int(math.Round(slidePos*197.0))
	pillB := box{pillX, 85, 194, 30}
	if pillB.inside(a.hoverX, a.hoverY) && d.pressing && !a.prefs.ReduceMotion {
		pillB.y += 1
		pillB.h -= 1
	}
	d.border(pillB, carFill, carStroke)
	d.fill(box{pillB.x + 1, pillB.y + 1, pillB.w - 2, 2}, carHi)

	for i, seg := range segs {
		b := deckSegBtnBox(i)
		dist := math.Abs(slidePos - float64(i))
		actMix := clamp01(1.0 - dist)
		fg := tint(muted, carInk, actMix)
		if actMix < 0.2 && b.inside(a.hoverX, a.hoverY) {
			fg = ink
		}
		d.text(seg.idx+"  "+a.ui(seg.zh, seg.en), b, 12, 750, false, fg, dtCenter)
	}

	// 2. Right Independent Quick Engine Status Pills
	tapeRun := a.tape.playing && !a.tape.ejected
	tB := deckQuickTapePill
	tHov := tB.inside(a.hoverX, a.hoverY)
	tFill, tStroke, tTxt := rgb(26, 30, 36), rgb(60, 68, 78), muted
	tLedOff, tLedOn := rgb(72, 80, 90), aqua
	if dayMode {
		tFill, tStroke, tLedOff, tLedOn = rgb(249, 248, 244), rgb(168, 172, 170), rgb(186, 190, 188), rhineLimeBright
		if tapeRun {
			tFill, tStroke, tTxt = rgb(24, 27, 30), rgb(24, 27, 30), rgb(252, 252, 250)
		} else if tHov {
			tFill, tStroke, tTxt = faceplate, amber, ink
		}
	} else {
		if tapeRun {
			tFill, tStroke, tTxt = rgb(28, 42, 46), aqua, ink
		} else if tHov {
			tFill, tStroke, tTxt = rgb(38, 44, 52), amber, ink
		}
	}
	if tHov && d.pressing && !a.prefs.ReduceMotion {
		tB.y += 2
		tB.h -= 2
	}
	d.border(tB, tFill, tStroke)
	d.flushAA()
	d.aaFillCircle(float64(tB.x+14), float64(tB.y+tB.h/2), 3.2, tint(tLedOff, tLedOn, boolF(tapeRun)), 0.98)
	tLbl := a.ui("磁带  ▶", "TAPE  ▶")
	if tapeRun {
		tLbl = a.ui("磁带  ❚❚", "TAPE  ❚❚")
	}
	d.text(tLbl, box{tB.x + 24, tB.y, tB.w - 30, tB.h}, 11, 700, false, tTxt, dtCenter)

	beatRun := a.synth.seqRunning && a.synth.enabled
	bB := deckQuickBeatPill
	bHov := bB.inside(a.hoverX, a.hoverY)
	bFill, bStroke, bTxt := rgb(26, 30, 36), rgb(60, 68, 78), muted
	bLedOff := rgb(72, 80, 90)
	if dayMode {
		bFill, bStroke, bLedOff = rgb(249, 248, 244), rgb(168, 172, 170), rgb(186, 190, 188)
		if beatRun {
			bFill, bStroke, bTxt = rgb(24, 27, 30), amber, rgb(252, 252, 250)
		} else if bHov {
			bFill, bStroke, bTxt = faceplate, amber, ink
		}
	} else {
		if beatRun {
			bFill, bStroke, bTxt = rgb(48, 40, 26), amber, ink
		} else if bHov {
			bFill, bStroke, bTxt = rgb(38, 44, 52), amber, ink
		}
	}
	if bHov && d.pressing && !a.prefs.ReduceMotion {
		bB.y += 2
		bB.h -= 2
	}
	d.border(bB, bFill, bStroke)
	d.flushAA()
	d.aaFillCircle(float64(bB.x+14), float64(bB.y+bB.h/2), 3.2, tint(bLedOff, amber, boolF(beatRun)), 0.98)
	bLbl := a.ui("节拍  ▶", "BEAT  ▶")
	if beatRun {
		bLbl = a.ui("节拍  ■", "BEAT  ■")
	}
	d.text(bLbl, box{bB.x + 24, bB.y, bB.w - 30, bB.h}, 11, 700, false, bTxt, dtCenter)
}

// ==============================================================================
// STAGE 01: Hero Sculptural Tape Deck + Restored v3.2.1 Hover-Accordion Archive Rack
// ==============================================================================
func (a *application) paintStage1TapeUnit(now time.Time) {
	d := a.draw
	s := &a.tape
	reduced := a.prefs.ReduceMotion
	cart := s.currentCart()
	tr := s.currentTrack()

	deck := tapeDeckBox
	bounceY := 0
	if !reduced && s.phase == tapePhaseLockBounce {
		bp := uiProgress(now, s.phaseAt, 0, tapeLockBounceDuration)
		bounceY = int(math.Round(2.5 * math.Sin(bp*math.Pi)))
	}
	deckDraw := box{deck.x, deck.y + bounceY, deck.w, deck.h}

	if dayMode {
		// Rhine Lab OP-1 Field Warm Frosted Anodized Aluminum Slab
		d.fill(box{deckDraw.x + 2, deckDraw.y + deckDraw.h, deckDraw.w - 2, 3}, rgb(214, 213, 207))
		d.border(deckDraw, rgb(248, 247, 243), rgb(134, 138, 142))
		d.segment(deckDraw.x+1, deckDraw.y+1, deckDraw.x+deckDraw.w-2, deckDraw.y+1, faceplate)
		d.fill(box{deckDraw.x, deckDraw.y, 4, 48}, amber)
		for _, pt := range [4][2]int{{7, 6}, {deckDraw.w - 9, 6}, {7, deckDraw.h - 8}, {deckDraw.w - 9, deckDraw.h - 8}} {
			d.fill(box{deckDraw.x + pt[0], deckDraw.y + pt[1], 2, 2}, rgb(164, 168, 166))
		}
	} else {
		// Endfield Matte Anodized Dark Steel Chassis
		d.border(deckDraw, rgb(25, 28, 33), rgb(74, 82, 92))
		d.segment(deckDraw.x+1, deckDraw.y+1, deckDraw.x+deckDraw.w-2, deckDraw.y+1, rgb(56, 62, 72))
		d.fill(box{deckDraw.x, deckDraw.y, 3, deckDraw.h}, amber)
		for _, pt := range [4][2]int{{7, 6}, {deckDraw.w - 9, 6}, {7, deckDraw.h - 8}, {deckDraw.w - 9, deckDraw.h - 8}} {
			d.fill(box{deckDraw.x + pt[0], deckDraw.y + pt[1], 2, 2}, rgb(92, 102, 114))
		}
	}

	// 1. Top Embedded Monochrome OLED Telemetry + Live Oscilloscope (Carbon Monolith in both themes!)
	oled := box{tapeOledBox.x, tapeOledBox.y + bounceY, tapeOledBox.w, tapeOledBox.h}
	oledBg, oledStroke := rgb(12, 15, 19), rgb(56, 64, 74)
	if dayMode {
		oledBg, oledStroke = rgb(22, 25, 28), rgb(44, 48, 52)
	}
	if oled.inside(a.hoverX, a.hoverY) {
		oledStroke = amber
	}
	if s.recording {
		oledStroke = rgb(232, 68, 62)
	}
	d.border(oled, oledBg, oledStroke)
	ledCol := amber
	stWord := "READY"
	if s.recording {
		ledCol = rgb(238, 68, 58)
		stWord = "REC"
	} else if s.ejected {
		ledCol = rgb(128, 134, 140)
		stWord = "OPEN"
	} else if s.phase == tapePhaseEjecting {
		stWord = "EJECT"
	} else if s.phase == tapePhaseLoading || s.phase == tapePhaseLockBounce {
		stWord = "LOAD"
	} else if s.scrubActive && s.scrubDir < 0 {
		stWord = "REW"
		ledCol = hotAmber
	} else if s.scrubActive && s.scrubDir > 0 {
		stWord = "FF"
		ledCol = hotAmber
	} else if s.playing {
		stWord = "PLAY"
		if dayMode {
			ledCol = rhineLimeBright
		} else {
			ledCol = aqua
		}
	} else if s.audioPaused && s.pausedPosMs > 0 {
		stWord = "PAUSE"
	}
	d.flushAA()
	d.aaFillCircle(float64(oled.x+14), float64(oled.y+14), 3.2, ledCol, 0.98)
	sideTag := "A"
	titleStr := tr.Title
	if s.sideB {
		sideTag = "B"
		if len(a.synth.sideBTracks) > 0 {
			titleStr = a.synth.sideBTracks[clamp(a.synth.sideBIdx, 0, len(a.synth.sideBTracks)-1)].Title
		} else {
			titleStr = a.ui("B 面空白磁带", "SIDE B Blank")
		}
	}
	d.text(cart.Code+"·"+sideTag+"  "+titleStr, box{oled.x + 24, oled.y + 1, oled.w - 248, 25}, 12, 700, true, rgb(242, 245, 240), dtLeft)

	scopeX := oled.x + oled.w - 220
	scopeW := 82
	scopeMidY := float64(oled.y) + 14.0
	d.segment(scopeX, oled.y+4, scopeX, oled.y+24, rgb(42, 48, 56))
	phaseT := float64(now.UnixMilli()%10000) / 1000.0
	amp := 1.2
	scopeCol := rgb(84, 96, 108)
	if s.playing && !s.ejected && !reduced {
		amp = 6.8 * max(0.25, s.volume)
		if dayMode {
			scopeCol = rhineLimeBright
		} else {
			scopeCol = aqua
		}
	}
	if s.recording {
		amp = 7.4
		scopeCol = rgb(238, 76, 66)
	}
	d.flushAA()
	prevX, prevY := float64(scopeX+5), scopeMidY
	for k := 1; k <= 18; k++ {
		fx := float64(scopeX+5) + float64(k)*float64(scopeW-10)/18.0
		u := float64(k) / 18.0
		wVal := math.Sin(u*math.Pi*4.0+phaseT*12.0)*0.65 + math.Sin(u*math.Pi*9.0-phaseT*19.0)*0.35
		fy := scopeMidY + wVal*amp*math.Sin(u*math.Pi)
		d.aaSegment(prevX, prevY, fx, fy, 1.3, scopeCol, 0.94)
		prevX, prevY = fx, fy
	}

	posSec := s.currentPosMs() / 1000
	lenSec := max(1, s.effectiveLenMs()/1000)
	rightInfo := fmt.Sprintf("%s %02d:%02d/%02d:%02d", stWord, posSec/60, posSec%60, lenSec/60, lenSec%60)
	if s.ejected {
		rightInfo = "NO TAPE"
	} else if s.draggingGain || (!s.gainChangedAt.IsZero() && now.Sub(s.gainChangedAt) < 1600*time.Millisecond) {
		if !s.audioEnabled() {
			rightInfo = "VOL MUTE"
		} else {
			rightInfo = fmt.Sprintf("VOL %3d%%", int(math.Round(s.volume*100)))
		}
	}
	d.text(rightInfo, box{oled.x + oled.w - 134, oled.y + 1, 126, 25}, 10, 750, true, ledCol, dtRight)

	// Interactive Bottom Seek Progress Rail inside OLED (click/drag/wheel to seek!)
	seekTrack := box{oled.x + 6, oled.y + oled.h - 6, oled.w - 12, 3}
	d.fill(seekTrack, rgb(36, 42, 50))
	seekFillW := int(math.Round(float64(seekTrack.w) * clamp01(s.tapePos)))
	if seekFillW > 0 {
		d.fill(box{seekTrack.x, seekTrack.y, seekFillW, seekTrack.h}, ledCol)
	}
	if s.draggingSeek || oled.inside(a.hoverX, a.hoverY) {
		d.flushAA()
		d.aaFillCircle(float64(seekTrack.x+seekFillW), float64(seekTrack.y)+1.5, 3.3, hotAmber, 0.98)
	}

	// 2. Left & Right Hardware Flanks
	a.paintStage1DeckFlanks(
		box{tapeLeftFlankBox.x, tapeLeftFlankBox.y + bounceY, tapeLeftFlankBox.w, tapeLeftFlankBox.h},
		box{tapeRightFlankBox.x, tapeRightFlankBox.y + bounceY, tapeRightFlankBox.w, tapeRightFlankBox.h},
		now,
	)

	// 3. Center Hero Recessed Tape Bay (350x180 hosting 268x160 true-proportion cassette!)
	bay := box{tapeBayBox.x, tapeBayBox.y + bounceY, tapeBayBox.w, tapeBayBox.h}
	bayBg, bayStroke, railC, spindleBg, spindleRim := rgb(14, 17, 21), rgb(64, 72, 82), rgb(34, 39, 46), rgb(28, 33, 40), rgb(76, 86, 98)
	if dayMode {
		bayBg, bayStroke, railC, spindleBg, spindleRim = rgb(226, 225, 219), rgb(162, 166, 164), rgb(206, 205, 199), rgb(212, 211, 205), rgb(146, 150, 152)
	}
	if s.recording {
		bayStroke = rgb(212, 62, 56)
	}
	d.border(bay, bayBg, bayStroke)
	d.fill(box{bay.x + 3, bay.y + 10, 4, bay.h - 20}, railC)
	d.fill(box{bay.x + bay.w - 7, bay.y + 10, 4, bay.h - 20}, railC)
	d.flushAA()
	for _, cx := range [2]float64{float64(bay.x) + 114, float64(bay.x+bay.w) - 114} {
		cy := float64(bay.y) + float64(bay.h)*0.5
		d.aaFillCircle(cx, cy, 15, spindleBg, 0.95)
		d.aaEllipseArc(cx, cy, 12.5, 12.5, 0, 360, 1.4, spindleRim, 0.9)
		d.aaFillCircle(cx, cy, 4.8, bayBg, 0.95)
	}
	if s.ejected && s.phase == tapePhaseIdle {
		d.text(a.ui("磁带舱空置 · 点击此处或从右侧档案架选择主题磁带装入", "BAY EMPTY · CLICK HERE OR SELECT A THEME IN RACK"),
			box{bay.x + 16, bay.y + bay.h - 32, bay.w - 32, 20}, 11, 600, false, muted, dtCenter)
	}

	cassW, cassH := 268, 160
	cassBase := box{bay.x + (bay.w-cassW)/2, bay.y + (bay.h-cassH)/2, cassW, cassH}
	bayClip := d.pushClip(box{bay.x + 1, bay.y + 1, bay.w - 2, bay.h - 2})
	switch s.phase {
	case tapePhaseEjecting:
		if s.ejectingIdx >= 0 {
			p := uiEase(uiProgress(now, s.phaseAt, 0, tapeEjectDuration))
			dy := -int(math.Round(p * float64(cassH+18)))
			a.paintFullCassetteBody(box{cassBase.x, cassBase.y + dy, cassBase.w, cassBase.h}, s.ejectingIdx, s.reelAngle, s.tapePos, false, false)
		}
	case tapePhaseLoading:
		if s.pendingIdx >= 0 {
			p := uiEase(uiProgress(now, s.phaseAt, 0, tapeLoadDuration))
			dy := -int(math.Round((1.0 - p) * float64(cassH+18)))
			a.paintFullCassetteBody(box{cassBase.x, cassBase.y + dy, cassBase.w, cassBase.h}, s.pendingIdx, s.reelAngle, s.tapePos, false, false)
		}
	case tapePhaseIdle, tapePhaseLockBounce:
		if !s.ejected {
			a.paintFullCassetteBody(cassBase, s.loadedIdx, s.reelAngle, s.tapePos, true, s.playing || s.recording)
		}
	}
	d.popClip(bayClip)

	// 4. Bottom 5-Key Piano Transport Well + Track Pill + Mute
	well := box{tapeTransportWell.x, tapeTransportWell.y + bounceY, tapeTransportWell.w, tapeTransportWell.h}
	wellBg, wellStroke := rgb(12, 15, 19), rgb(52, 58, 66)
	if dayMode {
		wellBg, wellStroke = rgb(214, 213, 207), rgb(156, 160, 162)
	}
	d.border(well, wellBg, wellStroke)
	a.paintTransportPianoKey(box{tapePrevBtn.x, tapePrevBtn.y + bounceY, tapePrevBtn.w, tapePrevBtn.h}, "prev", s.scrubActive && s.scrubDir < 0)
	playKind := "play"
	if s.playing && !s.ejected {
		playKind = "pause"
	}
	a.paintTransportPianoKey(box{tapePlayBtn.x, tapePlayBtn.y + bounceY, tapePlayBtn.w, tapePlayBtn.h}, playKind, s.playing && !s.ejected)
	a.paintTransportPianoKey(box{tapeNextBtn.x, tapeNextBtn.y + bounceY, tapeNextBtn.w, tapeNextBtn.h}, "next", s.scrubActive && s.scrubDir > 0)
	a.paintTransportPianoKey(box{tapeRecBtn.x, tapeRecBtn.y + bounceY, tapeRecBtn.w, tapeRecBtn.h}, "rec", s.recording)
	a.paintTransportPianoKey(box{tapeEjectBtn.x, tapeEjectBtn.y + bounceY, tapeEjectBtn.w, tapeEjectBtn.h}, "eject", s.ejected)

	// De-duplicated Middle Bay: Dedicated [⏪ -10s] + Pure Numeric [01/04] + Dedicated [+10s ⏩]
	paintDeckMiniKey := func(b box, topTxt, subTxt string, active bool) {
		hov := b.inside(a.hoverX, a.hoverY)
		fill, stroke, fg := rgb(32, 36, 42), rgb(68, 76, 86), ink
		if dayMode {
			fill, stroke = rgb(246, 245, 241), rgb(162, 166, 164)
		}
		if active {
			fill, stroke, fg = amber, hotAmber, terminalInk
			if dayMode {
				fill, stroke, fg = rgb(24, 27, 30), amber, rgb(252, 252, 250)
			}
		} else if hov {
			stroke = amber
			if dayMode {
				fill = faceplate
			} else {
				fill = rgb(44, 50, 58)
			}
		}
		if (hov && d.pressing && !a.prefs.ReduceMotion) || active {
			b.y += 2
			b.h -= 2
		}
		d.border(b, fill, stroke)
		if subTxt == "" {
			d.text(topTxt, b, 12, 750, true, fg, dtCenter)
		} else {
			d.text(topTxt, box{b.x, b.y + 5, b.w, 18}, 11, 800, true, fg, dtCenter)
			subCol := muted
			if active {
				subCol = fg
			}
			d.text(subTxt, box{b.x, b.y + 23, b.w, 15}, 9, 650, true, subCol, dtCenter)
		}
	}

	paintDeckMiniKey(box{tapeRewBtn.x, tapeRewBtn.y + bounceY, tapeRewBtn.w, tapeRewBtn.h}, "«", "-10s", s.scrubActive && s.scrubDir < 0)
	tracks := s.tracksForCart(s.loadedIdx)
	ti := s.currentTrackIndex()
	numTop := fmt.Sprintf("%02d/%02d", ti+1, max(1, len(tracks)))
	numSub := a.ui("歌单", "LIST")
	if s.sideB {
		numTop = fmt.Sprintf("B·%02d", len(a.synth.sideBTracks))
		numSub = a.ui("刻录", "REC")
	}
	paintDeckMiniKey(box{tapeTrackBtn.x, tapeTrackBtn.y + bounceY, tapeTrackBtn.w, tapeTrackBtn.h}, numTop, numSub, false)
	paintDeckMiniKey(box{tapeFfBtn.x, tapeFfBtn.y + bounceY, tapeFfBtn.w, tapeFfBtn.h}, "»", "+10s", s.scrubActive && s.scrubDir > 0)

	muteB := box{tapeMuteBtn.x, tapeMuteBtn.y + bounceY, tapeMuteBtn.w, tapeMuteBtn.h}
	muteFill, muteStroke, muteInk := rgb(32, 36, 42), rgb(68, 76, 86), ink
	if dayMode {
		muteFill, muteStroke = rgb(246, 245, 241), rgb(162, 166, 164)
	}
	if !s.audioEnabled() {
		if dayMode {
			muteFill, muteStroke, muteInk = rgb(252, 232, 228), rgb(206, 62, 48), rgb(182, 42, 32)
		} else {
			muteFill, muteStroke, muteInk = rgb(72, 34, 32), rgb(222, 86, 76), rgb(255, 208, 196)
		}
	} else if muteB.inside(a.hoverX, a.hoverY) {
		muteStroke = amber
		if dayMode {
			muteFill = faceplate
		} else {
			muteFill = rgb(44, 50, 58)
		}
		if d.pressing && !a.prefs.ReduceMotion {
			muteB.y += 2
			muteB.h -= 2
		}
	}
	d.border(muteB, muteFill, muteStroke)
	muteSym := "♪"
	if !s.audioEnabled() {
		muteSym = "×"
	}
	d.text(muteSym, muteB, 16, 750, true, muteInk, dtCenter)

	// 5. Bottom Mechanical Hardware Strip: Physical Stem Slide Switch (Zero Duplicate Titles!) + Add Songs
	strip := box{tapeAudioStripBox.x, tapeAudioStripBox.y + bounceY, tapeAudioStripBox.w, tapeAudioStripBox.h}
	stripBg, stripStroke := rgb(18, 21, 26), rgb(52, 58, 68)
	if dayMode {
		stripBg, stripStroke = rgb(242, 241, 236), rgb(176, 180, 178)
	}
	d.border(strip, stripBg, stripStroke)
	d.fill(box{strip.x, strip.y, 3, strip.h}, aqua)

	slideB := box{tapeStemSlideBox.x, tapeStemSlideBox.y + bounceY, tapeStemSlideBox.w, tapeStemSlideBox.h}
	if tr.hasDualStem() {
		// Physical Mechanical Horizontal Slide Switch: 伴奏 INST ◀━━━[ ||| ]━━━▶ 人声 VOCAL
		pos := s.stemSliderPos(now, reduced)
		hov := s.draggingStem || slideB.inside(a.hoverX, a.hoverY)
		sBg, sStroke, wellBg, thumbFill, thumbEdge, ribCol := rgb(25, 29, 36), rgb(62, 70, 82), rgb(12, 15, 19), rgb(216, 222, 228), rgb(116, 126, 138), rgb(52, 58, 68)
		instAcc, voxAcc := aqua, amber
		if dayMode {
			sBg, sStroke, wellBg = rgb(249, 248, 244), rgb(156, 160, 162), rgb(224, 223, 217)
			thumbFill, thumbEdge, ribCol = rgb(24, 27, 30), rgb(24, 27, 30), rgb(104, 110, 118)
			instAcc, voxAcc = rhineLimeBright, amber
		}
		if hov {
			sStroke = amber
		}
		d.border(slideB, sBg, sStroke)

		// Left label (INST) + Right label (VOCAL)
		d.flushAA()
		d.aaFillCircle(float64(slideB.x+14), float64(slideB.y+slideB.h/2), 3.1, tint(rgb(96, 104, 114), instAcc, 1.0-pos), 0.98)
		d.text(a.ui("伴奏 INST", "INST"), box{slideB.x + 22, slideB.y, 72, slideB.h}, 11, 750, false, tint(muted, ink, 1.0-pos), dtLeft)
		d.text(a.ui("人声 VOCAL", "VOCAL"), box{slideB.x + slideB.w - 94, slideB.y, 72, slideB.h}, 11, 750, false, tint(muted, ink, pos), dtRight)
		d.aaFillCircle(float64(slideB.x+slideB.w-14), float64(slideB.y+slideB.h/2), 3.1, tint(rgb(96, 104, 114), voxAcc, pos), 0.98)

		// Center recessed metal channel with calibration ticks
		rail := box{slideB.x + 102, slideB.y + 7, slideB.w - 204, slideB.h - 14}
		d.border(rail, wellBg, tint(sStroke, amber, 0.35*boolF(hov)))
		for k := 1; k <= 5; k++ {
			tx := rail.x + k*rail.w/6
			d.segment(tx, rail.y+4, tx, rail.y+rail.h-5, tint(wellBg, line, 0.65))
		}
		// Active glow channel behind thumb
		thumbW := 52
		travel := max(1, rail.w-thumbW-4)
		thumbX := rail.x + 2 + int(math.Round(float64(travel)*pos))
		if pos > 0.04 {
			d.fill(box{rail.x + 2, rail.y + 3, max(2, thumbX-rail.x), rail.h - 6}, tint(wellBg, voxAcc, 0.38))
		}
		if pos < 0.96 {
			rx := thumbX + thumbW
			d.fill(box{rx, rail.y + 3, max(0, rail.x+rail.w-2-rx), rail.h - 6}, tint(wellBg, instAcc, 0.32))
		}
		// Machined 3-rib knurled sliding thumb
		thumb := box{thumbX, rail.y + 2, thumbW, rail.h - 4}
		d.border(thumb, thumbFill, thumbEdge)
		d.fill(box{thumb.x + 1, thumb.y + 1, thumb.w - 2, 2}, tint(instAcc, voxAcc, pos))
		for _, dx := range [3]int{-6, 0, 6} {
			rx := thumb.x + thumb.w/2 + dx
			d.segment(rx, thumb.y+5, rx, thumb.y+thumb.h-5, ribCol)
		}
	} else {
		// Clean hardware status bezel (no duplicate song title!)
		hasLocal := a.trackPlayable(cart.ThemeID, tr)
		stBg, stStroke := rgb(24, 28, 34), rgb(52, 58, 68)
		if dayMode {
			stBg, stStroke = rgb(248, 247, 243), rgb(176, 180, 178)
		}
		d.border(slideB, stBg, stStroke)
		d.flushAA()
		dotCol := rgb(120, 130, 140)
		msg := a.ui("未检测到本地音频 · 拖入 MP3/WAV 或点右侧「+ 添加歌曲」", "No local audio · drag MP3/WAV here or click + Add Songs")
		if hasLocal {
			dotCol = aqua
			if dayMode {
				dotCol = rhineLimeBright
			}
			msg = a.ui("单轨音频就绪 · 支持拖入音频及同名 .lrc 歌词", "Single-stem audio ready · drag audio & sibling .lrc supported")
		}
		d.aaFillCircle(float64(slideB.x+14), float64(slideB.y+slideB.h/2), 3.0, dotCol, 0.96)
		d.text(msg, box{slideB.x + 24, slideB.y, slideB.w - 32, slideB.h}, 11, 600, false, muted, dtLeft)
	}

	fBtn := box{tapeFolderBtn.x, tapeFolderBtn.y + bounceY, tapeFolderBtn.w, tapeFolderBtn.h}
	fHov := fBtn.inside(a.hoverX, a.hoverY)
	fFill, fStroke, fInk := tint(rgb(30, 35, 42), rgb(44, 52, 62), boolF(fHov)), tint(brightLine, aqua, boolF(fHov)), tint(aqua, rgb(255, 255, 255), boolF(fHov))
	if dayMode {
		fFill, fStroke, fInk = tint(faceplate, rgb(24, 27, 30), boolF(fHov)), tint(rgb(138, 142, 146), rgb(24, 27, 30), boolF(fHov)), tint(ink, rgb(252, 252, 250), boolF(fHov))
	}
	if fHov && d.pressing && !a.prefs.ReduceMotion {
		fBtn.y += 2
		fBtn.h -= 2
	}
	d.border(fBtn, fFill, fStroke)
	d.text(a.ui("+ 添加歌曲", "+ Add Songs"), fBtn, 11, 700, false, fInk, dtCenter)
}

func (a *application) paintStage1DeckFlanks(leftB, rightB box, now time.Time) {
	d := a.draw
	s := &a.tape
	dy := leftB.y - tapeLeftFlankBox.y
	var flankBg, flankEdge, wellBg, tickCol, labelCol, dimLed, runAccent, thumbBg, thumbStroke color
	if dayMode {
		flankBg = rgb(242, 241, 236)
		flankEdge = rgb(168, 172, 170)
		wellBg = rgb(224, 223, 217)
		tickCol = rgb(146, 150, 152)
		labelCol = rgb(86, 92, 98)
		dimLed = rgb(172, 176, 174)
		runAccent = rhineLimeBright
		thumbBg = faceplate
		thumbStroke = rgb(88, 94, 100)
	} else {
		flankBg = rgb(29, 33, 39)
		flankEdge = rgb(62, 70, 80)
		wellBg = rgb(16, 19, 24)
		tickCol = rgb(84, 94, 106)
		labelCol = rgb(148, 158, 168)
		dimLed = rgb(62, 70, 80)
		runAccent = aqua
		thumbBg = rgb(218, 224, 230)
		thumbStroke = rgb(96, 106, 118)
	}

	// Left Flank: GAIN Fader + PWR + RUN
	d.border(leftB, flankBg, flankEdge)
	d.segment(leftB.x+1, leftB.y+1, leftB.x+leftB.w-2, leftB.y+1, tint(flankBg, faceplate, .30))

	gainB := box{tapeGainBox.x, tapeGainBox.y + dy, tapeGainBox.w, tapeGainBox.h}
	gainHov := s.draggingGain || gainB.inside(a.hoverX, a.hoverY)
	d.text(a.ui("音量 GAIN", "GAIN"), box{leftB.x, leftB.y + 3, leftB.w, 12}, 9, 750, false, tint(labelCol, amber, boolF(gainHov)), dtCenter)

	track := box{gainB.x + 28, gainB.y + 4, 10, gainB.h - 8}
	d.border(track, wellBg, tint(flankEdge, amber, boolF(gainHov)))
	for k := 0; k < 6; k++ {
		ty := track.y + 4 + k*(track.h-8)/5
		wT := 5
		if k == 0 || k == 5 {
			wT = 8
		}
		d.segment(gainB.x+10, ty, gainB.x+10+wT, ty, tickCol)
		d.segment(gainB.x+gainB.w-11-wT, ty, gainB.x+gainB.w-11, ty, tickCol)
	}
	vLevel := 0.0
	if s.audioEnabled() {
		vLevel = clamp01(s.volume)
	}
	fillH := int(math.Round(float64(track.h-4) * vLevel))
	if fillH > 0 {
		d.fill(box{track.x + 2, track.y + track.h - 2 - fillH, track.w - 4, fillH}, amber)
	}
	thumbY := track.y + track.h - 6 - int(math.Round(float64(track.h-10)*vLevel))
	thumb := box{track.x - 10, thumbY - 5, track.w + 20, 10}
	d.border(thumb, tint(thumbBg, amber, boolF(gainHov)), tint(thumbStroke, ink, boolF(gainHov)))
	d.segment(thumb.x+5, thumb.y+5, thumb.x+thumb.w-6, thumb.y+5, wellBg)

	d.segment(leftB.x+8, leftB.y+115, leftB.x+leftB.w-8, leftB.y+115, flankEdge)
	pwrB := box{tapePwrBtn.x, tapePwrBtn.y + dy, tapePwrBtn.w, tapePwrBtn.h}
	pwrOn := s.audioEnabled()
	pwrHov := pwrB.inside(a.hoverX, a.hoverY)
	d.border(pwrB, tint(wellBg, amber, 0.14*boolF(pwrHov)), tint(flankEdge, amber, boolF(pwrHov)))
	d.flushAA()
	d.aaFillCircle(float64(pwrB.x+10), float64(pwrB.y+pwrB.h/2), 2.9, tint(dimLed, amber, boolF(pwrOn)), 0.98)
	d.text("PWR", box{pwrB.x + 18, pwrB.y, pwrB.w - 20, pwrB.h}, 9, 750, true, tint(labelCol, ink, boolF(pwrOn)), dtLeft)

	runB := box{tapeRunBtn.x, tapeRunBtn.y + dy, tapeRunBtn.w, tapeRunBtn.h}
	runOn := s.playing && !s.ejected
	runHov := runB.inside(a.hoverX, a.hoverY)
	d.border(runB, tint(wellBg, runAccent, 0.16*boolF(runHov)), tint(flankEdge, runAccent, boolF(runHov)))
	d.flushAA()
	d.aaFillCircle(float64(runB.x+10), float64(runB.y+runB.h/2), 2.9, tint(dimLed, runAccent, boolF(runOn)), 0.98)
	d.text("RUN", box{runB.x + 18, runB.y, runB.w - 20, runB.h}, 9, 750, true, tint(labelCol, ink, boolF(runOn)), dtLeft)

	// Right Flank: LOCK + LOOP + SIDE A/B
	d.border(rightB, flankBg, flankEdge)
	d.segment(rightB.x+1, rightB.y+1, rightB.x+rightB.w-2, rightB.y+1, tint(flankBg, faceplate, .30))

	lockB := box{tapeLockBtn.x, tapeLockBtn.y + dy, tapeLockBtn.w, tapeLockBtn.h}
	lockHov := lockB.inside(a.hoverX, a.hoverY)
	d.border(lockB, wellBg, tint(flankEdge, amber, boolF(lockHov)))
	d.text(a.ui("舱锁", "LOCK"), box{lockB.x, lockB.y + 3, lockB.w, 12}, 9, 750, false, tint(labelCol, amber, boolF(lockHov)), dtCenter)
	latchWell := box{lockB.x + 21, lockB.y + 17, 24, 22}
	d.border(latchWell, flankBg, flankEdge)
	knobY := latchWell.y + 11
	knobCol := amber
	lockTxt := "IN"
	if s.ejected || s.phase == tapePhaseEjecting {
		knobY = latchWell.y + 2
		knobCol = dimLed
		lockTxt = "OUT"
	} else if s.phase == tapePhaseLoading {
		lp := uiEase(uiProgress(now, s.phaseAt, 0, tapeLoadDuration))
		knobY = latchWell.y + 2 + int(math.Round(9.0*lp))
		lockTxt = "LOAD"
	}
	d.fill(box{latchWell.x + 3, knobY, latchWell.w - 6, 9}, knobCol)
	d.text(lockTxt, box{lockB.x, lockB.y + 41, lockB.w, 12}, 8, 700, true, tint(labelCol, ink, boolF(!s.ejected)), dtCenter)

	loopB := box{tapeLoopBtn.x, tapeLoopBtn.y + dy, tapeLoopBtn.w, tapeLoopBtn.h}
	loopHov := loopB.inside(a.hoverX, a.hoverY)
	loopAcc := aqua
	switch s.playMode {
	case playModeSingle:
		loopAcc = amber
	case playModeShuffle:
		loopAcc = rgb(238, 122, 54)
	case playModeOnce:
		loopAcc = muted
	}
	loopTxt := s.playModeLabel(a.prefs.Language != "en")
	d.border(loopB, wellBg, tint(flankEdge, loopAcc, boolF(loopHov)))
	d.text(a.ui("顺序", "MODE"), box{loopB.x, loopB.y + 3, loopB.w, 12}, 9, 750, false, tint(labelCol, loopAcc, boolF(loopHov)), dtCenter)
	loopPill := box{loopB.x + 7, loopB.y + 20, loopB.w - 14, 22}
	d.border(loopPill, tint(wellBg, loopAcc, .20), loopAcc)
	d.text(loopTxt, loopPill, 10, 800, false, loopAcc, dtCenter)

	sideB := box{tapeSideBtn.x, tapeSideBtn.y + dy, tapeSideBtn.w, tapeSideBtn.h}
	sideHov := sideB.inside(a.hoverX, a.hoverY)
	sideAcc := amber
	if s.sideB {
		sideAcc = rgb(238, 122, 54)
		if dayMode {
			sideAcc = rgb(24, 27, 30)
		}
	}
	d.border(sideB, wellBg, tint(flankEdge, sideAcc, boolF(sideHov)))
	d.text(a.ui("磁带面", "SIDE"), box{sideB.x, sideB.y + 3, sideB.w, 12}, 9, 750, false, tint(labelCol, sideAcc, boolF(sideHov)), dtCenter)
	sideA := box{sideB.x + 7, sideB.y + 20, 24, 21}
	sideBRect := box{sideB.x + 35, sideB.y + 20, 24, 21}
	offBg := rgb(36, 42, 50)
	actText := terminalInk
	if dayMode {
		offBg = rgb(236, 235, 230)
		actText = rgb(252, 252, 250)
	}
	d.fill(sideA, tint(offBg, amber, boolF(!s.sideB)))
	d.fill(sideBRect, tint(offBg, sideAcc, boolF(s.sideB)))
	d.text("A", sideA, 10, 800, true, tint(muted, actText, boolF(!s.sideB)), dtCenter)
	d.text("B", sideBRect, 10, 800, true, tint(muted, actText, boolF(s.sideB)), dtCenter)
}

func (a *application) paintStage1HoverArchiveRack(now time.Time) {
	d := a.draw
	s := &a.tape
	reduced := a.prefs.ReduceMotion
	rack := tapeRackBox
	innerClip := tapeRackInnerBox

	if dayMode {
		d.fill(box{rack.x + 2, rack.y + rack.h, rack.w - 2, 3}, rgb(214, 213, 207))
		d.border(rack, rgb(244, 243, 238), rgb(134, 138, 142))
		d.segment(rack.x+1, rack.y+1, rack.x+rack.w-2, rack.y+1, faceplate)
	} else {
		d.border(rack, rgb(24, 27, 32), rgb(64, 72, 82))
		d.segment(rack.x+1, rack.y+1, rack.x+rack.w-2, rack.y+1, rgb(48, 54, 62))
	}

	slots, boxes := s.rackLayoutBoxes(now, reduced)
	headTxt := fmt.Sprintf(a.ui("磁带档案架  //  %d 盘  ·  悬停换带", "ARCHIVE RACK  //  %d  ·  HOVER"), len(slots))
	d.text(headTxt, box{rack.x + 12, rack.y + 6, rack.w - 24, 20}, 10, 700, true, muted, dtLeft)
	d.segment(rack.x+10, rack.y+28, rack.x+rack.w-10, rack.y+28, quietLine)

	rackClip := d.pushClip(innerClip)
	defer d.popClip(rackClip)

	railCol := tint(field, line, .65)
	d.fill(box{rack.x + 10, innerClip.y + 4, 3, innerClip.h - 8}, railCol)
	d.fill(box{rack.x + rack.w - 13, innerClip.y + 4, 3, innerClip.h - 8}, railCol)

	rackSlideOffset := func(slot int, b box) (int, bool) {
		if reduced {
			return 0, false
		}
		travel := float64(b.y - innerClip.y + b.h + 10)
		switch s.phase {
		case tapePhaseRackTake:
			if slot == s.takingIdx {
				p := uiEase(uiProgress(now, s.phaseAt, 0, tapeRackTakeDuration))
				return -int(math.Round(p * travel)), true
			}
		case tapePhaseEjecting:
			if slot == s.takingIdx {
				p := uiEase(uiProgress(now, s.phaseAt, 0, tapeEjectDuration))
				return -int(math.Round(p * travel)), true
			}
		case tapePhaseLoading:
			if slot == s.returningIdx {
				p := uiEase(uiProgress(now, s.phaseAt, 0, tapeLoadDuration))
				return -int(math.Round((1.0 - p) * travel)), true
			}
		case tapePhaseReturning:
			if slot == s.returningIdx {
				p := uiEase(uiProgress(now, s.phaseAt, 0, tapeReturnDuration))
				return -int(math.Round((1.0 - p) * travel)), true
			}
		}
		return 0, false
	}

	for i, slot := range slots {
		b := boxes[i]
		if _, moving := rackSlideOffset(slot, b); moving {
			d.border(b, field, quietLine)
			continue
		}
		if s.rackPullLevel(slot, now, reduced) <= 0.02 {
			a.paintRackTopEdgeSpine(b, slot, 0)
		}
	}

	for i, slot := range slots {
		b := boxes[i]
		if _, moving := rackSlideOffset(slot, b); moving {
			continue
		}
		pull := s.rackPullLevel(slot, now, reduced)
		if pull > 0.02 {
			a.paintRackPulledCassette(b, slot, pull)
		}
	}

	for i, slot := range slots {
		b := boxes[i]
		dy, moving := rackSlideOffset(slot, b)
		if !moving {
			continue
		}
		mb := box{b.x, b.y + dy, b.w, b.h}
		if mb.y+mb.h <= innerClip.y {
			continue
		}
		if (s.phase == tapePhaseEjecting || s.phase == tapePhaseRackTake) && slot == s.takingIdx && s.takingPull > 0.34 {
			a.paintRackPulledCassette(mb, slot, s.takingPull)
		} else {
			d.maskTextRuns(mb)
			a.paintRackTopEdgeSpine(mb, slot, 1.0)
		}
	}
}

func (a *application) paintRackPulledCassette(card box, slot int, pull float64) {
	d := a.draw
	const mid = 0.34
	if pull <= mid {
		a.paintRackTopEdgeSpine(card, slot, clamp01(pull/mid))
		return
	}
	u := clamp01((pull - mid) / (1.0 - mid))
	e := uiEase(u)
	d.maskTextRuns(card)
	d.fill(box{card.x + 2, card.y + 3, card.w, card.h}, tint(base, matteDark, 0.55*e))
	clip := d.pushClip(card)
	defer d.popClip(clip)
	a.paintRackProtectiveCasePoster(card, slot)
}

// ==============================================================================
// STAGE 02: Spacious Teenage Engineering OP-1 / OP-XY / OP-1 Field Instrument
//   - Endfield: Matte Dark Steel OP-XY (Amber / Ice Cyan / Titanium / Warning Orange)
//   - Rhine Lab: Warm Anodized Alabaster OP-1 Field (Cobalt / Ochre / Cool Grey / Surgical Orange)
// ==============================================================================
func synthEncoderColors() [4]color {
	if dayMode {
		// Authentic OP-1 Field × Rhine Lab Dieter Rams 4-color encoders
		return [4]color{rgb(38, 108, 214), rgb(206, 142, 22), rgb(92, 102, 112), rgb(226, 86, 18)}
	}
	return [4]color{amber, aqua, rgb(212, 220, 228), rgb(242, 118, 56)}
}

func synthOledCurveColors() [4]color {
	if dayMode {
		// Luminous phosphor counterparts inside the pure obsidian OLED glass
		return [4]color{rgb(88, 162, 255), rgb(246, 192, 66), rgb(224, 230, 236), rgb(244, 114, 42)}
	}
	return [4]color{amber, aqua, rgb(212, 220, 228), rgb(242, 118, 56)}
}

func (a *application) paintStage2SynthInstrument(now time.Time) {
	a.paintStage2VectorOLED(now)
	a.paintStage2SamplerBar(now)
	a.paintStage2FriendlyEncoders(now)
	a.paintStage2ControlStrip()
	a.paintStage2HeroKeybed(now)
}

func (a *application) paintStage2SamplerBar(now time.Time) {
	_ = now
	d := a.draw
	sy := &a.synth

	paintBtn := func(b box, label string, active bool, accent color, enabled bool) {
		hov := enabled && b.inside(a.hoverX, a.hoverY)
		fill, stroke, fg := rgb(29, 33, 40), rgb(62, 70, 80), muted
		if dayMode {
			fill, stroke, fg = rgb(248, 247, 243), rgb(166, 170, 168), rgb(68, 74, 80)
			if !enabled {
				fill, stroke, fg = rgb(238, 237, 232), rgb(206, 208, 204), rgb(156, 160, 164)
			} else if active {
				fill, stroke, fg = accent, accent, rgb(255, 255, 255)
			} else if hov {
				fill, stroke, fg = faceplate, accent, ink
			}
		} else {
			if !enabled {
				fill, stroke, fg = rgb(20, 23, 28), rgb(44, 50, 58), dim
			} else if active {
				fill, stroke, fg = accent, accent, terminalInk
				if accent == rgb(214, 54, 48) {
					fg = rgb(255, 244, 240)
				}
			} else if hov {
				fill, stroke, fg = rgb(44, 50, 60), accent, ink
			}
		}
		if hov && d.pressing && !a.prefs.ReduceMotion {
			b.y += 2
			b.h -= 2
		}
		d.border(b, fill, stroke)
		d.text(label, b, 10, 750, false, fg, dtCenter)
	}

	recLbl := a.ui("● 录音", "● REC")
	if sy.recActive {
		recLbl = a.ui("■ 停止", "■ STOP")
	}
	paintBtn(synthRecBtn, recLbl, sy.recActive, rgb(214, 54, 48), true)

	hasEvents := len(sy.recEvents) > 0
	loopLbl := a.ui("⟳ 循环", "⟳ LOOP")
	if sy.recLooping {
		loopLbl = a.ui("■ 停环", "■ LOOP")
	}
	loopAcc := aqua
	if dayMode {
		loopAcc = rgb(24, 27, 30)
	}
	paintBtn(synthLoopBtn, loopLbl, sy.recLooping, loopAcc, hasEvents || sy.recActive)
	paintBtn(synthSaveBtn, a.ui("保存", "SAVE"), false, amber, true)
	paintBtn(synthClearRecBtn, a.ui("清空", "CLR"), false, rgb(214, 54, 48), hasEvents || sy.recActive || sy.recLooping)
}

func (a *application) paintStage2VectorOLED(now time.Time) {
	d := a.draw
	sy := &a.synth
	b := synthOledBox

	// Always pure obsidian OP-1 vector OLED glass (framed in Carbon Monolith under Rhine Lab!)
	oledBg, oledStroke := rgb(10, 12, 16), rgb(70, 78, 90)
	if dayMode {
		d.fill(box{b.x + 2, b.y + b.h, b.w - 2, 3}, rgb(214, 213, 207))
		oledBg, oledStroke = rgb(20, 23, 26), rgb(44, 48, 52)
	}
	d.border(b, oledBg, oledStroke)
	d.segment(b.x+1, b.y+1, b.x+b.w-2, b.y+1, rgb(36, 42, 50))
	leftAccent := aqua
	if dayMode {
		leftAccent = amber
	}
	d.fill(box{b.x, b.y, 3, b.h}, leftAccent)

	curveCols := synthOledCurveColors()

	// Top status line inside OLED
	_, vZH, vEN := sy.voiceSpec(sy.voice)
	engPrefix := "END-01 // "
	topCol := amber
	scaleCol := aqua
	if sy.isRhine() {
		engPrefix = "RL-02 // "
		topCol = rgb(244, 124, 52)
		scaleCol = rhineLimeBright
	}
	d.text(engPrefix+a.ui(vZH, vEN), box{b.x + 12, b.y + 8, 174, 18}, 11, 750, false, topCol, dtLeft)
	scaleModeStr := sy.scaleLabel(a.prefs.Language != "en")
	if !sy.scaleLock {
		scaleModeStr = a.ui("自由半音", "CHROMATIC")
	}
	d.text(scaleModeStr, box{b.x + b.w - 110, b.y + 8, 98, 18}, 10, 700, true, scaleCol, dtRight)
	d.segment(b.x+10, b.y+30, b.x+b.w-10, b.y+30, rgb(34, 40, 48))

	showKnobViz := sy.dragKnob >= 0 || (!sy.lastKnobAt.IsZero() && now.Sub(sy.lastKnobAt) < 1400*time.Millisecond && sy.lastKnobIdx >= 0)
	cx := float64(b.x) + float64(b.w)*0.5
	cy := float64(b.y) + 64.0

	d.flushAA()
	if showKnobViz {
		ki := sy.lastKnobIdx
		if sy.dragKnob >= 0 {
			ki = sy.dragKnob
		}
		v := sy.knobs[ki]
		col := curveCols[ki]
		if sy.isRhine() {
			switch ki {
			case 0: // WARMTH: Twin BBD Analog Chorus phase-offset sine ribbons
				d.aaSegment(float64(b.x+20), cy, float64(b.x+b.w-20), cy, 0.9, rgb(38, 44, 52), 0.9)
				px1, py1, px2, py2 := float64(b.x+20), cy, float64(b.x+20), cy
				for k := 0; k <= 34; k++ {
					u := float64(k) / 34.0
					x := float64(b.x+20) + u*float64(b.w-40)
					y1 := cy - math.Sin(u*math.Pi*4.0)*24.0*math.Sin(u*math.Pi)
					y2 := cy - math.Sin(u*math.Pi*4.0+0.95*v)*24.0*math.Sin(u*math.Pi)
					if k > 0 {
						d.aaSegment(px1, py1, x, y1, 1.8, col, 0.95)
						d.aaSegment(px2, py2, x, y2, 1.5, rhineLimeBright, 0.55+0.4*v)
					}
					px1, py1, px2, py2 = x, y1, x, y2
				}
			case 1: // DRIFT: Gently wobbling vintage twin open-reel circles
				wob := math.Sin(float64(now.UnixMilli()%3000)/3000.0*math.Pi*2.0) * 6.0 * v
				d.aaEllipseArc(cx-34, cy+wob, 20, 20, 0, 360, 1.8, col, 0.95)
				d.aaEllipseArc(cx+34, cy-wob, 20, 20, 0, 360, 1.8, col, 0.95)
				d.aaSegment(cx-34, cy+wob-20, cx+34, cy-wob-20, 1.4, rgb(240, 244, 246), 0.85)
				d.aaFillCircle(cx-34, cy+wob, 5.0, col, 1)
				d.aaFillCircle(cx+34, cy-wob, 5.0, col, 1)
			case 2: // FILTER: Warm 12dB analog lowpass curve
				x0, x1 := float64(b.x+22), float64(b.x+b.w-22)
				yTop, yBot := cy-20, cy+28
				cutX := x0 + (x1-x0)*(0.20+0.64*v)
				d.aaSegment(x0, yBot, x1, yBot, 1.0, rgb(38, 44, 52), 0.9)
				d.aaSegment(x0, yTop, cutX, yTop, 2.2, col, 0.95)
				d.aaSegment(cutX, yTop, min(x1, cutX+48), yBot, 2.2, col, 0.95)
				d.aaFillCircle(cutX, yTop, 4.0, rgb(244, 114, 42), 1)
			default: // SPACE: Rhine Lab concentric orbital satellite rings
				for k := 0; k < 4; k++ {
					rad := 12.0 + float64(k)*9.0*(0.45+0.65*v)
					d.aaEllipseArc(cx, cy, rad, rad*0.64, 0, 360, 1.5, col, 0.92-float64(k)*0.20)
				}
				ang := v * math.Pi * 2.0
				d.aaFillCircle(cx+28*math.Cos(ang), cy+18*math.Sin(ang), 4.0, rhineLimeBright, 1)
			}
		} else {
			switch ki {
			case 0:
				d.aaEllipseArc(cx, cy, 38, 38, 0, 360, 1.5, rgb(42, 48, 56), 0.9)
				rMod := 12.0 + 26.0*v
				d.aaEllipseArc(cx, cy, rMod, rMod, 0, 360, 2.2, col, 0.95)
				d.aaEllipseArc(cx-10*v, cy, 20, 32*(0.4+0.6*v), 0, 360, 1.4, hotAmber, 0.85)
				d.aaFillCircle(cx+rMod*math.Cos(v*math.Pi*2), cy+rMod*math.Sin(v*math.Pi*2), 4.0, col, 1)
			case 1:
				d.aaSegment(float64(b.x+24), cy, float64(b.x+b.w-24), cy, 1.0, rgb(36, 44, 52), 0.9)
				d.aaSegment(cx, cy-36, cx, cy+36, 1.0, rgb(36, 44, 52), 0.9)
				px, py := float64(b.x+24), cy
				for k := 0; k <= 32; k++ {
					u := float64(k)/32.0*2.0 - 1.0
					x := float64(b.x+24) + float64(k)*float64(b.w-48)/32.0
					yVal := math.Tanh(u*(1.2+v*4.8)) + 0.16*v*math.Sin(u*math.Pi*5.0)
					y := cy - yVal*32.0
					if k > 0 {
						d.aaSegment(px, py, x, y, 2.0, col, 0.96)
					}
					px, py = x, y
				}
			case 2:
				x0, x1 := float64(b.x+22), float64(b.x+b.w-22)
				yTop, yBot := cy-22, cy+30
				cutX := x0 + (x1-x0)*(0.18+0.68*v)
				d.aaSegment(x0, yBot, x1, yBot, 1.0, rgb(38, 44, 52), 0.9)
				d.aaSegment(x0, yTop, cutX-14, yTop, 2.2, col, 0.95)
				d.aaSegment(cutX-14, yTop, cutX, yTop-11*v, 2.2, col, 0.98)
				d.aaSegment(cutX, yTop-11*v, min(x1, cutX+34), yBot, 2.2, col, 0.95)
				d.aaFillCircle(cutX, yTop-11*v, 4.0, amber, 1)
			default:
				for k := 0; k < 5; k++ {
					rad := 12.0 + float64(k)*10.0*(0.45+0.65*v)
					op := 0.95 - float64(k)*0.18
					d.aaEllipseArc(cx, cy+20, rad, rad*0.70, 195, 345, 2.0, col, op)
				}
				d.aaFillCircle(cx, cy+20, 4.0, col, 1)
			}
		}
		_, kZH, kEN, _, _, _ := sy.knobSpec(ki)
		d.text(fmt.Sprintf("%s  ·  %3d%%", a.ui(kZH, kEN), int(math.Round(v*100))),
			box{b.x + 12, b.y + b.h - 26, b.w - 24, 20}, 11, 750, false, col, dtCenter)
		return
	}

	// Default OLED view: Live Oscilloscope + 4-Color Micro Bars
	d.aaSegment(float64(b.x+14), cy, float64(b.x+b.w-14), cy, 0.9, rgb(34, 40, 48), 0.9)
	tSec := float64(now.UnixMilli()%10000) / 1000.0
	noteDecay := 0.24
	if !sy.lastNoteAt.IsZero() {
		dt := now.Sub(sy.lastNoteAt).Seconds()
		if dt >= 0 && dt < 0.45 {
			noteDecay = 0.24 + 0.76*math.Exp(-dt/0.16)
		}
	}
	if sy.seqRunning && sy.enabled {
		noteDecay = max(noteDecay, 0.62)
	}
	amp := 21.0 * noteDecay * max(0.25, sy.volume)
	wCol := curveCols[1]
	if sy.voice == synthVoiceLead {
		wCol = curveCols[0]
	} else if sy.voice == synthVoiceDrum {
		wCol = curveCols[3]
	}
	if sy.isRhine() && sy.voice == synthVoiceLead {
		wCol = rhineLimeBright
	}
	px, py := float64(b.x+16), cy
	for k := 0; k <= 40; k++ {
		u := float64(k) / 40.0
		x := float64(b.x+16) + u*float64(b.w-32)
		var val float64
		if sy.isRhine() {
			// Silky vintage Rhodes/chorus harmonic wave
			val = math.Sin(u*math.Pi*4.0+tSec*10.0)*0.72 + math.Sin(u*math.Pi*8.0+tSec*10.0+sy.knobs[0]*1.8)*0.28*sy.knobs[2]
		} else {
			harm := 1.0 + sy.knobs[0]*3.0
			val = math.Sin(u*math.Pi*4.0+tSec*14.0)*0.65 + math.Sin(u*math.Pi*4.0*harm-tSec*18.0)*0.35*sy.knobs[2]
			if sy.knobs[1] > 0.1 {
				val = math.Tanh(val * (1.0 + sy.knobs[1]*2.4))
			}
		}
		y := cy - val*amp*math.Sin(u*math.Pi)
		if k > 0 {
			d.aaSegment(px, py, x, y, 1.85, wCol, 0.96)
		}
		px, py = x, y
	}

	for i := 0; i < 4; i++ {
		bx := b.x + 14 + i*34
		d.fill(box{bx, b.y + b.h - 24, 26, 5}, rgb(34, 40, 48))
		d.fill(box{bx, b.y + b.h - 24, max(3, int(math.Round(26.0*sy.knobs[i]))), 5}, curveCols[i])
	}
	noteTxt := a.ui("按下方琴键试弹", "PLAY KEYS BELOW")
	noteCol := rgb(242, 245, 240)
	if sy.recActive {
		el := now.Sub(sy.recStartedAt).Seconds()
		if sy.recLooping && sy.recLoopDurMs > 0 {
			el = float64(int(now.Sub(sy.recLoopStart).Milliseconds())%sy.recLoopDurMs) / 1000.0
		}
		noteTxt = fmt.Sprintf("● REC %.1fs (%d)", el, len(sy.recEvents))
		noteCol = rgb(246, 92, 82)
	} else if sy.recLooping && sy.recLoopDurMs > 0 {
		el := float64(int(now.Sub(sy.recLoopStart).Milliseconds())%sy.recLoopDurMs) / 1000.0
		noteTxt = fmt.Sprintf("⟳ %.1f/%.1fs", el, float64(sy.recLoopDurMs)/1000.0)
		noteCol = aqua
	} else if sy.lastNoteName != "" && !sy.lastNoteAt.IsZero() && now.Sub(sy.lastNoteAt) < 2500*time.Millisecond {
		noteTxt = "NOTE · " + sy.lastNoteName
	}
	d.text(noteTxt, box{b.x + b.w - 144, b.y + b.h - 26, 132, 20}, 10, 750, true, noteCol, dtRight)
}

func (a *application) paintStage2FriendlyEncoders(now time.Time) {
	_ = now
	d := a.draw
	sy := &a.synth
	knobCols := synthEncoderColors()

	for i := 0; i < synthKnobCount; i++ {
		cell := synthKnobCellBox(i)
		_, kZH, kEN, hintZH, hintEN, _ := sy.knobSpec(i)
		v := clamp01(sy.knobs[i])
		col := knobCols[i]
		active := sy.dragKnob == i
		hov := active || cell.inside(a.hoverX, a.hoverY)

		podBg, podStroke, arcBg, capSh, capOuter, capInner, capRim := rgb(25, 29, 35), rgb(56, 64, 74), rgb(44, 50, 58), rgb(12, 14, 18), rgb(42, 47, 55), rgb(32, 36, 43), rgb(78, 86, 98)
		if dayMode {
			// OP-1 Field × Rhine Lab Frosted Alabaster Pod + Milled Light-Aluminum Dieter Rams Cap
			d.fill(box{cell.x + 2, cell.y + cell.h, cell.w - 2, 3}, rgb(214, 213, 207))
			podBg, podStroke = rgb(249, 248, 244), rgb(164, 168, 166)
			arcBg = rgb(218, 217, 211)
			capSh = rgb(188, 187, 181)
			capOuter = rgb(238, 237, 232)
			capInner = rgb(250, 249, 245)
			capRim = rgb(146, 150, 154)
		}

		d.border(cell, podBg, tint(podStroke, col, 0.75*boolF(hov)))
		d.fill(box{cell.x, cell.y, cell.w, 3}, tint(podStroke, col, 0.65+0.35*boolF(hov)))

		d.text(a.ui(kZH, kEN), box{cell.x + 6, cell.y + 10, cell.w - 12, 18}, 12, 750, false, tint(ink, col, boolF(hov)), dtCenter)

		cx, cy := synthKnobCenter(i)
		const (
			arcR  = 31.0
			bodyR = 25.0
		)
		d.flushAA()
		d.aaEllipseArc(cx, cy, arcR, arcR, 135, 405, 2.8, arcBg, 0.92)
		if v > 0.01 {
			d.aaEllipseArc(cx, cy, arcR, arcR, 135, 135+270*v, 3.2, col, 0.98)
		}
		d.aaFillCircle(cx, cy+2.0, bodyR, capSh, 0.78)
		d.aaFillCircle(cx, cy, bodyR, capOuter, 1)
		d.aaEllipseArc(cx, cy, bodyR-0.5, bodyR-0.5, 0, 360, 1.3, tint(capRim, col, 0.55*boolF(hov)), 0.95)
		d.aaFillCircle(cx, cy, bodyR-6.0, capInner, 1)

		ang := (135.0 + 270.0*v) * math.Pi / 180.0
		px := cx + (bodyR-9.0)*math.Cos(ang)
		py := cy + (bodyR-9.0)*math.Sin(ang)
		d.aaSegment(cx+5.0*math.Cos(ang), cy+5.0*math.Sin(ang), px, py, 2.2, col, 0.95)
		d.aaFillCircle(px, py, 3.2, col, 1)

		if active {
			d.aaEllipseArc(cx, cy, arcR+4.5, arcR+4.5, 135, 405, 1.2, col, 0.52)
		}
		d.text(fmt.Sprintf("%d%%", int(math.Round(v*100))), box{cell.x + 8, cell.y + 114, cell.w - 16, 18}, 11, 800, true, col, dtCenter)
		subTxt := a.ui(hintZH, hintEN)
		if active {
			subTxt = a.ui("沿圆弧旋转调节", "Rotate along arc")
		}
		d.text(subTxt, box{cell.x + 6, cell.y + 134, cell.w - 12, 18}, 10, 500, false, tint(muted, col, 0.65*boolF(active)), dtCenter)
	}
}

func (a *application) paintStage2ControlStrip() {
	d := a.draw
	sy := &a.synth

	pill := func(b box, label string, active bool, accent color, hasLed bool) {
		hov := b.inside(a.hoverX, a.hoverY)
		fill, stroke, fg := rgb(29, 33, 40), rgb(62, 70, 80), muted
		ledOff := rgb(64, 72, 82)
		if dayMode {
			fill, stroke, fg, ledOff = rgb(248, 247, 243), rgb(166, 170, 168), rgb(68, 74, 80), rgb(186, 190, 188)
			if hov {
				fill, stroke, fg = faceplate, ink, ink
			}
			if active {
				// Carbon Monolith active pill with pure white text!
				fill, stroke, fg = rgb(24, 27, 30), rgb(24, 27, 30), rgb(252, 252, 250)
			}
		} else {
			if hov {
				fill, stroke, fg = rgb(42, 48, 58), brightLine, ink
			}
			if active {
				fill, stroke, fg = rgb(40, 44, 52), accent, ink
			}
		}
		if hov && d.pressing && !a.prefs.ReduceMotion {
			b.y += 2
			b.h -= 2
			stroke = accent
		}
		d.border(b, fill, stroke)
		if !dayMode || !active {
			d.segment(b.x+1, b.y+1, b.x+b.w-2, b.y+1, tint(fill, faceplate, .18))
		}
		if hasLed {
			d.flushAA()
			d.aaFillCircle(float64(b.x+11), float64(b.y+b.h/2), 2.8, tint(ledOff, accent, boolF(active)), 0.98)
			d.text(label, box{b.x + 19, b.y, b.w - 23, b.h}, 11, 700, false, fg, dtLeft)
		} else {
			d.text(label, b, 11, 700, false, fg, dtCenter)
		}
	}

	voiceCols := synthEncoderColors()
	if dayMode {
		voiceCols = [4]color{amber, rhineLimeBright, rgb(88, 162, 255), amber}
	}
	for v := 0; v < 4; v++ {
		k, zh, en := sy.voiceSpec(v)
		pill(synthVoiceBtn(v), k+" "+a.ui(zh, en), sy.voice == v, voiceCols[v], true)
	}

	scaleLbl := sy.scaleLabel(a.prefs.Language != "en")
	if !sy.scaleLock {
		scaleLbl = a.ui("自由半音", "Chromatic")
	}
	pill(synthScaleBtn, scaleLbl, sy.scaleLock, amber, true)

	jamLbl := a.ui("伴奏同步", "Jam Gm120")
	if sy.isRhine() && sy.jamSync {
		jamLbl = a.ui("同步 Gm·120", "SYNC Gm120")
	}
	jamAcc := aqua
	if dayMode {
		jamAcc = rhineLimeBright
	}
	pill(synthJamBtn, jamLbl, sy.isRhine() && sy.jamSync, jamAcc, true)

	stripLbl := a.ui("标准琴键", "OP-1 Keys")
	if sy.stripMode {
		stripLbl = a.ui("简化音阶条", "Scale Strip")
	}
	stripAcc := rgb(242, 118, 56)
	if dayMode {
		stripAcc = rhineLimeBright
	}
	pill(synthStripBtn, stripLbl, sy.stripMode, stripAcc, true)

	octBg, octStroke, octReadBg := rgb(29, 33, 40), rgb(62, 70, 80), rgb(14, 17, 21)
	if dayMode {
		octBg, octStroke, octReadBg = rgb(248, 247, 243), rgb(166, 170, 168), rgb(24, 27, 30)
	}
	d.border(synthOctDown, octBg, tint(octStroke, amber, boolF(synthOctDown.inside(a.hoverX, a.hoverY))))
	d.text("-", synthOctDown, 14, 800, true, ink, dtCenter)
	d.border(synthOctRead, octReadBg, rgb(52, 58, 68))
	octTxtCol := amber
	if dayMode {
		octTxtCol = rgb(252, 252, 250)
	}
	d.text(fmt.Sprintf("%+d", sy.octave), synthOctRead, 11, 750, true, octTxtCol, dtCenter)
	d.border(synthOctUp, octBg, tint(octStroke, amber, boolF(synthOctUp.inside(a.hoverX, a.hoverY))))
	d.text("+", synthOctUp, 14, 800, true, ink, dtCenter)

	volHov := sy.dragVol || synthVolBar.inside(a.hoverX, a.hoverY)
	volBg, volTrack, volFillCol := rgb(16, 19, 24), rgb(32, 37, 44), aqua
	if dayMode {
		volBg, volTrack, volFillCol = rgb(248, 247, 243), rgb(222, 221, 215), amber
	}
	d.border(synthVolBar, volBg, tint(octStroke, volFillCol, boolF(volHov)))
	d.text(a.ui("音量", "VOL"), box{synthVolBar.x + 8, synthVolBar.y, 30, synthVolBar.h}, 10, 700, false, muted, dtLeft)
	barTrack := box{synthVolBar.x + 38, synthVolBar.y + 12, synthVolBar.w - 46, 10}
	d.fill(barTrack, volTrack)
	fillW := int(math.Round(float64(barTrack.w) * clamp01(sy.volume)))
	if fillW > 0 {
		d.fill(box{barTrack.x, barTrack.y, fillW, barTrack.h}, volFillCol)
	}
}

func (a *application) paintStage2HeroKeybed(now time.Time) {
	d := a.draw
	sy := &a.synth

	bedBg, bedStroke := rgb(13, 16, 20), rgb(64, 72, 82)
	if dayMode {
		d.fill(box{synthKeybedBox.x + 2, synthKeybedBox.y + synthKeybedBox.h, synthKeybedBox.w - 2, 3}, rgb(214, 213, 207))
		bedBg, bedStroke = rgb(224, 223, 217), rgb(150, 154, 156)
	}
	d.border(synthKeybedBox, bedBg, bedStroke)

	flashAmt := func(slot int) float64 {
		if slot < 0 || slot >= len(sy.keyFlashAt) || sy.keyFlashAt[slot].IsZero() {
			return 0
		}
		dt := now.Sub(sy.keyFlashAt[slot]).Seconds()
		if dt < 0 || dt > 0.34 {
			return 0
		}
		return clamp01(1.0 - dt/0.34)
	}

	// Drum Mode: 2x4 Spacious Percussion Pads
	if sy.voice == synthVoiceDrum {
		padCols := [8]color{amber, amber, rgb(242, 118, 56), rgb(242, 118, 56), aqua, aqua, rgb(206, 214, 224), rgb(206, 214, 224)}
		if dayMode {
			padCols = [8]color{rgb(226, 86, 18), rgb(226, 86, 18), rgb(38, 108, 214), rgb(38, 108, 214), rgb(104, 146, 20), rgb(104, 146, 20), rgb(206, 142, 22), rgb(92, 102, 112)}
		}
		padKeys := [8]string{"Z", "X", "C", "V", "A", "S", "D", "F"}
		for i := 0; i < synthDrumPads; i++ {
			b := synthDrumPadBox(i)
			fl := flashAmt(i)
			hov := b.inside(a.hoverX, a.hoverY)
			if fl > 0.25 {
				b.y += 2
				b.h -= 2
			}
			fill, stroke := rgb(30, 35, 42), rgb(64, 72, 82)
			keyTagBg := rgb(18, 21, 26)
			if dayMode {
				fill, stroke, keyTagBg = rgb(252, 251, 248), rgb(168, 172, 170), rgb(240, 239, 234)
				if hov {
					fill, stroke = faceplate, padCols[i]
				}
				if fl > 0.01 {
					fill = tint(fill, padCols[i], 0.30*fl)
					stroke = padCols[i]
				}
			} else {
				if hov {
					fill, stroke = rgb(44, 50, 60), padCols[i]
				}
				if fl > 0.01 {
					fill = tint(fill, padCols[i], 0.65*fl)
					stroke = padCols[i]
				}
			}
			d.border(b, fill, stroke)
			d.fill(box{b.x + 1, b.y + 1, b.w - 2, 3}, tint(padCols[i], rgb(255, 255, 255), 0.25*fl))
			dmZH, dmCode, dmSub := sy.drumSpec(i)
			d.text(a.ui(dmZH+" · "+dmCode, dmCode), box{b.x + 14, b.y + 12, b.w - 50, 22}, 14, 800, false, ink, dtLeft)
			d.text(a.ui(dmSub, dmCode+" PAD"), box{b.x + 14, b.y + 38, b.w - 50, 18}, 11, 500, false, muted, dtLeft)
			keyTag := box{b.x + b.w - 34, b.y + 14, 22, 22}
			d.border(keyTag, keyTagBg, padCols[i])
			d.text(padKeys[i], keyTag, 10, 800, true, padCols[i], dtCenter)
		}
		return
	}

	// Simplified Strip Mode: 12 Wide Zero-Mistake Scale Keys
	if sy.stripMode {
		for i := 0; i < synthStripKeys; i++ {
			b := synthStripKeyBox(i)
			fl := flashAmt(i)
			hov := b.inside(a.hoverX, a.hoverY)
			if fl > 0.25 {
				b.y += 2
				b.h -= 2
			}
			fill, stroke := rgb(36, 41, 49), rgb(70, 78, 88)
			dimpleCol := rgb(58, 66, 76)
			txtA, txtB := ink, muted
			if dayMode {
				fill, stroke, dimpleCol = rgb(252, 251, 248), rgb(174, 178, 176), rgb(212, 211, 205)
				if hov {
					fill, stroke = rgb(255, 246, 238), amber
				}
				if fl > 0.01 {
					fill, stroke = tint(fill, rgb(24, 27, 30), 0.85*fl), amber
					txtA = tint(ink, rgb(252, 252, 250), fl)
					txtB = tint(muted, rgb(220, 224, 226), fl)
				}
			} else {
				if hov {
					fill, stroke = rgb(48, 55, 65), amber
				}
				if fl > 0.01 {
					fill, stroke = tint(fill, amber, 0.72*fl), hotAmber
					txtA = tint(ink, terminalInk, 0.8*fl)
					txtB = tint(muted, terminalInk, 0.7*fl)
				}
			}
			d.border(b, fill, stroke)
			d.segment(b.x+1, b.y+1, b.x+b.w-2, b.y+1, tint(fill, faceplate, .25))
			d.flushAA()
			d.aaFillCircle(float64(b.x+b.w/2), float64(b.y+14), 3.0, tint(amber, hotAmber, fl), 0.96)
			d.aaEllipseArc(float64(b.x+b.w/2), float64(b.y+64), 13.0, 13.0, 0, 360, 1.2, dimpleCol, 0.85)
			_, noteNm := sy.stripNote(i)
			d.text(noteNm, box{b.x, b.y + b.h - 46, b.w, 20}, 13, 800, true, txtA, dtCenter)
			d.text(endfieldStripPC[i], box{b.x, b.y + b.h - 24, b.w, 16}, 11, 700, true, txtB, dtCenter)
		}
		return
	}

	// Classic OP-1 / OP-1 Field Hero Keybed: 10 Natural + 7 Recessed Sharp Micro-Keys
	hovSlot, _, _, _ := sy.hitKeybed(a.hoverX, a.hoverY)
	for i := 0; i < 10; i++ {
		b := synthWhiteKeyBox(i)
		fl := flashAmt(i)
		hov := hovSlot == i
		wLocked := sy.scaleLock && !sy.inScale(synthWhiteSemis[i])
		if fl > 0.25 && !wLocked {
			b.y += 2
			b.h -= 2
		}
		fill, stroke := rgb(44, 50, 58), rgb(76, 86, 98)
		txtA, txtB := ink, muted
		if dayMode {
			fill, stroke = rgb(252, 251, 248), rgb(172, 176, 174)
			if wLocked {
				fill, stroke = rgb(234, 233, 227), rgb(196, 198, 194)
				txtA, txtB = rgb(164, 168, 170), rgb(180, 184, 186)
			} else if hov {
				fill, stroke = rgb(255, 246, 238), amber
			}
			if fl > 0.01 && !wLocked {
				fill, stroke = tint(fill, rgb(24, 27, 30), 0.88*fl), amber
				txtA = tint(ink, rgb(252, 252, 250), fl)
				txtB = tint(muted, rgb(216, 220, 222), fl)
			}
		} else {
			if wLocked {
				fill, stroke = rgb(28, 32, 38), rgb(52, 58, 66)
				txtA, txtB = dim, dim
			} else if hov {
				fill, stroke = rgb(58, 66, 78), amber
			}
			if fl > 0.01 && !wLocked {
				fill, stroke = tint(fill, amber, 0.78*fl), hotAmber
				txtA = tint(ink, terminalInk, 0.85*fl)
				txtB = tint(muted, terminalInk, 0.75*fl)
			}
		}
		d.border(b, fill, stroke)
		if !wLocked {
			d.segment(b.x+1, b.y+1, b.x+b.w-2, b.y+1, tint(fill, faceplate, .25))
			d.flushAA()
			pipCol := amber
			if sy.voice == synthVoiceBass {
				if dayMode {
					pipCol = rgb(38, 108, 214)
				} else {
					pipCol = aqua
				}
			}
			d.aaFillCircle(float64(b.x+b.w/2), float64(b.y+b.h-50), 3.0, tint(pipCol, rgb(255, 255, 255), fl*0.6), 0.96)
		}
		d.text(synthWhiteLabels[i], box{b.x, b.y + b.h - 42, b.w, 20}, 14, 800, true, txtA, dtCenter)
		d.text(synthWhiteKeysPC[i], box{b.x, b.y + b.h - 22, b.w, 16}, 11, 700, true, txtB, dtCenter)
	}

	for i := 0; i < 7; i++ {
		b := synthBlackKeyBox(i)
		fl := flashAmt(10 + i)
		hov := hovSlot == 10+i
		locked := sy.scaleLock && !sy.inScale(synthBlackSemis[i])
		if fl > 0.25 && !locked {
			b.y += 2
			b.h -= 2
		}
		shCol := rgb(12, 15, 19)
		fill, stroke := rgb(22, 26, 32), rgb(64, 72, 84)
		dimpleCol := rgb(48, 54, 64)
		sharpAcc := aqua
		if dayMode {
			shCol = rgb(198, 197, 191)
			fill, stroke = rgb(32, 35, 39), rgb(64, 68, 72)
			dimpleCol = rgb(68, 72, 78)
			sharpAcc = amber
			if locked {
				fill, stroke = rgb(206, 205, 199), rgb(174, 178, 176)
				dimpleCol = rgb(180, 184, 182)
			}
		} else if locked {
			fill, stroke = rgb(18, 21, 26), rgb(40, 46, 54)
		}
		if !locked && hov {
			if dayMode {
				fill, stroke = rgb(52, 56, 62), amber
			} else {
				fill, stroke = rgb(36, 42, 50), aqua
			}
		}
		if fl > 0.01 && !locked {
			fill, stroke = tint(fill, sharpAcc, 0.78*fl), sharpAcc
		}
		d.fill(box{b.x - 2, b.y, b.w + 4, b.h + 3}, shCol)
		d.border(b, fill, stroke)
		d.flushAA()
		d.aaEllipseArc(float64(b.x+b.w/2), float64(b.y+34), 9.0, 9.0, 0, 360, 1.2, tint(dimpleCol, sharpAcc, 0.4*boolF(!locked)), 0.85)
		if !locked {
			d.aaFillCircle(float64(b.x+b.w/2), float64(b.y+12), 2.6, sharpAcc, 0.95)
		}
		kCol := tint(dim, muted, boolF(!locked))
		if dayMode && !locked {
			kCol = rgb(224, 228, 232)
		}
		d.text(synthBlackKeysPC[i], box{b.x, b.y + b.h - 22, b.w, 16}, 10, 750, true, kCol, dtCenter)
	}
}

// ==============================================================================
// STAGE 03: Beginner Beat Maker (Left) + A/B Track Library (Right)
// ==============================================================================
func (a *application) paintStage3BeatAndTracks(now time.Time) {
	_ = now
	d := a.draw
	sy := &a.synth
	s := &a.tape

	panelBg, panelStroke := rgb(24, 27, 32), rgb(64, 72, 82)
	btnBg, btnStroke, btnHovBg := rgb(30, 34, 40), rgb(60, 68, 78), rgb(42, 48, 58)
	if dayMode {
		d.fill(box{beatPanelBox.x + 2, beatPanelBox.y + beatPanelBox.h, beatPanelBox.w - 2, 3}, rgb(214, 213, 207))
		d.fill(box{trackPanelBox.x + 2, trackPanelBox.y + trackPanelBox.h, trackPanelBox.w - 2, 3}, rgb(214, 213, 207))
		panelBg, panelStroke = rgb(247, 246, 242), rgb(156, 160, 162)
		btnBg, btnStroke, btnHovBg = rgb(252, 251, 248), rgb(172, 176, 174), faceplate
	}

	// === Left Panel: 4-Track x 16-Step Beginner Beat Maker ===
	d.border(beatPanelBox, panelBg, panelStroke)
	d.fill(box{beatPanelBox.x, beatPanelBox.y, 3, beatPanelBox.h}, amber)

	playFill, playStroke, playFg := btnBg, btnStroke, ink
	playTxt := a.ui("▶ 播放节拍", "▶ PLAY BEAT")
	if sy.seqRunning && sy.enabled {
		if dayMode {
			playFill, playStroke, playFg = rgb(24, 27, 30), amber, rgb(252, 252, 250)
		} else {
			playFill, playStroke, playFg = aqua, aqua, terminalInk
		}
		playTxt = a.ui("■ 停止节拍", "■ STOP BEAT")
	} else if deckSeqPlayBtn.inside(a.hoverX, a.hoverY) {
		playFill, playStroke = btnHovBg, amber
	}
	d.border(deckSeqPlayBtn, playFill, playStroke)
	d.text(playTxt, deckSeqPlayBtn, 11, 750, false, playFg, dtCenter)

	d.border(deckSeqBpmDown, btnBg, tint(btnStroke, amber, boolF(deckSeqBpmDown.inside(a.hoverX, a.hoverY))))
	d.text("-", deckSeqBpmDown, 14, 800, true, ink, dtCenter)
	bpmBg, bpmCol := rgb(14, 17, 21), amber
	if dayMode {
		bpmBg, bpmCol = rgb(24, 27, 30), rgb(252, 252, 250)
	}
	d.border(deckSeqBpmRead, bpmBg, rgb(52, 58, 68))
	d.text(fmt.Sprintf("%d", sy.seqBPM), deckSeqBpmRead, 12, 750, true, bpmCol, dtCenter)
	d.border(deckSeqBpmUp, btnBg, tint(btnStroke, amber, boolF(deckSeqBpmUp.inside(a.hoverX, a.hoverY))))
	d.text("+", deckSeqBpmUp, 14, 800, true, ink, dtCenter)

	for p := 0; p < synthSeqPatterns; p++ {
		pb := deckSeqPatternBtn(p)
		act := sy.seqPat == p
		fill, stroke, fg := btnBg, btnStroke, muted
		if act {
			if dayMode {
				fill, stroke, fg = rgb(24, 27, 30), rgb(24, 27, 30), rgb(252, 252, 250)
			} else {
				fill, stroke, fg = amber, hotAmber, terminalInk
			}
		} else if pb.inside(a.hoverX, a.hoverY) {
			fill, fg = btnHovBg, ink
		}
		d.border(pb, fill, stroke)
		d.text(fmt.Sprintf("%c", 'A'+p), pb, 11, 800, true, fg, dtCenter)
	}
	clrHov := deckSeqClearBtn.inside(a.hoverX, a.hoverY)
	clrFill, clrStroke, clrInk := tint(btnBg, rgb(64, 34, 34), boolF(clrHov)), tint(btnStroke, rgb(228, 86, 76), boolF(clrHov)), tint(muted, rgb(255, 200, 192), boolF(clrHov))
	if dayMode {
		clrFill, clrStroke, clrInk = tint(btnBg, rgb(252, 232, 228), boolF(clrHov)), tint(btnStroke, rgb(206, 62, 48), boolF(clrHov)), tint(muted, rgb(186, 42, 32), boolF(clrHov))
	}
	d.border(deckSeqClearBtn, clrFill, clrStroke)
	d.text(a.ui("清空", "CLR"), deckSeqClearBtn, 11, 700, false, clrInk, dtCenter)

	trackCols := [4]color{amber, aqua, rgb(188, 198, 210), rgb(242, 118, 56)}
	if dayMode {
		trackCols = [4]color{rgb(226, 86, 18), rgb(38, 108, 214), rgb(104, 146, 20), rgb(24, 27, 30)}
	}
	for tr := 0; tr < synthSeqTracks; tr++ {
		lblB := deckSeqTrackLabelBox(tr)
		lblBg, lblStroke := rgb(20, 23, 28), rgb(48, 54, 64)
		if dayMode {
			lblBg, lblStroke = rgb(252, 251, 248), rgb(186, 190, 188)
		}
		d.border(lblB, lblBg, lblStroke)
		d.fill(box{lblB.x, lblB.y, 3, lblB.h}, trackCols[tr])
		_, vZH, vEN := sy.voiceSpec(tr)
		d.text(a.ui(vZH, vEN), box{lblB.x + 6, lblB.y + 8, lblB.w - 8, 20}, 11, 750, false, ink, dtCenter)
		d.text(vEN, box{lblB.x + 6, lblB.y + 30, lblB.w - 8, 16}, 9, 650, true, muted, dtCenter)

		for st := 0; st < synthSeqSteps; st++ {
			sb := deckSeqStepBox(tr, st)
			val := sy.patterns[sy.seqPat][tr][st]
			isHead := sy.seqRunning && sy.enabled && sy.seqStep == st
			hov := sb.inside(a.hoverX, a.hoverY)

			fill, stroke := rgb(22, 26, 32), rgb(48, 54, 62)
			if dayMode {
				fill, stroke = rgb(236, 235, 230), rgb(194, 196, 192)
				if (st/4)%2 == 1 {
					fill = rgb(226, 225, 219)
				}
			} else if (st/4)%2 == 1 {
				fill = rgb(28, 32, 40)
			}
			if val == 1 {
				if dayMode {
					fill = tint(rgb(252, 251, 248), trackCols[tr], 0.36)
				} else {
					fill = tint(rgb(24, 28, 34), trackCols[tr], 0.50)
				}
				stroke = trackCols[tr]
			} else if val == 2 {
				fill = trackCols[tr]
				stroke = trackCols[tr]
				if !dayMode {
					stroke = hotAmber
				}
			}
			if isHead {
				if dayMode {
					stroke = rgb(24, 27, 30)
					if val == 0 {
						fill = rgb(214, 213, 207)
					}
				} else {
					stroke = rgb(255, 255, 255)
					if val == 0 {
						fill = rgb(44, 52, 62)
					}
				}
			} else if hov {
				stroke = brightLine
			}
			d.border(sb, fill, stroke)
			if val > 0 || isHead {
				pipCol := trackCols[tr]
				if val == 2 {
					if dayMode {
						pipCol = rgb(252, 252, 250)
					} else {
						pipCol = terminalInk
					}
				} else if isHead && val == 0 {
					pipCol = ink
				}
				d.fill(box{sb.x + sb.w/2 - 2, sb.y + sb.h/2 - 2, 4, 4}, pipCol)
			}
		}
	}

	cHov := deckSeqCommitBtn.inside(a.hoverX, a.hoverY)
	cFill, cStroke, cInk := tint(rgb(64, 26, 26), rgb(188, 54, 48), 0.45+0.45*boolF(cHov)), rgb(232, 78, 70), rgb(255, 238, 234)
	if dayMode {
		cFill, cStroke, cInk = tint(rgb(226, 86, 18), rgb(24, 27, 30), 0.55*boolF(cHov)), rgb(206, 68, 16), rgb(255, 255, 255)
	}
	d.border(deckSeqCommitBtn, cFill, cStroke)
	d.text(a.ui("● 将当前节拍刻录至磁带 B 面", "● BURN BEAT TO SIDE B"), deckSeqCommitBtn, 11, 750, false, cInk, dtCenter)
	d.text(a.ui("左键点亮节拍 · 右键切换重音", "Left-click toggle · Right-click accent"), box{274, 452, 232, 36}, 11, 500, false, muted, dtRight)

	// === Right Panel: Clean A/B Side Track Library ===
	d.border(trackPanelBox, panelBg, panelStroke)
	d.fill(box{trackPanelBox.x, trackPanelBox.y, 3, trackPanelBox.h}, aqua)

	for _, spec := range [2]struct {
		b      box
		active bool
		zh, en string
	}{
		{deckSideABtn, !s.sideB, "SIDE A · 主题原声", "SIDE A · OST"},
		{deckSideBBtn, s.sideB, "SIDE B · 我的刻录", "SIDE B · RECORDED"},
	} {
		hov := spec.b.inside(a.hoverX, a.hoverY)
		fill, stroke, fg := btnBg, btnStroke, muted
		if hov && !spec.active {
			fill, fg = btnHovBg, ink
		}
		if spec.active {
			if dayMode {
				fill, stroke, fg = rgb(24, 27, 30), rgb(24, 27, 30), rgb(252, 252, 250)
			} else {
				fill, stroke, fg = amber, hotAmber, terminalInk
			}
		}
		d.border(spec.b, fill, stroke)
		d.text(a.ui(spec.zh, spec.en), spec.b, 11, 750, false, fg, dtCenter)
	}

	if !s.sideB {
		cart := s.currentCart()
		tracks := s.tracksForCart(s.loadedIdx)
		maxScroll := max(0, len(tracks)-4)
		s.trackScroll = clamp(s.trackScroll, 0, maxScroll)
		curTI := s.currentTrackIndex()
		for row := 0; row < 4 && s.trackScroll+row < len(tracks); row++ {
			i := s.trackScroll + row
			tr := tracks[i]
			r := deckTrackRowBox(row)
			active := curTI == i
			hov := r.inside(a.hoverX, a.hoverY)
			fill, stroke := btnBg, btnStroke
			if hov {
				fill, stroke = btnHovBg, brightLine
			}
			if active {
				if dayMode {
					fill, stroke = rgb(255, 243, 234), amber
				} else {
					fill, stroke = rgb(46, 42, 30), amber
				}
			}
			d.border(r, fill, stroke)
			if active {
				d.fill(box{r.x, r.y, 3, r.h}, amber)
			}
			idxTxt := fmt.Sprintf("%02d", i+1)
			if active && s.playing && !s.ejected {
				idxTxt = "▶"
			} else if active && s.audioPaused {
				idxTxt = "❚❚"
			}
			d.text(idxTxt, box{r.x + 6, r.y, 26, r.h}, 12, 800, true, tint(muted, amber, boolF(active)), dtCenter)
			titleW := 196
			if tr.isCustom() && hov {
				titleW = 180
			}
			d.text(tr.Title, box{r.x + 34, r.y + 7, titleW, 20}, 12, 750, false, ink, dtLeft)
			subLbl := tr.Album
			if tr.isCustom() {
				subLbl = a.ui("自选导入 · ", "Custom · ") + tr.Album
			}
			d.text(subLbl, box{r.x + 34, r.y + 28, titleW, 16}, 10, 500, false, muted, dtLeft)

			if tr.isCustom() && hov {
				upB := deckTrackMoveUpBtn(row)
				rmB := deckTrackRemoveBtn(row)
				d.border(upB, field, tint(line, amber, boolF(upB.inside(a.hoverX, a.hoverY))))
				d.text("↑", upB, 11, 800, true, ink, dtCenter)
				d.border(rmB, field, tint(line, rgb(228, 86, 76), boolF(rmB.inside(a.hoverX, a.hoverY))))
				d.text("×", rmB, 12, 800, true, rgb(228, 86, 76), dtCenter)
			} else {
				hasFile := a.trackPlayable(cart.ThemeID, tr)
				srcTag := a.ui("未放入", "EMPTY")
				srcCol := dim
				if hasFile {
					if tr.hasDualStem() {
						if s.vocalOn {
							srcTag = a.ui("双轨·人声", "STEM·VOX")
							srcCol = amber
						} else {
							srcTag = a.ui("双轨·伴奏", "STEM·INST")
							srcCol = aqua
						}
					} else if tr.isCustom() {
						srcTag = a.ui("自选音频", "CUSTOM")
						srcCol = aqua
					} else {
						srcTag = a.ui("本地原声", "LOCAL")
						srcCol = aqua
					}
				}
				d.text(srcTag, box{r.x + r.w - 84, r.y + 8, 74, 18}, 10, 700, false, srcCol, dtRight)
				d.text(fmt.Sprintf("%02d:%02d", tr.DurSec/60, tr.DurSec%60), box{r.x + r.w - 84, r.y + 28, 74, 16}, 10, 650, true, muted, dtRight)
			}
		}
		// Compact vertical scrollbar indicator when playlist exceeds 4 tracks
		if maxScroll > 0 {
			sbTrack := box{873, 188, 5, 232}
			d.fill(sbTrack, quietLine)
			thumbH := max(26, sbTrack.h*4/len(tracks))
			thumbY := sbTrack.y + (sbTrack.h-thumbH)*s.trackScroll/maxScroll
			d.fill(box{sbTrack.x, thumbY, sbTrack.w, thumbH}, amber)
		}
	} else {
		if len(sy.sideBTracks) == 0 {
			d.text(a.ui("暂无已保存的刻录曲目 · 在「02 合成演奏台」录音并保存，或点左下角刻录节拍", "No saved recordings · record & save in Stage 02 or burn beat on left"),
				box{548, 256, 320, 48}, 11, 500, false, muted, dtCenter)
		}
		maxScroll := max(0, len(sy.sideBTracks)-4)
		sy.sideBScroll = clamp(sy.sideBScroll, 0, maxScroll)
		for row := 0; row < 4 && sy.sideBScroll+row < len(sy.sideBTracks); row++ {
			i := sy.sideBScroll + row
			lp := sy.sideBTracks[i]
			r := deckTrackRowBox(row)
			active := sy.sideBIdx == i
			hov := r.inside(a.hoverX, a.hoverY)
			fill, stroke := btnBg, btnStroke
			if hov {
				fill, stroke = btnHovBg, brightLine
			}
			if active {
				if dayMode {
					fill, stroke = rgb(255, 243, 234), amber
				} else {
					fill, stroke = rgb(48, 36, 30), rgb(238, 122, 54)
				}
			}
			d.border(r, fill, stroke)
			if active {
				d.fill(box{r.x, r.y, 3, r.h}, amber)
			}
			d.text(fmt.Sprintf("B%d", i+1), box{r.x + 6, r.y, 26, r.h}, 11, 800, true, amber, dtCenter)
			d.text(lp.Title, box{r.x + 34, r.y + 7, 206, 20}, 12, 750, false, ink, dtLeft)
			subTxt := fmt.Sprintf("%d BPM · %02d:%02d", lp.BPM, lp.DurSec/60, lp.DurSec%60)
			if len(lp.Events) > 0 {
				subTxt += fmt.Sprintf(" · %d音", len(lp.Events))
			}
			d.text(subTxt, box{r.x + 34, r.y + 28, 206, 16}, 10, 550, true, aqua, dtLeft)

			// Crisp [MP3] Export & [×] Delete action buttons on every saved SIDE B recording!
			expB := sideBExportBtn(row)
			expHov := expB.inside(a.hoverX, a.hoverY)
			expBg, expStroke, expFg := field, tint(line, aqua, 0.55), aqua
			if dayMode {
				expBg, expStroke, expFg = faceplate, rgb(146, 150, 154), ink
			}
			if expHov {
				expBg, expStroke, expFg = amber, hotAmber, terminalInk
				if dayMode {
					expBg, expStroke, expFg = rgb(24, 27, 30), rgb(24, 27, 30), rgb(252, 252, 250)
				}
			}
			d.border(expB, expBg, expStroke)
			d.text("MP3", expB, 9, 800, true, expFg, dtCenter)

			delB := sideBDeleteBtn(row)
			delHov := delB.inside(a.hoverX, a.hoverY)
			delCol := rgb(214, 76, 68)
			delBg := field
			if dayMode {
				delBg = faceplate
			}
			if delHov {
				delBg, delCol = rgb(206, 56, 48), rgb(255, 244, 240)
			}
			d.border(delB, delBg, tint(line, rgb(214, 76, 68), 0.45+0.55*boolF(delHov)))
			d.text("×", delB, 12, 800, true, delCol, dtCenter)
		}
		if maxScroll > 0 {
			sbTrack := box{873, 188, 5, 232}
			d.fill(sbTrack, quietLine)
			thumbH := max(26, sbTrack.h*4/len(sy.sideBTracks))
			thumbY := sbTrack.y + (sbTrack.h-thumbH)*sy.sideBScroll/maxScroll
			d.fill(box{sbTrack.x, thumbY, sbTrack.w, thumbH}, amber)
		}
	}

	dropHov := deckDropZoneHint.inside(a.hoverX, a.hoverY)
	dropBg, dropStroke, dropTitle := tint(rgb(18, 21, 26), rgb(30, 36, 44), boolF(dropHov)), tint(rgb(64, 72, 82), aqua, boolF(dropHov)), tint(aqua, rgb(255, 255, 255), boolF(dropHov))
	if dayMode {
		dropBg, dropStroke, dropTitle = tint(rgb(240, 239, 234), faceplate, boolF(dropHov)), tint(rgb(162, 166, 164), amber, boolF(dropHov)), tint(ink, amber, boolF(dropHov))
	}
	d.border(deckDropZoneHint, dropBg, dropStroke)
	d.text(a.ui("+ 添加本地歌曲（支持多选或直接拖入窗口）", "+ Add Local Songs (Multi-Select or Drag & Drop)"), box{deckDropZoneHint.x + 12, deckDropZoneHint.y + 9, deckDropZoneHint.w - 24, 20}, 11, 750, false, dropTitle, dtCenter)
	d.text(a.ui("支持 MP3 / WAV / M4A / WMA · 自动识别同目录同名 .lrc 歌词 · 右键开 tapes/", "MP3 / WAV / M4A / WMA · Auto-loads sibling .lrc lyrics · Right-click for tapes/"), box{deckDropZoneHint.x + 12, deckDropZoneHint.y + 30, deckDropZoneHint.w - 24, 18}, 9, 500, false, muted, dtCenter)
}

// ==============================================================================
// Unified Animated Top-Bar Dropdown Drawer (Endfield Steel <-> Rhine Frosted Lab)
// ==============================================================================
func (a *application) setNavDrawer(mode, slotIdx int, now time.Time) {
	if a.navDrawerMode == mode && (mode != navDrawerSlot || a.navDrawerSlotIdx == slotIdx) {
		return
	}
	a.navDrawerMode = mode
	a.navDrawerSlotIdx = slotIdx
	target := 0.0
	if mode != navDrawerClosed {
		target = 1.0
	}
	if a.prefs.ReduceMotion {
		a.navDrawerTween.jump(target)
	} else {
		a.navDrawerTween.move(now, target, navDrawerDuration)
	}
}

func (a *application) navDrawerSpec(hdr headerMetrics) (anchor box, primaries []string, includeSlotTools bool, includeReorder bool) {
	order := a.prefs.navOrder()
	if a.navDrawerMode == navDrawerSlot {
		idx := clamp(a.navDrawerSlotIdx, 0, 2)
		return hdr.pinned[idx], nil, true, false
	}
	for _, id := range order[3:] {
		if id == navSlot {
			includeSlotTools = true
		} else {
			primaries = append(primaries, id)
		}
	}
	return hdr.expand, primaries, includeSlotTools, true
}

func (a *application) navDrawerHoverID(hdr headerMetrics, x, y int) int {
	if a.navDrawerMode == navDrawerClosed {
		return -1
	}
	anchor, primaries, incSlot, incReorder := a.navDrawerSpec(hdr)
	drawer := navDrawerBox(anchor, len(primaries), incSlot, incReorder)
	if !drawer.inside(x, y) {
		return -1
	}
	for i := range primaries {
		if navDrawerPrimaryItemBox(drawer, i).inside(x, y) {
			return 240 + i
		}
	}
	if incSlot {
		for i := range slotSecondaryTools {
			if navDrawerSlotToolBox(drawer, len(primaries), i).inside(x, y) {
				return 248 + i
			}
		}
	}
	if incReorder && navDrawerReorderBox(drawer).inside(x, y) {
		return 255
	}
	return 239
}

func (a *application) paintNavDrawer(now time.Time) {
	p := a.navDrawerTween.at(now)
	if a.prefs.ReduceMotion {
		if a.navDrawerMode != navDrawerClosed {
			p = 1
		} else {
			p = 0
		}
	}
	if p <= 0.01 {
		return
	}
	d := a.draw
	hdr := a.headerLayout(now)
	anchor, primaries, incSlot, incReorder := a.navDrawerSpec(hdr)
	drawer := navDrawerBox(anchor, len(primaries), incSlot, incReorder)

	visH := max(14, int(math.Round(float64(drawer.h)*p)))
	visDrawer := box{drawer.x, drawer.y, drawer.w, visH}

	d.maskTextRuns(visDrawer)
	shCol, drBg, drStroke := rgb(8, 10, 14), rgb(24, 28, 34), amber
	if dayMode {
		shCol, drBg, drStroke = rgb(198, 197, 191), rgb(250, 249, 246), rgb(24, 27, 30)
	}
	d.fill(box{visDrawer.x + 3, visDrawer.y + 4, visDrawer.w, visDrawer.h}, shCol)
	d.border(visDrawer, drBg, drStroke)
	d.fill(box{visDrawer.x, visDrawer.y, visDrawer.w, 3}, amber)

	clip := d.pushClip(box{visDrawer.x + 1, visDrawer.y + 3, visDrawer.w - 2, max(1, visDrawer.h-4)})
	defer d.popClip(clip)

	itemBase, itemStroke, itemHov := rgb(30, 34, 41), rgb(52, 58, 68), rgb(44, 50, 60)
	disBg, disStroke := rgb(22, 26, 31), rgb(42, 48, 56)
	if dayMode {
		itemBase, itemStroke, itemHov = rgb(246, 245, 241), rgb(186, 190, 188), faceplate
		disBg, disStroke = rgb(238, 237, 232), rgb(210, 212, 208)
	}

	for i, id := range primaries {
		spec, ok := navModuleByID(id)
		if !ok {
			continue
		}
		itemB := navDrawerPrimaryItemBox(drawer, i)
		active := !a.settings && a.activeNavModuleID() == id
		hov := itemB.inside(a.hoverX, a.hoverY)
		fill, stroke, fg := itemBase, itemStroke, ink
		if hov {
			fill, stroke = itemHov, brightLine
			if d.pressing && !a.prefs.ReduceMotion {
				itemB.y += 1
				itemB.h -= 1
				stroke = amber
			}
		}
		if active {
			fill, stroke, fg = goldTile, amber, goldInk
		}
		d.border(itemB, fill, stroke)
		d.icon(spec.Icon, itemB.x+10, itemB.y+(itemB.h-16)/2, fg)
		d.text(a.ui(spec.ZH, spec.EN), box{itemB.x + 34, itemB.y, itemB.w - 42, itemB.h}, 12, 700, false, fg, dtLeft)
	}

	if incSlot {
		hy := navDrawerSlotHeaderY(drawer, len(primaries))
		d.text(a.ui("SLOT · 次级功能直达", "SLOT · SECONDARY TOOLS"), box{drawer.x + 10, hy, drawer.w - 20, 16}, 9, 750, true, aqua, dtLeft)
		for i, tool := range slotSecondaryTools {
			tb := navDrawerSlotToolBox(drawer, len(primaries), i)
			active := tool.ID == slotToolConvert && a.converting && !a.settings
			hov := tool.Ready && tb.inside(a.hoverX, a.hoverY)
			fill, stroke, fg := disBg, disStroke, dim
			if tool.Ready {
				fill, stroke, fg = itemBase, itemStroke, ink
				if hov {
					fill, stroke = itemHov, amber
					if d.pressing && !a.prefs.ReduceMotion {
						tb.y += 1
						tb.h -= 1
					}
				}
				if active {
					fill, stroke, fg = goldTile, amber, goldInk
				}
			}
			d.border(tb, fill, stroke)
			if tool.Ready {
				d.fill(box{tb.x, tb.y, 3, tb.h}, tint(amber, aqua, boolF(!active)))
			}
			d.icon(tool.Icon, tb.x+10, tb.y+(tb.h-16)/2, fg)
			d.text(a.ui(tool.ZH, tool.EN), box{tb.x + 32, tb.y, tb.w - 72, tb.h}, 12, 650, false, fg, dtLeft)
			tagCol := dim
			if tool.Ready {
				tagCol = aqua
				if active {
					tagCol = hotAmber
				}
			}
			d.text(a.ui(tool.TagZH, tool.TagEN), box{tb.x + tb.w - 42, tb.y, 34, tb.h}, 9, 750, true, tagCol, dtRight)
		}
	}

	if incReorder {
		divY := drawer.y + drawer.h - 42
		d.segment(drawer.x+8, divY, drawer.x+drawer.w-8, divY, line)
		reB := navDrawerReorderBox(drawer)
		reHov := reB.inside(a.hoverX, a.hoverY)
		if reHov && d.pressing && !a.prefs.ReduceMotion {
			reB.y += 1
			reB.h -= 1
		}
		d.border(reB, tint(drBg, itemHov, boolF(reHov)), tint(quietLine, amber, boolF(reHov)))
		d.text(a.ui("⚙ 调整顶栏排序", "⚙ Reorder tabs"), reB, 11, 650, false, tint(muted, amber, boolF(reHov)), dtCenter)
	}
}

func (a *application) navDrawerClick(x, y int) bool {
	if a.navDrawerMode == navDrawerClosed {
		return false
	}
	now := time.Now()
	hdr := a.headerLayout(now)
	anchor, primaries, incSlot, incReorder := a.navDrawerSpec(hdr)
	drawer := navDrawerBox(anchor, len(primaries), incSlot, incReorder)
	if !drawer.inside(x, y) {
		prevMode := a.navDrawerMode
		a.setNavDrawer(navDrawerClosed, -1, now)
		a.redraw()
		if prevMode == navDrawerExpand && hdr.expand.inside(x, y) {
			return true
		}
		if prevMode == navDrawerSlot && anchor.inside(x, y) {
			return true
		}
		return false
	}
	for i, id := range primaries {
		if navDrawerPrimaryItemBox(drawer, i).inside(x, y) {
			a.triggerClickFlash(navDrawerPrimaryItemBox(drawer, i), now)
			a.setNavDrawer(navDrawerClosed, -1, now)
			a.activateNavModule(id, now)
			return true
		}
	}
	if incSlot {
		for i, tool := range slotSecondaryTools {
			tb := navDrawerSlotToolBox(drawer, len(primaries), i)
			if tb.inside(x, y) {
				if tool.ID == slotToolConvert {
					a.triggerClickFlash(tb, now)
					a.setNavDrawer(navDrawerClosed, -1, now)
					a.beginPanelTransition(box{1, 74, panelWidth - 2, 441}, 1, now)
					a.switchPanel(true)
					playTapeSFX(tapeSFXClick)
				} else {
					a.status = fmt.Sprintf(a.ui("「%s」属于 P4 扩展规划槽位，将于后续版本实装", "«%s» is planned for a future P4 update"), a.ui(tool.ZH, tool.EN))
					playTapeSFX(tapeSFXClick)
					a.redraw()
				}
				return true
			}
		}
	}
	if incReorder && navDrawerReorderBox(drawer).inside(x, y) {
		a.setNavDrawer(navDrawerClosed, -1, now)
		a.beginPanelTransition(box{1, 74, panelWidth - 2, 441}, 1, now)
		a.standby = false
		a.memoMode = false
		a.deckMode = false
		a.converting = false
		a.changeSettings(true)
		a.settingsPage = displayPage
		a.pickerMotion.selectCategory(now, displayPage)
		a.pickerMotion.updateHeader(now, a.activeHeaderTab(), -1, a.prefs.ReduceMotion)
		a.redraw()
		return true
	}
	return true
}

func (a *application) paintClickFlash(now time.Time) {
	if !a.clickFlashActive(now) {
		return
	}
	t := uiProgress(now, a.clickFlashAt, 0, clickFlashDuration)
	alpha := (1.0 - t) * 0.82
	if alpha <= 0.02 {
		return
	}
	b := a.clickFlashBox
	d := a.draw
	d.flushAA()
	col := tint(amber, hotAmber, 1.0-t)
	d.aaSegment(float64(b.x), float64(b.y), float64(b.x+b.w), float64(b.y), 1.6, col, alpha)
	d.aaSegment(float64(b.x), float64(b.y+b.h), float64(b.x+b.w), float64(b.y+b.h), 1.6, col, alpha)
	d.aaSegment(float64(b.x), float64(b.y), float64(b.x), float64(b.y+b.h), 1.6, col, alpha)
	d.aaSegment(float64(b.x+b.w), float64(b.y), float64(b.x+b.w), float64(b.y+b.h), 1.6, col, alpha)
}
