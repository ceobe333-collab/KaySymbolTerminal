package main

import (
	"math"
	"time"
)

type screenSide int

const (
	noSide    screenSide = 0
	leftSide  screenSide = -1
	rightSide screenSide = 1
)

const (
	edgeDistance = 24
	dockDelay    = 650 * time.Millisecond
	peekDelay    = 190 * time.Millisecond
	dockSlide    = .23
	peekSlide    = .19
)

type edgeSlide struct {
	from, to float64
	since    time.Time
}

func (s edgeSlide) at(now time.Time, duration float64) float64 {
	return mix(s.from, s.to, ramp(now.Sub(s.since).Seconds(), 0, duration))
}

func (s *edgeSlide) move(now time.Time, to, duration float64) {
	if s.to != to {
		*s = edgeSlide{s.at(now, duration), to, now}
	}
}

type companionDock struct {
	side, candidate   screenSide
	candidateAt       time.Time
	awaySince         time.Time
	parkedAt          time.Time
	body, head        edgeSlide
	blocked, holdIdle bool
	returnAfterPanel  bool
}

type dockFrame struct {
	side            screenSide
	park, peek, ear float64
}

func nearbySide(left, right, workLeft, workRight, margin int) screenSide {
	lo, hi := left-workLeft, workRight-right
	switch {
	case lo == hi || min(lo, hi) < 0 || min(lo, hi) > margin:
		return noSide
	case lo < hi:
		return leftSide
	default:
		return rightSide
	}
}

func (d *companionDock) parked() bool { return d.body.to == 1 }

func (d *companionDock) wait(now time.Time, side screenSide) bool {
	if side != d.candidate {
		d.candidate, d.candidateAt = side, now
	}
	return side != noSide && now.Sub(d.candidateAt) >= dockDelay
}

func (d *companionDock) park(now time.Time, side screenSide) {
	var body edgeSlide
	parkedAt := now
	if d.side == side {
		body = d.body
		if body.at(now, dockSlide) > .002 {
			parkedAt = d.parkedAt
		}
	}
	*d = companionDock{side: side, body: body, parkedAt: parkedAt}
	d.body.move(now, 1, dockSlide)
}

func (d *companionDock) reveal(now time.Time, drag bool) {
	d.wait(now, noSide)
	d.body.move(now, 0, dockSlide)
	d.blocked, d.holdIdle = !drag, !drag
	d.returnAfterPanel = false
}

func (d *companionDock) showForPanel(now time.Time) {
	if d.parked() {
		d.reveal(now, true)
		d.head.move(now, 0, peekSlide)
		d.returnAfterPanel = true
	}
}

func (d *companionDock) closePanel(now time.Time) {
	if d.returnAfterPanel {
		d.park(now, d.side)
	}
}

func (d *companionDock) updatePeek(now time.Time, over bool) {
	if over {
		d.awaySince = time.Time{}
		d.head.move(now, 1, peekSlide)
	} else if d.awaySince.IsZero() {
		d.awaySince = now
	} else if now.Sub(d.awaySince) >= peekDelay {
		d.head.move(now, 0, peekSlide)
	}
}

func (d companionDock) frame(now time.Time, still bool) dockFrame {
	f := dockFrame{side: d.side, park: d.body.to, peek: d.head.to}
	if still {
		return f
	}
	f.park, f.peek = d.body.at(now, dockSlide), d.head.at(now, peekSlide)
	const first, interval = 1.25, 5.2
	if phase := now.Sub(d.parkedAt).Seconds() - first; f.park > .002 && !d.parkedAt.IsZero() && phase >= 0 {
		age := math.Mod(phase, interval)
		f.ear = .16*earFlick(age) + .095*earFlick(age-.235)
	}
	return f
}
