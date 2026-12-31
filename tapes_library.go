package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type customTrackEntry struct {
	ID       string `json:"id"`
	ThemeID  string `json:"theme_id"`
	Title    string `json:"title"`
	Artist   string `json:"artist,omitempty"`
	FilePath string `json:"file_path"`
	DurSec   int    `json:"dur_sec,omitempty"`
}

type tapesLibrary struct {
	Items []customTrackEntry `json:"items"`
}

func tapesLibraryPath() string {
	if cfg, err := os.UserConfigDir(); err == nil {
		return filepath.Join(cfg, "KayDeckTerminal", "tapes_library.json")
	}
	return ""
}

func loadTapesLibrary() tapesLibrary {
	var lib tapesLibrary
	path := tapesLibraryPath()
	if path == "" {
		return lib
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return lib
	}
	if json.Unmarshal(data, &lib) != nil {
		return tapesLibrary{}
	}
	cleaned := make([]customTrackEntry, 0, len(lib.Items))
	seen := make(map[string]bool, len(lib.Items))
	for _, it := range lib.Items {
		if it.FilePath == "" || it.Title == "" {
			continue
		}
		if it.ThemeID != themeRhineLab {
			it.ThemeID = themeEndfield
		}
		key := it.ThemeID + "|" + strings.ToLower(filepath.Clean(it.FilePath))
		if seen[key] {
			continue
		}
		seen[key] = true
		if it.ID == "" {
			it.ID = fmt.Sprintf("u_%d", len(cleaned)+1)
		}
		cleaned = append(cleaned, it)
	}
	lib.Items = cleaned
	return lib
}

func (l *tapesLibrary) save() {
	path := tapesLibraryPath()
	if path == "" || os.MkdirAll(filepath.Dir(path), 0700) != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "tapes-lib-*.tmp")
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	err = enc.Encode(l)
	closeErr := tmp.Close()
	if err == nil && closeErr == nil {
		_ = os.Rename(tmp.Name(), path)
	}
}

func isSupportedAudioExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".wav", ".m4a", ".wma":
		return true
	}
	return false
}

// cleanTrackMetaFromPath derives clean Title and Artist from a filename like "Artist - Song Title.mp3".
func cleanTrackMetaFromPath(path string) (title, artist string) {
	base := filepath.Base(path)
	ext := filepath.Ext(base)
	stem := strings.TrimSpace(strings.TrimSuffix(base, ext))
	if stem == "" {
		return "Untitled Track", "Local Audio"
	}
	if idx := strings.Index(stem, " - "); idx > 0 && idx+3 < len(stem) {
		artist = strings.TrimSpace(stem[:idx])
		title = strings.TrimSpace(stem[idx+3:])
		if title != "" {
			return title, artist
		}
	}
	return stem, "Local Audio"
}

func (l tapesLibrary) tracksForTheme(themeID string) []tapeTrack {
	var out []tapeTrack
	for _, it := range l.Items {
		if it.ThemeID != themeID {
			continue
		}
		dur := it.DurSec
		if dur <= 0 {
			dur = 180
		}
		album := it.Artist
		if album == "" {
			album = "Local Audio"
		}
		out = append(out, tapeTrack{
			ID:         it.ID,
			Title:      it.Title,
			Album:      album,
			Artist:     it.Artist,
			CustomPath: it.FilePath,
			CustomID:   it.ID,
			DurSec:     dur,
		})
	}
	return out
}

func (l *tapesLibrary) addFiles(themeID string, paths []string, durFn func(string) int) int {
	if themeID != themeRhineLab {
		themeID = themeEndfield
	}
	existing := make(map[string]bool, len(l.Items))
	for _, it := range l.Items {
		if it.ThemeID == themeID {
			existing[strings.ToLower(filepath.Clean(it.FilePath))] = true
		}
	}
	added := 0
	nowNs := time.Now().UnixNano()
	for idx, raw := range paths {
		p := filepath.Clean(strings.TrimSpace(raw))
		if p == "" || !isSupportedAudioExt(p) {
			continue
		}
		key := strings.ToLower(p)
		if existing[key] {
			continue
		}
		existing[key] = true
		title, artist := cleanTrackMetaFromPath(p)
		dur := 0
		if durFn != nil {
			dur = durFn(p)
		}
		l.Items = append(l.Items, customTrackEntry{
			ID:       fmt.Sprintf("usr_%d_%d", nowNs, idx),
			ThemeID:  themeID,
			Title:    title,
			Artist:   artist,
			FilePath: p,
			DurSec:   dur,
		})
		added++
	}
	if added > 0 {
		l.save()
	}
	return added
}

func (l *tapesLibrary) moveUp(themeID, id string) bool {
	prevIdx := -1
	for i := range l.Items {
		if l.Items[i].ThemeID != themeID {
			continue
		}
		if l.Items[i].ID == id {
			if prevIdx < 0 {
				return false
			}
			l.Items[prevIdx], l.Items[i] = l.Items[i], l.Items[prevIdx]
			l.save()
			return true
		}
		prevIdx = i
	}
	return false
}

func (l *tapesLibrary) remove(themeID, id string) bool {
	for i := range l.Items {
		if l.Items[i].ThemeID == themeID && l.Items[i].ID == id {
			l.Items = append(l.Items[:i], l.Items[i+1:]...)
			l.save()
			return true
		}
	}
	return false
}
