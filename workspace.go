package main

import "math"

// The artwork uses its own reference coordinates. All hit tests and native
// editors use this same transform to reach the desktop's client coordinates.
type workViewport struct {
	box
	scale float64
}

func fitWorkViewport(width, height int, scale float64) workViewport {
	top := int(math.Round(72 * scale))
	bottom := height - int(math.Round(82*scale))
	zoom := min(float64(width)/panelWidth, float64(bottom-top)/panelHeight)
	zoom = max(.01, zoom)
	w, h := int(math.Round(panelWidth*zoom)), int(math.Round(panelHeight*zoom))
	return workViewport{box{(width - w) / 2, top + (bottom-top-h)/2, w, h}, zoom}
}
func (v workViewport) pointAt(x, y int, t panelTilt) (int, int) {
	return t.logical(x-v.x, y-v.y, v.scale)
}
func toolRoute(id string) int {
	switch id {
	case "events", "edit", "new":
		return 2
	case "chrono":
		return 3
	case "deck", "library":
		return 4
	default:
		return -1
	}
}
func fullToolFor(id string) string {
	switch id {
	case "route2", "agenda", "tasksFull":
		return "events"
	case "route3", "dial", "timerDetails":
		return "chrono"
	case "mediaLibrary":
		return "library"
	case "route4", "nowPlaying":
		return "deck"
	case "world", "daily", "symbols", "convert", "studio", "settings", "new", "edit", "events", "chrono", "deck", "library":
		return id
	}
	return ""
}
func workTitle(id string, en bool) string {
	title := map[string][2]string{
		"world": {"世界时钟", "World clocks"}, "daily": {"日常提醒", "Daily reminders"},
		"events": {"事项管理", "Tasks"}, "edit": {"编辑事项", "Edit task"}, "new": {"新建事项", "New task"}, "chrono": {"专注计时", "Focus timer"},
		"deck": {"磁带机", "Tape deck"}, "library": {"节拍与曲库", "Beat & library"}, "studio": {"声音创作", "Sound studio"},
		"symbols": {"符号输入", "Symbols"}, "convert": {"简繁转换", "Conversion"}, "settings": {"系统设置", "Settings"},
	}[id]
	if en {
		return title[1]
	}
	return title[0]
}
