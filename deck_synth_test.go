package main

import (
	"testing"
	"time"
)

func TestHeaderDynamic3Plus1ZeroOverlap(t *testing.T) {
	widths := [3]int{108, 104, 100} // Worst-case 3 widest pinned tabs
	combos := [][5]float64{
		{1, 0, 0, 0, 0},
		{0, 1, 0, 0, 0},
		{0, 0, 1, 0, 0},
		{0, 0, 0, 1, 0}, // Overflow module active inside Expand pill
		{0, 0, 0, 0, 1}, // Settings active
		{0, 1, 1, 0, 0}, // Active + hover neighbor
		{0, 1, 0, 1, 0}, // Overflow active + hover pinned
		{0, 1, 0, 0, 1}, // Active + hover settings
		{0, 0, 0, 1, 1}, // Overflow active + hover settings
	}
	for ci, exp := range combos {
		h := computeHeaderLayout(exp, widths)
		boxes := []box{h.pinned[0], h.pinned[1], h.pinned[2], h.expand, h.search, h.settings, closeKey}
		if h.search.w < 200 {
			t.Fatalf("combo %d search capsule too narrow: %d", ci, h.search.w)
		}
		for i, a := range boxes {
			if a.x < 232 || a.x+a.w > panelRightEdge || a.y != 18 || a.h != 39 {
				t.Fatalf("combo %d header box %d out of header band: %+v", ci, i, a)
			}
			for j, b := range boxes[:i] {
				if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
					t.Fatalf("combo %d header overlap between %d(%+v) and %d(%+v)", ci, i, a, j, b)
				}
			}
		}
		if h.settings.w != 42 {
			t.Fatalf("combo %d expected fixed 42px settings button (no hover expand), got %d", ci, h.settings.w)
		}
		drawer := navDrawerBox(h.expand, 0, true, true)
		if drawer.x < 16 || drawer.x+drawer.w > panelRightEdge || drawer.y < 60 || drawer.y+drawer.h > footerLineY {
			t.Fatalf("combo %d nav drawer out of bounds: %+v", ci, drawer)
		}
	}
}

func TestRotaryArcValueCircularInteraction(t *testing.T) {
	cx, cy := 200.0, 200.0
	// 135 deg (bottom-left) -> 0.0
	if v := rotaryArcValue(160, 240, cx, cy, 0.5); v > 0.02 {
		t.Fatalf("bottom-left (135 deg) should map near 0.0, got %v", v)
	}
	// 270 deg (straight top) -> 0.5
	if v := rotaryArcValue(200, 150, cx, cy, 0.1); v < 0.48 || v > 0.52 {
		t.Fatalf("top (270 deg) should map near 0.5, got %v", v)
	}
	// 45 deg (bottom-right) -> 1.0
	if v := rotaryArcValue(240, 240, cx, cy, 0.5); v < 0.98 {
		t.Fatalf("bottom-right (45 deg) should map near 1.0, got %v", v)
	}
	// Dead-zone clamping: sweeping past 100% into bottom gap stays clamped at 1.0 (never wraps to 0!)
	if v := rotaryArcValue(210, 250, cx, cy, 0.96); v != 1.0 {
		t.Fatalf("crossing bottom dead-zone from right must clamp to 1.0, got %v", v)
	}
	// Center dead-zone preserves previous value
	if v := rotaryArcValue(200, 200, cx, cy, 0.63); v != 0.63 {
		t.Fatalf("center dead-zone must preserve prev value 0.63, got %v", v)
	}
}

func TestNavDrawerDirectSlotItemsNoOverlap(t *testing.T) {
	anchor := box{428, 18, 32, 39}
	for _, cfg := range []struct {
		prim       int
		incSlot    bool
		incReorder bool
	}{
		{0, true, true},  // Default Expand drawer (SLOT tools directly unfolded + reorder)
		{1, false, true}, // Expand drawer when SLOT is pinned on top bar
		{0, true, false}, // Pinned SLOT direct dropdown
	} {
		dr := navDrawerBox(anchor, cfg.prim, cfg.incSlot, cfg.incReorder)
		var items []box
		for i := 0; i < cfg.prim; i++ {
			items = append(items, navDrawerPrimaryItemBox(dr, i))
		}
		if cfg.incSlot {
			for i := range slotSecondaryTools {
				items = append(items, navDrawerSlotToolBox(dr, cfg.prim, i))
			}
		}
		if cfg.incReorder {
			items = append(items, navDrawerReorderBox(dr))
		}
		for i, a := range items {
			if a.x < dr.x || a.x+a.w > dr.x+dr.w || a.y < dr.y || a.y+a.h > dr.y+dr.h {
				t.Fatalf("cfg %+v item %d out of drawer %+v: %+v", cfg, i, dr, a)
			}
			for j, b := range items[:i] {
				if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
					t.Fatalf("cfg %+v overlap between %d(%+v) and %d(%+v)", cfg, i, a, j, b)
				}
			}
		}
	}
}

func TestDeckStudioFullCanvasBoundsAndNoOverlap(t *testing.T) {
	for _, stage := range []int{deckStageTape, deckStageSynth, deckStageBeat} {
		for _, mode := range []struct {
			voice int
			strip bool
		}{
			{synthVoiceLead, false},
			{synthVoiceLead, true},
			{synthVoiceDrum, false},
		} {
			boxes := deckStudioControlBoxes(stage, mode.voice, mode.strip)
			for i, a := range boxes {
				if a.x < 16 || a.x+a.w > panelRightEdge || a.y < 82 || a.y+a.h > 504 {
					t.Fatalf("stage=%d voice=%d strip=%v box %d out of canvas: %+v", stage, mode.voice, mode.strip, i, a)
				}
				for j, b := range boxes[:i] {
					if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
						t.Fatalf("stage=%d voice=%d strip=%v overlap between %d(%+v) and %d(%+v)", stage, mode.voice, mode.strip, i, a, j, b)
					}
				}
			}
		}
	}
}

func TestSynthIndependentKeybedAndSequencer(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	sy := newSynthState()
	if !sy.enabled || !sy.scaleLock || sy.seqBPM != 120 {
		t.Fatalf("unexpected initial synth state: %+v", sy)
	}

	// Classic OP-1 keybed: black key hit takes priority over underlying white key
	bk := synthBlackKeyBox(0)
	slot, _, _, locked := sy.hitKeybed(bk.x+bk.w/2, bk.y+bk.h/2)
	if slot != 10 || !locked {
		t.Fatalf("expected C# black key slot=10 locked=true under D Dorian Scale Lock, got slot=%d locked=%v", slot, locked)
	}
	sy.scaleLock = false
	slot, _, _, locked = sy.hitKeybed(bk.x+bk.w/2, bk.y+bk.h/2)
	if slot != 10 || locked {
		t.Fatalf("expected C# unlocked when scaleLock=false, got slot=%d locked=%v", slot, locked)
	}

	// Strip mode: 12 equal-width scale-locked keys
	sy.stripMode = true
	sk := synthStripKeyBox(5)
	slot, semi, _, locked := sy.hitKeybed(sk.x+sk.w/2, sk.y+sk.h/2)
	if slot != 5 || semi != endfieldScaleSemis[5] || locked {
		t.Fatalf("unexpected strip hit: slot=%d semi=%d locked=%v", slot, semi, locked)
	}

	// Drum mode: 8 pads
	sy.voice = synthVoiceDrum
	dp := synthDrumPadBox(3)
	slot, _, lbl, _ := sy.hitKeybed(dp.x+dp.w/2, dp.y+dp.h/2)
	if slot != 3 || lbl != "METAL" {
		t.Fatalf("unexpected drum pad hit: slot=%d lbl=%q", slot, lbl)
	}

	// Sequencer independent stepping
	sy.seqRunning = true
	sy.seqLastAt = now
	if adv, st := sy.stepSequencer(now.Add(150 * time.Millisecond)); !adv || st != 1 {
		t.Fatalf("expected sequencer step advance to 1 at 120 BPM (+150ms), got adv=%v st=%d", adv, st)
	}
	before := len(sy.sideBTracks)
	sy.addSideBRecording()
	if len(sy.sideBTracks) != before+1 {
		t.Fatalf("expected Side B recording appended, got %d", len(sy.sideBTracks))
	}
}

func TestSynthThemeProfileSwitchAndBankPersistence(t *testing.T) {
	now := time.Date(2026, 12, 26, 15, 0, 0, 0, time.Local)
	sy := newSynthState()
	if sy.isRhine() || sy.seqBPM != 120 {
		t.Fatalf("expected default Endfield 120 BPM profile, got rhine=%v bpm=%d", sy.isRhine(), sy.seqBPM)
	}
	// Customize Endfield knob 0 before switching
	sy.setKnob(0, 0.91, now)
	sy.applyThemeProfile(themeRhineLab)
	if !sy.isRhine() || sy.seqBPM != 98 {
		t.Fatalf("expected Rhine Lab 98 BPM retro-lab profile, got rhine=%v bpm=%d", sy.isRhine(), sy.seqBPM)
	}
	if _, _, en, _, _, _ := sy.knobSpec(0); en != "WARMTH" {
		t.Fatalf("expected Rhine Lab knob 0 WARMTH, got %q", en)
	}
	if _, nm := sy.stripNote(0); nm != "F3" {
		t.Fatalf("expected Rhine Lab F Lydian strip root F3, got %q", nm)
	}
	if _, code, _ := sy.drumSpec(2); code != "RIM" {
		t.Fatalf("expected Rhine Lab CR-78 drum pad 2 RIM, got %q", code)
	}
	sy.setKnob(1, 0.88, now)

	// Switch back to Endfield and verify custom knob 0 was preserved
	sy.applyThemeProfile(themeEndfield)
	if sy.isRhine() || sy.seqBPM != 120 || sy.knobs[0] < 0.90 {
		t.Fatalf("Endfield bank did not preserve tweaks: rhine=%v bpm=%d k0=%v", sy.isRhine(), sy.seqBPM, sy.knobs[0])
	}
	// Switch back to Rhine Lab and verify Rhine knob 1 was preserved
	sy.applyThemeProfile(themeRhineLab)
	if !sy.isRhine() || sy.knobs[1] < 0.87 {
		t.Fatalf("Rhine Lab bank did not preserve tweaks: rhine=%v k1=%v", sy.isRhine(), sy.knobs[1])
	}
}

func TestRhineLabDualStemAndJamSyncGmBb(t *testing.T) {
	// 1. Verify Rhine Lab TR 01 (Make a Little Room) dual-stem slug toggling
	td := newTapeDeckState(themeEndfield)
	td.loadedIdx = 1 // historical media fixture only, bypass UI theme resolution
	tr := td.currentTrack()
	if tr.ID != "make_a_little_room" || !tr.hasDualStem() {
		t.Fatalf("expected Rhine Lab TR 01 to be dual-stem make_a_little_room, got %+v", tr)
	}
	if td.vocalOn || td.activeTrackSlug() != "make_a_little_room_inst" {
		t.Fatalf("expected default focus INST stem, got vocalOn=%v slug=%q", td.vocalOn, td.activeTrackSlug())
	}
	if !td.toggleVocal() || !td.vocalOn || td.activeTrackSlug() != "make_a_little_room" {
		t.Fatalf("expected toggleVocal to switch to full vocal mix, got vocalOn=%v slug=%q", td.vocalOn, td.activeTrackSlug())
	}

	// 2. Verify Stage 02 Jam Sync switches Rhine Lab from F Lydian 98 BPM -> Gm/Bb 120 BPM
	sy := newSynthState()
	if sy.toggleJamSync() {
		t.Fatal("Jam Sync should only activate on Rhine Lab theme")
	}
	sy.applyThemeProfile(themeRhineLab)
	if !sy.toggleJamSync() || !sy.jamSync || sy.seqBPM != 120 || sy.seqPat != 3 {
		t.Fatalf("expected Rhine Jam Sync Gm/Bb 120 BPM Pattern D, got sync=%v bpm=%d pat=%d", sy.jamSync, sy.seqBPM, sy.seqPat)
	}
	// In Gm/Bb: Eb (semi 3) and Bb (semi 10) are IN scale; E (semi 4) and B (semi 11) are LOCKED out!
	if !sy.inScale(3) || !sy.inScale(10) || sy.inScale(4) || sy.inScale(11) {
		t.Fatalf("unexpected Gm/Bb pitch class membership: Eb=%v Bb=%v E=%v B=%v", sy.inScale(3), sy.inScale(10), sy.inScale(4), sy.inScale(11))
	}
	// Classic keybed hit on E3 white key (index 2) must be locked under Scale Lock + Jam Sync!
	wkE := synthWhiteKeyBox(2)
	if _, _, _, locked := sy.hitKeybed(wkE.x+wkE.w/2, wkE.y+wkE.h-10); !locked {
		t.Fatal("expected E natural white key to be locked under Gm/Bb Scale Lock")
	}
	// Black key Eb (index 1) must be UNLOCKED under Gm/Bb Scale Lock!
	bkEb := synthBlackKeyBox(1)
	if _, _, nm, locked := sy.hitKeybed(bkEb.x+bkEb.w/2, bkEb.y+bkEb.h/2); locked || nm != "Eb" {
		t.Fatalf("expected Eb black key unlocked under Gm/Bb, got nm=%q locked=%v", nm, locked)
	}
	// Strip mode root must remap to G3
	if semi, nm := sy.stripNote(0); semi != 7 || nm != "G3" {
		t.Fatalf("expected Gm/Bb strip root G3 (semi 7), got semi=%d nm=%q", semi, nm)
	}
}
