package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLRCParserAndTimestampSync(t *testing.T) {
	sample := "\uFEFF" + `[ti:Make a Little Room]
[ar:Rhine Lab]
[offset:200]
[00:16.80]The coffee's cold
[00:20.70][01:03.40]Pull another chair
[00:24.600]Hold tight
`
	sheet := parseLRC(sample)
	if !sheet.valid() || len(sheet.Lines) != 4 || sheet.Title != "Make a Little Room" || sheet.OffsetMs != 200 {
		t.Fatalf("unexpected parsed LRC sheet: %+v", sheet)
	}
	// With +200ms offset, posMs=16700 -> t=16900 -> matches 00:16.80
	if txt, idx := sheet.lineAt(16700); txt != "The coffee's cold" || idx != 0 {
		t.Fatalf("expected first line at 16700ms, got %q (idx=%d)", txt, idx)
	}
	if txt, idx := sheet.lineAt(20600); txt != "Pull another chair" || idx != 1 {
		t.Fatalf("expected second line at 20600ms, got %q (idx=%d)", txt, idx)
	}
	if txt, idx := sheet.lineAt(25000); txt != "Hold tight" || idx != 2 {
		t.Fatalf("expected third line at 25000ms, got %q (idx=%d)", txt, idx)
	}
	if txt, idx := sheet.lineAt(64000); txt != "Pull another chair" || idx != 3 {
		t.Fatalf("expected repeated multi-tag line at 64000ms, got %q (idx=%d)", txt, idx)
	}
}

func TestLoadLRCForDualStemSibling(t *testing.T) {
	dir := t.TempDir()
	lrcPath := filepath.Join(dir, "make_a_little_room.lrc")
	if err := os.WriteFile(lrcPath, []byte("[00:05.00]Hello Rhine Lab\n"), 0600); err != nil {
		t.Fatal(err)
	}
	// Instrumental stem should automatically resolve make_a_little_room.lrc!
	sheet, gotPath := loadLRCForAudio(filepath.Join(dir, "make_a_little_room_inst.wav"))
	if !sheet.valid() || gotPath != lrcPath {
		t.Fatalf("expected sibling LRC resolution for _inst stem, got valid=%v path=%q", sheet.valid(), gotPath)
	}
}

func TestCustomTapesLibraryAddReorderRemoveAndPersistence(t *testing.T) {
	tmp := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("APPDATA", tmp)
	} else {
		t.Setenv("XDG_CONFIG_HOME", tmp)
	}
	lib := loadTapesLibrary()
	added := lib.addFiles(themeRhineLab, []string{
		filepath.Join(tmp, "MSR - Control Wishes.mp3"),
		filepath.Join(tmp, "Midnight Lab.wav"),
		filepath.Join(tmp, "not_audio.txt"),
		filepath.Join(tmp, "Midnight Lab.wav"), // duplicate ignored
	}, func(string) int { return 195 })
	if added != 2 {
		t.Fatalf("expected 2 added tracks, got %d", added)
	}

	reopened := loadTapesLibrary()
	tracks := reopened.tracksForTheme(themeRhineLab)
	if len(tracks) != 2 || tracks[0].Title != "Control Wishes" || tracks[0].Artist != "MSR" || tracks[1].Title != "Midnight Lab" {
		t.Fatalf("unexpected persisted custom tracks: %+v", tracks)
	}
	if !reopened.moveUp(themeRhineLab, tracks[1].CustomID) {
		t.Fatal("expected moveUp on second custom track to succeed")
	}
	tracks = reopened.tracksForTheme(themeRhineLab)
	if tracks[0].Title != "Midnight Lab" {
		t.Fatalf("expected Midnight Lab moved to top, got %+v", tracks)
	}
	if !reopened.remove(themeRhineLab, tracks[0].CustomID) {
		t.Fatal("expected remove to succeed")
	}
	after := loadTapesLibrary()
	if got := after.tracksForTheme(themeRhineLab); len(got) != 1 {
		t.Fatalf("expected 1 track remaining after remove, got %d", len(got))
	}
}
