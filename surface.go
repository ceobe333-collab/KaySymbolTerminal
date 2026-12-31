package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type deskEntry struct {
	Name, Path, Type string
	Dir              bool
}
type surfaceState struct {
	folders                         []string
	loading                         bool
	tool                            string
	motion                          surfaceMotion
	route, source, sheet            int
	query                           string
	searching, windowed, registered bool
	items                           []deskEntry
}

func (s surfaceState) filtered() []deskEntry {
	q := strings.ToLower(strings.TrimSpace(s.query))
	if q == "" {
		return s.items
	}
	var out []deskEntry
	for _, e := range s.items {
		if strings.Contains(strings.ToLower(e.Name), q) {
			out = append(out, e)
		}
	}
	return out
}
func (s surfaceState) grid(b box) (int, int) {
	if s.source == 3 {
		return max(1, b.w/410), max(1, (b.h-170)/74)
	}
	return max(2, (b.w-16)/103), max(1, (b.h-170)/105)
}
func (s surfaceState) pageData(b box) ([]deskEntry, int, int, int) {
	cols, rows := s.grid(b)
	entries := s.filtered()
	pages := max(1, (len(entries)+cols*rows-1)/(cols*rows))
	page := clamp(s.sheet, 0, pages-1)
	start := page * cols * rows
	return entries[start:min(len(entries), start+cols*rows)], page, pages, start
}

var (
	surfBG     = rgb(20, 23, 26)
	surfRail   = rgb(30, 34, 38)
	surfHair   = rgb(56, 62, 67)
	surfAccent = rgb(255, 198, 46)
	surfPaper  = rgb(229, 232, 227)
	surfMuted  = rgb(163, 175, 184)
)

func surface(m deskVM, b box, bg color) deskLayer {
	d := deskLayer{bounds: b, hover: m.hover, key: m.key, press: m.press}
	d.rect(0, 0, b.w, b.h, bg)
	return d
}
func (d *deskLayer) active(id string) bool {
	return id != "" && (d.hover == id || d.key == id || d.press == id)
}
func (d *deskLayer) cut(id, label string, b box, sel bool) {
	d.hit(id, b)
	fg, bg := surfPaper, surfRail
	if sel {
		fg, bg = kVoid, surfAccent
	}
	if d.active(id) {
		fg, bg = kVoid, surfPaper
		if id == d.press {
			bg = kHot
		}
	}
	d.rect(b.x, b.y, b.w, b.h, bg)
	d.text(label, b.x+4, b.y, b.w-8, b.h, 15, 660, 1, fg)
	if d.key == id && id != "" {
		d.rect(b.x, b.y+b.h-3, b.w, 3, kCyan)
	}
}
func (d *deskLayer) etch(x, y, w int) {
	for i := 0; i < w-7; i += 7 {
		d.line(x+i, y+7, x+i+5, y, 2, surfHair)
	}
}
func (d *deskLayer) cross(x, y int, c color) { d.rect(x-4, y, 9, 1, c); d.rect(x, y-4, 1, 9, c) }
func (d *deskLayer) cap(s, tag string) {
	w := d.bounds.w
	d.rect(0, 0, w, 52, surfRail)
	d.rect(0, 0, 5, 52, surfAccent)
	d.text(s, 19, 0, w-130, 52, 18, 720, 0, kWhite)
	d.text(tag, w-124, 0, 108, 52, 12, 650, 2, surfMuted)
	d.rect(0, 51, w, 1, surfHair)
}

func shellScene(m deskVM) deskScene {
	w, h := m.w, m.h
	pad := clamp(w/54, 16, 46)
	top := surface(m, box{0, 0, w, 72}, surfRail)
	top.rect(0, 71, w, 1, surfHair)
	top.logo(pad, 23)
	top.text("KAYDECK", pad+44, 9, 128, 32, 22, 850, 0, kWhite)
	top.text("END-01    /    "+m.tr("终末地", "ENDFIELD"), pad+45, 38, 143, 21, 12, 700, 0, surfAccent)
	bx := pad + 186
	nw := min(148, (w-bx-pad-265)/6)
	for i, label := range []string{m.tr("桌面", "Home"), m.tr("文件与应用", "Launcher"), m.tr("事项", "Tasks"), m.tr("专注", "Focus"), m.tr("播放", "Audio"), m.tr("总览", "Overview")} {
		id := "route" + strconv.Itoa(i)
		x := bx + i*nw
		fg := kFog
		top.hit(id, box{x, 0, nw, 71})
		if top.active(id) {
			top.rect(x, 0, nw, 71, kEdge)
			fg = kWhite
		}
		if m.shell.tool == "" && m.shell.route == i || m.shell.tool != "" && toolRoute(m.shell.tool) == i {
			top.rect(x, 0, nw, 71, surfAccent)
			fg = kVoid
		}
		if nw >= 119 {
			top.text(fmt.Sprintf("%02d", i), x+9, 7, 30, 16, 11, 700, 0, fg)
		}
		top.text(label, x+4, 9, nw-8, 55, 16, 700, 1, fg)
	}
	if w-pad-277-(bx+nw*6) > 100 {
		title := m.now.Format("15:04")
		if m.shell.route == 0 {
			title = fmt.Sprintf(m.tr("待办   /   %02d", "TASKS   /   %02d"), len(m.tasks))
		}
		top.text(title, bx+nw*6, 0, w-pad-280-bx-nw*6, 70, 22, 700, 2, kWhite)
	}
	fit := m.tr("任务栏  F11", "Fit   F11")
	if m.shell.windowed {
		fit = m.tr("全屏  F11", "Full    F11")
	}
	top.keyBox("fit", fit, w-pad-250, 15, 110, 42, 3)
	top.keyBox("collapse", m.tr("返回 Windows", "Windows"), w-pad-132, 15, 132, 42, 0)
	result := deskScene{top}
	y := 72 + pad
	bh := h - y - pad - 82
	gap := clamp(w/95, 10, 26)
	sw := w - 2*pad
	left := clamp(sw*28/100, 312, 570)
	right := clamp(sw*26/100, 308, 560)
	mid := sw - left - right - 2*gap
	center := box{pad + left + gap, y, mid, bh}
	a, b := box{pad, y, left, bh}, box{w - pad - right, y, right, bh}
	if m.shell.tool == "" {
		switch m.shell.route {
		case 0:
			result = append(result, launcher(m, a), orbit(m, center))
			rh := clamp(bh*33/100, 160, 244)
			result = append(result, agenda(m, box{b.x, y, right, bh - rh - gap}), transport(m, box{b.x, y + bh - rh, right, rh}))
		case 1:
			result = append(result, launcher(m, box{pad, y, sw, bh}))
		case 2, 3, 4, 5:
			// The three tools keep the same controller, selection, focus session and player.
			// Route changes give the active tool more horizontal space.
			w1, w2 := max(340, sw*29/100), max(320, sw*27/100)
			if sw >= 1250 {
				widths := [3]int{w1, sw - w1 - w2 - 2*gap, w2}
				sel := m.shell.route - 2
				if sel == 3 {
					sel = 1
				}
				widths[1], widths[sel] = widths[sel], widths[1]
				x := pad
				for i, f := range []func(deskVM, box) deskLayer{taskLayer, focusLayer, mediaLayer} {
					d := f(m, box{x, y, widths[i], bh})
					if i == sel {
						d.rect(0, 0, widths[i], 3, surfAccent)
					}
					result = append(result, d)
					x += widths[i] + gap
				}
			} else {
				first := sw * 43 / 100
				d1 := taskLayer(m, box{pad, y, first, bh})
				f := focusLayer
				if m.shell.route == 4 {
					f = mediaLayer
				}
				d2 := f(m, box{pad + first + gap, y, sw - first - gap, bh})
				if m.shell.route == 2 {
					d1.rect(0, 0, first, 3, surfAccent)
				} else {
					d2.rect(0, 0, sw-first-gap, 3, surfAccent)
				}
				result = append(result, d1, d2)
			}
		}
	} else {
		result = append(result, workMargins(m)...)
	}
	foot := surface(m, box{0, h - 82, w, 82}, surfRail)
	foot.rect(0, 0, w, 1, surfHair)
	labels := []string{m.tr("世界时钟", "Clocks"), m.tr("日常提醒", "Habits"), m.tr("符号输入", "Symbols"), m.tr("简繁转换", "Convert"), m.tr("声音创作", "Studio"), m.tr("曲库", "Library"), m.tr("设置", "Settings")}
	bw := clamp((w-2*pad-240)/7, 94, 151)
	for i, id := range []string{"world", "daily", "symbols", "convert", "studio", "library", "settings"} {
		x := pad + i*bw
		fg := surfPaper
		foot.hit(id, box{x, 8, bw, 66})
		if foot.active(id) || m.shell.tool == id {
			foot.rect(x, 8, bw, 66, kEdge)
			fg = surfAccent
			foot.rect(x, 72, bw, 2, surfAccent)
		}
		foot.rect(x, 22, 1, 38, surfHair)
		if bw >= 113 {
			foot.symbol(i, x+22, 41, fg)
			foot.text(labels[i], x+41, 9, bw-44, 64, 15, 650, 0, fg)
		} else {
			foot.symbol(i, x+bw/2, 27, fg)
			foot.text(labels[i], x+3, 42, bw-6, 27, 14, 640, 1, fg)
		}
	}
	start := pad + 7*bw + 16
	rem := w - pad - start
	if m.notice != "" {
		foot.text(m.notice, start, 4, rem, 72, 15, 600, 2, kGold)
	} else {
		hint := m.tr("F3  快速打开   /   单击托盘返回", "F3   /   Tray to return")
		if m.shell.registered {
			hint = m.tr("切换桌面", "Desktop") + "    Ctrl + Alt + D"
		}
		foot.text(hint, start, 12, rem, 28, 14, 600, 2, surfAccent)
		foot.text("KAYDECK    /    "+appVersion, start, 41, rem, 27, 12, 500, 2, surfMuted)
	}
	return surfaceFeedback(m, append(result, foot))
}
func (d *deskLayer) symbol(i, x, y int, c color) {
	l := func(a, b, u, v int) { d.line(x+a, y+b, x+u, y+v, 1.8, c) }
	switch i {
	case 0:
		d.ring(x, y, 10, 2, c, 1)
		l(0, -6, 0, 0)
		l(0, 0, 5, 3)
	case 1:
		for _, j := range []int{-7, 0, 7} {
			l(-9, j, -7, j)
			l(-3, j, 9, j)
		}
	case 2:
		l(-6, -8, -10, -8)
		l(-10, -8, -10, 8)
		l(-10, 8, -6, 8)
		l(6, -8, 10, -8)
		l(10, -8, 10, 8)
		l(10, 8, 6, 8)
		l(-4, 0, 4, 0)
		l(0, -4, 0, 4)
	case 3:
		l(-10, -4, 9, -4)
		l(4, -9, 9, -4)
		l(-9, 4, 10, 4)
		l(-4, 9, -9, 4)
	case 4:
		for j, k := range []int{3, 7, 10, 4, 6} {
			l(j*5-10, -k, j*5-10, k)
		}
	case 5:
		for _, v := range []int{-9, -4, 1} {
			l(v, -9, v, 9)
		}
		l(5, -8, 10, 9)
	case 6:
		for j, v := range []int{4, -4, 3} {
			y1 := -7 + j*7
			l(-10, y1, 10, y1)
			d.circle(x+v, y+y1, 3, c)
		}
	}
}
func launcher(m deskVM, b box) deskLayer {
	d := surface(m, b, surfBG)
	s := m.shell
	w, h := b.w, b.h
	names := []string{m.tr("常用", "Places"), m.tr("桌面", "Desktop"), m.tr("应用", "Apps"), m.tr("窗口", "Windows")}
	for i, k := range names {
		bw := w / 4
		d.cut("source"+strconv.Itoa(i), k, box{i * bw, 0, bw - 1, 48}, s.source == i)
	}
	d.rect(0, 56, w-54, 42, kSlot)
	d.hit("search", box{0, 56, w - 54, 42})
	d.ring(20, 75, 7, 2, kFog, 1)
	d.line(25, 80, 31, 86, 2, kFog)
	query := s.query
	if s.searching {
		query += " |"
		d.rect(0, 96, w-54, 2, surfAccent)
	} else if query == "" {
		query = m.tr("搜索当前页签    Ctrl + F", "Search   Ctrl + F")
		if len(s.folders) > 0 {
			query = s.folders[len(s.folders)-1]
			if i := strings.LastIndexAny(query, "/\\"); i >= 0 {
				query = query[i+1:]
			}
			query = m.tr("搜索  /  ", "Search  /  ") + query
		}
	}
	if d.active("search") {
		d.rect(0, 96, w-54, 2, kCyan)
	}
	d.text(query, 43, 57, w-101, 40, 14, 550, 0, kFog)
	if s.query != "" || s.searching {
		d.cut("clearQuery", "×", box{w - 48, 56, 48, 42}, false)
	} else {
		d.cut("rescan", "F5", box{w - 48, 56, 48, 42}, false)
	}
	cols, rows := s.grid(b)
	items, page, pages, start := s.pageData(b)
	cw, ch := (w-10)/cols, (h-160)/rows
	for i, v := range items {
		id := "launch/" + strconv.Itoa(start+i)
		x := 5 + i%cols*cw
		y := 104 + i/cols*ch
		d.hit(id, box{x, y, cw - 2, ch - 2})
		cx, cy := x+cw/2, y+ch/2-14-m.lift(id)
		if d.active(id) {
			d.rect(x, y, cw-2, ch-2, kKey)
			d.rect(x, y, 3, ch-2, surfAccent)
		}
		if s.source == 3 {
			d.rect(x+11, cy+4, 36, 25, kFog)
			d.rect(x+13, cy+9, 32, 18, surfBG)
			d.rect(x+25, cy+31, 8, 3, surfAccent)
			d.text(v.Name, x+61, cy-5, cw-74, 38, 16, 630, 0, kWhite)
			d.rect(x+12, y+ch-4, cw-28, 1, surfHair)
			continue
		}
		if v.Dir && strings.HasPrefix(v.Type, "P") {
			d.placeIcon(cx, cy, v.Type)
		} else if v.Dir {
			c := surfAccent
			if s.source == 0 && i%3 == 1 {
				c = surfPaper
			}
			d.rect(cx-24, cy-17, 19, 8, c)
			d.rect(cx-24, cy-13, 48, 30, c)
			d.rect(cx-22, cy-10, 44, 6, kBase)
			d.rect(cx-20, cy-8, 40, 4, surfPaper)
			d.rect(cx+9, cy+9, 10, 3, kVoid)
		} else {
			cc := kCyan
			if v.Type == "APP" {
				cc = surfPaper
			} else if v.Type == "PDF" {
				cc = rgb(255, 144, 100)
			}
			d.rect(cx-20, cy-20, 40, 40, cc)
			d.rect(cx+10, cy-20, 10, 9, surfBG)
			d.text(v.Type, cx-19, cy-7, 38, 24, 11, 800, 1, kVoid)
		}
		d.text(v.Name, x+4, cy+24, cw-9, 29, 14, 620, 1, kWhite)
	}
	if len(items) == 0 {
		empty := m.tr("没有匹配的项目", "No matching items")
		if s.loading {
			empty = m.tr("正在读取目录…", "Reading folder…")
		} else if len(s.folders) > 0 && s.query == "" {
			empty = m.tr("此处没有可显示的文件", "No visible files")
		} else if s.source == 3 && s.query == "" {
			empty = m.tr("没有其他窗口", "No other windows")
		}
		d.text(empty, 10, 106, w-20, h-162, 15, 550, 1, kFog)
	}
	prior, next := "prevSheet", "nextSheet"
	if page == 0 {
		prior = ""
	}
	if page+1 == pages {
		next = ""
	}
	d.keyBox(prior, "<", 0, h-44, 44, 44, 3)
	d.text(fmt.Sprintf("%02d   /   %02d", page+1, pages), 45, h-44, 84, 44, 14, 650, 1, kFog)
	d.keyBox(next, ">", 130, h-44, 44, 44, 3)
	if len(s.folders) > 0 {
		d.cut("goUp", m.tr("返回上层", "Back"), box{w - 124, h - 44, 124, 44}, false)
	} else if s.route == 0 {
		d.cut("allEntries", m.tr("展开全部", "Expand"), box{w - 124, h - 44, 124, 44}, false)
	} else {
		d.cut("backHome", m.tr("返回桌面", "Home"), box{w - 124, h - 44, 124, 44}, false)
	}
	return d
}
func orbit(m deskVM, b box) deskLayer {
	d := surface(m, b, surfBG)
	w, h := b.w, b.h
	for x := w / 2 % 24; x < w; x += 24 {
		for y := h / 2 % 24; y < h; y += 24 {
			d.rect(x, y, 1, 1, surfHair)
		}
	}
	for _, x := range []int{10, w - 11} {
		for _, y := range []int{10, h - 11} {
			d.cross(x, y, kDim)
		}
	}
	d.text("T  /  01      "+m.tr("本地时间", "LOCAL TIME"), 27, 0, w/2-30, 32, 13, 650, 0, kFog)
	d.text(m.now.Format("2006.01.02"), w/2, 0, w/2-26, 32, 14, 680, 2, surfPaper)
	x, y := w/2, (h-67)/2
	r := min(x-13, y-34, 343)
	d.circle(x, y, r, kVoid)
	d.ring(x, y, r, 1, surfHair, 1)
	d.circle(x, y, r-12, surfRail)
	d.ring(x, y, r-11, 2, kEdge, 1)
	pt := func(i, n, rad int) (int, int) {
		a := float64(i) * 2 * math.Pi / float64(n)
		return x + int(math.Round(math.Sin(a)*float64(rad))), y - int(math.Round(math.Cos(a)*float64(rad)))
	}
	for i := 0; i < 120; i++ {
		l, wt, c := 5, 1.2, rgb(92, 103, 108)
		if i%10 == 0 {
			l, wt, c = 17, 2.5, surfPaper
		} else if i%2 == 0 {
			l, wt, c = 9, 1.6, kDim
		}
		u, v := pt(i, 120, r-17)
		p, q := pt(i, 120, r-17-l)
		d.line(u, v, p, q, wt, c)
	}
	d.circle(x, y, r-36, surfHair)
	d.circle(x, y, r-39, kVoid)
	d.circle(x, y, r-40, kSlot)
	d.lens(x, y, r-40)
	if r >= 196 {
		for i := range 12 {
			u, v := pt(i, 12, r-56)
			d.text(fmt.Sprintf("%02d", i*5), u-13, v-10, 26, 20, 12, 600, 1, surfMuted)
		}
		for i := 0; i < 7; i++ {
			fg := surfHair
			if i == (int(m.now.Weekday())+6)%7 {
				fg = surfAccent
			}
			d.rect(x-47+14*i, y+r*54/100, 10, 4, fg)
		}
	}
	d.ring(x, y, r-40, 1, surfHair, 1)
	frac := float64(m.now.Second()) / 60
	if m.quiet {
		frac = float64(m.now.Minute()) / 60
	}
	active := m.timing || m.paused || m.finished
	if active {
		frac = m.progress
	}
	d.ring(x, y, r-6, 5, surfAccent, frac)
	px, py := pt(int(frac*360), 360, r-6)
	d.circle(px, py, 5, surfAccent)
	num, tag, detail := m.now.Format("15:04"), m.dateLabel(), m.tr("专注   /   ", "FOCUS   /   ")+m.timerText
	if active {
		num = m.timerText
		tag = m.timerStateText()
		detail = m.now.Format("15:04") + "    /    " + m.dateLabel()
	}
	sz := int(float64(r) * .39)
	if len(num) > 5 {
		sz = sz * 65 / 100
	}
	d.text(tag, x-r+45, y-r*48/100-13, 2*r-90, 27, clamp(r/13, 14, 21), 640, 1, surfAccent)
	d.text(num, x-r+36, y-sz*2/3, 2*r-72, sz*4/3, sz, 770, 1, kWhite)
	d.text(detail, x-r+37, y+r*31/100, 2*r-74, 29, clamp(r/14, 13, 19), 630, 1, kFog)
	d.hit("dial", box{x - r/2, y - r/2, r, r})
	if d.active("dial") {
		d.ring(x, y, r-40, 2, kGold, 1)
	}
	d.text(m.task, 24, h-95, w-48, 30, 16, 600, 1, surfPaper)
	bw := min(200, (w-88)/2)
	d.cut("timer", m.timerButton(), box{x - bw - 4, h - 58, bw, 46}, true)
	d.cut("timerDetails", m.tr("计时设置", "Timer settings"), box{x + 4, h - 58, bw, 46}, false)
	return d
}
func agenda(m deskVM, b box) deskLayer {
	d := surface(m, b, surfBG)
	w, h := b.w, b.h
	d.cap(m.tr("待办事项", "To do"), fmt.Sprintf("%02d    /    LIST", len(m.tasks)))
	d.hit("agenda", box{0, 0, w, 52})
	if d.active("agenda") {
		d.rect(0, 49, w, 3, kGold)
	}
	n := min((h-110)/62, len(m.tasks))
	for i := 0; i < n; i++ {
		e := m.tasks[i]
		id := "item/" + e.ID
		y := 60 + 62*i
		sel := m.selectedID == e.ID
		d.hit(id, box{0, y, w, 59})
		c := kFog
		if sel || d.active(id) {
			d.rect(0, y, w, 59, kKey)
			d.rect(0, y, 3, 59, surfAccent)
			c = surfAccent
		}
		d.text(e.DueAt.Local().Format("15:04"), 14, y, 64, 59, 17, 700, 0, c)
		d.text(e.Title, 86, y+2, w-98, 32, 16, 650, 0, surfPaper)
		d.text(e.DueAt.Local().Format("01 / 02")+"    "+localizeEventCategory(e.EventType, !m.en), 86, y+31, w-98, 24, 13, 500, 0, surfMuted)
		d.rect(0, y+58, w, 1, surfHair)
	}
	if n == 0 {
		d.text(m.tr("暂无待办事项", "No pending items"), 8, 52, w-16, h-104, 16, 600, 1, surfMuted)
	}
	bw := (w - 6) / 2
	d.cut("new", m.tr("+  新建事项", "+  New task"), box{0, h - 44, bw, 44}, false)
	d.cut("tasksFull", m.tr("管理事项", "Manage"), box{bw + 6, h - 44, bw, 44}, false)
	return d
}
func transport(m deskVM, b box) deskLayer {
	w, h := b.w, b.h
	d := surface(m, b, surfRail)
	d.rect(0, 0, w, 2, surfAccent)
	d.hit("nowPlaying", box{0, 0, w, h - 63})
	if d.active("nowPlaying") {
		d.rect(0, 0, w, h-63, kKey)
	}
	d.text("A   /   LOCAL AUDIO", 14, 6, w-110, 27, 12, 700, 0, surfAccent)
	d.etch(w-82, 16, 72)
	cy := (h-32)/2 - 5
	d.rect(14, cy-25, 84, 50, kSlot)
	d.rect(17, cy-22, 78, 36, surfPaper)
	d.rect(17, cy-22, 78, 9, surfAccent)
	d.rect(23, cy-9, 66, 18, kSlot)
	for _, x := range []int{35, 77} {
		d.ring(x, cy, 6, 2, surfPaper, 1)
		d.circle(x, cy, 2, surfPaper)
	}
	label, detail := m.track, deskClock(m.pos)+"    /    "+deskClock(m.lenMS)
	if !m.hasTrack {
		label = m.tr("本地播放", "Local audio")
		detail = m.tr("未装入磁带", "No tape loaded")
	}
	d.text(label, 111, cy-28, w-123, 32, 16, 660, 0, kWhite)
	if m.hasTrack && m.lyricLine != "" {
		detail = m.lyricLine
	}
	d.text(detail, 111, cy+2, w-123, 24, 13, 570, 0, kFog)
	d.rect(14, h-64, w-28, 2, kEdge)
	if m.hasTrack {
		d.rect(14, h-64, int(float64(w-28)*clamp01(float64(m.pos)/float64(max(m.lenMS, 1)))), 2, surfAccent)
	}
	prev, next := "prev", "next"
	if !m.hasTrack || m.ejected {
		prev = ""
		next = ""
	}
	bw := (w - 40) / 3
	d.keyBox(prev, m.tr("上一首", "Prev"), 14, h-53, bw, 42, 3)
	d.keyBox(m.deckAction(), m.playText(), 20+bw, h-53, bw, 42, 1)
	d.keyBox(next, m.tr("下一首", "Next"), 26+2*bw, h-53, bw, 42, 3)
	return d
}

func (d *deskLayer) placeIcon(x, y int, kind string) {
	g, white, ink := surfAccent, surfPaper, kVoid
	line := func(a, b, c, e int, col color) { d.line(x+a, y+b, x+c, y+e, 3, col) }
	switch kind {
	case "P0":
		d.rect(x-24, y-18, 48, 32, white)
		d.rect(x-21, y-15, 42, 24, ink)
		d.rect(x-9, y+16, 18, 3, white)
		d.rect(x-17, y-11, 11, 8, g)
		d.rect(x-17, y, 6, 5, kDim)
	case "P1":
		d.rect(x-15, y-21, 30, 42, white)
		d.rect(x-9, y-14, 13, 4, g)
		for i := 0; i < 3; i++ {
			d.rect(x-9, y-4+i*7, 19-i*2, 2, ink)
		}
	case "P2":
		d.rect(x-3, y-20, 6, 24, g)
		line(-11, -3, 0, 8, g)
		line(0, 8, 11, -3, g)
		d.rect(x-20, y+15, 40, 4, white)
		d.rect(x-20, y+9, 4, 7, white)
		d.rect(x+16, y+9, 4, 7, white)
	case "P3":
		d.rect(x-22, y-17, 44, 34, white)
		d.rect(x-19, y-14, 38, 28, ink)
		d.circle(x+10, y-6, 4, g)
		line(-16, 10, -6, -2, white)
		line(-6, -2, 5, 10, white)
		line(2, 7, 7, 2, white)
		line(7, 2, 15, 10, white)
	case "P4":
		d.circle(x-12, y+13, 6, g)
		d.circle(x+10, y+8, 6, g)
		line(-7, 12, -7, -12, white)
		line(15, 8, 15, -17, white)
		line(-7, -12, 15, -17, white)
		line(-7, -8, 15, -13, white)
	case "P5":
		d.rect(x-23, y-15, 46, 31, white)
		d.rect(x-19, y-11, 38, 24, ink)
		for j := 0; j < 12; j++ {
			d.rect(x-5+j, y-7+j*2/3, 1, 16-j*4/3, g)
		}
		for i := 0; i < 5; i++ {
			d.rect(x-22+i*10, y-19, 8, 4, g)
		}
	case "P6":
		d.circle(x, y-10, 10, white)
		d.circle(x, y+20, 16, g)
		d.rect(x-19, y+19, 40, 20, surfBG)
	case "P7":
		d.rect(x-15, y-20, 30, 39, g)
		for j := 0; j < 14; j++ {
			d.rect(x-j, y+8+j, 1, 12, surfBG)
			d.rect(x+j, y+8+j, 1, 12, surfBG)
		}
		d.rect(x-8, y-12, 16, 3, ink)
	case "P8":
		d.rect(x-23, y-16, 36, 26, white)
		d.rect(x-20, y-13, 30, 20, ink)
		d.rect(x-10, y-6, 33, 25, g)
		d.rect(x-7, y-3, 27, 19, ink)
		line(-18, 17, -18, 5, white)
		line(-18, 17, -11, 17, white)
	}
}
