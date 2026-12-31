package main

import (
	"testing"
	"time"
)

func TestTapeDeckEndfieldBaselineAndHoverAccordionRack(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.Local)
	s := newTapeDeckState(themeEndfield)
	if s.loadedIdx != 0 || s.ejected || s.currentCart().Code != "END-01" {
		t.Fatalf("unexpected initial tape deck state: %+v", s)
	}
	if tapeRackSlotCount != 6 || tapeActiveSlotCount != 2 {
		t.Fatalf("expected 6 rack slots with 2 active themes (Endfield & Rhine Lab), got %d / %d", tapeRackSlotCount, tapeActiveSlotCount)
	}
	// Loaded END-01 (slot 0) is removed from right rack -> 5 visible slots [1..5]
	vis := s.rackVisibleSlots()
	if len(vis) != 5 || vis[0] != 1 || vis[4] != 5 {
		t.Fatalf("expected 5 rack slots [1..5], got %v", vis)
	}

	// Hover-accordion sweep test: hover slot 1, then immediately sweep to slot 3 mid-tween.
	// Verify NO frame EVER overflows tapeRackInnerBox or overlaps neighbors!
	_, restBoxes := s.rackLayoutBoxes(now, false)
	s.updateRackHover(restBoxes[0].x+10, restBoxes[0].y+10, now, false)
	t1 := now.Add(90 * time.Millisecond)
	_, bMid1 := s.rackLayoutBoxes(t1, false)
	s.updateRackHover(bMid1[2].x+10, bMid1[2].y+10, t1, false)
	for ms := 0; ms <= 220; ms += 15 {
		ts := t1.Add(time.Duration(ms) * time.Millisecond)
		_, boxes := s.rackLayoutBoxes(ts, false)
		for i, b := range boxes {
			if b.y < tapeRackInnerBox.y || b.y+b.h > tapeRackInnerBox.y+tapeRackInnerBox.h {
				t.Fatalf("overflow at +%dms box %d: %+v (rackInner=%+v)", ms, i, b, tapeRackInnerBox)
			}
			if i > 0 && b.y < boxes[i-1].y+boxes[i-1].h {
				t.Fatalf("overlap at +%dms boxes %d/%d: %+v vs %+v", ms, i-1, i, boxes[i-1], b)
			}
		}
	}

	// Upcoming preview slots 2..5 must not load yet
	for slot := tapeActiveSlotCount; slot < tapeRackSlotCount; slot++ {
		if _, started := s.requestLoad(slot, now, false); started {
			t.Fatalf("preview slot %d must not load yet", slot)
		}
	}

	// Swap END-01 -> RL-02 (Rhine Lab Access OS)
	swapAt := t1.Add(300 * time.Millisecond)
	if _, started := s.requestLoad(1, swapAt, false); !started || s.phase != tapePhaseEjecting || s.ejectingIdx != 0 || s.takingIdx != 1 {
		t.Fatalf("expected simultaneous eject+rackTake to RL-02, got phase=%d ej=%d take=%d", s.phase, s.ejectingIdx, s.takingIdx)
	}
	loadRL := swapAt.Add(tapeEjectDuration)
	s.step(loadRL, false)
	if s.phase != tapePhaseLoading || s.returningIdx != 0 || s.pendingIdx != 1 {
		t.Fatalf("expected Loading RL-02 + Returning END-01, got phase=%d ret=%d pend=%d", s.phase, s.returningIdx, s.pendingIdx)
	}
	lockRL := loadRL.Add(tapeLoadDuration)
	if id, locked := s.step(lockRL, false); !locked || id != themeRhineLab || s.loadedIdx != 1 {
		t.Fatalf("expected RL-02 lock with themeRhineLab, got id=%q locked=%v idx=%d", id, locked, s.loadedIdx)
	}
	s.step(lockRL.Add(tapeLockBounceDuration), false)
	if s.phase != tapePhaseIdle {
		t.Fatalf("expected idle after RL-02 bounce, got %d", s.phase)
	}

	// Pure Eject RL-02 -> Ejecting -> Returning (all 6 slots back in rack) -> Idle
	ejAt := lockRL.Add(200 * time.Millisecond)
	if !s.requestEject(ejAt, false) || s.phase != tapePhaseEjecting {
		t.Fatalf("expected ejecting phase, got %d", s.phase)
	}
	retAt := ejAt.Add(tapeEjectDuration)
	s.step(retAt, false)
	if s.phase != tapePhaseReturning || s.returningIdx != 1 || len(s.rackVisibleSlots()) != 6 {
		t.Fatalf("expected returning phase with 6 slots, got phase=%d ret=%d len=%d", s.phase, s.returningIdx, len(s.rackVisibleSlots()))
	}
	doneAt := retAt.Add(tapeReturnDuration)
	s.step(doneAt, false)
	if s.phase != tapePhaseIdle || !s.ejected {
		t.Fatalf("expected ejected idle after return, got phase=%d ejected=%v", s.phase, s.ejected)
	}

	// Verify 6-slot rack accordion also stays strictly inside tapeRackInnerBox for every hovered slot
	for _, slot := range s.rackVisibleSlots() {
		s.hoveredRack = slot
		s.rackPull[slot].jump(1)
		_, boxes := s.rackLayoutBoxes(doneAt, false)
		for i, b := range boxes {
			if b.y < tapeRackInnerBox.y || b.y+b.h > tapeRackInnerBox.y+tapeRackInnerBox.h {
				t.Fatalf("6-slot hover=%d box %d out of rack interior: %+v", slot, i, b)
			}
			if i > 0 && b.y < boxes[i-1].y+boxes[i-1].h {
				t.Fatalf("6-slot hover=%d boxes %d/%d overlap: %+v vs %+v", slot, i-1, i, boxes[i-1], b)
			}
		}
		s.rackPull[slot].jump(0)
	}

	// Reload Endfield (slot 0) from empty deck -> RackTake -> Loading -> LockBounce -> Idle
	takeAt := doneAt.Add(50 * time.Millisecond)
	if _, started := s.requestLoad(0, takeAt, false); !started || s.phase != tapePhaseRackTake {
		t.Fatalf("expected RackTake phase, got phase=%d", s.phase)
	}
	loadAt := takeAt.Add(tapeRackTakeDuration)
	s.step(loadAt, false)
	if s.phase != tapePhaseLoading || len(s.rackVisibleSlots()) != 5 {
		t.Fatalf("expected Loading with 5 rack slots, got phase=%d slots=%v", s.phase, s.rackVisibleSlots())
	}
	lockAt := loadAt.Add(tapeLoadDuration)
	if id, locked := s.step(lockAt, false); !locked || id != themeEndfield || s.loadedIdx != 0 || s.ejected {
		t.Fatalf("expected END-01 lock, got id=%q locked=%v idx=%d ejected=%v", id, locked, s.loadedIdx, s.ejected)
	}
	s.step(lockAt.Add(tapeLockBounceDuration), false)
	if s.phase != tapePhaseIdle {
		t.Fatalf("expected idle after bounce, got %d", s.phase)
	}
}

func TestDisplaySettingsBoundsAndNoOverlap(t *testing.T) {
	targets := displaySettingsTargets()
	for i, b := range targets {
		if b.x < settingsX || b.x+b.w > panelRightEdge || b.y < 126 || b.y+b.h > footerLineY {
			t.Fatalf("display target %d out of bounds: %+v", i, b)
		}
		for j, other := range targets[:i] {
			if b.x < other.x+other.w && other.x < b.x+b.w && b.y < other.y+other.h && other.y < b.y+b.h {
				t.Fatalf("display target overlap between %d(%+v) and %d(%+v)", i, b, j, other)
			}
		}
	}
}

func TestTapeDeckInteractiveFlanksAndSideFlip(t *testing.T) {
	now := time.Date(2026, 12, 26, 19, 0, 0, 0, time.Local)
	s := newTapeDeckState(themeEndfield)

	s.setVolumeFromY(tapeGainBox.y+8, now)
	if s.volume < 0.99 || !s.audioEnabled() {
		t.Fatalf("expected top of GAIN rail to be 100%% enabled, got vol=%v muted=%v", s.volume, s.muted)
	}
	s.setVolumeFromY(tapeGainBox.y+tapeGainBox.h-8, now)
	if s.volume != 0 || s.audioEnabled() {
		t.Fatalf("expected bottom of GAIN rail to mute cleanly, got vol=%v muted=%v", s.volume, s.muted)
	}
	s.toggleMute(now)
	if !s.audioEnabled() || s.volume < 0.5 {
		t.Fatalf("expected PWR toggle to restore volume, got vol=%v muted=%v", s.volume, s.muted)
	}
	if s.sideB {
		t.Fatal("expected default SIDE A")
	}
	s.toggleSide()
	if !s.sideB {
		t.Fatal("expected toggleSide to switch to SIDE B")
	}

	// Cycle through all 4 standard playback modes (Seq -> Single -> Shuffle -> Once -> Seq)
	if s.playMode != playModeSeq {
		t.Fatalf("expected default playModeSeq, got %d", s.playMode)
	}
	if m := s.cyclePlayMode(); m != playModeSingle {
		t.Fatalf("expected playModeSingle, got %d", m)
	}
	if m := s.cyclePlayMode(); m != playModeShuffle {
		t.Fatalf("expected playModeShuffle, got %d", m)
	}
	if m := s.cyclePlayMode(); m != playModeOnce {
		t.Fatalf("expected playModeOnce, got %d", m)
	}
	if m := s.cyclePlayMode(); m != playModeSeq {
		t.Fatalf("expected wrap back to playModeSeq, got %d", m)
	}

	// Switching to a new theme cassette resets to that theme's default track (index 0) & pos 0
	s.selectTrack(2)
	s.pausedPosMs = 45000
	s.switchLoadedThemeReset(1)
	if s.loadedIdx != 1 || s.currentTrackIndex() != 0 || s.pausedPosMs != 0 || s.currentTrack().ID != "make_a_little_room" {
		t.Fatalf("theme switch did not reset cleanly to new theme default track: idx=%d ti=%d pos=%d tr=%s", s.loadedIdx, s.currentTrackIndex(), s.pausedPosMs, s.currentTrack().ID)
	}
}
