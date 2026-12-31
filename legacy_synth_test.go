package main

// Original v3 audio presets, available only to backwards-compatibility tests.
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
	if newIdx == 1 && s.banks[1].seqBPM == 0 {
		s.banks[1] = defaultRhineBank()
	}
	b := s.banks[newIdx]
	s.knobs = b.knobs
	s.seqBPM = b.seqBPM
	s.seqPat = b.seqPat
	s.patterns = b.patterns
	s.lastNoteName = ""
	s.lastKnobIdx = -1
}
