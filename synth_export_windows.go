package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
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
		defName := sanitizeFileName(loop.Title)
		copy(buf, utf16.Encode([]rune(defName)))

		formats := "WAV Audio (*.wav)\x00*.wav\x00"
		if _, err := exec.LookPath("ffmpeg"); err == nil {
			formats += "MP3 Audio (*.mp3)\x00*.mp3\x00"
		}
		filter := utf16.Encode([]rune(formats + "\x00"))
		defExt := textPointer("wav")
		title := textPointer(a.ui("导出刻录音频 · MP3 需要 FFmpeg", "Export audio · MP3 requires FFmpeg"))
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
		if filepath.Ext(outPath) == "" {
			if ofn.nFilterIndex == 2 {
				outPath += ".mp3"
			} else {
				outPath += ".wav"
			}
		}
		a.runExportSideBLoop(loop, outPath)
		return
	}
	a.status = a.ui("无法打开保存对话框", "Cannot open the save dialog")
	a.redraw()
}

func quietEncoder(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

func (a *application) runExportSideBLoop(loop sideBLoop, path string) {
	if a.exportDone != nil {
		a.status = a.ui("正在导出，请稍候", "Export in progress")
		a.redraw()
		return
	}
	a.exportDone = make(chan exportReport, 1)
	loop.Events = append([]synthRecEvent(nil), loop.Events...)
	a.status = a.ui("正在导出音频…", "Exporting audio…")
	a.redraw()
	go func(done chan exportReport) {
		mode, err := exportSideBLoopToFile(loop, path)
		done <- exportReport{mode, filepath.Base(path), err}
	}(a.exportDone)
}
func (a *application) pollExport(now time.Time) {
	if a.exportDone == nil {
		return
	}
	select {
	case r := <-a.exportDone:
		a.exportDone = nil
		if r.err != nil {
			a.status = a.ui("导出失败，可改选 WAV · ", "Export failed · try WAV · ") + r.err.Error()
		} else {
			a.status = fmt.Sprintf(a.ui("已导出 %s (%s)", "Saved %s (%s)"), r.file, r.mode)
		}
		a.desk.flash(now, a.status)
		a.redraw()
	default:
	}
}
