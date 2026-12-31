package main

import "time"

func (a *application) paintSettings(now time.Time) {
	d := a.draw
	page := settingsSections[a.settingsPage]
	d.fill(box{settingsX, 92, 4, 19}, amber)
	d.fill(box{settingsX, 113, 4, 2}, tint(amber, hotAmber, .6))
	d.text(a.ui(page.zh, page.en), box{settingsX + 13, 81, 420, 39}, 21, 700, false, ink, dtLeft)
	d.text([]string{"01   /   GENERAL", "02   /   KEYS", "03   /   DISPLAY", "04   /   LICENSES"}[a.settingsPage], box{674, 82, 214, 36}, 13, 600, true, muted, dtRight)
	d.segment(settingsX, 120, panelRightEdge, 120, brightLine)
	d.fill(box{panelRightEdge - 36, 119, 36, 2}, amber)
	small := func(y int, zh, en string) {
		d.text(a.ui(zh, en), box{settingsX, y, 648, 22}, 12, 550, false, muted, dtLeft)
	}
	switch a.settingsPage {
	case basicPage:
		small(126, "呼出方式", "Open panel")
		a.modeCard(clickMode, a.ui("点击", "Click"), a.ui("单击小刻打开面板", "Click Kay to open the panel"), !a.prefs.OpenOnHover)
		a.modeCard(hoverMode, a.ui("悬停", "Hover"), a.ui("移入预览，点击后输入", "Hover to preview, click to type"), a.prefs.OpenOnHover)
		small(218, "桌面行为", "Desktop behavior")
		a.switchRow(topmostKey, a.ui("保持置顶", "Always on top"), a.ui("小刻和面板保持在前台", "Keep Kay and the panel on top"), a.prefs.Topmost)
		a.switchRow(edgeHideKey, a.ui("自动贴边隐藏", "Hide at screen edges"), a.ui("拖到屏幕两侧，移开鼠标后收起", "Drag to either side to tuck away"), a.prefs.EdgeHide)
		a.switchRow(startupOption, a.ui("开机自启", "Start with Windows"), a.ui("登录当前账户时启动", "Launch when you sign in"), a.startupEnabled)
		a.switchRow(fullscreenKey, a.ui("全屏自动避让", "Yield to fullscreen"), a.ui("全屏游戏或视频时暂停置顶", "Pause topmost over fullscreen"), a.prefs.FullscreenYield)
		d.keyFace(alertRow, sidebar, line)
		d.text(a.ui("到时提醒方式", "Alert channel"), box{settingsX + 14, alertRow.y + 8, 280, 22}, 14, 700, false, ink, dtLeft)
		d.text(a.ui("仅触发所选单一渠道，避免双重弹窗", "Single channel only, no duplicate popups"), box{settingsX + 14, alertRow.y + 30, 350, 18}, 11, 500, false, muted, dtLeft)
		a.panelButton(alertToastKey, "", a.ui("程序弹窗", "App Toast"), true, a.prefs.AlertChannel != alertChannelSystem)
		a.panelButton(alertSystemKey, "", a.ui("系统通知", "System"), true, a.prefs.AlertChannel == alertChannelSystem)
		d.segment(settingsX, footerLineY, panelRightEdge, footerLineY, line)
		d.text(a.ui("退出后可重新双击程序打开小刻", "Run the app again to bring Kay back"), box{settingsX, footerBtnY, 464, footerBtnH}, 13, 500, false, muted, dtLeft)
		a.panelButton(exitKey, "close", a.ui("退出程序", "Quit"), true, false)
	case keysPage:
		a.paintShortcutSettings()
	case displayPage:
		a.paintDisplayPage(now)
	case aboutPage:
		d.keyFace(box{settingsX, 140, 648, 91}, sidebar, line)
		d.text(a.ui(appName, appNameEN)+"   v"+appVersion, box{258, 147, 570, 37}, 20, 700, false, ink, dtLeft)
		d.text(a.ui("非官方同人多功能桌宠终端。角色及相关形象归原权利方所有。", "Unofficial fan desktop companion & utility terminal. Characters belong to their original rights holders."), box{258, 186, 610, 27}, 13, 500, false, muted, dtLeft)
		for i, v := range [][3]string{
			{"Unicode 17 / CLDR 48", "符号与中英文检索数据", "Symbol names and search data"},
			{"Noto Emoji", "彩色表情图形", "Emoji artwork"},
			{"Noto Sans CJK SC", "内置简繁字体子集", "Bundled CJK font subset"},
			{"OpenCC 1.2.0", "简繁字词表与地区字形", "Offline dictionaries and regional variants"},
		} {
			y := 247 + i*43
			d.text(v[0], box{250, y, 248, 39}, 15, 600, true, ink, dtLeft)
			d.text(a.ui(v[1], v[2]), box{506, y, 371, 39}, 14, 500, false, muted, dtLeft)
			d.segment(settingsX, y+40, panelRightEdge, y+40, line)
		}
		d.segment(settingsX, footerLineY, panelRightEdge, footerLineY, line)
		a.panelButton(licensesKey, "document", a.ui("查看完整许可与来源", "Full notices and credits"), true, false)
	}
}

func (a *application) modeCard(b box, title, description string, active bool) {
	d := a.draw
	fill, stroke, foreground := header, line, ink
	if a.over(b) {
		fill, stroke = opticRim, aqua
		if dayMode {
			fill, stroke = faceplate, ink
		}
	}
	if active {
		fill, stroke, foreground = rgb(74, 64, 39), amber, hotAmber
		if dayMode {
			fill, stroke, foreground = rgb(255, 234, 218), amber, ink
		}
	}
	if d.pressing && a.over(b) && !a.prefs.ReduceMotion {
		b.y += 2
		b.h -= 2
		stroke = amber
	}
	d.keyFace(b, fill, stroke)
	d.border(box{b.x + 14, b.y + 13, 17, 17}, field, stroke)
	if active {
		d.icon("check", b.x+14, b.y+13, amber)
	}
	d.text(title, box{b.x + 42, b.y + 8, b.w - 56, 24}, 15, 750, false, foreground, dtLeft)
	descColor := muted
	if active {
		descColor = tint(muted, ink, .48)
	}
	d.text(description, box{b.x + 42, b.y + 34, b.w - 56, 20}, 12, 500, false, descColor, dtLeft)
}

func (a *application) switchRow(b box, title, description string, on bool) {
	d := a.draw
	now := time.Now()
	fill, strokeRow := sidebar, line
	if a.over(b) {
		fill, strokeRow = opticRim, brightLine
		if dayMode {
			fill = faceplate
		}
	}
	if d.pressing && a.over(b) && !a.prefs.ReduceMotion {
		b.y += 2
		b.h -= 2
		strokeRow = amber
	}
	d.keyFace(b, fill, strokeRow)
	if b.h <= 48 {
		d.text(title, box{b.x + 14, b.y + 4, b.w - 72, 20}, 13, 700, false, ink, dtLeft)
		d.text(description, box{b.x + 14, b.y + 23, b.w - 72, 17}, 11, 500, false, muted, dtLeft)
	} else {
		d.text(title, box{b.x + 14, b.y + 8, b.w - 72, 22}, 14, 700, false, ink, dtLeft)
		d.text(description, box{b.x + 14, b.y + 31, b.w - 72, 19}, 12, 500, false, muted, dtLeft)
	}
	toggle := box{b.x + b.w - 50, b.y + (b.h-18)/2, 36, 18}
	p := a.switchProgress(title, on, now)
	leverX := toggle.x + 4 + int(float64(18)*p+0.5)
	leverColor := tint(dim, amber, p)
	stroke := tint(brightLine, amber, p)
	d.border(toggle, field, stroke)
	if p > 0.05 {
		d.fill(box{toggle.x + 2, toggle.y + 2, max(2, leverX-toggle.x-2), toggle.h - 4}, tint(field, amber, 0.22*p))
	}
	d.fill(box{leverX, toggle.y + 4, 10, 10}, leverColor)
}

func (a *application) paintShortcutSettings() {
	d := a.draw
	zh := a.prefs.Language != "en"
	scopeIdx := clamp(a.keysScope, 0, len(hotkeyScopes)-1)
	curScope := hotkeyScopes[scopeIdx]

	// 1. Panel-scope selector tabs (全局 / 符号面板 / 备忘/计时 / 转换/扩展)
	for i, sc := range hotkeyScopes {
		tb := hotkeyScopeTabBox(i)
		a.panelButton(tb, "", a.ui(sc.zh, sc.en), true, i == scopeIdx)
	}
	d.segment(settingsX, 170, panelRightEdge, 170, line)

	// 2. Active scope hotkey rows (including reserved slots clearly marked)
	actions := hotkeyActionsForScope(curScope.key)
	for i, act := range actions {
		row := hotkeyRowBox(i)
		btn := hotkeyButtonBox(i)
		rowFill, rowStroke := sidebar, line
		if act.Reserved {
			rowFill, rowStroke = field, quietLine
		}
		d.border(row, rowFill, rowStroke)
		tag := a.ui(curScope.zh, curScope.en)
		tagCol := aqua
		if act.Global {
			tagCol = amber
		}
		if act.Reserved {
			tag = a.ui("预留", "SLOT")
			tagCol = dim
		}
		d.fill(box{row.x, row.y, 3, row.h}, tagCol)
		labelCol := ink
		if act.Reserved {
			labelCol = muted
		}
		d.text("["+tag+"]  "+a.ui(act.ZH, act.EN), box{row.x + 14, row.y, 398, row.h}, 13, 600, false, labelCol, dtLeft)
		if act.Reserved {
			a.panelButton(btn, "", a.ui("待接入 · 预留槽位", "Reserved slot"), false, false)
			continue
		}
		recordingThis := a.recording && a.recordingAction == act.ID
		value := hotkeyDisplayString(a.prefs.hotkeyFor(act.ID), zh)
		if recordingThis {
			value = a.ui("按下新组合键...", "Press keys...")
		}
		a.panelButton(btn, "", value, true, recordingThis)
	}
	d.text(a.ui("除「呼出 / 收起面板」外，其余快捷键默认为空；录制时按 Backspace / Delete 可清空。", "Only open/close has a default key. Press Backspace/Delete while recording to clear."),
		box{settingsX, 422, 648, 20}, 11, 500, false, dim, dtLeft)

	d.segment(settingsX, footerLineY, panelRightEdge, footerLineY, line)
	status, statusColor := a.shortcutStatus, muted
	if a.shortcutConflict || a.recording || a.hotkeyID == 0 {
		statusColor = amber
	}
	if status == "" {
		switch {
		case a.recording:
			status = a.ui("请按下组合键 · Backspace 清空 · Esc 取消", "Press keys · Backspace clears · Esc cancels")
		case a.hotkeyID == 0:
			status = a.ui("全局呼出键被系统或应用占用，请点击重绑。", "Global shortcut unavailable. Click to rebind.")
		default:
			status = a.ui("按板块区分设置快捷键；已预留未来扩展功能占位。", "Bindings organized by panel scope with reserved slots.")
		}
	}
	d.text(status, box{settingsX, footerBtnY, hotkeyResetAll.x - settingsX - spSection, footerBtnH}, 12, 500, false, statusColor, dtLeft)
	a.panelButton(hotkeyResetAll, "", a.ui("全部恢复默认", "Reset all"), true, false)
}


func (a *application) paintDisplayPage(now time.Time) {
	_ = now
	d := a.draw

	// Row 1: Active Theme Tape Status + Direct Shortcut to Deck Studio
	cart := a.tape.currentCart()
	descZH := "在刻录台更换磁带即可实时切换「终末地 / 莱茵生命」全域主题与专属合成器音色"
	descEN := "Swap cassettes in Deck Studio to switch Endfield / Rhine Lab theme & synth engine"
	a.paintPrefCardFrame(displayThemeRow, a.ui("当前主题磁带 · "+cart.NameZH, "Active Tape · "+cart.NameEN), a.ui(descZH, descEN))
	a.panelButton(displayOpenDeckKey, "deck", a.ui("前往刻录台 →", "Open Deck →"), true, true)

	// Row 2: Top Bar Module Order (First 3 Pinned | 4th+ in Expand Drawer)
	d.keyFace(displayNavOrderRow, sidebar, line)
	d.fill(box{displayNavOrderRow.x, displayNavOrderRow.y, 4, displayNavOrderRow.h}, amber)
	d.text(a.ui("顶栏入口排序 · 前 3 项常驻顶栏，其余收纳至展开钮", "Top Bar Order · First 3 pinned, remaining in Expand drawer"),
		box{displayNavOrderRow.x + 16, displayNavOrderRow.y + 5, 420, 18}, 12, 700, false, ink, dtLeft)
	d.text(a.ui("常驻顶栏 (3)", "PINNED (3)"), box{displayNavOrderRow.x + 370, displayNavOrderRow.y + 5, 96, 18}, 10, 700, true, amber, dtRight)
	d.text(a.ui("展开抽屉", "DRAWER"), box{displayNavOrderRow.x + 516, displayNavOrderRow.y + 5, 118, 18}, 10, 700, true, aqua, dtRight)

	// Amber dashed divider between Slot #3 (index 2) and Slot #4 (index 3)
	divX := navOrderCardBox(2).x + navOrderCardBox(2).w + 12
	for yy := displayNavOrderRow.y + 24; yy < displayNavOrderRow.y+displayNavOrderRow.h-8; yy += 6 {
		d.fill(box{divX, yy, 2, 3}, amber)
	}

	order := a.prefs.navOrder()
	for i, id := range order {
		spec, ok := navModuleByID(id)
		if !ok {
			continue
		}
		card := navOrderCardBox(i)
		leftB := navOrderLeftBtn(i)
		rightB := navOrderRightBtn(i)
		isPinned := i < 3
		cFill, cStroke := rgb(30, 34, 41), line
		arrowBase := rgb(22, 26, 32)
		if dayMode {
			cFill = rgb(252, 251, 248)
			arrowBase = rgb(238, 237, 232)
		}
		if isPinned {
			cStroke = tint(line, amber, 0.55)
		} else {
			if dayMode {
				cFill = rgb(242, 241, 236)
			} else {
				cFill = rgb(24, 28, 34)
			}
			cStroke = tint(line, aqua, 0.55)
		}
		d.border(card, cFill, cStroke)

		// Left arrow button
		canL := i > 0
		lHov := canL && leftB.inside(a.hoverX, a.hoverY)
		if lHov && d.pressing && !a.prefs.ReduceMotion {
			leftB.y += 1
			leftB.h -= 1
		}
		d.border(leftB, tint(arrowBase, amber, 0.22*boolF(lHov)), tint(quietLine, amber, boolF(lHov)))
		lCol := dim
		if canL {
			lCol = tint(ink, amber, boolF(lHov))
		}
		d.text("◂", leftB, 11, 750, true, lCol, dtCenter)

		// Right arrow button
		canR := i < len(order)-1
		rHov := canR && rightB.inside(a.hoverX, a.hoverY)
		if rHov && d.pressing && !a.prefs.ReduceMotion {
			rightB.y += 1
			rightB.h -= 1
		}
		d.border(rightB, tint(arrowBase, amber, 0.22*boolF(rHov)), tint(quietLine, amber, boolF(rHov)))
		rCol := dim
		if canR {
			rCol = tint(ink, amber, boolF(rHov))
		}
		d.text("▸", rightB, 11, 750, true, rCol, dtCenter)

		// Module center label
		d.text(a.ui(spec.ZH, spec.EN), box{leftB.x + leftB.w + 2, card.y, rightB.x - (leftB.x + leftB.w) - 4, card.h}, 12, 700, false, ink, dtCenter)
	}

	// Row 3: Reduce Motion / Cursor Follow / Buddy Lyrics Floating OLED
	a.switchRow(motionKey, a.ui("减少动效", "Reduce motion"), a.ui("简化过渡动效", "Simplify animations"), a.prefs.ReduceMotion)
	a.switchRow(followKey, a.ui("光标跟随", "Cursor follow"), a.ui("面板微透视倾斜", "Subtle panel tilt"), a.prefs.FollowCursor)
	a.switchRow(buddyLyricKey, a.ui("桌宠歌词", "Buddy lyrics"), a.ui("时间板下显歌名歌词", "Song & LRC below clock"), !a.prefs.HideBuddyLyrics)

	segWell := rgb(20, 23, 27)
	if dayMode {
		segWell = rgb(228, 227, 221)
	}
	// Row 4: Language
	a.paintPrefCardFrame(languageRow, a.ui("界面语言", "Language"), a.ui("即时切换全部面板与提醒文案", "Switch all panel and alert labels live"))
	d.border(box{chineseKey.x - 2, chineseKey.y - 2, chineseKey.w + englishKey.w + 6, chineseKey.h + 4}, segWell, line)
	a.paintSegmentedOption(chineseKey, "A", "简体中文", a.prefs.Language != "en")
	a.paintSegmentedOption(englishKey, "B", "English", a.prefs.Language == "en")

	// Row 5: Default Launch Section (Last / Symbols / Memos / Deck Studio)
	a.paintPrefCardFrame(launchRow, a.ui("呼出优先显示", "Default view"), a.ui("选择打开面板时默认进入的板块", "Initial section when panel opens"))
	d.border(box{launchLastKey.x - 2, launchLastKey.y - 2, launchDeckKey.x + launchDeckKey.w - launchLastKey.x + 4, launchLastKey.h + 4}, segWell, line)
	a.paintSegmentedOption(launchLastKey, "", a.ui("上一次", "Last"), a.prefs.LaunchSection == launchLast)
	a.paintSegmentedOption(launchSymbolKey, "", a.ui("符号", "Symbols"), a.prefs.LaunchSection == launchSymbol)
	a.paintSegmentedOption(launchMemoKey, "", a.ui("备忘录", "Memos"), a.prefs.LaunchSection == launchMemo)
	a.paintSegmentedOption(launchDeckKey, "", a.ui("刻录台", "Deck"), a.prefs.LaunchSection == launchDeck)

	d.segment(settingsX, footerLineY, panelRightEdge, footerLineY, line)
	d.text(a.ui("点击 ◂ / ▸ 实时调整顶栏前 3 项常驻板块顺序 · 所有设置自动保存", "Use ◂ / ▸ to reorder pinned top-bar tabs live · settings auto-save"),
		box{settingsX, footerBtnY, 648, footerBtnH}, 12, 500, false, muted, dtLeft)
}
