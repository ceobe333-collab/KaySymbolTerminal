package main

import (
	"testing"
	"time"
)

func TestFocusReacquiresOnlyAfterWindowSettles(t *testing.T) {
	var focus stableFocus
	start := time.Unix(15, 0)
	at := func(ms int) time.Time { return start.Add(time.Duration(ms) * time.Millisecond) }
	if focus.ready(10, at(0)) || focus.ready(0, at(30)) || focus.ready(11, at(100)) || focus.ready(11, at(119)) {
		t.Fatal("stale or transient focus became eligible for input")
	}
	if !focus.ready(11, at(130)) {
		t.Fatal("replacement focus did not become eligible for continuation")
	}
	if focus.ready(12, at(131)) || focus.ready(11, at(140)) {
		t.Fatal("subsequent focus transitions carried stale stability")
	}
}

func TestRootDoesNotReplaceChildCaret(t *testing.T) {
	if outputFocus(10, 11, 10) != 0 || outputFocus(10, 11, 12) != 12 || outputFocus(10, 10, 10) != 10 {
		t.Fatal("incorrect treatment of a temporary root focus or replacement child")
	}
}
