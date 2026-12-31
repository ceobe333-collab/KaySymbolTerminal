package main

import "time"

// A replacement focus window must belong to the same target and remain focused
// across two observations before input can follow it.
type stableFocus struct {
	window uintptr
	since  time.Time
}

func (f *stableFocus) ready(window uintptr, now time.Time) bool {
	if f.window != window {
		f.window, f.since = window, now
		return false
	}
	return window != 0 && now.Sub(f.since) >= 22*time.Millisecond
}

// After activating a window that had a child editor, its top-level can briefly
// become focused before that editor is reinstated or replaced.
func outputFocus(top, original, current uintptr) uintptr {
	if original != 0 && original != top && current == top {
		return 0
	}
	return current
}
