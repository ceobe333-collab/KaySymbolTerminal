package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var sideBPreviewWav []byte

func (a *application) playSideBLoopPreview(loop sideBLoop) {
	if playSoundW.Find() != nil {
		return
	}
	const sr = 22050
	left, right := renderSideBLoopStereo(loop, sr)
	sideBPreviewWav = encodeStereoWAV(left, right, sr)
	if len(sideBPreviewWav) > 44 {
		call(playSoundW, uintptr(unsafe.Pointer(&sideBPreviewWav[0])), 0, 0x00000007)
	}
}

func sanitizeFileName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*':
			b.WriteByte('_')
		default:
			if r >= 32 {
				b.WriteRune(r)
			}
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "KayDeck_Recording"
	}
	return out
}

func (a *application) promptExportSideBLoop(loop sideBLoop) {
	if getSaveFileNameW.Find() == nil {
		const bufLen = 2048
		buf := make([]uint16, bufLen)
		defName := sanitizeFileName(loop.Title) + ".mp3"
		copy(buf, utf16.Encode([]rune(defName)))

		filter := utf16.Encode([]rune("MP3 Audio (*.mp3)\x00*.mp3\x00WAV Audio (*.wav)\x00*.wav\x00\x00"))
		defExt := textPointer("mp3")
		title := textPointer(a.ui("导出刻录音频（支持 .mp3 / .wav）", "Export Recording (.mp3 / .wav)"))

		ofn := openFileNameW{
			lStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
			hwndOwner:   a.panel,
			lpstrFilter: &filter[0],
			lpstrFile:   &buf[0],
			nMaxFile:    bufLen,
			lpstrTitle:  title,
			lpstrDefExt: defExt,
			flags:       0x00080000 | 0x00000002 | 0x00000800 | 0x00000008, // EXPLORER | OVERWRITEPROMPT | PATHMUSTEXIST | NOCHANGEDIR
		}
		if call(getSaveFileNameW, uintptr(unsafe.Pointer(&ofn))) == 0 {
			return
		}
		outPath := syscall.UTF16ToString(buf)
		if outPath == "" {
			return
		}
		if ofn.nFilterIndex == 2 && !strings.EqualFold(filepath.Ext(outPath), ".wav") {
			outPath += ".wav"
		} else if filepath.Ext(outPath) == "" {
			outPath += ".mp3"
		}
		a.runExportSideBLoop(loop, outPath)
		return
	}

	// Fallback if comdlg32 unavailable: export straight into %APPDATA%/KayDeckTerminal/exports/
	dir := "."
	if cfg, err := os.UserConfigDir(); err == nil {
		dir = filepath.Join(cfg, "KayDeckTerminal", "exports")
		_ = os.MkdirAll(dir, 0700)
	}
	a.runExportSideBLoop(loop, filepath.Join(dir, sanitizeFileName(loop.Title)+".mp3"))
}

func (a *application) runExportSideBLoop(loop sideBLoop, outPath string) {
	mode, err := exportSideBLoopToFile(loop, outPath)
	if err != nil {
		a.status = a.ui("导出失败：", "Export failed: ") + err.Error()
		playTapeSFX(tapeSFXClick)
		a.redraw()
		return
	}
	playTapeSFX(tapeSFXLock)
	base := filepath.Base(outPath)
	a.status = fmt.Sprintf(a.ui("已导出 %s (%s)", "Exported %s (%s)"), base, mode)
	a.redraw()
}

func exportSideBLoopToFile(loop sideBLoop, outPath string) (string, error) {
	const sr = 44100
	left, right := renderSideBLoopStereo(loop, sr)
	ext := strings.ToLower(filepath.Ext(outPath))
	if ext == ".wav" {
		wav := encodeStereoWAV(left, right, sr)
		if err := os.WriteFile(outPath, wav, 0644); err != nil {
			return "", err
		}
		return "WAV 44.1kHz", nil
	}

	// Try system ffmpeg first (silent hidden process -> 192kbps LAME MP3)
	if ff, err := exec.LookPath("ffmpeg"); err == nil && ff != "" {
		wavBytes := encodeStereoWAV(left, right, sr)
		tmpWav, err := os.CreateTemp(filepath.Dir(outPath), "kdeck-exp-*.wav")
		if err == nil {
			tmpPath := tmpWav.Name()
			_, wErr := tmpWav.Write(wavBytes)
			cErr := tmpWav.Close()
			defer os.Remove(tmpPath)
			if wErr == nil && cErr == nil {
				cmd := exec.Command(ff, "-y", "-v", "error", "-i", tmpPath,
					"-codec:a", "libmp3lame", "-b:a", "192k",
					"-metadata", "title="+loop.Title,
					"-metadata", "artist=KayDeck Terminal",
					outPath)
				cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
				if cmd.Run() == nil {
					if info, stErr := os.Stat(outPath); stErr == nil && info.Size() > 256 {
						return "MP3 192kbps", nil
					}
				}
			}
		}
	}

	// Zero-dependency built-in ISO/IEC 11172-3 MPEG-1 320kbps Stereo + ID3v2.3 fallback
	artist := "KayDeck Terminal"
	if loop.ThemeID == themeRhineLab {
		artist = "KayDeck · Rhine Lab"
	}
	mp3Bytes := encodeMPEG1AudioMP3(left, right, sr, loop.Title, artist)
	if err := os.WriteFile(outPath, mp3Bytes, 0644); err != nil {
		return "", err
	}
	return "MP3 320kbps", nil
}
