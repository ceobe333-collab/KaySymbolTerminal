package main

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestWorkViewportResponsive(t *testing.T) {
	checks := 0
	for _, sz := range [][2]int{{1024, 600}, {1280, 720}, {1366, 768}, {1600, 900}, {1920, 1080}, {2560, 1440}, {3440, 1440}, {3840, 2160}, {1080, 1920}} {
		for _, dpi := range []float64{1, 1.25, 1.5, 1.75, 2, 2.25, 2.5} {
			w, h := sz[0], sz[1]
			scale := min(dpi, float64(w)/1070, float64(h)/610)
			v := fitWorkViewport(w, h, scale)
			if v.x < 0 || v.y < int(math.Round(72*scale)) || v.x+v.w > w || v.y+v.h > h-int(math.Round(82*scale)) {
				t.Fatalf("outside desk %v %+v", sz, v)
			}
			for _, tilt := range []panelTilt{{}, {-.000026, .000046}, {.000026, -.000046}} {
				for _, b := range []box{{756, 16, 132, 42}, {387, 25, 302, 24}, memoComposeTitleEdit, memoComposeTimeEdit, inputEditor, outputEditor, insertKey, copyKey, categoryPrev, timerStepperBar} {
					x, y := b.x+b.w/2, b.y+b.h/2
					a, c := tilt.project(float64(x), float64(y))
					i, j := v.pointAt(v.x+int(a*v.scale), v.y+int(c*v.scale), tilt)
					if !b.inside(i, j) || absolute(x-i) > 1 || absolute(y-j) > 1 {
						t.Fatalf("size %v scale %.2f control %+v points %d/%d to %d/%d", sz, scale, b, x, y, i, j)
					}
					checks++
				}
			}
		}
	}
	t.Logf("Verified %d transformed control centers", checks)
}
func TestWorkChrome(t *testing.T) {
	m := previewShell()
	n := 0
	for _, sz := range [][2]int{{1070, 610}, {1280, 720}, {1366, 768}, {1536, 864}, {1600, 900}, {1920, 1080}, {2560, 1440}, {3840, 2160}, {3440, 1440}, {1080, 1920}} {
		m.w, m.h = sz[0], sz[1]
		for _, id := range []string{"events", "new", "edit", "world", "daily", "chrono", "deck", "library", "studio", "symbols", "convert", "settings"} {
			m.shell.tool = id
			for _, lang := range []bool{false, true} {
				m.en = lang
				if workTitle(id, lang) == "" {
					t.Fatal(id)
				}
				checkScene(t, m)
				targets := deskUI(m).targets()
				for _, k := range targets {
					if k.id == "buddy" || k.b.y >= 72 && k.b.y < m.h-82 {
						t.Fatal("inactive view can be clicked", k)
					}
				}
				if len(targets) != 15 {
					t.Fatal(id, len(targets))
				}
				n++
			}
		}
	}
	t.Logf("Verified %d full-screen tool layouts", n)
}
func TestToolDestinations(t *testing.T) {
	for k, v := range map[string]string{"route2": "events", "route3": "chrono", "route4": "deck", "mediaLibrary": "library", "library": "library", "new": "new", "edit": "edit", "studio": "studio", "symbols": "symbols", "settings": "settings", "convert": "convert", "buddy": "", "route5": "", "launch/0": ""} {
		if fullToolFor(k) != v {
			t.Fatalf("action %s", k)
		}
	}
	for _, h := range hotkeyActions {
		if h.ID == "buddy_action" {
			t.Fatal("retired hotkey")
		}
	}
}
func TestMotionPreservesTargetsAndSettles(t *testing.T) {
	m := previewShell()
	m.w, m.h = 1600, 900
	m.hover = "launch/2"
	m.shell.motion = surfaceMotion{start: m.now, hoverAt: m.now, flashAt: m.now, flash: "route0"}
	s := m.shell.motion
	hits := deskUI(m).targets()
	if m.lift(m.hover) != 0 || !s.moving(m.now, false) {
		t.Fatal("motion did not start")
	}
	for i := 0; i < 27; i++ {
		m.now = m.now.Add(16 * time.Millisecond)
		checkScene(t, m)
		if !slices.Equal(hits, deskUI(m).targets()) {
			t.Fatal("moving hit area")
		}
	}
	if s.moving(m.now, false) || m.lift(m.hover) != tileLiftHeight {
		t.Fatal("motion did not settle")
	}
	m.quiet = true
	if s.moving(s.start, true) || m.lift(m.hover) != 0 {
		t.Fatal("reduced motion")
	}
}
