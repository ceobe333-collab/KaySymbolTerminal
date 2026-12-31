package main

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type lyricLine struct {
	TimeMs int
	Text   string
}

type lyricSheet struct {
	Title    string
	Artist   string
	OffsetMs int
	Lines    []lyricLine
}

func (s lyricSheet) valid() bool {
	return len(s.Lines) > 0
}

// parseLRC parses standard LRC synced lyrics supporting [mm:ss], [mm:ss.xx],
// [mm:ss.xxx], multiple timestamps per line, UTF-8 BOM, and [offset:+/-ms].
func parseLRC(raw string) lyricSheet {
	raw = strings.TrimPrefix(raw, "\uFEFF")
	var sheet lyricSheet
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var times []int
		rest := line
		for strings.HasPrefix(rest, "[") {
			closeIdx := strings.IndexByte(rest, ']')
			if closeIdx <= 1 {
				break
			}
			tag := strings.TrimSpace(rest[1:closeIdx])
			if ms, ok := parseLRCTimestamp(tag); ok {
				times = append(times, ms)
				rest = rest[closeIdx+1:]
				continue
			}
			// Metadata tags
			if low := strings.ToLower(tag); strings.HasPrefix(low, "ti:") {
				sheet.Title = strings.TrimSpace(tag[3:])
				rest = rest[closeIdx+1:]
				continue
			} else if strings.HasPrefix(low, "ar:") {
				sheet.Artist = strings.TrimSpace(tag[3:])
				rest = rest[closeIdx+1:]
				continue
			} else if strings.HasPrefix(low, "offset:") {
				if off, err := strconv.Atoi(strings.TrimSpace(tag[7:])); err == nil {
					sheet.OffsetMs = off
				}
				rest = rest[closeIdx+1:]
				continue
			} else if strings.Contains(tag, ":") {
				// Ignore other LRC metadata headers like [al:], [by:]
				rest = rest[closeIdx+1:]
				continue
			}
			break
		}
		text := strings.TrimSpace(rest)
		if len(times) == 0 || text == "" {
			continue
		}
		for _, ms := range times {
			sheet.Lines = append(sheet.Lines, lyricLine{TimeMs: ms, Text: text})
		}
	}
	sort.SliceStable(sheet.Lines, func(i, j int) bool {
		return sheet.Lines[i].TimeMs < sheet.Lines[j].TimeMs
	})
	return sheet
}

func parseLRCTimestamp(tag string) (int, bool) {
	colon := strings.IndexByte(tag, ':')
	if colon <= 0 {
		return 0, false
	}
	minStr := tag[:colon]
	secPart := tag[colon+1:]
	mins, err := strconv.Atoi(minStr)
	if err != nil || mins < 0 {
		return 0, false
	}
	var secs, ms int
	if dot := strings.IndexAny(secPart, ".:"); dot >= 0 {
		s, err1 := strconv.Atoi(secPart[:dot])
		if err1 != nil || s < 0 {
			return 0, false
		}
		secs = s
		frac := secPart[dot+1:]
		if len(frac) == 1 {
			if v, err2 := strconv.Atoi(frac); err2 == nil {
				ms = v * 100
			}
		} else if len(frac) == 2 {
			if v, err2 := strconv.Atoi(frac); err2 == nil {
				ms = v * 10
			}
		} else if len(frac) >= 3 {
			if v, err2 := strconv.Atoi(frac[:3]); err2 == nil {
				ms = v
			}
		}
	} else {
		s, err1 := strconv.Atoi(secPart)
		if err1 != nil || s < 0 {
			return 0, false
		}
		secs = s
	}
	return mins*60000 + secs*1000 + ms, true
}

// lineAt returns the active synced lyric line for playback position posMs.
func (s lyricSheet) lineAt(posMs int) (string, int) {
	n := len(s.Lines)
	if n == 0 {
		return "", -1
	}
	t := posMs + s.OffsetMs
	if t < s.Lines[0].TimeMs {
		return s.Lines[0].Text, 0
	}
	// Binary search for last line with TimeMs <= t
	lo, hi := 0, n-1
	ans := 0
	for lo <= hi {
		mid := (lo + hi) / 2
		if s.Lines[mid].TimeMs <= t {
			ans = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return s.Lines[ans].Text, ans
}

// loadLRCForAudio resolves sibling .lrc files beside an audio file (and strips _inst suffix for dual-stem tracks).
func loadLRCForAudio(audioPath string) (lyricSheet, string) {
	if audioPath == "" {
		return lyricSheet{}, ""
	}
	ext := filepath.Ext(audioPath)
	base := strings.TrimSuffix(audioPath, ext)
	candidates := []string{base + ".lrc"}
	if strings.HasSuffix(strings.ToLower(base), "_inst") {
		candidates = append(candidates, base[:len(base)-5]+".lrc")
	}
	for _, p := range candidates {
		data, err := os.ReadFile(p)
		if err == nil && len(data) > 0 {
			sheet := parseLRC(string(data))
			if sheet.valid() {
				return sheet, p
			}
		}
	}
	return lyricSheet{}, ""
}
