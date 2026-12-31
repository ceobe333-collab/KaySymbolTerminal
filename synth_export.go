package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
)

type synthRecEvent struct {
	OffsetMs int    `json:"offset_ms"`
	Voice    int    `json:"voice"`
	Semi     int    `json:"semi"`
	Label    string `json:"label,omitempty"`
}

type sideBLoop struct {
	ID      string                               `json:"id"`
	Title   string                               `json:"title"`
	ThemeID string                               `json:"theme_id,omitempty"`
	DurSec  int                                  `json:"dur_sec"`
	BPM     int                                  `json:"bpm"`
	Pattern int                                  `json:"pattern"`
	Knobs   [synthKnobCount]float64              `json:"knobs,omitempty"`
	Grid    [synthSeqTracks][synthSeqSteps]uint8 `json:"grid,omitempty"`
	HasGrid bool                                 `json:"has_grid,omitempty"`
	Events  []synthRecEvent                      `json:"events,omitempty"`
}

func synthRecordingsPath() string {
	if cfg, err := os.UserConfigDir(); err == nil {
		return filepath.Join(cfg, previewDir, "synth_recordings.json")
	}
	return ""
}

func loadSynthRecordings() []sideBLoop {
	path := synthRecordingsPath()
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var list []sideBLoop
	if json.Unmarshal(data, &list) != nil {
		return nil
	}
	out := make([]sideBLoop, 0, len(list))
	for _, it := range list {
		if it.ID == "" || it.Title == "" {
			continue
		}
		if it.ThemeID != themeRhineLab {
			it.ThemeID = themeEndfield
		}
		if it.BPM < 60 || it.BPM > 180 {
			it.BPM = 120
		}
		if it.DurSec < 2 {
			it.DurSec = 8
		}
		out = append(out, it)
	}
	return out
}

func saveSynthRecordings(list []sideBLoop) {
	path := synthRecordingsPath()
	saveDocument(path, list)
}

// mixSynthVoiceStereo renders one musical note/hit into stereo float64 buffers at sample offset startIdx.
func mixSynthVoiceStereo(left, right []float64, sr, startIdx int, themeID string, voice, semi int, knobs [synthKnobCount]float64, vel float64) {
	if startIdx >= len(left) || vel <= 0.005 {
		return
	}
	isRhine := themeID == themeRhineLab
	k0, k1, filt, space := clamp01(knobs[0]), clamp01(knobs[1]), clamp01(knobs[2]), clamp01(knobs[3])
	durMs := 320
	if voice == synthVoicePad {
		durMs = 780
	} else if voice == synthVoiceBass {
		durMs = 360
	} else if voice == synthVoiceDrum {
		durMs = 230
	} else if isRhine {
		durMs = 440
	}
	total := sr * durMs / 1000
	if startIdx+total > len(left) {
		total = len(left) - startIdx
	}
	if total <= 0 {
		return
	}

	freq := synthFreqForSemi(semi)
	if voice == synthVoiceBass {
		freq *= 0.5
	}
	var rng uint32 = 0x7E31A9B5 ^ uint32(semi*7919+voice*131+startIdx)
	if isRhine {
		rng ^= 0x3C91F02A
	}
	nextNoise := func() float64 {
		rng = rng*1664525 + 1013904223
		return float64(rng&0xFFFF)/32768.0 - 1.0
	}

	alpha := 0.06 + 0.58*filt
	if isRhine {
		alpha = 0.05 + 0.44*filt
	}
	// Scale filter coefficient cleanly for sample rate (calibrated at 22050Hz)
	alpha = clamp01(alpha * (22050.0 / float64(sr)))

	// Subtle stereo panning per voice for wide studio mix
	pan := 0.0
	if voice == synthVoiceLead {
		pan = -0.18
	} else if voice == synthVoicePad {
		pan = 0.22
	} else if voice == synthVoiceDrum && (semi%synthDrumPads) >= 2 {
		if (semi % 2) == 0 {
			pan = -0.24
		} else {
			pan = 0.24
		}
	}
	gainL := vel * (0.5 - 0.35*pan)
	gainR := vel * (0.5 + 0.35*pan)

	lpL, lpR := 0.0, 0.0
	phase, phaseCh := 0.0, 0.0
	fs := float64(sr)

	for i := 0; i < total; i++ {
		t := float64(i) / fs
		var sL, sR float64
		if isRhine {
			wow := 1.0 + (0.008*k1)*math.Sin(2*math.Pi*4.6*t) + (0.003*k1)*math.Sin(2*math.Pi*11.3*t)
			instF := freq * wow
			phase += 2 * math.Pi * instF / fs
			phaseCh += 2 * math.Pi * (instF * (1.0 + 0.0055*k0)) / fs
			switch voice {
			case synthVoiceDrum:
				pad := semi % synthDrumPads
				var s float64
				switch pad {
				case 0, 1:
					f0, fEnd := 124.0, 48.0
					if pad == 1 {
						f0, fEnd = 82.0, 38.0
					}
					f := fEnd + (f0-fEnd)*math.Exp(-t/0.028)
					s = math.Sin(2*math.Pi*f*t) * math.Exp(-t/(0.085+0.07*space))
				case 2:
					s = (0.62*math.Sin(2*math.Pi*520*t) + 0.38*math.Sin(2*math.Pi*1240*t) + 0.18*nextNoise()) * math.Exp(-t/0.024)
				case 3:
					s = (0.46*math.Sin(2*math.Pi*195*t)*math.Exp(-t/0.032) + 0.54*nextNoise()) * math.Exp(-t/(0.062+0.05*space))
				case 4, 5:
					dec := 0.026
					if pad == 5 {
						dec = 0.078
					}
					s = nextNoise() * min(1.0, t/0.006) * math.Exp(-t/dec) * 0.58
				case 6:
					s = (0.65*math.Sin(2*math.Pi*1046.5*t) + 0.35*math.Sin(2*math.Pi*2093.0*t)*math.Exp(-t/0.045)) * math.Exp(-t/(0.11+0.09*space))
				default:
					s = (0.45*nextNoise() + 0.28*math.Sin(2*math.Pi*330*t)) * min(1.0, t/0.025) * math.Exp(-t/0.11)
				}
				sL, sR = s, s
			case synthVoiceBass:
				env := min(1.0, t/0.008) * math.Exp(-t/(0.15+0.12*space))
				tri := (2.0 / math.Pi) * math.Asin(math.Sin(phase))
				s := (0.55*tri + 0.30*math.Sin(phase) + 0.15*math.Sin(phaseCh)*k0) * env
				sL, sR = s, s
			case synthVoicePad:
				att := min(1.0, t/0.095)
				rel := math.Exp(-max(0, t-0.22) / (0.22 + 0.20*space))
				sL = (0.42*math.Sin(phase) + 0.34*math.Sin(phaseCh) + 0.24*math.Sin(phase*2.0)*0.65) * att * rel
				sR = (0.42*math.Sin(phaseCh) + 0.34*math.Sin(phase) + 0.24*math.Sin(phase*2.0+0.6*k0)*0.65) * att * rel
			default:
				env := min(1.0, t/0.005) * math.Exp(-t/(0.16+0.16*space))
				tineEnv := math.Exp(-t / 0.032)
				tine := math.Sin(phase*4.0) * tineEnv * (0.28 + 0.36*filt)
				body := math.Sin(phase + 0.45*tineEnv*math.Sin(phase*2.0))
				ch := math.Sin(phaseCh) * (0.32 + 0.48*k0)
				sL = (0.65*body + 0.35*ch + 0.24*tine) * env
				sR = (0.58*body + 0.42*ch + 0.24*tine) * env
			}
			lpL += alpha * (sL - lpL)
			lpR += alpha * (sR - lpR)
			left[startIdx+i] += math.Tanh(lpL*(1.05+0.8*k0)) * gainL
			right[startIdx+i] += math.Tanh(lpR*(1.05+0.8*k0)) * gainR
			continue
		}

		// Endfield Industrial Engine
		var s float64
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
				s = math.Sin(2*math.Pi*f*t) * math.Exp(-t/(0.075+0.08*space))
				if t < 0.008 {
					s += 0.35 * nextNoise() * math.Exp(-t/0.003)
				}
			case 2, 3:
				fm := math.Sin(2*math.Pi*(420+260*k0)*t + (2.4+3.0*k0)*math.Sin(2*math.Pi*1180*t))
				s = (0.55*fm + 0.45*nextNoise()) * math.Exp(-t/(0.048+0.06*space))
			case 4, 5:
				dec := 0.022
				if pad == 5 {
					dec = 0.095
				}
				s = nextNoise() * math.Exp(-t/dec) * 0.72
			default:
				f := 960.0 + float64(pad-6)*420.0
				s = (0.65*math.Sin(2*math.Pi*f*t) + 0.35*math.Sin(2*math.Pi*f*1.5*t)) * math.Exp(-t/(0.055+0.07*space))
			}
		case synthVoiceBass:
			env := min(1.0, t/0.006) * math.Exp(-t/(0.12+0.12*space))
			sub := math.Sin(2 * math.Pi * freq * t)
			sq := 1.0
			if sub < 0 {
				sq = -1.0
			}
			s = (0.65*sub + 0.35*sq*(0.3+0.7*k0)) * env
		case synthVoicePad:
			att := min(1.0, t/0.085)
			rel := math.Exp(-max(0, t-0.20) / (0.20 + 0.18*space))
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
		lpL += alpha * (s - lpL)
		out := lpL
		if k1 > 0.02 {
			out = math.Tanh(out * (1.0 + k1*3.0))
		}
		left[startIdx+i] += out * gainL
		right[startIdx+i] += out * gainR
	}
}

// renderSideBLoopStereo synthesizes a complete stereo float64 mix of a saved SIDE B loop
// (combining both its 4-track 16-step beat grid and any recorded live keyboard/pad events).
func renderSideBLoopStereo(loop sideBLoop, sr int) (left, right []float64) {
	bpm := clamp(loop.BPM, 60, 180)
	stepSec := 60.0 / float64(bpm) / 4.0
	barSec := stepSec * 16.0
	bars := 2
	durSec := float64(bars) * barSec
	for _, ev := range loop.Events {
		evEnd := float64(ev.OffsetMs)/1000.0 + 0.85
		if evEnd > durSec {
			durSec = evEnd
		}
	}
	if durSec < 3.5 {
		durSec = 4.0
	}
	if durSec > 32.0 {
		durSec = 32.0
	}

	totalSamples := int(math.Ceil((durSec + 0.45) * float64(sr)))
	left = make([]float64, totalSamples)
	right = make([]float64, totalSamples)

	themeID := loop.ThemeID
	if themeID != themeRhineLab {
		themeID = themeEndfield
	}
	knobs := loop.Knobs
	if knobs[0] == 0 && knobs[1] == 0 && knobs[2] == 0 && knobs[3] == 0 {
		if themeID == themeRhineLab {
			for i := range knobs {
				knobs[i] = rhineKnobSpecs[i].Default
			}
		} else {
			for i := range knobs {
				knobs[i] = endfieldKnobSpecs[i].Default
			}
		}
	}

	// Render 16-step beat grid across full duration if present
	if loop.HasGrid {
		var leadNotes, bassNotes, padNotes [4]int
		if themeID == themeRhineLab {
			leadNotes = [4]int{17, 19, 21, 24} // F4 G4 A4 C5
			bassNotes = [4]int{5, 7, 9, 12}    // F3 G3 A3 C4
			padNotes = [4]int{5, 9, 12, 16}    // Fmaj7 chord
		} else {
			leadNotes = [4]int{14, 17, 19, 21} // D4 F4 G4 A4
			bassNotes = [4]int{2, 5, 7, 9}     // D3 F3 G3 A3
			padNotes = [4]int{2, 5, 9, 12}     // Dm7 chord
		}
		totalSteps := int(math.Floor(durSec / stepSec))
		for sIdx := 0; sIdx < totalSteps; sIdx++ {
			st := sIdx % synthSeqSteps
			pos := int(math.Round(float64(sIdx) * stepSec * float64(sr)))
			for tr := 0; tr < synthSeqTracks; tr++ {
				val := loop.Grid[tr][st]
				if val == 0 {
					continue
				}
				vel := 0.52
				if val == 2 {
					vel = 0.78
				}
				switch tr {
				case 0:
					mixSynthVoiceStereo(left, right, sr, pos, themeID, synthVoiceLead, leadNotes[(st/4+sIdx/16)%4], knobs, vel*0.72)
				case 1:
					mixSynthVoiceStereo(left, right, sr, pos, themeID, synthVoiceBass, bassNotes[(st/4)%4], knobs, vel*0.85)
				case 2:
					mixSynthVoiceStereo(left, right, sr, pos, themeID, synthVoicePad, padNotes[(st/8)%4], knobs, vel*0.58)
				case 3:
					pad := 0
					if val == 1 {
						if st%4 == 2 {
							pad = 4 // Hi-hat
						} else {
							pad = 2 // Clap / Rim
						}
					}
					mixSynthVoiceStereo(left, right, sr, pos, themeID, synthVoiceDrum, pad, knobs, vel*0.88)
				}
			}
		}
	}

	// Overlay recorded live synthesizer performance events
	for _, ev := range loop.Events {
		pos := int(math.Round(float64(max(0, ev.OffsetMs)) * float64(sr) / 1000.0))
		mixSynthVoiceStereo(left, right, sr, pos, themeID, ev.Voice, ev.Semi, knobs, 0.85)
	}

	// Subtle stereo ping-pong delay tail controlled by SPACE knob + safe peak normalization
	space := clamp01(knobs[3])
	if space > 0.08 {
		delayL := int(math.Round(stepSec * 3.0 * float64(sr)))
		delayR := int(math.Round(stepSec * 4.0 * float64(sr)))
		wet := 0.28 * space
		for i := 0; i < totalSamples; i++ {
			if i >= delayL {
				left[i] += right[i-delayL] * wet
			}
			if i >= delayR {
				right[i] += left[i-delayR] * wet
			}
		}
	}

	peak := 0.0
	for i := 0; i < totalSamples; i++ {
		if a := math.Abs(left[i]); a > peak {
			peak = a
		}
		if a := math.Abs(right[i]); a > peak {
			peak = a
		}
	}
	if peak > 1e-6 {
		norm := 0.88 / peak
		if norm > 1.8 {
			norm = 1.8
		}
		for i := 0; i < totalSamples; i++ {
			left[i] = math.Tanh(left[i] * norm)
			right[i] = math.Tanh(right[i] * norm)
		}
	}
	return left, right
}

// encodeStereoWAV writes a standard 16-bit PCM stereo RIFF WAVE file.
func encodeStereoWAV(left, right []float64, sr int) []byte {
	n := min(len(left), len(right))
	dataSize := n * 4
	wav := make([]byte, 44+dataSize)
	copy(wav[0:4], "RIFF")
	binary.LittleEndian.PutUint32(wav[4:8], uint32(36+dataSize))
	copy(wav[8:12], "WAVE")
	copy(wav[12:16], "fmt ")
	binary.LittleEndian.PutUint32(wav[16:20], 16)
	binary.LittleEndian.PutUint16(wav[20:22], 1)
	binary.LittleEndian.PutUint16(wav[22:24], 2)
	binary.LittleEndian.PutUint32(wav[24:28], uint32(sr))
	binary.LittleEndian.PutUint32(wav[28:32], uint32(sr*4))
	binary.LittleEndian.PutUint16(wav[32:34], 4)
	binary.LittleEndian.PutUint16(wav[34:36], 16)
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[40:44], uint32(dataSize))
	for i := 0; i < n; i++ {
		l := clamp01((left[i]+1.0)*0.5)*2.0 - 1.0
		r := clamp01((right[i]+1.0)*0.5)*2.0 - 1.0
		binary.LittleEndian.PutUint16(wav[44+i*4:46+i*4], uint16(int16(l*32767.0)))
		binary.LittleEndian.PutUint16(wav[46+i*4:48+i*4], uint16(int16(r*32767.0)))
	}
	return wav
}
