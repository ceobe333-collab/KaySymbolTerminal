package main

import "unsafe"

func (a *application) ui(chinese, english string) string {
	if a.prefs.Language == "en" {
		return english
	}
	return chinese
}

func (a *application) title() string {
	return a.ui(appName, appNameEN) + "  v" + appVersion
}

func (a *application) panelTitle() string {
	return a.title() + a.ui(" / 面板", " / Panel")
}

func (a *application) setLanguage(language string) {
	if a.prefs.Language == language {
		return
	}
	a.prefs.Language = language
	a.prefs.save()
	a.status, a.shortcutStatus = "", ""
	a.recording = false
	call(setWindowText, a.buddy, uintptr(unsafe.Pointer(textPointer(a.title()))))
	call(setWindowText, a.panel, uintptr(unsafe.Pointer(textPointer(a.panelTitle()))))
	clear(a.tray.Tip[:])
	copy(a.tray.Tip[:], utf16Text(a.title()))
	call(shellNotify, 1, uintptr(unsafe.Pointer(&a.tray)))
	a.updateSearchCue()
	a.redraw()
}

func (a *application) updateSearchCue() {
	cue := a.ui("检索符号或编码", "Search symbols or codes")
	if a.memoMode {
		switch {
		case a.memos.subTab == memoTabEvents && a.memos.rightView == memoViewCompose && a.memos.catManageOpen:
			cue = a.ui("输入分类名称（回车添加/保存）", "Enter category name (Enter to save)")
		case a.memos.subTab == memoTabDaily && a.memos.dailyEditOpen:
			cue = a.ui("输入日常提醒名称（回车保存）", "Enter habit title (Enter to save)")
		default:
			cue = a.ui("输入事件标题（回车确认）", "Enter event title (Enter to confirm)")
		}
	}
	call(sendMessage, a.edit, 0x1501, 1, uintptr(unsafe.Pointer(textPointer(cue))))
	a.editNeedsRedraw = true
}
