package main

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type exportReport struct {
	mode, file string
	err        error
}

// No container fallback under the wrong extension. The destination is not
// touched until rendering and encoding have both completed successfully.
func exportSideBLoopToFile(loop sideBLoop, path string) (string, error) {
	const sr = 44100
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".wav" && ext != ".mp3" {
		return "", errors.New("choose .wav or .mp3")
	}
	var ff string
	if ext == ".mp3" {
		var err error
		ff, err = exec.LookPath("ffmpeg")
		if err != nil {
			return "", errors.New("MP3 requires FFmpeg with libmp3lame")
		}
	}
	left, right := renderSideBLoopStereo(loop, sr)
	wav := encodeStereoWAV(left, right, sr)
	if ext == ".wav" {
		return "WAV 44.1 kHz", replaceBytes(path, wav)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, ff, "-hide_banner", "-loglevel", "error", "-nostdin", "-f", "wav", "-i", "pipe:0", "-codec:a", "libmp3lame", "-b:a", "192k", "-metadata", "title="+loop.Title, "-metadata", "artist=KayDeck Terminal", "-f", "mp3", "pipe:1")
	quietEncoder(cmd)
	cmd.Stdin = bytes.NewReader(wav)
	buf, err := cmd.Output()
	if err != nil || len(buf) < 256 {
		return "", errors.New("FFmpeg could not encode MP3")
	}
	return "MP3 192 kbps", replaceBytes(path, buf)
}
