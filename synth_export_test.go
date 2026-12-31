package main

import (
	"bytes"
	"runtime"
	"testing"
	"time"
)

func TestSynthSamplerRecordLoopSaveDeleteAndPersistence(t *testing.T) {
	tmp := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", tmp)
	} else {
		t.Setenv("XDG_CONFIG_HOME", tmp)
	}

	now := time.Date(2026, 12, 29, 18, 0, 0, 0, time.Local)
	sy := newSynthState()
	sy.applyThemeProfile(themeRhineLab)

	// Start recording and capture 3 live notes
	if !sy.toggleRec(now) || !sy.recActive {
		t.Fatal("expected toggleRec to start recording")
	}
	sy.recordNoteEvent(synthVoiceLead, 5, "F3", now.Add(100*time.Millisecond))
	sy.recordNoteEvent(synthVoiceLead, 9, "A3", now.Add(600*time.Millisecond))
	sy.recordNoteEvent(synthVoiceLead, 12, "C4", now.Add(1100*time.Millisecond))
	if len(sy.recEvents) != 3 {
		t.Fatalf("expected 3 recorded events, got %d", len(sy.recEvents))
	}
	if sy.toggleRec(now.Add(2400*time.Millisecond)) || sy.recActive {
		t.Fatal("expected second toggleRec to stop recording")
	}

	// Loop playback should trigger recorded events in order
	if !sy.toggleRecLoop(now.Add(2500*time.Millisecond)) || !sy.recLooping {
		t.Fatal("expected toggleRecLoop to start loop playback")
	}
	tLoop := now.Add(2500 * time.Millisecond)
	fired1 := sy.stepRecLoop(tLoop.Add(150 * time.Millisecond))
	if len(fired1) != 1 || fired1[0].Label != "F3" {
		t.Fatalf("expected F3 fired at +150ms, got %+v", fired1)
	}
	fired2 := sy.stepRecLoop(tLoop.Add(650 * time.Millisecond))
	if len(fired2) != 1 || fired2[0].Label != "A3" {
		t.Fatalf("expected A3 fired at +650ms, got %+v", fired2)
	}

	// Save to SIDE B & verify persistence across reload
	saved := sy.addSideBRecording()
	if saved.ThemeID != themeRhineLab || len(saved.Events) != 3 {
		t.Fatalf("unexpected saved recording: %+v", saved)
	}
	reloaded := loadSynthRecordings()
	if len(reloaded) != len(sy.sideBTracks) || reloaded[0].ID != saved.ID || len(reloaded[0].Events) != 3 {
		t.Fatalf("saved recording did not survive reload: %+v", reloaded)
	}

	// Delete saved recording & verify persisted deletion
	before := len(sy.sideBTracks)
	if !sy.deleteSideBRecording(0) || len(sy.sideBTracks) != before-1 {
		t.Fatalf("expected deleteSideBRecording(0) to remove entry, got len=%d", len(sy.sideBTracks))
	}
	afterReload := loadSynthRecordings()
	if len(afterReload) != len(sy.sideBTracks) {
		t.Fatalf("deleted recording count mismatch after reload: %d vs %d", len(afterReload), len(sy.sideBTracks))
	}
}

func TestOfflineSynthRenderWAVAndBuiltInMPEG1MP3(t *testing.T) {
	sy := newSynthState()
	sy.applyThemeProfile(themeRhineLab)
	loop := sideBLoop{
		ID:      "test_mp3",
		Title:   "Rhine Lab Test Take",
		ThemeID: themeRhineLab,
		DurSec:  4,
		BPM:     120,
		Pattern: 0,
		Knobs:   sy.knobs,
		Grid:    sy.patterns[0],
		HasGrid: true,
		Events: []synthRecEvent{
			{OffsetMs: 0, Voice: synthVoiceLead, Semi: 5, Label: "F3"},
			{OffsetMs: 500, Voice: synthVoiceLead, Semi: 12, Label: "C4"},
		},
	}

	left, right := renderSideBLoopStereo(loop, 44100)
	if len(left) < 44100*3 || len(left) != len(right) {
		t.Fatalf("unexpected rendered PCM lengths: L=%d R=%d", len(left), len(right))
	}
	nonZero := false
	for _, v := range left {
		if v > 0.01 || v < -0.01 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Fatal("rendered stereo PCM is completely silent")
	}

	wav := encodeStereoWAV(left[:44100], right[:44100], 44100)
	if len(wav) != 44+44100*4 || !bytes.HasPrefix(wav, []byte("RIFF")) || string(wav[8:12]) != "WAVE" {
		t.Fatalf("invalid WAV output header/len: len=%d", len(wav))
	}

	mp3 := encodeMPEG1AudioMP3(left[:44100], right[:44100], 44100, loop.Title, "KayDeck Terminal")
	if !bytes.HasPrefix(mp3, []byte("ID3")) {
		t.Fatal("expected ID3v2.3 header prefix on exported MP3")
	}
	// Parse syncsafe ID3 size and verify MPEG-1 Layer II frame sync 0xFF 0xFD right after ID3 header!
	id3Size := int(mp3[6])<<21 | int(mp3[7])<<14 | int(mp3[8])<<7 | int(mp3[9])
	frameOff := 10 + id3Size
	if frameOff+4 >= len(mp3) || mp3[frameOff] != 0xFF || mp3[frameOff+1] != 0xFD {
		t.Fatalf("missing valid MPEG-1 frame sync at offset %d: got %X %X", frameOff, mp3[frameOff], mp3[frameOff+1])
	}
	if len(mp3) < 35000 {
		t.Fatalf("expected ~40KB MPEG-1 320kbps payload for 1s audio, got %d bytes", len(mp3))
	}
}
