package main

import (
	"fmt"
	"math"
	"time"
)

func (a *application) scriptLabel(v variant) string {
	s := scripts[v]
	return a.ui(s.zh, s.en)
}
func (a *application) paintRoute(m pickerMotion, now time.Time, detail float64) {
	d := a.draw
	dir := a.pair()
	t := m.step(uiEase(uiProgress(now, m.inspected, 0, inspectDuration)))
	off := int(math.Round(9 * (1 - t)))
	paper := plateInk
	tone := func(c color) color { return tint(paper, c, detail) }
	// Route, visible representative glyphs, and four positions on the selector.
	d.text(scripts[dir.From].code+"   /   "+scripts[dir.To].code, box{lensX - 83, 181, 166, 24}, 17, 700, true, tone(muted), dtCenter)
	d.segment(260, 211, 408, 211, tone(glassEdge))
	mid := lensX
	from, to := scripts[dir.From].short, scripts[dir.To].short
	d.text(from, box{mid - 107, 218, 87, 76}, 52, 600, false, tone(ink), dtCenter)
	d.text(to, box{mid + 20, 218 + off, 87, 76}, 52, 600, false, tone(probeGlow), dtCenter)
	for j := range 3 {
		x := mid - 15 + j*11
		col := tone(tint(glassEdge, probeGlow, clamp01(3*t-float64(j))))
		d.strokePath([]point{{int32(x), 247}, {int32(x + 8), 255}, {int32(x), 263}}, col)
	}
	d.text(a.scriptLabel(dir.From), box{mid - 117, 294, 106, 23}, 14, 600, false, tone(muted), dtCenter)
	d.text(a.scriptLabel(dir.To), box{mid + 11, 294 + off, 106, 23}, 14, 700, false, tone(ink), dtCenter)
	d.segment(255, 325, 413, 325, tone(glassEdge))
	for i := range scripts {
		b := box{mid - 62 + i*32, 339, 28, 5}
		focus := max(0, 1-math.Abs(float64(i)-m.rail.at(now)))
		active := goldTile
		if dayMode {
			active = channels[i]
		}
		d.fill(b, tone(tint(opticMarks, active, focus)))
	}
	status := a.ui("等待输入", "Ready")
	c := a.convert
	if c.busy {
		status = a.ui("转换中", "Working")
	} else if c.failure {
		status = a.ui("词典异常", "Error")
	} else if c.source != "" {
		status = fmt.Sprintf(a.ui("改动 %d 字", "%d changed"), c.result.changed)
	}
	d.text(status, box{mid - 83, 351, 166, 22}, 13, 600, false, tone(muted), dtCenter)
}

func clamp01(v float64) float64 { return min(1, max(0, v)) }

func (a *application) paintConversion(m pickerMotion, now time.Time) {
	c, d := &a.convert, a.draw
	d.text(a.ui("原文", "From"), box{501, 83, 60, 28}, 14, 650, false, ink, dtLeft)
	for i, s := range scripts {
		b := sourceKey(i)
		a.panelButton(b, "", a.ui(s.zh, s.code), true, variant(i) == a.prefs.Source)
	}
	v := m.projection(now)
	offsets := m.editorOffsets(now)
	for i, b := range []box{inputFrame, outputFrame} {
		b.x += offsets[i]
		active := call(getFocus) == c.input && i == 0 || call(getFocus) == c.output && i == 1
		arrival := m.step(uiEase(uiProgress(now, m.opened, time.Duration(114+26*i)*time.Millisecond, 171*time.Millisecond)))
		card := arcCard{box{b.x, b.y + (b.h-68)/2, b.w, 68}, 0}
		level := .45
		if active {
			level = 1
		}
		d.paintLensLead(card, 1, min(arrival, v.sockets), level, m.linkProgress(now))
		outline := line
		if active {
			outline = amber
		}
		if i == 1 && m.linkProgress(now) < 1 {
			outline = tint(amber, outline, m.linkProgress(now))
		}
		d.fill(box{b.x + 2, b.y + 3, b.w - 2, b.h}, matteDark)
		d.border(b, field, outline)
		d.fill(box{b.x + 1, b.y + 1, b.w - 2, 34}, tint(field, header, arrival))
		d.segment(b.x+1, b.y+35, b.x+b.w-1, b.y+35, line)
		badge := aqua
		if i == 1 {
			badge = amber
		}
		d.fill(box{b.x + 11, b.y + 11, 3, 14}, badge)
		title := a.ui("原文", "Input")
		if i == 1 {
			title = a.ui("结果", "Result")
		}
		d.text(title, box{b.x + 21, b.y + 2, 57, 31}, 14, 650, false, ink, dtLeft)
		name, count := a.scriptLabel(a.prefs.Source), c.result.inputCount
		if i == 1 {
			name, count = a.scriptLabel(a.prefs.Target), c.result.outputCount
		}
		d.text(name, box{b.x + 83, b.y + 2, 95, 31}, 13, 600, false, muted, dtLeft)
		counter := fmt.Sprintf("%d", count)
		if c.busy {
			counter = "..."
		}
		counterX := b.x + b.w - 95
		if i == 0 {
			counterX = b.x + 176
		}
		d.text(counter, box{counterX, b.y + 2, 75, 31}, 13, 600, true, muted, dtRight)
		if arrival < 1 {
			d.fill(box{b.x + 1, b.y + 34, int(float64(b.w-2) * arrival), 2}, badge)
		}
	}
	paste, clearButton := pasteTextKey, clearTextKey
	paste.x += offsets[0]
	clearButton.x += offsets[0]
	a.panelButton(paste, "", a.ui("粘贴", "Paste"), true, false)
	a.panelButton(clearButton, "", a.ui("清空", "Clear"), c.source != "", false)
	d.segment(504, footerLineY, panelRightEdge, footerLineY, line)
	enabled := c.rich && !c.formatFailed
	a.panelButton(highlightKey, "", "", enabled, false)
	check := box{highlightKey.x + 14, highlightKey.y + 12, 17, 17}
	d.border(check, field, brightLine)
	if a.prefs.Highlight && enabled {
		d.icon("check", check.x, check.y, amber)
	}
	d.text(a.ui("高亮改动", "Highlight"), box{check.x + 23, highlightKey.y, 113, highlightKey.h}, 14, 600, false, ink, dtLeft)
	label, icon := a.ui("复制转换结果", "Copy result"), "copy"
	if !c.copied.IsZero() && now.Sub(c.copied) < tileFlashDuration {
		label, icon = a.ui("已复制", "Copied"), "check"
	}
	a.panelButton(copyTextKey, icon, label, (c.busy && !c.limited) || c.canCopy(), c.canCopy())
	if progress := uiProgress(now, c.copied, 0, tileFlashDuration); progress < 1 {
		b := copyTextKey
		if a.prefs.ReduceMotion {
			progress = 1
		}
		bx1, bx2 := keyBottomSpan(b)
		d.fill(box{bx1 + 1, b.y + b.h - 3, int(float64(max(4, bx2-bx1-2)) * progress), 2}, ink)
	}
}
