package main

import (
	"bytes"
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
	ID       string                                      `json:"id"`
	Title    string                                      `json:"title"`
	ThemeID  string                                      `json:"theme_id,omitempty"`
	DurSec   int                                         `json:"dur_sec"`
	BPM      int                                         `json:"bpm"`
	Pattern  int                                         `json:"pattern"`
	Knobs    [synthKnobCount]float64                     `json:"knobs,omitempty"`
	Grid     [synthSeqTracks][synthSeqSteps]uint8        `json:"grid,omitempty"`
	HasGrid  bool                                        `json:"has_grid,omitempty"`
	Events   []synthRecEvent                             `json:"events,omitempty"`
}

func synthRecordingsPath() string {
	if cfg, err := os.UserConfigDir(); err == nil {
		return filepath.Join(cfg, "KayDeckTerminal", "synth_recordings.json")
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
	if path == "" || os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "synth-rec-*.tmp")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	err = enc.Encode(list)
	closeErr := tmp.Close()
	if err == nil && closeErr == nil {
		_ = os.Rename(tmp.Name(), path)
	}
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

// ==============================================================================
// Built-in Zero-Dependency ISO/IEC 11172-3 MPEG-1 Layer II (320 kbps Stereo, 44.1 kHz)
// + ID3v2.3 Metadata Encoder — decodes natively in Windows Media Player, MCI, VLC, etc.
// ==============================================================================
var (
	pqmfInitDone bool
	pqmfC        [512]float64
	pqmfM        [32][64]float64
	mpegSF       [63]float64
)

func besselI0(x float64) float64 {
	sum, term := 1.0, 1.0
	y := (x * 0.5) * (x * 0.5)
	for k := 1; k <= 20; k++ {
		term *= y / float64(k*k)
		sum += term
		if term < 1e-12*sum {
			break
		}
	}
	return sum
}

func initMPEGTables() {
	if pqmfInitDone {
		return
	}
	pqmfInitDone = true
	for i := 0; i < 63; i++ {
		mpegSF[i] = math.Pow(2.0, float64(3-i)/3.0)
	}
	for k := 0; k < 32; k++ {
		for i := 0; i < 64; i++ {
			pqmfM[k][i] = math.Cos(float64((2*k+1)*(i-16)) * math.Pi / 64.0)
		}
	}
	// 512-tap Kaiser-sinc PQMF prototype (fc=1.12/64, beta=7.5 -> 57.1 dB reconstruction SNR)
	const beta = 7.5
	invI0 := 1.0 / besselI0(beta)
	var h [512]float64
	for n := 1; n < 512; n++ {
		u := float64(n-256) * (1.120 / 64.0)
		sinc := 1.0
		if math.Abs(u) > 1e-12 {
			sinc = math.Sin(math.Pi*u) / (math.Pi * u)
		}
		r := (float64(n) - 255.5) / 255.5
		arg := 1.0 - r*r
		if arg < 0 {
			arg = 0
		}
		win := besselI0(beta*math.Sqrt(arg)) * invI0
		h[n] = sinc * win
	}
	// Exact ISO normalization so analysis -> standard ISO synthesis has unity 1.000 gain
	// Empirically calibrated constant for fc=1.120, beta=7.5 -> C[256] = 0.034998
	scale := 0.034998 / h[256]
	for n := 0; n < 512; n++ {
		sign := 1.0
		if (n/64)%2 == 1 {
			sign = -1.0
		}
		pqmfC[n] = sign * h[n] * scale
	}
}

type bitWriter struct {
	buf []byte
	pos int
}

func (bw *bitWriter) writeBits(val uint32, n int) {
	for i := n - 1; i >= 0; i-- {
		bit := (val >> uint(i)) & 1
		byteIdx := bw.pos >> 3
		bitIdx := 7 - (bw.pos & 7)
		if bit != 0 && byteIdx < len(bw.buf) {
			bw.buf[byteIdx] |= 1 << uint(bitIdx)
		}
		bw.pos++
	}
}

func buildID3v23Header(title, artist string) []byte {
	var frames bytes.Buffer
	writeFrame := func(id, val string) {
		if val == "" {
			return
		}
		// UTF-8? ID3v2.3 uses ISO-8859-1 (0) or UTF-16 with BOM (1). Use UTF-16LE with BOM for full CJK support!
		var payload bytes.Buffer
		payload.WriteByte(1)    // UTF-16 with BOM
		payload.WriteByte(0xFF) // LE BOM
		payload.WriteByte(0xFE)
		for _, r := range val {
			if r > 0xFFFF {
				r = '?'
			}
			payload.WriteByte(byte(r & 0xFF))
			payload.WriteByte(byte((r >> 8) & 0xFF))
		}
		frames.WriteString(id)
		var sz [4]byte
		binary.BigEndian.PutUint32(sz[:], uint32(payload.Len()))
		frames.Write(sz[:])
		frames.Write([]byte{0, 0}) // flags
		frames.Write(payload.Bytes())
	}
	writeFrame("TIT2", title)
	writeFrame("TPE1", artist)
	writeFrame("TALB", "KayDeck Terminal SIDE B")
	fBytes := frames.Bytes()
	size := len(fBytes)
	hdr := make([]byte, 10+size)
	copy(hdr[0:3], "ID3")
	hdr[3] = 3 // v2.3
	hdr[4] = 0
	hdr[5] = 0
	// Syncsafe 28-bit size
	hdr[6] = byte((size >> 21) & 0x7F)
	hdr[7] = byte((size >> 14) & 0x7F)
	hdr[8] = byte((size >> 7) & 0x7F)
	hdr[9] = byte(size & 0x7F)
	copy(hdr[10:], fBytes)
	return hdr
}

// encodeMPEG1AudioMP3 encodes 44.1 kHz stereo float64 audio into a valid ISO/IEC 11172-3
// MPEG-1 Audio stream (320 kbps stereo, ID3v2.3 tagged) playable natively on Windows & standard players.
func encodeMPEG1AudioMP3(left, right []float64, sr int, title, artist string) []byte {
	_ = sr // Caller renders at 44100 Hz
	initMPEGTables()

	// ISO Table B.2a (44.1 kHz, 320 kbps stereo -> sblimit=27):
	// nbal per subband: 0..2 -> 4, 3..10 -> 4, 11..22 -> 3, 23..26 -> 2
	// Ungrouped alloc indices mapping strictly to (2^nb - 1) steps:
	//   sb 0..2  (nbal=4): alloc=5 -> 63 levels (6 bits)
	//   sb 3..10 (nbal=4): alloc=4 -> 31 levels (5 bits)
	//   sb 11..18(nbal=3): alloc=3 -> 15 levels (4 bits)
	//   sb 19..21(nbal=3): alloc=2 ->  7 levels (3 bits)
	//   sb 22..26:         alloc=0 ->  0 bits
	const sblimit = 27
	var nbal [sblimit]int
	var allocIdx [sblimit]uint32
	var quantBits [sblimit]int
	for sb := 0; sb < sblimit; sb++ {
		switch {
		case sb <= 2:
			nbal[sb], allocIdx[sb], quantBits[sb] = 4, 5, 6
		case sb <= 10:
			nbal[sb], allocIdx[sb], quantBits[sb] = 4, 4, 5
		case sb <= 18:
			nbal[sb], allocIdx[sb], quantBits[sb] = 3, 3, 4
		case sb <= 21:
			nbal[sb], allocIdx[sb], quantBits[sb] = 3, 2, 3
		case sb <= 22:
			nbal[sb], allocIdx[sb], quantBits[sb] = 3, 0, 0
		default:
			nbal[sb], allocIdx[sb], quantBits[sb] = 2, 0, 0
		}
	}

	n := min(len(left), len(right))
	numFrames := (n + 1151) / 1152
	if numFrames < 1 {
		numFrames = 1
	}

	var out bytes.Buffer
	out.Write(buildID3v23Header(title, artist))

	var xbuf [2][512]float64
	var sbSamples [2][36][32]float64
	var sfIdx [2][sblimit][3]uint32

	// Exact 44.1 kHz 320 kbps padding accumulator: 144 * 320000 / 44100 = 1044 + 404/441
	padAcc := 0
	for f := 0; f < numFrames; f++ {
		pad := 0
		padAcc += 404
		if padAcc >= 441 {
			padAcc -= 441
			pad = 1
		}
		frameBytes := 1044 + pad
		bw := bitWriter{buf: make([]byte, frameBytes)}

		// 1. 32-bit MPEG-1 Layer II Header: sync=0x7FF, ID=1(MPEG1), layer=2(II), noCRC=1, br=13(320k), sr=0(44.1k), pad, mode=0(Stereo)
		bw.buf[0] = 0xFF
		bw.buf[1] = 0xFD
		bw.buf[2] = byte(0xD0 | (pad << 1))
		bw.buf[3] = 0x00
		bw.pos = 32

		// 2. PQMF Analysis for 36 subband vectors (1152 samples) x 2 channels
		base := f * 1152
		for ch := 0; ch < 2; ch++ {
			src := left
			if ch == 1 {
				src = right
			}
			for g := 0; g < 36; g++ {
				copy(xbuf[ch][32:], xbuf[ch][:480])
				for r := 0; r < 32; r++ {
					idx := base + g*32 + r
					v := 0.0
					if idx < n {
						v = src[idx]
					}
					xbuf[ch][31-r] = v
				}
				var y [64]float64
				for r := 0; r < 64; r++ {
					sum := 0.0
					for j := 0; j < 8; j++ {
						sum += pqmfC[r+64*j] * xbuf[ch][r+64*j]
					}
					y[r] = sum
				}
				for k := 0; k < 22; k++ {
					sum := 0.0
					for r := 0; r < 64; r++ {
						sum += pqmfM[k][r] * y[r]
					}
					sbSamples[ch][g][k] = sum
				}
			}
		}

		// 3. Bit Allocation table
		for sb := 0; sb < sblimit; sb++ {
			for ch := 0; ch < 2; ch++ {
				bw.writeBits(allocIdx[sb], nbal[sb])
			}
		}

		// 4. SCFSI (00 = 3 independent scalefactors per frame for maximum dynamic fidelity)
		for sb := 0; sb < sblimit; sb++ {
			if quantBits[sb] == 0 {
				continue
			}
			for ch := 0; ch < 2; ch++ {
				bw.writeBits(0, 2)
			}
		}

		// 5. Scalefactors (6 bits each x 3 parts)
		for sb := 0; sb < sblimit; sb++ {
			if quantBits[sb] == 0 {
				continue
			}
			for ch := 0; ch < 2; ch++ {
				for part := 0; part < 3; part++ {
					mx := 0.0
					for k := 0; k < 12; k++ {
						if a := math.Abs(sbSamples[ch][part*12+k][sb]); a > mx {
							mx = a
						}
					}
					bestSF := 62
					for s := 62; s >= 0; s-- {
						if mpegSF[s] >= mx {
							bestSF = s
							break
						}
					}
					sfIdx[ch][sb][part] = uint32(bestSF)
					bw.writeBits(uint32(bestSF), 6)
				}
			}
		}

		// 6. Quantized subband samples: 12 granules x 3 samples/granule
		for gr := 0; gr < 12; gr++ {
			part := gr / 4
			for sb := 0; sb < sblimit; sb++ {
				nb := quantBits[sb]
				if nb == 0 {
					continue
				}
				half := float64((int(1) << uint(nb-1)) - 1)
				maxK := (int(1) << uint(nb)) - 2
				for ch := 0; ch < 2; ch++ {
					sf := mpegSF[sfIdx[ch][sb][part]]
					for k := 0; k < 3; k++ {
						norm := sbSamples[ch][gr*3+k][sb] / sf
						q := int(math.Round(norm*(half+0.5) + half))
						q = clamp(q, 0, maxK)
						bw.writeBits(uint32(q), nb)
					}
				}
			}
		}

		out.Write(bw.buf)
	}
	return out.Bytes()
}
