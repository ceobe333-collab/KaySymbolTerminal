package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const shellHotkey = 0x43D

// Read the shell's redirected directories. No shortcut is resolved or launched while indexing.
func shellDir(id uintptr) string {
	var dst [260]uint16
	if call(proc(shell32, "SHGetFolderPathW"), 0, id, 0, 0, uintptr(unsafe.Pointer(&dst[0]))) != 0 {
		return ""
	}
	return syscall.UTF16ToString(dst[:])
}
func shellPlaces(en bool) []deskEntry {
	var result []deskEntry
	for i, name := range []string{"桌面", "文档", "下载", "图片", "音乐", "视频", "用户目录", "收藏夹", "公共桌面"} {
		id := []uintptr{16, 5, 40, 39, 13, 14, 40, 6, 25}[i]
		path := shellDir(id)
		if path == "" {
			continue
		}
		if i == 2 {
			path = filepath.Join(path, "Downloads")
			if info, err := os.Stat(path); err != nil || !info.IsDir() {
				continue
			}
		}
		if en {
			name = []string{"Desktop", "Documents", "Downloads", "Pictures", "Music", "Videos", "Home", "Favorites", "Public desktop"}[i]
		}
		result = append(result, deskEntry{name, path, "P" + strconv.Itoa(i), true})
	}
	return result
}

type indexedEntries struct {
	entries []deskEntry
	source  int
	partial bool
}

func scanDesk(source int, folder string) indexedEntries {
	result := indexedEntries{source: source}
	seen := map[string]bool{}
	ids := []uintptr{16, 25}
	if source == 2 {
		ids = []uintptr{2, 23}
	}
	roots := []string{folder}
	if folder == "" {
		roots = nil
		for _, id := range ids {
			roots = append(roots, shellDir(id))
		}
	}
	for _, root := range roots {
		if root == "" {
			result.partial = true
			continue
		}
		filepath.WalkDir(root, func(path string, f os.DirEntry, err error) error {
			if err != nil {
				result.partial = true
				return nil
			}
			if path == root {
				return nil
			}
			if len(result.entries) >= 10000 {
				result.partial = true
				return filepath.SkipAll
			}
			name := f.Name()
			ext := strings.ToLower(filepath.Ext(name))
			skip := strings.HasPrefix(name, ".") || strings.EqualFold(name, "desktop.ini") || strings.EqualFold(name, "thumbs.db")
			if stat, e := f.Info(); e == nil {
				if a, ok := stat.Sys().(*syscall.Win32FileAttributeData); ok && a.FileAttributes&6 != 0 {
					skip = true
				}
			}
			if skip {
				if f.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if source == 2 && f.IsDir() {
				if f.Type()&os.ModeSymlink != 0 {
					return filepath.SkipDir
				}
				return nil
			}
			if source == 2 && ext != ".lnk" && ext != ".appref-ms" && ext != ".url" {
				return nil
			}
			key := strings.ToLower(name)
			if !seen[key] {
				seen[key] = true
				kind := strings.ToUpper(strings.TrimPrefix(ext, "."))
				if kind == "" || len(kind) > 4 {
					kind = "FILE"
				}
				if !f.IsDir() && (ext == ".lnk" || ext == ".appref-ms" || ext == ".url") {
					name = strings.TrimSuffix(name, filepath.Ext(name))
					kind = "APP"
				}
				result.entries = append(result.entries, deskEntry{name, path, kind, f.IsDir()})
			}
			if f.IsDir() {
				return filepath.SkipDir
			}
			return nil
		})
	}
	slices.SortStableFunc(result.entries, func(a, b deskEntry) int {
		if a.Dir != b.Dir {
			if a.Dir {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return result
}
func (a *application) readSource(n int) {
	h := &a.desk
	s := &h.shell
	if n != s.source {
		s.searching = false
		s.query = ""
		s.sheet = 0
	}
	s.source = n
	h.key = ""
	h.press = ""
	h.hover = ""
	h.index = nil
	s.loading = false
	if n == 3 {
		s.items = openWindows()
		return
	}
	if n == 0 && len(s.folders) == 0 {
		s.items = shellPlaces(a.prefs.Language == "en")
		return
	}
	s.items = nil
	ch := make(chan indexedEntries, 1)
	h.index = ch
	folder := ""
	if len(s.folders) > 0 {
		folder = s.folders[len(s.folders)-1]
	}
	s.loading = true
	go func() { ch <- scanDesk(n, folder) }()
}
func (a *application) collectIndex() {
	h := &a.desk
	if h.index == nil {
		return
	}
	select {
	case data := <-h.index:
		h.index = nil
		if data.source == h.shell.source {
			h.shell.items = data.entries
			h.shell.loading = false
			h.press = ""
			h.key = ""
			if data.partial {
				h.flash(time.Now(), a.ui("部分路径无法列出", "Some paths unavailable"))
			}
			a.refreshDesk(time.Now(), true)
		}
	default:
	}
}
func (a *application) showSurface() {
	h := &a.desk
	if a.workBusy() {
		if a.inWork() && call(isIconic, h.board) != 0 {
			call(showWindow, h.board, 9)
		}
		a.activatePicker()
		return
	}
	if a.opened {
		a.hidePanel()
	}
	h.hideAll = false

	h.switchAt = time.Now()
	h.shell.route = 0
	h.done = false
	h.page = -1
	h.shell.searching = false
	a.readSource(h.shell.source)
	a.arrangeDesk(true, true)
	a.applyBuddyMode()
}
func (a *application) leaveSurface() {
	if a.workBusy() {
		a.blockedWork()
		return
	}
	if a.opened {
		a.hidePanel()
	}
	h := &a.desk

	h.shell.searching = false
	a.arrangeDesk(false, false)
	a.applyBuddyMode()
}
func (a *application) toggleSurface() {
	h := &a.desk
	if h.expanded && call(getForegroundWindow) == h.board && call(isIconic, h.board) == 0 {
		a.leaveSurface()
	} else {
		a.showSurface()
	}
}
func (a *application) surfaceCmd(id string) bool {
	h := &a.desk
	s := &h.shell
	if !h.expanded {
		return false
	}
	route := -1
	switch id {
	case "collapse":
		a.leaveSurface()
		return true
	case "fit":
		s.windowed = !s.windowed
		a.prefs.FitWorkArea = s.windowed
		a.prefs.save()
		a.arrangeDesk(true, false)
		return true
	case "backHome", "route0":
		route = 0
	case "allEntries", "route1":
		route = 1
	case "route5":
		route = 5
	case "rescan":
		a.readSource(s.source)
		return true
	case "goUp":
		if len(s.folders) > 0 {
			s.folders = s.folders[:len(s.folders)-1]
			s.sheet = 0
			s.query = ""
			s.searching = false
			a.readSource(s.source)
		}
		return true
	case "source0", "source1", "source2", "source3":
		s.folders = nil
		s.sheet = 0
		s.query = ""
		s.searching = false
		a.readSource(int(id[len(id)-1] - '0'))
		return true
	case "search":
		s.searching = true
		h.key = ""
		return true
	case "clearQuery":
		s.searching = false
		s.query = ""
		s.sheet = 0
		return true
	case "prevSheet", "nextSheet":
		if len(h.scene) > 1 {
			_, page, pages, _ := s.pageData(h.scene[1].bounds)
			if id == "prevSheet" {
				page--
			} else {
				page++
			}
			s.sheet = clamp(page, 0, pages-1)
		}
		return true
	}
	if route >= 0 {
		if route == 0 {
			h.done = false
			h.page = -1
		}
		if route != s.route {
			s.sheet = 0
		}
		s.route = route
		h.hover = ""
		h.key = ""
		s.searching = false
		return true
	}
	if strings.HasPrefix(id, "launch/") {
		i, err := strconv.Atoi(strings.TrimPrefix(id, "launch/"))
		list := s.filtered()
		if err == nil && i >= 0 && i < len(list) {
			e := list[i]
			s.searching = false
			if e.Type == "WIN" && s.source == 3 {
				if !raiseWindow(e) {
					h.flash(time.Now(), a.ui("无法切换窗口，请按 F5 刷新", "Window unavailable · F5 to refresh"))
				}
				return true
			}
			if e.Dir {
				s.folders = append(s.folders, e.Path)
				s.query = ""
				s.sheet = 0
				a.readSource(s.source)
				return true
			}
			res := call(proc(shell32, "ShellExecuteW"), h.board, 0, uintptr(unsafe.Pointer(textPointer(e.Path))), 0, 0, 1)
			if res <= 32 {
				h.flash(time.Now(), fmt.Sprintf(a.ui("无法打开 %s · F5 刷新", "Cannot open %s · F5 to refresh"), e.Name))
			}
		}
		return true
	}
	return false
}
func (a *application) surfaceKey(msg, w, l uintptr) bool {
	h := &a.desk
	s := &h.shell
	if !h.expanded {
		return false
	}
	if msg == wmChar {
		if !s.searching {
			return false
		}
		if w == 8 {
			v := []rune(s.query)
			if len(v) > 0 {
				s.query = string(v[:len(v)-1])
			}
		} else if w >= 32 && w != 127 && len([]rune(s.query)) < 80 && !(w >= 0xd800 && w <= 0xdfff) {
			s.query += string(rune(w))
		} else {
			return true
		}
		h.key = ""
		s.sheet = 0
		a.refreshDesk(time.Now(), true)
		return true
	}
	repeat := l&(1<<30) != 0
	switch w {
	case vkEscape:
		if !repeat {
			if s.searching || s.query != "" && s.route <= 1 {
				a.deskAction("clearQuery")
			} else if len(s.folders) > 0 && s.route <= 1 {
				a.deskAction("goUp")
			} else if s.route != 0 {
				a.deskAction("backHome")
			} else {
				a.deskAction("collapse")
			}
		}
		return true
	case 8:
		if !s.searching && s.route <= 1 && len(s.folders) > 0 {
			if !repeat {
				a.deskAction("goUp")
			}
			return true
		}
	case 0x72: // F3 opens the preferred tool from home, overview or launcher.
		if !repeat {
			a.openPanel(true, false)
		}
		return true
	case 0x7A:
		if !repeat {
			a.deskAction("fit")
		}
		return true
	case 0x74:
		if !repeat && s.route <= 1 {
			a.deskAction("rescan")
		}
		return true
	case 'F':
		if keyboardActive(0x11) && s.route <= 1 {
			a.deskAction("search")
			return true
		}
	case vkTab:
		s.searching = false
	case vkReturn:
		if s.searching {
			if !repeat && len(s.filtered()) > 0 && len(h.scene) > 1 {
				_, _, _, start := s.pageData(h.scene[1].bounds)
				a.deskAction("launch/" + strconv.Itoa(start))
			}
			return true
		}
	case 32:
		if s.searching {
			return true
		}
	}
	return false
}

// Refresh only on explicit tab selection, re-entry or F5. Keep captions in memory only.
func openWindows() []deskEntry {
	var list []deskEntry
	next := proc(user32, "GetWindow")
	cloaked := proc(syscall.NewLazyDLL("dwmapi.dll"), "DwmGetWindowAttribute")
	seen := map[uintptr]bool{}
	for win := call(proc(user32, "GetTopWindow"), 0); win != 0 && !seen[win] && len(seen) < 4096; win = call(next, win, 2) {
		seen[win] = true
		if call(isWindowVisible, win) == 0 || call(getWindowLong, win, signed(gwlExStyle))&wsExToolWindow != 0 || isShellSurface(win) {
			continue
		}
		var pid, hidden uint32
		call(getWindowThread, win, uintptr(unsafe.Pointer(&pid)))
		if pid == 0 || uintptr(pid) == call(getCurrentPID) {
			continue
		}
		if cloaked.Find() == nil {
			call(cloaked, win, 14, uintptr(unsafe.Pointer(&hidden)), 4)
		}
		if hidden != 0 {
			continue
		}
		caption := strings.TrimSpace(windowText(win))
		if caption == "" {
			continue
		}
		list = append(list, deskEntry{caption, fmt.Sprintf("%d/%d", win, pid), "WIN", false})
	}
	return list
}
func raiseWindow(e deskEntry) bool {
	if e.Type != "WIN" {
		return false
	}
	var win uintptr
	var pid, now uint32
	if n, _ := fmt.Sscanf(e.Path, "%d/%d", &win, &pid); n != 2 || win == 0 || pid == 0 {
		return false
	}
	call(getWindowThread, win, uintptr(unsafe.Pointer(&now)))
	if now != pid || call(isWindowVisible, win) == 0 {
		return false
	}
	if call(isIconic, win) != 0 {
		call(proc(user32, "ShowWindowAsync"), win, 9)
	}
	return call(setForegroundWindow, win) != 0
}
