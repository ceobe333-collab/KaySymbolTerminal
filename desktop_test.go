package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func sampleDesk() (time.Time, deskController, memoStore, preferences) {
	now := time.Date(2026, 12, 30, 14, 30, 0, 0, time.Local)
	s := memoStore{items: []memoEvent{
		{ID: "one", Title: "整理工作台测试记录", EventType: "工作", DueAt: now.Add(15 * time.Minute)},
		{ID: "two", Title: "复查磁带机播放进度", EventType: "工作", DueAt: now.Add(80 * time.Minute)},
		{ID: "three", Title: "导出本周的设计草稿", EventType: "个人", DueAt: now.Add(125 * time.Minute)},
	}}
	s.setTimerDurationMinutes(25)
	s.filter()
	return now, deskController{page: -1}, s, preferences{Theme: themeEndfield, Shortcut: defaultShortcut}
}
func TestSlotsRejectWithoutSideEffects(t *testing.T) {
	now := time.Now()
	for _, id := range []string{themeEndfield, themeRhineLab, "03", "", "unknown"} {
		deck := newTapeDeckState(id)
		if deck.currentCart().ThemeID != themeEndfield || resolvedTheme(id) != themeEndfield {
			t.Fatalf("unexpected %s", id)
		}
		deck.pausedPosMs = 17121
		deck.tapePos = .35
		deck.playing = true
		deck.volume = .4
		for _, reduced := range []bool{true, false} {
			for _, idx := range []int{-1, 1, 2, 3, 4, 5, 6, 120} {
				old := deck
				for range 100 {
					if name, ok := deck.requestLoad(idx, now, reduced); ok || name != "" {
						t.Fatal(idx)
					}
					deck.switchLoadedThemeReset(idx)
				}
				if !reflect.DeepEqual(deck, old) {
					t.Fatal("changed under reserved command")
				}
			}
			slots, b := deck.rackLayoutBoxes(now, reduced)
			for i, slot := range slots {
				if slot != 0 && deck.rackHitSlot(b[i].x+2, b[i].y+2, now, reduced) != -1 {
					t.Fatal("placeholder hit", slot)
				}
			}
		}
	}
}
func TestSharedTimerNeverCompletesTasks(t *testing.T) {
	now, d, m, p := sampleDesk()
	d.timerAction(&m, "preset0", now, true)
	d.timerAction(&m, "timer", now, true)
	if d.linked != "one" {
		t.Fatal("binding", d.linked)
	}
	m.advanceTimer(now.Add(7 * time.Second))
	d.goTo(&m, "two")
	for i := range 100 {
		p.BuddyMode = i % 3
		v := d.snapshot(&m, p, now)
		v.bar = i%2 == 0
		v.w = 1750
		v.h = 900
		v.tab = i % 3
		_ = deskUI(v)
		if v.timerText != "00:23" || v.task != m.items[0].Title {
			t.Fatal("view reset", v.task, v.timerText)
		}
	}
	d.timerAction(&m, "timer", now.Add(7*time.Second), true)
	m.advanceTimer(now.Add(70 * time.Second))
	d.timerAction(&m, "timer", now.Add(70*time.Second), true)
	if d.linked != "one" || !m.advanceTimer(now.Add(94*time.Second)) || m.advanceTimer(now.Add(95*time.Second)) || m.timer.completedCnt != 1 {
		t.Fatal("unexpected alert count or link")
	}
	for _, it := range m.items {
		if it.Done {
			t.Fatal("timer marked a task")
		}
	}
	d.timerAction(&m, "timer", now.Add(101*time.Second), false)
	if d.linked != "two" || m.timer.remaining != 30*time.Second {
		t.Fatal("new session did not rebind")
	}
}
func TestDesktopEventsStableID(t *testing.T) {
	now, d, m, _ := sampleDesk()
	m.filterIdx = 3
	d.goTo(&m, "two")
	due := m.items[1].DueAt
	if !d.mutate(&m, "later", now) || m.items[1].DueAt != due.Add(15*time.Minute) || m.filterIdx != 3 {
		t.Fatal("snooze")
	}
	if !d.mutate(&m, "done", now) || m.items[0].Done || !m.items[1].Done {
		t.Fatal("completed wrong item")
	}
	d.done = true
	if !d.mutate(&m, "done", now) || m.items[1].Done {
		t.Fatal("restore failed")
	}
	d.done = false
	d.goTo(&m, "one")
	if !d.mutate(&m, "later", now.Add(50*time.Minute)) || m.items[0].DueAt != now.Add(65*time.Minute) {
		t.Fatal("overdue snooze")
	}
}
func TestDesktopStorageAndBackup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	for _, p := range []string{preferencePath(), memosPath(), synthRecordingsPath(), tapesLibraryPath()} {
		if filepath.Dir(p) != filepath.Join(dir, previewDir) {
			t.Fatal("old data directory", p)
		}
		if err := writeDocument(p, []byte(`{"n":1}`)); err != nil {
			t.Fatal(err)
		}
		if err := writeDocument(p, []byte(`{"n":2}`)); err != nil {
			t.Fatal(err)
		}
		v, err := os.ReadFile(p + ".bak")
		if err != nil || string(v) != `{"n":1}` {
			t.Fatal("backup", err)
		}
		if writeDocument(p, []byte("bad")) == nil {
			t.Fatal("corrupt write accepted")
		}
		v, _ = os.ReadFile(p)
		if string(v) != `{"n":2}` {
			t.Fatal("damaged current file")
		}
	}
	if err := os.WriteFile(preferencePath(), []byte(`{"theme":"rhinelab","buddy_mode":2,"recent":["📚"]}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := loadPreferences(false)
	if cfg.Theme != themeEndfield || cfg.BuddyMode != 2 || !slices.Equal(cfg.History, []string{"📚"}) {
		t.Fatal("preference fallback")
	}
	if err := saveDocument(filepath.Join(memosPath(), "fail.json"), cfg); err == nil || storeIssues() == "" {
		t.Fatal("hidden storage failure")
	}
	delete(unsaved, filepath.Join(memosPath(), "fail.json"))
}
func TestMediaIdentityOnReorder(t *testing.T) {
	s := newTapeDeckState(themeEndfield)
	s.customLib.Items = []customTrackEntry{{"x", themeEndfield, "X", "", "x.wav", 40}, {"y", themeEndfield, "Y", "", "y.wav", 26}}
	s.selectTrack(len(s.tracksForCart(0)) - 1)
	s.pausedPosMs = 4137
	s.customLib.Items[0], s.customLib.Items[1] = s.customLib.Items[1], s.customLib.Items[0]
	s.relocatePlaying("y")
	if s.currentTrack().ID != "y" || s.currentPosMs() != 4137 {
		t.Fatal("queue change reset track")
	}
}
func TestTimeZonesAcrossSeasons(t *testing.T) {
	for _, c := range worldCityCatalog {
		if c.ID != "local" {
			if name := cityAreas[c.ID]; name == "" {
				t.Fatal(c.ID)
			} else if _, e := time.LoadLocation(name); e != nil {
				t.Fatal(e)
			}
		}
	}
	for mon, diff := range map[time.Month]int{time.January: -300, time.July: -240} {
		_, got := cityLocalTime(worldCity{ID: "nyc"}, time.Date(2026, mon, 20, 12, 0, 0, 0, time.UTC))
		if got != diff {
			t.Fatalf("NYC %d %d", mon, got)
		}
	}
}
func checkScene(t *testing.T, v deskVM) {
	t.Helper()
	scene := deskUI(v)
	targets := scene.targets()
	err := func(s string, data any) {
		t.Fatalf("size %dx%d tab %d bar %v · %s %+v", v.w, v.h, v.tab, v.bar, s, data)
	}
	for i, layer := range scene {
		b := layer.bounds
		if b.x < 0 || b.y < 0 || b.x+b.w > v.w || b.y+b.h > v.h {
			err("layer", b)
		}
		for _, earlier := range scene[:i] {
			q := earlier.bounds
			if q.x < b.x+b.w && b.x < q.x+q.w && q.y < b.y+b.h && b.y < q.y+q.h {
				err("layer overlap", b)
			}
		}
		for _, p := range layer.paint {
			r := p.b
			if p.kind == 't' || p.kind == 'r' {
				if r.w < 1 || r.h < 1 || r.x < 0 || r.y < 0 || r.x+r.w > b.w || r.y+r.h > b.h {
					err("primitive", p)
				}
			}
		}
	}
	for i, k := range targets {
		b := k.b
		if b.w < 40 || b.h < 40 || b.x < 0 || b.y < 0 || b.x+b.w > v.w || b.y+b.h > v.h {
			err("target", k)
		}
		for _, earlier := range targets[:i] {
			q := earlier.b
			if k.id == earlier.id || q.x < b.x+b.w && b.x < q.x+q.w && q.y < b.y+b.h && b.y < q.y+q.h {
				err("target overlap", []deskHit{earlier, k})
			}
		}
		if scene.hitAt(b.x+b.w/2, b.y+b.h/2).id != k.id {
			err("center miss", k)
		}
		if deskStep(targets, k.id, false) != targets[(i+1)%len(targets)].id || deskStep(targets, k.id, true) != targets[(i+len(targets)-1)%len(targets)].id {
			err("tab order", k)
		}
		if strings.HasPrefix(k.id, "theme") {
			err("unavailable theme", k)
		}
	}
}
func TestLayoutBreakpointsAndTargets(t *testing.T) {
	now, d, m, p := sampleDesk()
	for i := range 14 {
		m.items = append(m.items, memoEvent{ID: fmt.Sprint(i), Title: strings.Repeat("标题", 80), DueAt: now})
	}
	v := d.snapshot(&m, p, now)
	n := 0
	for _, wh := range [][2]int{{620, 550}, {720, 560}, {960, 580}, {1093, 583}, {1119, 760}, {1120, 649}, {1120, 650}, {1366, 720}, {1536, 824}, {1599, 800}, {1600, 840}, {1707, 920}, {1920, 1040}, {2560, 1392}, {3840, 2080}} {
		v.w, v.h = wh[0], wh[1]
		for lang := range 2 {
			v.en = lang == 1
			for tab := range 3 {
				v.tab = tab
				for media := range 2 {
					v.hasTrack = media == 1
					v.playing = v.hasTrack
					checkScene(t, v)
					n++
				}
			}
		}
	}
	for _, small := range []bool{false, true} {
		v.bar = true
		v.small = small
		v.w = 370
		v.h = 298
		if small {
			v.w, v.h = 342, 190
		}
		for lang := range 2 {
			v.en = lang == 1
			for media := range 2 {
				v.hasTrack = media == 1
				checkScene(t, v)
				n++
			}
		}
	}
	t.Logf("Verified %d geometry cases", n)
}
func TestNoSourceNoPlayback(t *testing.T) {
	now, d, s, p := sampleDesk()
	v := d.snapshot(&s, p, now)
	v.w, v.h = 1920, 1080
	for _, b := range []bool{false, true} {
		v.bar = b
		if b {
			v.w, v.h = 370, 298
		}
		v.hasTrack = false
		ok := false
		for _, key := range deskUI(v).targets() {
			if key.id == "play" || key.id == "prev" || key.id == "next" || key.id == "seek" {
				t.Fatal(key.id)
			}
			if key.id == "import" {
				ok = true
			}
		}
		if !ok {
			t.Fatal("no import action")
		}
	}
}

func TestClassicResetAndBarSelection(t *testing.T) {
	now, d, s, p := sampleDesk()
	d.timerAction(&s, "timer", now, true)
	s.advanceTimer(now.Add(3 * time.Second))
	d.goTo(&s, "two")
	b := d.snapshotView(&s, p, now, true)
	if b.task != s.items[0].Title || len(b.tasks) > 0 {
		t.Fatal("bar lost the active ID or rebuilt the workbench")
	}
	s.setTimerDurationSeconds(900)
	if d.snapshot(&s, p, now).task != s.items[1].Title || d.attached {
		t.Fatal("classic duration change retained old ID")
	}
	d.timerAction(&s, "timer", now, true)
	if d.linked != "two" {
		t.Fatal("timer did not rebind")
	}
}
func TestEndfieldStartupHasNoSecondBank(t *testing.T) {
	s := newSynthState()
	if s.themeID != themeEndfield || s.banks[1] != (synthThemeBank{}) {
		t.Fatal("reserved bank initialized")
	}
}
