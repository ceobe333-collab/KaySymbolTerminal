package main

import (
	"fmt"
	"slices"
	"time"
)

// This controller stores only presentation and the stable ID of a focus session.
// The existing memoStore and tapeDeckState own the clock and transport.
type deskController struct {
	selected, linked string
	page, tab        int
	done, attached   bool
	notice           string
	noticeUntil      time.Time
}

func (d *deskController) flash(now time.Time, text string) {
	d.notice = text
	d.noticeUntil = now.Add(4 * time.Second)
}
func (d *deskController) list(m *memoStore) []int {
	result := make([]int, 0, len(m.items))
	for i := range m.items {
		if m.items[i].Done == d.done {
			result = append(result, i)
		}
	}
	slices.SortStableFunc(result, func(i, j int) int {
		a, b := m.items[i], m.items[j]
		if d.done {
			return b.CompletedAt.Compare(a.CompletedAt)
		}
		return a.DueAt.Compare(b.DueAt)
	})
	return result
}
func eventByID(m *memoStore, id string) *memoEvent {
	if id != "" {
		for i := range m.items {
			if m.items[i].ID == id {
				return &m.items[i]
			}
		}
	}
	return nil
}
func (d *deskController) current(m *memoStore) *memoEvent {
	if v := eventByID(m, d.selected); v != nil && v.Done == d.done {
		return v
	}
	ids := d.list(m)
	d.selected = ""
	if len(ids) > 0 {
		d.selected = m.items[ids[0]].ID
		return &m.items[ids[0]]
	}
	return nil
}
func (d *deskController) next(m *memoStore) *memoEvent {
	if !d.done {
		return d.current(m)
	}
	var best *memoEvent
	for i := range m.items {
		v := &m.items[i]
		if !v.Done && (best == nil || v.DueAt.Before(best.DueAt)) {
			best = v
		}
	}
	return best
}
func (d *deskController) timerAction(m *memoStore, cmd string, now time.Time, reduced bool) bool {
	t := &m.timer
	switch cmd {
	case "timer":
		if !t.stopwatchMode && !t.running && (!d.attached || t.remaining == 0 || t.remaining == t.totalDuration) {
			d.linked = ""
			if it := d.next(m); it != nil {
				d.linked = it.ID
			}
			d.attached = true
		}
		m.toggleTimerStartPause(now, reduced)
	case "reset":
		if !m.triggerTimerResetOrLap(now, reduced) {
			d.attached = false
			d.linked = ""
		}
	default:
		if t.running || t.stopwatchMode {
			return false
		}
		for i, n := range timerPresetsSec {
			if cmd == fmt.Sprint("preset", i) {
				m.setTimerDurationSeconds(n)
				d.attached = false
				d.linked = ""
				return true
			}
		}
		return false
	}
	return true
}
func (d *deskController) linkLabel(m *memoStore, fallback, free, removed string) string {
	t := &m.timer
	if !d.attached || t.stopwatchMode {
		return fallback
	}
	if d.linked == "" {
		return free
	}
	it := eventByID(m, d.linked)
	if it == nil {
		return removed
	}
	return it.Title
}
func (d *deskController) mutate(m *memoStore, command string, now time.Time) bool {
	it := d.current(m)
	if it == nil {
		return false
	}
	savedFilter := m.filterIdx
	m.filterIdx = 0
	defer func() { m.filterIdx = savedFilter; m.filter() }()
	if !m.filterKeepID(it.ID) {
		return false
	}
	switch command {
	case "done":
		if _, ok := m.toggleDoneSelected(now); !ok {
			return false
		}
		d.selected = ""
	case "later":
		if !m.snoozeSelected(time.Minute*15, now) {
			return false
		}
	default:
		return false
	}
	return true
}
func (d *deskController) goTo(m *memoStore, id string) {
	if it := eventByID(m, id); it != nil {
		d.selected = id
		d.done = it.Done
	}
}

type deskVM struct {
	lyricLine                                                                                             string
	shell                                                                                                 *surfaceState
	en, small, bar                                                                                        bool
	w, h, tab                                                                                             int
	hover, press, key                                                                                     string
	now                                                                                                   time.Time
	timing, paused, finished, watch, playing, hasTrack, hasLyrics, quiet, fixed, ejected, muted, showDone bool
	timerText, task, next, selectedID, track, artist, shortcut, notice                                    string
	mode, pos, lenMS, volume, preset, count, pet                                                          int
	progress                                                                                              float64
	tasks                                                                                                 []memoEvent
	page                                                                                                  int
}

func (m deskVM) tr(zh, en string) string {
	if m.en {
		return en
	}
	return zh
}
func (m deskVM) timerButton() string {
	if m.timing {
		return m.tr("暂停", "Pause")
	}
	if m.paused {
		return m.tr("继续", "Resume")
	}
	if m.watch {
		return m.tr("开始秒表", "Start")
	}
	if m.finished {
		return m.tr("再来一轮", "Again")
	}
	return m.tr("启动专注", "Focus")
}
func (m deskVM) playText() string {
	if !m.hasTrack {
		return m.tr("导入音频", "Import")
	}
	if m.ejected {
		return m.tr("装入播放", "Load & play")
	}
	if m.playing {
		return m.tr("暂停", "Pause")
	}
	return m.tr("播放", "Play")
}
func (m deskVM) deckAction() string {
	if !m.hasTrack {
		return "import"
	}
	return "play"
}
func (m deskVM) timerStateText() string {
	if m.watch {
		return m.tr("秒表", "STOPWATCH")
	}
	if m.timing {
		return m.tr("专注中", "IN FOCUS")
	}
	if m.paused {
		return m.tr("已暂停", "PAUSED")
	}
	if m.finished {
		return m.tr("本轮结束", "TIME UP")
	}
	return m.tr("准备专注", "READY")
}
func (d *deskController) snapshot(store *memoStore, prefs preferences, now time.Time) deskVM {
	return d.snapshotView(store, prefs, now, false)
}
func (d *deskController) snapshotView(store *memoStore, prefs preferences, now time.Time, bar bool) deskVM {
	m := deskVM{now: now, tab: d.tab, pet: prefs.BuddyMode, quiet: prefs.ReduceMotion, fixed: prefs.FixedLyrics, hasLyrics: !prefs.HideBuddyLyrics, en: prefs.Language == "en", shortcut: prefs.Shortcut.String(), showDone: d.done, page: d.page}
	if now.Before(d.noticeUntil) {
		m.notice = d.notice
	}
	if issue := storeIssues(); issue != "" {
		m.notice = m.tr("尚未保存 · ", "Unsaved · ") + issue
	}
	m.next = m.tr("自由专注", "Free focus")
	if event := d.next(store); event != nil {
		m.next = event.Title
	}
	if !bar {
		d.current(store)
		m.selectedID = d.selected
		for _, j := range d.list(store) {
			m.tasks = append(m.tasks, store.items[j])
		}
	}
	t := store.timer
	if !t.running && (t.stopwatchMode || t.remaining == t.totalDuration) {
		d.attached = false
		d.linked = ""
	}
	m.watch = t.stopwatchMode
	m.timing = t.running
	m.count = t.completedCnt
	m.finished = !t.stopwatchMode && !t.running && t.remaining <= 0
	m.paused = !t.running && !m.finished && ((t.stopwatchMode && t.elapsed > 0) || (!t.stopwatchMode && t.remaining < t.totalDuration))
	m.preset = t.presetSec
	m.timerText = formatTimerClock(t.remaining)
	if t.totalDuration > 0 {
		m.progress = clamp01(1 - float64(t.remaining)/float64(t.totalDuration))
	}
	m.task = d.linkLabel(store, m.next, m.tr("自由专注", "Free focus"), m.tr("原事项已删除", "Task removed"))
	if m.watch {
		m.timerText = formatTimerClock(t.elapsed.Truncate(time.Second))
		m.progress = float64(int(t.elapsed.Seconds())%60) / 60
		m.task = fmt.Sprintf(m.tr("秒表  /  已记 %d 圈", "Stopwatch  /  %d laps"), len(t.laps))
	}
	return m
}
func deskSize(w, h int) int {
	if w < 1120 || h < 650 {
		return 1
	}
	if w < 1600 {
		return 2
	}
	return 3
}
func deskClock(ms int) string { s := max(ms, 0) / 1000; return fmt.Sprintf("%02d:%02d", s/60, s%60) }
func (m deskVM) dateLabel() string {
	if m.en {
		return m.now.Format("Mon, 02 Jan")
	}
	return m.now.Format("01 月 02 日") + "   周" + string([]rune("日一二三四五六")[m.now.Weekday()])
}
func (m deskVM) shortTimerText() string {
	if m.timing {
		return m.tr("暂停计时", "Pause timer")
	}
	if m.paused {
		return m.tr("继续计时", "Resume")
	}
	return m.timerButton()
}
func (m deskVM) shortAudioText() string {
	if m.playing {
		return m.tr("暂停播放", "Pause audio")
	}
	return m.playText()
}
