package main

import (
	"encoding/binary"
	"math"
)

// Package-level immutable PCM WAV buffers so PlaySoundW(SND_ASYNC|SND_MEMORY)
// can safely read them from the OS audio thread without GC relocation.
var (
	alertWavUrgent = buildDaDaWav([]float64{980, 980, 1020, 1020, 1180}, 0.78, 92, 58)
	alertWavGentle = buildDaDaWav([]float64{780, 860, 940}, 0.56, 112, 62)
)

// buildDaDaWav synthesizes a crisp percussive "哒哒哒哒哒" 5-beat (or 3-beat)
// tactile woodblock/terminal cue as a 22.05 kHz 16-bit mono RIFF WAVE slice.
func buildDaDaWav(freqs []float64, gain float64, stepMs, durMs int) []byte {
	const sampleRate = 22050
	if len(freqs) == 0 {
		return nil
	}
	stepSamples := sampleRate * stepMs / 1000
	durSamples := sampleRate * durMs / 1000
	tailSamples := sampleRate * 80 / 1000
	totalSamples := (len(freqs)-1)*stepSamples + durSamples + tailSamples

	dataSize := totalSamples * 2
	wav := make([]byte, 44+dataSize)
	copy(wav[0:4], "RIFF")
	binary.LittleEndian.PutUint32(wav[4:8], uint32(36+dataSize))
	copy(wav[8:12], "WAVE")
	copy(wav[12:16], "fmt ")
	binary.LittleEndian.PutUint32(wav[16:20], 16)
	binary.LittleEndian.PutUint16(wav[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(wav[22:24], 1) // Mono
	binary.LittleEndian.PutUint32(wav[24:28], sampleRate)
	binary.LittleEndian.PutUint32(wav[28:32], sampleRate*2)
	binary.LittleEndian.PutUint16(wav[32:34], 2)
	binary.LittleEndian.PutUint16(wav[34:36], 16)
	copy(wav[36:40], "data")
	binary.LittleEndian.PutUint32(wav[40:44], uint32(dataSize))

	// Deterministic pseudo-random seed for crisp percussive "d-" onset transient
	var rng uint32 = 0x9E3779B9
	for idx, freq := range freqs {
		start := idx * stepSamples
		accent := 1.0
		if idx == 0 || idx == len(freqs)-1 {
			accent = 1.08
		}
		for i := 0; i < durSamples; i++ {
			pos := start + i
			if pos >= totalSamples {
				break
			}
			t := float64(i) / sampleRate
			// Sharp 2ms attack + crisp 21ms exponential decay = snappy "哒"
			env := math.Exp(-t / 0.021)
			if t < 0.0022 {
				env *= t / 0.0022
			}
			// Slight downward pitch chirp at onset for woodblock articulation
			fInst := freq * (1.0 + 0.14*math.Exp(-t/0.006))
			w := 2.0 * math.Pi * fInst * t
			body := math.Sin(w) + 0.34*math.Sin(2.0*w) + 0.12*math.Sin(3.0*w)
			// Crisp short click transient (first 3.5ms)
			click := 0.0
			if t < 0.0035 {
				rng = rng*1664525 + 1013904223
				n := (float64(rng&0xFFFF)/32768.0 - 1.0)
				click = n * 0.42 * (1.0 - t/0.0035)
			}
			sample := (body*0.72 + click) * env * gain * accent
			off := 44 + pos*2
			prev := float64(int16(binary.LittleEndian.Uint16(wav[off:off+2]))) / 32767.0
			sum := prev + sample
			if sum > 0.96 {
				sum = 0.96
			} else if sum < -0.96 {
				sum = -0.96
			}
			binary.LittleEndian.PutUint16(wav[off:off+2], uint16(int16(sum*32767.0)))
		}
	}
	return wav
}

type color uintptr

func rgb(r, g, b uint8) color { return color(uint32(r) | uint32(g)<<8 | uint32(b)<<16) }

// toGrayscale converts an RGB color to neutral monochrome luminance (BT.709).
func toGrayscale(c color) color {
	r := float64(c & 255)
	g := float64((c >> 8) & 255)
	b := float64((c >> 16) & 255)
	l := uint8(math.Round(0.2126*r + 0.7152*g + 0.0722*b))
	return rgb(l, l, l)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}
