package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMP3NeedsEncoderAndPreservesDestination(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PATH", d)
	p := filepath.Join(d, "sample.mp3")
	if err := os.WriteFile(p, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := exportSideBLoopToFile(sideBLoop{}, p); err == nil {
		t.Fatal("unexpected success")
	}
	if content, err := os.ReadFile(p); err != nil || string(content) != "unchanged" {
		t.Fatal("failed export overwrote destination")
	}
}
func TestIndependentDecode(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("FFmpeg unavailable")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe unavailable")
	}
	dir := t.TempDir()
	item := sideBLoop{Title: "QA", ThemeID: themeEndfield, DurSec: 4, BPM: 120, Events: []synthRecEvent{{OffsetMs: 0, Voice: synthVoiceLead, Semi: 5}}}
	for ext, codec := range map[string]string{".mp3": "mp3", ".wav": "pcm_s16le"} {
		dest := filepath.Join(dir, "test"+ext)
		if _, err := exportSideBLoopToFile(item, dest); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "stream=codec_name,sample_rate", "-of", "csv=p=0", dest).Output()
		if err != nil || !strings.Contains(string(out), codec+",44100") {
			t.Fatalf("%v %s", err, out)
		}
		raw, err := exec.Command("ffmpeg", "-v", "error", "-i", dest, "-f", "s16le", "-ac", "1", "pipe:1").Output()
		if err != nil || len(raw) < 44100*2*4 || len(raw) > 44100*2*5 || len(bytes.Trim(raw, "\x00")) < 100 {
			t.Fatal(codec, err, len(raw))
		}
		t.Logf("%s, %.2fs", strings.TrimSpace(string(out)), float64(len(raw))/88200)
	}
}
