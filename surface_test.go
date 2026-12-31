package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func previewShell() deskVM {
	now, d, s, p := sampleDesk()
	now = now.AddDate(0, 0, 1).Add(23 * time.Second)
	for i, v := range []string{"复核桌面交互流程", "整理视觉参考", "导出动效样片"} {
		s.items[i].Title = v
		s.items[i].DueAt = s.items[i].DueAt.AddDate(0, 0, 1)
	}
	m := d.snapshot(&s, p, now)
	m.shell = &surfaceState{registered: true}
	for _, v := range []string{"桌面", "文档", "下载", "图片", "音乐", "视频", "用户目录", "收藏夹", "公共桌面"} {
		m.shell.items = append(m.shell.items, deskEntry{v, "", fmt.Sprint("P", len(m.shell.items)), true})
	}
	return m
}
func TestSurfaceGeometry(t *testing.T) {
	m := previewShell()
	n := 0
	for _, wh := range [][2]int{{1070, 610}, {1093, 615}, {1120, 650}, {1190, 630}, {1280, 720}, {1366, 768}, {1440, 900}, {1536, 864}, {1600, 900}, {1920, 1080}, {2560, 1440}, {3440, 1440}, {3840, 2160}, {1080, 1920}} {
		m.w, m.h = wh[0], wh[1]
		for route := range 6 {
			m.shell.route = route
			for lang := range 2 {
				m.en = lang == 1
				for state := range 3 {
					m.hasTrack = state == 1
					m.playing = m.hasTrack
					m.shell.searching = state == 2
					m.shell.windowed = state != 0
					checkScene(t, m)
					n++
				}
			}
		}
	}
	t.Logf("Verified %d full desktop cases", n)
}
func TestSurfaceLaunchPages(t *testing.T) {
	m := previewShell()
	s := m.shell
	for i := range 319 {
		s.items = append(s.items, deskEntry{fmt.Sprintf("App %d", i), "", "APP", false})
	}
	s.query = "  APP 1 "
	if len(s.filtered()) != 111 {
		t.Fatal("filter")
	}
	m.w, m.h = 1070, 610
	for _, route := range []int{0, 1} {
		s.route = route
		b := deskUI(m)[1].bounds
		for _, p := range []int{-1, 0, 3, 10000} {
			s.sheet = p
			items, page, pages, start := s.pageData(b)
			if page < 0 || page >= pages || len(items) == 0 || start+len(items) > 111 {
				t.Fatal("invalid page")
			}
			checkScene(t, m)
		}
	}
	s.query = "missing symbol"
	checkScene(t, m)
	if len(s.filtered()) != 0 {
		t.Fatal("empty")
	}
}
func TestSurfacePreservesFocus(t *testing.T) {
	now, d, s, p := sampleDesk()
	d.timerAction(&s, "timer", now, true)
	s.advanceTimer(now.Add(45 * time.Second))
	d.goTo(&s, "two")
	for i := range 5 {
		m := d.snapshot(&s, p, now)
		m.shell = &surfaceState{route: i}
		m.w, m.h = 1440, 900
		if len(deskUI(m)) < 3 || m.task != s.items[0].Title || m.timerText != "24:15" {
			t.Fatal("lost state", i)
		}
	}
}
func TestSurfaceViews(t *testing.T) {
	root := os.Getenv("KAY_LAYOUT_DIR")
	if root == "" {
		return
	}
	m := previewShell()
	for i, wh := range [][3]int{{1600, 900, 0}, {1070, 610, 0}, {1920, 1080, 2}, {1536, 864, 1}, {1366, 768, 3}, {1366, 768, 4}, {1920, 1080, 0}} {
		m.w, m.h = wh[0], wh[1]
		m.shell.route = wh[2]
		if i == 6 {
			m.tasks = nil
			m.task = "自由专注"
			m.timerText = "25:00"
		}
		data := renderDeskProof(m)
		if !strings.Contains(data, "返回 Windows") {
			t.Fatal(i)
		}
		if err := os.WriteFile(filepath.Join(root, fmt.Sprint("home", i, ".svg")), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
}
func TestShellSources(t *testing.T) {
	m := previewShell()
	n := 0
	for _, wh := range [][2]int{{1070, 610}, {1280, 660}, {1600, 900}, {1920, 1080}, {2560, 1440}} {
		m.w, m.h = wh[0], wh[1]
		for route := range 2 {
			m.shell.route = route
			for src := range 4 {
				m.shell.source = src
				for mode := range 3 {
					if mode == 1 {
						m.shell.folders = []string{"Desktop", "Pictures"}
					} else {
						m.shell.folders = nil
					}
					if mode == 2 {
						m.shell.query = "not found"
					} else {
						m.shell.query = ""
					}
					checkScene(t, m)
					n++
				}
			}
		}
	}
	t.Logf("Verified %d launcher cases", n)
}
