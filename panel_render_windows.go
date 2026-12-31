package main

import (
	"fmt"
	"math"
	"time"
)

var (
	resultGuide = rgb(53, 66, 81)
	matteDark   = rgb(7, 11, 17)
	opticRim    = rgb(73, 88, 103)
	opticGlass  = rgb(35, 44, 52)
	opticMarks  = rgb(67, 83, 92)
	paleEdge    = rgb(144, 160, 169)
)

func panelContour() []point {
	return []point{{0, 12}, {12, 0}, {panelWidth - cornerCut, 0}, {panelWidth, cornerCut},
		{panelWidth, panelHeight - 17}, {panelWidth - 17, panelHeight}, {15, panelHeight}, {0, panelHeight - 15}, {0, 12}}
}

func (a *application) drawPanel(now time.Time) {
	draw, motion := a.draw, a.motion()
	draw.paintBackdrop()
	a.workBar(now)
	if a.deckMode && !a.settings {
		a.paintDeckStudio(now)
	} else {
		a.paintCategoryRail(motion, now)
		if !a.settings {
			a.paintInspector(motion, now)
		}
		if a.settings {
			a.paintSettings(now)
		} else if a.converting {
			a.paintConversion(motion, now)
		} else if a.memoMode {
			a.paintMemo(motion, now)
		} else {
			a.paintResults(motion, now)
		}
	}
	a.paintFooter()
	a.paintClickFlash(now)

}

// Cache the grain and the reflected light in the glass so moving controls can
// repaint without regenerating the background at every frame.
func (d *drawing) paintBackdrop() {
	if dayMode {
		d.daylightBackdrop()
		return
	}
	width, height := d.px(panelWidth), d.px(panelHeight)
	if d.backdrop == nil || d.backdrop.width != width || d.backdrop.height != height {
		d.backdrop.release()
		d.backdrop = newDIB(width, height)
		if d.backdrop != nil {
			for y := range height {
				v := float64(y) / float64(height)
				for x := range width {
					u := float64(x) / float64(width)
					light := max(0, 23*(1-3.3*(u-.44)*(u-.44)-2.4*(v-.18)*(v-.18)))
					haze := max(0, 8*(1-8*(u-.16)*(u-.16)-9*(v-.63)*(v-.63)))
					noise := (x*211 ^ y*73 ^ (x*y)>>3) & 3
					p := (y*width + x) * 4
					level := uint8(light+haze) + uint8(noise)
					d.backdrop.pixels[p], d.backdrop.pixels[p+1], d.backdrop.pixels[p+2] = 27+level, 21+level, 16+level
				}
			}
		}
	}
	if d.backdrop != nil {
		call(bitBlt, d.dc, 0, 0, uintptr(width), uintptr(height), d.backdrop.dc, 0, 0, srccopy)
	} else {
		d.fill(box{0, 0, panelWidth, panelHeight}, base)
	}
	d.fill(box{1, 1, panelWidth - 2, 72}, field)
	d.segment(0, 73, panelWidth, 73, brightLine)
	d.fill(box{1, 516, panelWidth - 2, panelHeight - 517}, field)
	d.segment(1, 516, panelWidth-1, 516, opticRim)
	// Endfield inner frame hairline bevel and four-corner registration ticks.
	d.segment(16, 2, panelWidth-24, 2, opticRim)
	d.segment(16, 74, panelWidth-16, 74, matteDark)
	d.segment(16, 515, panelWidth-16, 515, matteDark)
	d.strokePath([]point{{8, 86}, {8, 80}, {14, 80}}, opticMarks)
	d.strokePath([]point{{panelWidth - 14, 80}, {panelWidth - 8, 80}, {panelWidth - 8, 86}}, opticMarks)
	d.strokePath([]point{{8, 504}, {8, 510}, {14, 510}}, opticMarks)
	d.strokePath([]point{{panelWidth - 14, 510}, {panelWidth - 8, 510}, {panelWidth - 8, 504}}, opticMarks)

}

func (a *application) tacticalHeaderButton(b box, icon, label string, primary bool, expand float64) {
	d := a.draw
	baseFG := rgb(255, 255, 255)
	if dayMode {
		baseFG = ink
	}
	fill, stroke, foreground := header, brightLine, baseFG
	if primary {
		fill, stroke, foreground = goldTile, hotAmber, goldInk
		if dayMode {
			stroke = goldTile
		}
		if a.over(b) {
			if dayMode {
				fill, stroke, foreground = amber, ink, rgb(255, 255, 255)
			} else {
				fill, stroke, foreground = hotAmber, faceplate, terminalInk
			}
		}
	} else if a.over(b) {
		// Neutral tactile feedback on hover so amber strictly signifies selection.
		fill, stroke, foreground = tint(header, tileOver, .48), tint(brightLine, faceplate, .30), ink
	}
	if d.pressing && a.over(b) && !a.prefs.ReduceMotion {
		b.y += 2
		b.h -= 2
		stroke = brightLine
		if primary {
			stroke = amber
		}
	}
	d.keyFace(b, fill, stroke)
	tx1, tx2 := keyTopSpan(b)
	if tx2 > tx1 {
		d.segment(tx1, b.y+1, tx2, b.y+1, tint(fill, faceplate, .22))
	}
	bx1, bx2 := keyBottomSpan(b)
	if primary && bx2 > bx1+2 {
		d.fill(box{bx1 + 1, b.y + b.h - 3, max(4, bx2-bx1-2), 2}, amber)
	} else if a.over(b) && bx2 > bx1 {
		d.segment(bx1, b.y+b.h-2, bx2, b.y+b.h-2, tint(stroke, faceplate, .28))
	}
	t := max(0, min(1, expand))
	iconX := int(math.Round(mix(float64(b.x+(b.w-16)/2), float64(b.x+11), t)))
	iconColor := baseFG
	if primary {
		iconColor = goldInk
		if a.over(b) {
			if dayMode {
				iconColor = rgb(255, 255, 255)
			} else {
				iconColor = terminalInk
			}
		}
	}
	d.icon(icon, iconX, b.y+(b.h-16)/2, iconColor)
	if t > 0.08 && b.w > 48 {
		fade := min(1, (t-0.08)/0.45)
		txtColor := tint(fill, foreground, fade)
		clip := d.pushClip(box{b.x + 28, b.y + 1, max(0, b.w-34), b.h - 2})
		d.text(label, box{b.x + 31, b.y, max(0, b.w-38), b.h}, 13, 650, false, txtColor, dtLeft)
		d.popClip(clip)
	}
}

func (a *application) paintCategoryRail(m pickerMotion, now time.Time) {
	d, viewport := a.draw, categoryFrame
	heading := a.ui("分类", "CATEGORIES")
	if a.settings {
		heading = a.ui("设置", "SETTINGS")
	} else if a.converting {
		heading = a.ui("目标文字", "OUTPUT")
	} else if a.memoMode {
		heading = a.ui("时刻模块", "MODULES")
	}
	d.text(heading, box{34, 86, 132, 27}, 14, 700, false, ink, dtLeft)
	d.segment(34, 114, 188, 114, resultGuide)
	d.paintTrack(-1, -9, viewport, opticMarks)
	d.paintTrack(-1, categoryW+11, viewport, resultGuide)

	rail := m.rail.at(now)
	if !a.settings {
		a.paintCategoryWiring(m, now, rail)
	}
	clip := d.pushClip(viewport)
	for index := range a.railCount() {
		b, arrival := m.railItem(index, now)
		if arrival < .03 || b.y+b.h <= viewport.y || b.y >= viewport.y+viewport.h {
			continue
		}
		active := max(0, 1-math.Abs(float64(index)-rail))
		fill, edge := tileFill, plateLine
		if b.onKey(a.hoverX, a.hoverY) {
			fill, edge = tileOver, faceplate
		}
		fill, edge = tint(fill, goldTile, active), tint(edge, hotAmber, active)
		if d.pressing && !a.prefs.ReduceMotion && b.onKey(a.hoverX, a.hoverY) {
			b.y += 2
		}
		d.paintStackedCard(b, fill, edge, arrival, active)
		cardInk := tint(muted, ink, .72)
		if b.onKey(a.hoverX, a.hoverY) {
			cardInk = ink
		}
		cardInk = tint(cardInk, goldInk, active)
		foreground := tint(muted, cardInk, arrival)
		if a.settings {
			sec := settingsSections[index]
			d.iconSize(sec.icon, b.leftAt(24)+(b.w-24)/2, b.y+10, 24, foreground)
			d.text(a.ui(sec.zh, sec.en), box{b.leftAt(50) + 6, b.y + 37, b.w - 12, 23}, 15, 650, false, foreground, dtCenter)
		} else if a.converting {
			script := scripts[index]
			d.text(script.code, box{b.leftAt(24) + 6, b.y + 7, b.w - 12, 29}, 21, 700, true, foreground, dtCenter)
			d.text(a.ui(script.zh, script.en), box{b.leftAt(50) + 6, b.y + 37, b.w - 12, 23}, 15, 650, false, foreground, dtCenter)
		} else if a.memoMode {
			tab := memoLeftTabs[index]
			d.iconSize(tab.icon, b.leftAt(24)+(b.w-24)/2, b.y+10, 24, foreground)
			d.text(a.ui(tab.zh, tab.en), box{b.leftAt(50) + 6, b.y + 37, b.w - 12, 23}, 15, 650, false, foreground, dtCenter)
		} else {
			section := categories[index]
			d.iconSize(section.ID, b.leftAt(24)+(b.w-24)/2, b.y+11, 24, foreground)
			d.text(a.ui(section.Label, section.English), box{b.leftAt(52) + 8, b.y + 41, b.w - 16, 21},
				14, 700, false, foreground, dtCenter)
		}

		d.paintCardContact(b, -1, arrival, active)
	}
	d.popClip(clip)
	d.segment(32, footerLineY, 196, footerLineY, line)
	if a.settings {
		d.text("KAY   /   v"+appVersion, box{16, footerBtnY, 184, footerBtnH}, 14, 600, true, muted, dtCenter)
		return
	}
	if a.converting {
		d.text(a.ui("按需设定快捷键", "Custom hotkeys"), box{24, footerBtnY, 176, footerBtnH}, 13, 600, false, muted, dtCenter)
		return
	}
	if a.memoMode {
		d.text("TODAY  /  v"+appVersion, box{16, footerBtnY, 184, footerBtnH}, 13, 600, true, muted, dtCenter)
		return
	}
	first := int(m.categoryScroll.target)
	a.panelButton(categoryPrev, "up", "", first > 0, false)
	a.panelButton(categoryNext, "down", "", first < len(categories)-rows, false)
	d.text(fmt.Sprintf("%d–%d / %d", first+1, first+rows, len(categories)),
		box{68, footerBtnY, 92, footerBtnH}, 12, 650, true, muted, dtCenter)
}

func (d *drawing) paintTrack(side, offset int, frame box, stroke color) {
	var trace [32]point
	for index := range trace {
		y := frame.y + index*(frame.h-1)/(len(trace)-1)
		trace[index] = point{int32(orbitX(y, side) + side*offset), int32(y)}
	}
	d.strokePath(trace[:], stroke)
}

func (a *application) panelButton(b box, icon, label string, enabled, primary bool) {
	d := a.draw
	fill, stroke, foreground := header, brightLine, ink
	if !enabled {
		fill, stroke, foreground = field, line, dim
	} else if primary {
		fill, stroke, foreground = goldTile, hotAmber, goldInk
		if dayMode {
			stroke = goldTile
		}
		if a.over(b) {
			if dayMode {
				fill, stroke, foreground = amber, ink, rgb(255, 255, 255)
			} else {
				fill, stroke, foreground = hotAmber, faceplate, terminalInk
			}
		}
	} else if a.over(b) {
		if dayMode {
			fill, stroke, foreground = faceplate, ink, ink
		} else {
			fill, stroke, foreground = opticRim, aqua, ink
		}
	}
	if enabled && d.pressing && a.over(b) && !a.prefs.ReduceMotion {
		b.y += 2
		b.h -= 2
		stroke = amber
	}
	d.keyFace(b, fill, stroke)
	if enabled {
		tx1, tx2 := keyTopSpan(b)
		if tx2 > tx1 {
			d.segment(tx1, b.y+1, tx2, b.y+1, tint(fill, faceplate, .24))
		}
		bx1, bx2 := keyBottomSpan(b)
		if primary && bx2 > bx1+2 {
			d.fill(box{bx1 + 1, b.y + b.h - 3, max(4, bx2-bx1-2), 2}, amber)
		} else if a.over(b) && bx2 > bx1 {
			d.segment(bx1, b.y+b.h-2, bx2, b.y+b.h-2, tint(stroke, aqua, .72))
		}
	}
	switch {
	case icon == "":
		d.text(label, b, 13, 650, false, foreground, dtCenter)
	case label == "":
		d.icon(icon, b.x+(b.w-16)/2, b.y+(b.h-16)/2, foreground)
	default:
		d.icon(icon, b.x+13, b.y+(b.h-16)/2, foreground)
		d.text(label, box{b.x + 34, b.y, b.w - 41, b.h}, 14, 600, false, foreground, dtLeft)
	}
}

func (a *application) paintSearch(hdr headerMetrics) {
	d, b := a.draw, hdr.search
	stroke := opticRim
	if call(getForegroundWindow) == a.panel && call(getFocus) == a.edit {
		stroke = amber
	}
	d.keyFace(b, field, stroke)
	d.icon("search", b.x+13, b.y+12, stroke)
	if a.query != "" {
		a.panelButton(hdr.clear, "close", "", true, false)
	}
}

func (a *application) paintResults(m pickerMotion, now time.Time) {
	d, b := a.draw, gridFrame
	count := len(a.results)
	section := categories[a.activeCategory()]
	label := a.ui(section.Label, section.English)
	if a.category == "recent" && a.query == "" {
		label = a.ui("常用符号", "Recent symbols")
	} else if a.query != "" {
		label = a.ui("搜索结果", "Search results")
	}
	d.fill(box{466, 94, 3, 18}, amber)
	d.text(label, box{477, 81, 266, 40}, 20, 750, false, ink, dtLeft)
	d.text(fmt.Sprintf(a.ui("%d 项", "%d symbols"), count), box{745, 84, 143, 35}, 13, 600, false, aqua, dtRight)
	d.segment(465, 114, 888, 114, resultGuide)
	d.paintTrack(1, -9, b, opticMarks)
	d.paintTrack(1, (columns-1)*tileStepX+tileW+10, b, resultGuide)

	if count == 0 {
		a.paintEmpty()
	} else {
		first := firstGridItem(m.page.at(now))
		last := min(count, first+2*perPage)
		a.paintCandidateWiring(m, now, first, last)
		clip := d.pushClip(b)
		for index := first; index < last; index++ {
			cell, opacity := m.tile(index, now)
			if opacity > .04 && cell.y+cell.h > b.y && cell.y < b.y+b.h {
				a.paintTile(cell, index, opacity, m, now)
			}
		}
		d.popClip(clip)
	}
	d.segment(470, footerLineY, panelRightEdge, footerLineY, line)
	if count > 0 {
		rank := fmt.Sprintf("%d–%d / %d", a.page*perPage+1, min(count, (a.page+1)*perPage), count)
		d.text(rank, box{470, footerBtnY, 184, footerBtnH}, 12, 650, true, muted, dtLeft)
	}
	a.panelButton(previousKey, "left", "", a.page > 0, false)
	a.panelButton(nextKey, "right", "", a.page < a.lastPage(), false)
	d.text(fmt.Sprintf("%d / %d", a.page+1, a.lastPage()+1), box{788, footerBtnY, 64, footerBtnH}, 12, 650, true, ink, dtCenter)
}

var (
	candidateFace         = rgb(235, 238, 236)
	candidateHoverFace    = rgb(242, 234, 199)
	candidateSelectedEdge = rgb(199, 176, 98)
	candidateBacking      = rgb(57, 68, 76)
	candidateBackingEdge  = rgb(104, 121, 130)
	candidateBezel        = rgb(121, 137, 142)
	candidateFlash        = rgb(255, 229, 52)
)

func (a *application) paintTile(b arcCard, index int, opacity float64, m pickerMotion, now time.Time) {
	d := a.draw
	item := &a.catalog.items[a.results[index]]
	feedback := a.pickerMotion.visibleTileFeedback(now, index)
	reduced := a.prefs.ReduceMotion
	hover := feedback.hover.at(now)
	if reduced {
		hover = 0
		if m.hoveredTile == index {
			hover = 1
		}
	}
	fill, stroke := candidateFace, paleEdge
	active := 0.0
	if index == a.selected {
		stroke = faceplate
		if dayMode {
			stroke = ink
		}
		active = 1
	}
	if feedback.suppressTint || now.Sub(feedback.inputAt) < tileFlashDuration {
		hover = 0
	}
	fill, stroke = tint(fill, candidateHoverFace, hover), tint(stroke, candidateSelectedEdge, .66*hover)

	back := b
	if dayMode {
		back.x, back.y = back.x-2, back.y+3
		d.candidatePlate(back, tint(base, rgb(216, 215, 209), opacity), tint(base, rgb(210, 209, 203), opacity))
	} else {
		back.x, back.y = back.x-4, back.y+6
		d.candidatePlate(back, tint(base, matteDark, opacity), tint(base, candidateBacking, opacity))
		back.x, back.y = back.x+1, back.y-2
		d.candidatePlate(back, tint(base, candidateBacking, opacity), tint(base, candidateBackingEdge, opacity))
	}

	face := b
	face.y -= m.tileLift(index, now, reduced)
	if d.pressing && !reduced && m.hoveredTile == index {
		face.y = b.y + 2
	}
	d.candidatePlate(face, tint(base, candidateBezel, opacity), tint(base, stroke, opacity))
	d.candidateShape(insetCard(face, 2), tint(base, fill, opacity))

	size, top := 42, 13
	if a.prefs.Language != "en" {
		size, top = 35, 7
		baseX := face.leftAt(face.h - 12)
		// Keep the full catalog label for search and the center readout.
		label := item.Name
		switch item.Glyph {
		case "🔍", "🔎":
			label = "放大镜"
		case "💻":
			label = "笔记本"
		}
		d.text(label, box{baseX + 4, face.y + face.h - 24, face.w - 8, 18},
			12, 500, false, tint(base, terminalInk, opacity), dtCenter)
	}
	center := face.leftAt(top+size/2) + face.w/2
	if d.glyphIsPale(item) {
		paleBg := opticGlass
		if dayMode {
			paleBg = rgb(72, 78, 84)
		}
		d.arcFace(arcCard{box{center - (size+8)/2, face.y + top - 2, size + 8, size + 4}, face.lean * (size + 4) / face.h},
			tint(base, paleBg, opacity), tint(line, paleEdge, opacity))
		size, top = size-4, top+2
	}
	d.glyphOpacity(item, center-size/2, face.y+top, size, uint8(opacity*255))
	d.paintCardContact(b, 1, opacity, active)
	if progress := uiProgress(now, feedback.inputAt, 0, tileFlashDuration); progress < 1 {
		d.paintTileFlash(face, progress, opacity, reduced)
	}
}

func candidateContour(b arcCard) [8]point {
	corners := cardContour(b)
	for i := range corners {
		corners[i].Y += int32(b.candidateSlope(int(corners[i].X)))
	}
	return corners
}

func (d *drawing) candidateShape(b arcCard, fill color) {
	corners := candidateContour(b)
	d.shape(corners[:], fill)
}

func (d *drawing) candidatePlate(b arcCard, fill, edge color) {
	d.candidateShape(b, edge)
	d.candidateShape(insetCard(b, 1), fill)
}

func (d *drawing) paintTileFlash(b arcCard, progress, opacity float64, reduced bool) {
	if reduced || progress < .30 {
		// A full bright rim makes the input visible on the first painted frame.
		for inset := range 2 {
			corners := candidateContour(insetCard(b, inset))
			d.strokePath(append(corners[:], corners[0]), tint(base, candidateFlash, opacity))
		}
		return
	}
	progress = (progress - .30) / .70
	corners := candidateContour(insetCard(b, 1))
	var outline [9]point
	copy(outline[:], corners[:])
	outline[8] = outline[0]

	var distance [9]float64
	for i := range corners {
		p, q := outline[i], outline[i+1]
		distance[i+1] = distance[i] + math.Hypot(float64(q.X-p.X), float64(q.Y-p.Y))
	}
	const trail = 95.0
	head := trail*.25 + progress*(distance[8]+trail*.75)
	for i := range corners {
		start, end := max(head-trail, distance[i]), min(head, distance[i+1])
		if start >= end {
			continue
		}
		length := distance[i+1] - distance[i]
		p, q := outline[i], outline[i+1]
		f, g := (start-distance[i])/length, (end-distance[i])/length
		strength := .54 + .46*(1-(head-(start+end)/2)/trail)
		d.segment(int(math.Round(mix(float64(p.X), float64(q.X), f))),
			int(math.Round(mix(float64(p.Y), float64(q.Y), f))),
			int(math.Round(mix(float64(p.X), float64(q.X), g))),
			int(math.Round(mix(float64(p.Y), float64(q.Y), g))),
			tint(candidateSelectedEdge, candidateFlash, opacity*strength))
	}
}

func (a *application) paintEmpty() {
	d := a.draw
	x, y := gridFrame.x+gridFrame.w/2, gridFrame.y+120
	d.oval(box{x - 26, y - 26, 52, 52}, brightLine, true)
	d.oval(box{x - 17, y - 17, 34, 34}, line, true)
	d.segment(x-35, y, x-13, y, aqua)
	d.segment(x+13, y, x+35, y, aqua)
	d.text(a.ui("未找到匹配的符号", "No matching symbols"), box{gridFrame.x, y + 47, gridFrame.w, 28}, 17, 650, false, ink, dtCenter)
	d.text(a.ui("试试其他关键词，或切换到「全部」", "Try another keyword, or switch to All."),
		box{gridFrame.x + 23, y + 79, gridFrame.w - 46, 24}, 13, 500, false, muted, dtCenter)
}

func (a *application) paintFooter() {
	d := a.draw
	if dayMode {
		d.fill(box{19, 516, 56, 2}, ink)
		d.fill(box{79, 516, 16, 2}, amber)
		d.fill(box{99, 516, 22, 2}, rhineLimeBright)
	} else {
		d.fill(box{19, 516, 89, 2}, aqua)
	}
	dot := aqua
	var status string
	switch {
	case a.deckMode && !a.settings:
		if a.tape.rackNoteZH != "" && time.Since(a.tape.rackNoteAt) < 4*time.Second {
			status = a.ui(a.tape.rackNoteZH, a.tape.rackNoteEN)
		} else if a.status != "" {
			status = a.status
		} else if a.tape.playing && a.tape.audioNoteZH != "" {
			status = a.ui(a.tape.audioNoteZH, a.tape.audioNoteEN)
		} else {
			switch a.tape.stage {
			case deckStageSynth:
				status = a.ui("02 合成演奏台 · 点按或按 Z-/ 试弹 · 沿圆弧旋转 4 枚旋钮塑形音色（右键重置）", "02 Synth · Click or press Z-/ to play · rotate 4 encoders along arc (right-click resets)")
			case deckStageBeat:
				status = a.ui("03 节拍与曲库 · 左键点亮节拍块，右侧切换 A/B 面原声或刻录循环", "03 Beat & List · Click grid to program beats, browse SIDE A/B tracks on right")
			default:
				status = a.ui("01 终末地磁带 · 可导入本地音频 · 02–06 仅预留", "01 Endfield · Import local audio · 02–06 reserved")
			}
		}
	case a.standby && !a.settings:
		status = a.ui("SLOT 01 扩展工具舱 · 简繁转换已就绪（按需加载）", "SLOT 01 Expansion Bay · Convert ready (lazy-loaded)")
	case a.memoMode && !a.settings:
		if a.status != "" {
			status = a.status
		} else {
			switch {
			case a.memoEditorActive():
				status = a.ui("保存后切换页面，按 Esc 取消编辑", "Save before switching pages. Esc cancels editing.")
			case a.memos.subTab == memoTabTimer:
				status = a.ui("拖动内外环调整时间，滚轮微调秒数", "Drag either ring or scroll to fine-tune seconds")
			default:
				status = a.ui("点击「+」添加内容，按 Esc 返回上一级", "Click + to add · Esc to go back")
			}
		}
	case a.settings:
		status = a.ui("设置自动保存", "Settings are saved automatically")
	case a.converting:
		status = a.conversionStatus()
	case a.status != "":
		status = a.status
		if len(a.recovery) != 0 {
			dot = amber
		}
	case a.copyMode():
		status = a.ui("单击符号即可复制，使用 Ctrl + V 粘贴", "Click to copy. Paste with Ctrl + V.")
	case a.target.label != "":
		status = a.ui("输出至  ", "Target  ") + a.target.label
	default:
		dot = amber
		status = a.ui("先在目标窗口定位光标 · 可直接复制", "Place the caret in a target window · copying is available")
	}
	if dayMode {
		d.fill(box{20, 531, 6, 6}, dot)
	} else {
		d.shape([]point{{23, 529}, {28, 534}, {23, 539}, {18, 534}}, dot)
	}
	d.text(status, box{35, 521, 483, 27}, 12, 500, false, muted, dtLeft)
	d.segment(530, 522, 530, 546, line)
	switch {
	case a.converting && !a.settings:
		if hk := a.prefs.hotkeyFor(hotkeyCopy); hk.valid() {
			a.paintKeyHint(544, hk.String(), a.ui("复制", "Copy"))
		}
		a.paintKeyHint(696, "Tab", a.ui("切换", "Focus"))
		a.paintKeyHint(792, "Esc", a.ui("返回", "Back"))
	case a.deckMode && !a.settings:
		a.paintKeyHint(542, "Z-/", a.ui("演奏", "Play"))
		a.paintKeyHint(656, "1-4", a.ui("音色", "Voice"))
		a.paintKeyHint(768, "Space", a.ui("音序", "Seq"))
	case call(getForegroundWindow) == a.panel && !a.settings:
		if hk := a.prefs.hotkeyFor(hotkeySwitchMode); hk.valid() {
			a.paintKeyHint(538, hk.String(), a.ui("切换", "Mode"))
		} else {
			a.paintKeyHint(538, "Ctrl+Tab", a.ui("切换", "Cycle"))
		}
		if !a.memoMode {
			label := a.ui("插入", "Insert")
			if a.copyMode() {
				label = a.ui("复制", "Copy")
			}
			a.paintKeyHint(672, "Enter", label)
		}
		a.paintKeyHint(792, "Esc", a.ui("返回", "Back"))
	case call(getForegroundWindow) == a.panel:
		a.paintKeyHint(792, "Esc", a.ui("返回", "Back"))
	case a.hotkeyID != 0:
		d.text(a.prefs.Shortcut.String()+a.ui("  聚焦面板", "  Focus picker"), box{541, 522, 325, 26}, 12, 650, false, muted, dtRight)
	case !a.settings:
		d.text(a.ui("点击插入   右键复制", "Click to insert   Right-click to copy"), box{541, 522, 325, 26}, 12, 650, false, muted, dtRight)
	}
}

func (a *application) paintKeyHint(x int, key, label string) {
	d := a.draw
	w := 13 + len(key)*7
	b := box{x, 524, w, 20}
	d.border(b, sidebar, line)
	d.text(key, b, 12, 600, true, ink, dtCenter)
	d.text(label, box{x + w + 6, b.y, 43, b.h}, 12, 500, false, muted, dtLeft)
}

func tint(from, to color, t float64) color {
	steps := uint32(max(16, activeTheme.tintSteps))
	step := uint32(math.Round(float64(steps) * max(0, min(1, t))))
	half := steps / 2
	blend := func(shift int) uint8 {
		a, b := uint32(from>>shift)&255, uint32(to>>shift)&255
		return uint8((a*(steps-step) + b*step + half) / steps)
	}
	return rgb(blend(0), blend(8), blend(16))
}
