package main

import (
	"fmt"
	"math"
	"strings"
)

// A single layout supplies paint instructions, mouse targets and focus order.
// Coordinates on each surface are DIPs. No Win32 handles or per-view timers here.
type deskOp struct {
	kind               byte
	b                  box
	c                  color
	txt                string
	font, weight, side int
	amount             float64
}
type deskHit struct {
	b  box
	id string
}
type deskLayer struct {
	bounds            box
	paint             []deskOp
	hits              []deskHit
	hover, press, key string
}
type deskScene []deskLayer

var (
	kVoid  = rgb(14, 17, 21)
	kBase  = rgb(22, 25, 29)
	kEdge  = rgb(55, 62, 69)
	kPanel = rgb(28, 32, 37)
	kSlot  = rgb(18, 21, 25)
	kKey   = rgb(44, 50, 57)
	kDown  = rgb(74, 80, 86)
	kDim   = rgb(142, 155, 167)
	kFog   = rgb(182, 194, 201)
	kWhite = rgb(240, 243, 241)
	kGold  = rgb(245, 190, 68)
	kHot   = rgb(255, 218, 120)
	kCyan  = rgb(111, 212, 216)
)

func newLayer(m deskVM, b box) deskLayer {
	d := deskLayer{bounds: b, hover: m.hover, press: m.press, key: m.key}
	d.rect(0, 0, b.w, b.h, kEdge)
	d.rect(1, 1, b.w-2, b.h-2, kPanel)
	return d
}
func (d *deskLayer) rect(x, y, w, h int, c color) {
	if w > 0 && h > 0 {
		d.paint = append(d.paint, deskOp{kind: 'r', b: box{x, y, w, h}, c: c})
	}
}
func (d *deskLayer) line(x, y, u, v int, weight float64, c color) {
	d.paint = append(d.paint, deskOp{kind: 'l', b: box{x, y, u, v}, c: c, amount: weight})
}
func (d *deskLayer) circle(x, y, r int, c color) {
	d.paint = append(d.paint, deskOp{kind: 'c', b: box{x, y, r, 0}, c: c})
}
func (d *deskLayer) ring(x, y, r, width int, c color, progress float64) {
	d.paint = append(d.paint, deskOp{kind: 'a', b: box{x, y, r, width}, c: c, amount: progress})
}
func (d *deskLayer) text(s string, x, y, w, h, sz, wt, side int, c color) {
	if w > 0 && s != "" {
		d.paint = append(d.paint, deskOp{kind: 't', txt: s, b: box{x, y, w, h}, c: c, font: sz, weight: wt, side: side})
	}
}
func (d *deskLayer) hit(id string, b box) {
	if id != "" {
		d.hits = append(d.hits, deskHit{b, id})
	}
}
func (d *deskLayer) keyBox(id, label string, x, y, w, h int, mode int) {
	d.hit(id, box{x, y, w, h})
	bg, fg, top := kKey, kWhite, kEdge
	switch mode {
	case 1:
		bg, fg, top = kGold, kVoid, kHot
	case 2:
		bg, fg, top = rgb(56, 48, 33), kGold, kGold
	case 3:
		bg, fg, top = kSlot, kFog, kEdge
	}
	if id == "" {
		bg, fg, top = kBase, kDim, kBase
		if mode == 2 {
			fg = kGold
			top = kGold
		}
	}
	if id != "" && (d.hover == id || d.key == id) {
		bg, top = rgb(62, 70, 81), kCyan
		fg = kWhite
		if mode == 1 {
			bg, fg = kHot, kVoid
		}
	}
	if id != "" && d.press == id {
		bg, fg = kDown, kWhite
		y += 2
		h -= 2
	}
	d.rect(x, y, w, h, kVoid)
	d.rect(x, y, w, h-2, bg)
	d.rect(x, y, w, 1, top)
	if d.key == id && id != "" {
		d.rect(x, y+h-4, w, 2, kCyan)
	}
	d.text(label, x+3, y-1, w-6, h, 14, 650, 1, fg)
}
func (d *deskLayer) logo(x, y int) {
	for i := 0; i < 8; i++ {
		d.line(x+10+i, y, x+i, y+24, 1.3, kGold)
		d.line(x+19+i, y+8, x+12+i, y+24, 1.3, kWhite)
	}
	d.rect(x+22, y, 8, 4, kGold)
}
func (d *deskLayer) title(n, t, tag string) {
	w := d.bounds.w
	d.rect(0, 0, 4, 52, kGold)
	d.text(n, 19, 0, 28, 52, 14, 700, 0, kGold)
	d.text(t, 52, 0, w-164, 52, 19, 700, 0, kWhite)
	d.text(tag, w-115, 0, 96, 52, 13, 650, 2, kDim)
	d.rect(16, 51, w-32, 1, kEdge)
}
func (s deskScene) targets() []deskHit {
	out := []deskHit{}
	for _, l := range s {
		for _, v := range l.hits {
			v.b.x += l.bounds.x
			v.b.y += l.bounds.y
			out = append(out, v)
		}
	}
	return out
}
func (s deskScene) hitAt(x, y int) deskHit {
	for _, l := range s {
		if l.bounds.inside(x, y) {
			for _, v := range l.hits {
				if v.b.inside(x-l.bounds.x, y-l.bounds.y) {
					v.b.x += l.bounds.x
					v.b.y += l.bounds.y
					return v
				}
			}
		}
	}
	return deskHit{}
}
func slotMode(b bool) int {
	if b {
		return 2
	}
	return 0
}
func deskUI(m deskVM) deskScene {
	if m.shell != nil {
		return shellScene(m)
	}
	if m.bar {
		return deskScene{deskBar(m)}
	}
	columns := deskSize(m.w, m.h)
	side, gap := max(14, (m.w-1560)/2), 16
	w := m.w - 2*side
	h := min(688, m.h-168)
	y := (m.h-h)/2 - 2
	top := newLayer(m, box{side, y - 70, w, 58})
	top.rect(1, 1, w-2, 56, kBase)
	top.logo(16, 17)
	top.text("KAYDECK", 58, 3, 125, 30, 20, 800, 0, kWhite)
	top.text("END-01  /  "+m.tr("终末地", "ENDFIELD"), 58, 29, 140, 21, 12, 600, 0, kGold)
	if columns == 1 {
		bw := min((w-305)/3, 120)
		for i, label := range []string{m.tr("事项", "Tasks"), m.tr("专注", "Focus"), m.tr("播放", "Audio")} {
			top.keyBox(fmt.Sprint("tab", i), label, 174+i*(bw+6), 9, bw, 40, slotMode(m.tab == i))
		}
	} else {
		top.text(m.dateLabel(), 193, 0, 148, 58, 15, 550, 0, kFog)
		top.text(m.now.Format("15:04"), 341, 0, 110, 58, 29, 650, 0, kWhite)
		if columns == 2 {
			top.keyBox("tab1", m.tr("专注", "Focus"), w-340, 9, 99, 40, slotMode(m.tab != 2))
			top.keyBox("tab2", m.tr("播放", "Audio"), w-235, 9, 99, 40, slotMode(m.tab == 2))
		} else {
			top.text(m.tr("桌面工作台", "DESKTOP WORKBENCH")+"     /     "+appVersion, w-470, 0, 324, 58, 14, 500, 2, kDim)
		}
	}
	top.keyBox("collapse", m.tr("收起", "Close")+"   Esc", w-110, 9, 100, 40, 3)
	s := deskScene{top}
	add := func(which, x, cw int) {
		b := box{x, y, cw, h}
		switch which {
		case 0:
			s = append(s, taskLayer(m, b))
		case 1:
			s = append(s, focusLayer(m, b))
		case 2:
			s = append(s, mediaLayer(m, b))
		}
	}
	switch columns {
	case 3:
		outer := (w - 2*gap) * 31 / 100
		add(0, side, outer)
		add(1, side+outer+gap, w-2*(outer+gap))
		add(2, side+w-outer, outer)
	case 2:
		left := (w - gap) * 46 / 100
		add(0, side, left)
		right := 1
		if m.tab == 2 {
			right = 2
		}
		add(right, side+left+gap, w-left-gap)
	default:
		cw := min(w, 760)
		add(m.tab, side+(w-cw)/2, cw)
	}
	bottom := newLayer(m, box{side, y + h + 10, w, 68})
	bottom.rect(1, 1, w-2, 66, kBase)
	keys := []struct{ id, label string }{
		{"world", m.tr("世界时钟", "Clocks")}, {"daily", m.tr("日常提醒", "Habits")}, {"symbols", m.tr("符号", "Symbols")}, {"convert", m.tr("简繁转换", "Text")}, {"studio", m.tr("创作", "Studio")}, {"library", m.tr("曲库", "Library")}, {"settings", m.tr("设置", "Settings")},
	}
	width := min(108, (w-18)/len(keys)-5)
	if width < 88 {
		keys[0].label = m.tr("时钟", "Clocks")
		keys[1].label = m.tr("日常", "Daily")
		keys[3].label = m.tr("简繁", "Text")
	}
	for i, k := range keys {
		bottom.keyBox(k.id, k.label, 10+i*(width+5), 14, width, 40, 0)
	}
	start := 10 + len(keys)*(width+5) + 12
	if w-start > 140 {
		bottom.text(m.tr("快捷输入", "Symbols")+"    /    "+m.shortcut, start, 10, w-start-18, 24, 14, 600, 2, kFog)
		bottom.text("KAYDECK    /    "+appVersion, start, 34, w-start-18, 21, 13, 500, 2, kDim)
	}
	if m.notice != "" {
		top.rect(53, 2, 116, 54, kBase)
		top.text(m.notice, 56, 3, 111, 52, 13, 650, 0, kGold)
		if columns > 1 && w >= 960 {
			top.rect(52, 1, w-412, 56, kBase)
			top.text(m.notice, 57, 2, w-425, 54, 15, 600, 0, kGold)
		}
	}
	s = append(s, bottom)
	return s
}
func deskBar(m deskVM) deskLayer {
	d := newLayer(m, box{0, 0, m.w, m.h})
	w := m.w
	d.rect(1, 1, w-2, 3, kGold)
	d.logo(16, 16)
	d.text("KAYDECK", 56, 7, 98, 38, 16, 800, 0, kWhite)
	d.text("END-01", 154, 7, 65, 38, 12, 650, 0, kDim)
	d.keyBox("expand", m.tr("工作台", "Open"), w-137, 8, 82, 40, 3)
	d.keyBox("hide", "–", w-50, 8, 40, 40, 3)
	d.rect(14, 54, w-28, 1, kEdge)
	if m.small {
		d.text(m.timerText, 15, 57, w-136, 55, 36, 700, 0, kWhite)
		d.text(m.now.Format("15:04")+"   /   "+m.task, 16, 105, w-32, 27, 14, 550, 0, kFog)
		d.keyBox("timer", m.shortTimerText(), w-122, 66, 108, 40, 1)
		d.keyBox(m.deckAction(), m.shortAudioText(), 14, 138, 108, 40, 0)
		label := m.track
		if !m.hasTrack {
			label = m.tr("本地播放", "Local audio")
		}
		d.text(label, 135, 138, w-149, 40, 14, 500, 0, kFog)
	} else {
		d.text(m.now.Format("15:04"), 16, 57, 140, 59, 42, 720, 0, kWhite)
		d.text(m.dateLabel(), 148, 60, w-166, 54, 15, 600, 2, kFog)
		d.hit("openTasks", box{12, 115, w - 24, 42})
		d.rect(14, 116, w-28, 40, kSlot)
		d.rect(14, 116, 3, 40, kCyan)
		d.text(m.task, 27, 115, w-92, 42, 15, 600, 0, kWhite)
		d.text(m.tr("事项", "Tasks"), w-78, 115, 52, 42, 13, 600, 2, kCyan)
		d.text(m.timerText, 15, 160, 147, 53, 32, 700, 0, kGold)
		d.text(m.timerStateText(), 16, 201, 150, 24, 14, 550, 0, kFog)
		d.keyBox("timer", m.shortTimerText(), w-179, 173, 106, 44, 1)
		d.keyBox("reset", m.tr("复位", "Reset"), w-67, 173, 53, 44, 0)
		d.rect(14, 231, w-28, 1, kEdge)
		label := m.track
		if !m.hasTrack {
			label = m.tr("本地播放", "Local audio")
		}
		d.text(label, 16, 236, w-153, 32, 15, 600, 0, kWhite)
		info := deskClock(m.pos) + "   /   " + deskClock(m.lenMS)
		if !m.hasTrack {
			info = m.tr("尚未选择音源", "No file selected")
		}
		d.text(info, 16, 262, w-154, 23, 13, 500, 0, kFog)
		d.keyBox(m.deckAction(), m.shortAudioText(), w-124, 242, 110, 42, 0)
	}
	if m.notice != "" {
		d.rect(8, 8, w-148, 42, kPanel)
		d.text(m.notice, 13, 8, w-155, 42, 13, 600, 0, kGold)
	}
	return d
}
func taskLayer(m deskVM, b box) deskLayer {
	d := newLayer(m, b)
	w, h := b.w, b.h
	d.title("01", m.tr("事项", "Tasks"), fmt.Sprintf("%02d    /    LIST", len(m.tasks)))
	bw := (w - 141) / 2
	d.keyBox("todo", m.tr("待办", "To do"), 16, 62, bw, 40, slotMode(!m.showDone))
	d.keyBox("archive", m.tr("已完成", "Done"), 21+bw, 62, bw, 40, slotMode(m.showDone))
	d.keyBox("new", m.tr("+  新建", "+  New"), w-111, 62, 95, 40, 0)
	per := max(1, (h-236)/68)
	pages := max(1, (len(m.tasks)+per-1)/per)
	page := clamp(m.page, 0, pages-1)
	if m.page < 0 {
		for i, t := range m.tasks {
			if t.ID == m.selectedID {
				page = i / per
				break
			}
		}
	}
	if len(m.tasks) == 0 {
		main, sub := m.tr("暂无待办事项", "No pending tasks"), m.tr("新建一件事，或直接开始专注。", "Add a task or start a free focus session.")
		if m.showDone {
			main, sub = m.tr("还没有已完成的事项", "No completed tasks"), m.tr("手动完成的事项会保留在这里。", "Tasks appear here when you complete them.")
		}
		mid := h / 2
		for i := 0; i < 3; i++ {
			d.rect(w/2-29, mid-47+i*11, 7, 6, kGold)
			d.rect(w/2-16, mid-47+i*11, 42-i*7, 6, kEdge)
		}
		d.text(main, 18, mid-8, w-36, 32, 18, 650, 1, kWhite)
		d.text(sub, 10, mid+25, w-20, 26, 14, 500, 1, kFog)
	}
	onPage := false
	for i := 0; i < per && i+page*per < len(m.tasks); i++ {
		t := m.tasks[page*per+i]
		id := "item/" + t.ID
		y := 114 + i*68
		selected := m.selectedID == t.ID
		bg, fg := kSlot, kFog
		if selected {
			onPage = true
			bg, fg = rgb(53, 46, 33), kHot
		}
		if id == m.hover || id == m.key {
			bg = kKey
		}
		d.hit(id, box{16, y, w - 32, 61})
		d.rect(16, y, w-32, 61, bg)
		if selected {
			d.rect(16, y, 4, 61, kGold)
		}
		if id == m.key {
			d.rect(w-20, y, 4, 61, kCyan)
		}
		d.text(t.Title, 31, y+3, w-64, 30, 16, 640, 0, kWhite)
		tag := t.DueAt.Local().Format("01/02   15:04")
		if !m.showDone && t.DueAt.Before(m.now) {
			tag += "  ·  " + m.tr("逾期", "Overdue")
			fg = kHot
		}
		d.text(tag, 31, y+31, w-155, 24, 14, 500, 0, fg)
		d.text(localizeEventCategory(t.EventType, !m.en), w-141, y+31, 108, 24, 13, 600, 2, kDim)
	}
	prev, next := "", ""
	if page > 0 {
		prev = fmt.Sprint("page", page-1)
	}
	if page+1 < pages {
		next = fmt.Sprint("page", page+1)
	}
	d.keyBox(prev, "<", 16, h-110, 42, 40, 3)
	d.text(fmt.Sprintf("%d   /   %d", page+1, pages), 59, h-110, 76, 40, 14, 650, 1, kFog)
	d.keyBox(next, ">", 136, h-110, 42, 40, 3)
	d.keyBox("events", m.tr("全部事项", "All tasks"), w-132, h-110, 116, 40, 3)
	done, edit, later := "done", "edit", "later"
	if !onPage {
		done, edit, later = "", "", ""
	}
	label := m.tr("完成所选", "Complete")
	if m.showDone {
		label = m.tr("恢复待办", "Restore")
		later = ""
	}
	key := (w - 44) / 3
	d.keyBox(edit, m.tr("编辑", "Edit"), 16, h-59, key, 44, 0)
	d.keyBox(later, m.tr("推迟 15 分", "Delay 15m"), 22+key, h-59, key, 44, 0)
	d.keyBox(done, label, 28+2*key, h-59, w-44-2*key, 44, 2)
	return d
}
func focusLayer(m deskVM, b box) deskLayer {
	d := newLayer(m, b)
	w, h := b.w, b.h
	d.title("02", m.tr("专注计时", "Focus"), fmt.Sprintf("RUNS   /   %02d", m.count))
	d.text(m.task, 16, 57, w-32, 33, 17, 600, 1, kWhite)
	x, y := w/2, (h-44)/2
	r := min((h-242)/2, (w-58)/2, 201)
	d.circle(x, y, r, kVoid)
	d.circle(x, y, r-4, kSlot)
	if m.shell != nil {
		d.lens(x, y, r-5)
	}
	d.ring(x, y, r-3, 1, kEdge, 1)
	for i := 0; i < 60; i++ {
		a := float64(i) * math.Pi / 30
		size, col := 4, kEdge
		if i%5 == 0 {
			size, col = 9, kFog
		}
		px := func(r int) int { return x + int(math.Round(math.Sin(a)*float64(r))) }
		py := func(r int) int { return y - int(math.Round(math.Cos(a)*float64(r))) }
		d.line(px(r-9), py(r-9), px(r-9-size), py(r-9-size), 1.6, col)
	}
	d.ring(x, y, r-24, 4, kEdge, 1)
	c := kGold
	if m.finished {
		c = kCyan
	}
	d.ring(x, y, r-24, 4, c, m.progress)
	a := (m.progress*2 - .5) * math.Pi
	d.circle(x+int(math.Cos(a)*float64(r-24)), y+int(math.Sin(a)*float64(r-24)), 4, c)
	sz := min(84, int(float64(r-27)*.61))
	if len(m.timerText) > 5 {
		sz = int(float64(sz) * .64)
	}
	d.text(m.timerText, 18, y-sz*2/3, w-36, sz*4/3, sz, 700, 1, kWhite)
	if r > 95 {
		d.text(m.timerStateText(), 18, y-sz/2-29, w-36, 24, 14, 600, 1, c)
		d.text("T   /   "+m.now.Format("15:04"), 18, y+sz/2+5, w-36, 24, 14, 600, 1, kDim)
	} else {
		d.text(m.timerStateText(), x+r+6, y-13, min(88, w-x-r-9), 27, 13, 550, 1, c)
	}
	key := (w - 48) / 4
	for i, sec := range timerPresetsSec {
		id := fmt.Sprint("preset", i)
		if m.timing || m.watch {
			id = ""
		}
		d.keyBox(id, formatDurationPreset(sec), 16+i*(key+5), h-113, key, 40, slotMode(sec == m.preset))
	}
	reset := m.tr("复位", "Reset")
	if m.watch && m.timing {
		reset = m.tr("记圈", "Lap")
	}
	key = (w - 44) / 4
	d.keyBox("timer", m.timerButton(), 16, h-59, key*2, 44, 1)
	d.keyBox("reset", reset, 22+2*key, h-59, key, 44, 0)
	d.keyBox("chrono", m.tr("计时器", "Timer"), 28+3*key, h-59, w-44-3*key, 44, 3)
	return d
}
func mediaLayer(m deskVM, b box) deskLayer {
	d := newLayer(m, b)
	w, h := b.w, b.h
	d.title("03", m.tr("本地播放", "Local audio"), "SIDE   /   A")
	center := (h - 139) / 2
	tw := min(w-54, int(float64(h-268)*1.66), 360)
	th := int(float64(tw) * .593)
	x, y := (w-tw)/2, center-th/2
	d.rect(x+2, y+5, tw, th, kVoid)
	d.rect(x, y, tw, th, kEdge)
	d.rect(x+2, y+2, tw-4, th-4, kKey)
	d.rect(x+9, y+9, tw-18, th*2/3, kFog)
	d.rect(x+9, y+9, tw-18, th/5, kGold)
	d.text("A    /    END-01", x+16, y+8, tw-54, th/5, clamp(th/10, 12, 17), 800, 0, kVoid)
	d.text("C60", x+tw-65, y+8, 47, th/5, clamp(th/10, 12, 17), 750, 2, kVoid)
	mid := y + th/2 + 3
	d.rect(x+tw/6, mid-th/7, tw*2/3, 2*(th/7), kSlot)
	for i := 0; i < 9; i++ {
		d.rect(w/2-32+i*8, mid-3, 2, 6, kDim)
	}
	for _, u := range []int{x + tw/4, x + tw*3/4} {
		rr := th / 9
		d.circle(u, mid, rr, kWhite)
		d.circle(u, mid, rr-3, kVoid)
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 + float64(m.pos)/2400
			d.circle(u+int(math.Sin(a)*float64(rr-4)), mid+int(math.Cos(a)*float64(rr-4)), 2, kWhite)
		}
	}
	for i := 0; i < 4; i++ {
		d.circle(x+6+(i%2)*(tw-12), y+6+(i/2)*(th-12), 2, kDim)
	}
	d.rect(w/2-tw/5, y+th-th/6, tw*2/5, th/6, kPanel)
	for _, u := range []int{w/2 - tw/7, w/2 + tw/7} {
		d.circle(u, y+th-th/12, 3, kVoid)
	}
	title, secondary := m.track, m.artist
	if !m.hasTrack {
		title, secondary = m.tr("导入本地音频", "Import local audio"), "MP3    /    WAV    /    M4A    /    WMA"
	}
	d.text(title, 18, h-203, w-36, 27, 18, 650, 0, kWhite)
	if m.lyricLine != "" {
		secondary = m.lyricLine
	}
	d.text(secondary, 18, h-175, w-160, 24, 13, 500, 0, kDim)
	if m.hasTrack {
		d.text(deskClock(m.pos)+"  /  "+deskClock(m.lenMS), w-174, h-175, 156, 24, 14, 600, 2, kFog)
		d.hit("seek", box{16, h - 153, w - 32, 40})
		d.rect(16, h-134, w-32, 4, kEdge)
		p := int(clamp01(float64(m.pos)/float64(max(m.lenMS, 1))) * float64(w-32))
		d.rect(16, h-134, p, 4, kGold)
		d.circle(16+p, h-132, 4, kGold)
	} else {
		d.rect(16, h-134, w-32, 1, kEdge)
	}
	prev, next := "prev", "next"
	if !m.hasTrack || m.ejected {
		prev = ""
		next = ""
	}
	key := (w - 44) / 4
	d.keyBox(prev, m.tr("上一首", "Prev"), 16, h-111, key, 43, 0)
	d.keyBox(m.deckAction(), m.playText(), 22+key, h-111, key*2, 43, 1)
	d.keyBox(next, m.tr("下一首", "Next"), 28+3*key, h-111, w-44-3*key, 43, 0)
	d.keyBox("mediaLibrary", m.tr("曲库", "Library"), 16, h-59, key, 43, 3)
	d.keyBox("deck", m.tr("磁带机", "Deck"), 22+key, h-59, key, 43, 3)
	d.keyBox("lyrics", m.tr("歌词", "Lyrics"), 28+2*key, h-59, key, 43, slotMode(m.hasLyrics))
	if m.hasTrack {
		d.keyBox("import", m.tr("+ 导入", "+ Add"), 34+3*key, h-59, w-50-3*key, 43, 3)
	} else {
		d.keyBox("folder", m.tr("文件夹", "Folder"), 34+3*key, h-59, w-50-3*key, 43, 3)
	}
	return d
}
func deskStep(keys []deskHit, current string, back bool) string {
	if len(keys) == 0 {
		return ""
	}
	for i, k := range keys {
		if k.id == current {
			delta := 1
			if back {
				delta = -1
			}
			return keys[(i+len(keys)+delta)%len(keys)].id
		}
	}
	if back {
		return keys[len(keys)-1].id
	}
	return keys[0].id
}
func isTaskID(id string) bool { return strings.HasPrefix(id, "item/") }
