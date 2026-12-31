package main

import (
	"testing"
	"time"
)

func TestPanelTileHitsFollowTheNewGrid(t *testing.T) {
	var m pickerMotion
	now := time.Now()
	for slot := range perPage {
		b, _ := m.tile(slot, now)
		if !gridFrame.inside(b.leftAt(0), b.y) || !gridFrame.inside(b.leftAt(b.h-1)+b.w-1, b.y+b.h-1) {
			t.Fatalf("tile %d exceeds the grid frame", slot)
		}
		if got := m.tileAt(b.x+b.w/2, b.y+b.h/2, perPage, now, false); got != slot {
			t.Fatalf("tile %d hit tile %d", slot, got)
		}
		middle := b.y + b.h/2
		right := b.leftAt(b.h/2) + b.w
		bottom := b.x + b.w/2
		if m.tileAt(right, middle+b.candidateSlope(right), perPage, now, false) != -1 ||
			m.tileAt(bottom, b.y+b.h+b.candidateSlope(bottom), perPage, now, false) != -1 {
			t.Fatalf("tile %d overlaps the gaps between candidates", slot)
		}
	}
}

func TestPanelScrollKeepsMovingSymbolsSelectable(t *testing.T) {
	start := time.Unix(100, 0)
	var m pickerMotion
	m.browse(start, 1)
	at := start.Add(75 * time.Millisecond)
	for _, index := range []int{18, 25} {
		b, _ := m.tile(index, at)
		if got := m.tileAt(b.x+b.w/2, b.y+b.h/2, 3*perPage, at, false); got != index {
			t.Fatalf("visible moving symbol %d points to %d", index, got)
		}
	}
	position := m.page.at(at)
	m.browse(at, 2)
	if m.page.at(at) != position {
		t.Fatal("rolling again should continue from the displayed position")
	}
	end := at.Add(pageDuration)
	if m.page.at(end) != 2 || m.settled().page.at(at) != 2 {
		t.Fatal("normal scrolling and reduced motion must settle on the target page")
	}
}

func TestPanelRevealsLensBeforeKeys(t *testing.T) {
	var m pickerMotion
	now := time.Unix(100, 0)
	m.begin(now)
	first := now.Add(99 * time.Millisecond)
	card := gridItem(0, 0)
	if m.ring(first) <= .4 || m.tileAt(card.x+card.w/2, card.y+card.h/2, perPage, first, false) >= 0 {
		t.Fatal("invisible keys should not accept clicks while the lens unfolds")
	}
	end := now.Add(openDuration)
	if m.ring(end) != 1 || m.active(end) || m.settled().active(now) {
		t.Fatal("the opening animation should stop after the keys are seated")
	}
}

func TestProjectionPowersUpInLayers(t *testing.T) {
	var m pickerMotion
	now := time.Unix(100, 0)
	m.begin(now)
	pilot := m.projection(now.Add(72 * time.Millisecond))
	if pilot.pilot <= 0 || pilot.glass != 0 || pilot.detail != 0 || pilot.sockets != 0 {
		t.Fatalf("the pilot rings should show before the glass and contacts: %+v", pilot)
	}
	glass := m.projection(now.Add(185 * time.Millisecond))
	if glass.glass <= 0 || glass.sockets <= 0 || glass.detail != 0 {
		t.Fatalf("the glass and terminals should precede the symbol readout: %+v", glass)
	}
	if f := m.settled().projection(now); f != (projectionMotion{1, 1, 1, 1, 1}) {
		t.Fatalf("reduced motion should draw every projection layer immediately: %+v", f)
	}
}

func TestPanelCardsShareTheCircularLensTrack(t *testing.T) {
	lens := lensOpening(1)
	if lens.w != lens.h || lens.x+lens.w/2 != lensX || lens.y+lens.h/2 != lensY {
		t.Fatalf("the settled lens needs a circular footprint around its track origin: %+v", lens)
	}
	for row := range rows {
		left, right := categoryItem(row, 0), gridItem(row*columns, 0)
		if left.y != right.y || left.x+left.w+right.x != 2*lensX || left.lean != -right.lean {
			t.Fatalf("row %d should mirror around the lens: %+v and %+v", row, left, right)
		}
		y := right.y + right.h/2
		portY := y - (y-lensY)/18
		leading := rimPortX(portY, 1)
		if leading <= lensX || leading >= right.x || rimPortX(portY, -1) != 2*lensX-leading {
			t.Fatalf("row %d connection should land in the gap between the rim and the cards", row)
		}
	}
	if gridItem(columns, 0).x-gridItem(0, 0).x < 32 {
		t.Fatal("the side modules should visibly curve out from the top toward the equator")
	}
}

func TestCategoryRailScrollAndClipping(t *testing.T) {
	start := time.Unix(400, 0)
	var m pickerMotion
	m.scrollCategories(start, 1)
	at := start.Add(80 * time.Millisecond)
	b, _ := m.railItem(2, at)
	if got := m.categoryAt(b.x+b.w/2, b.y+b.h/2, at); got != 2 {
		t.Fatalf("moving category hit row %d instead of row 2", got)
	}
	if m.categoryAt(125, categoryFrame.y-1, at) != -1 {
		t.Fatal("a partially hidden card must be clipped for input")
	}
	m.scrollCategories(at, 99)
	last := len(categories) - 1
	at = at.Add(categoryScrollTime)
	b, _ = m.railItem(last, at)
	if got := m.categoryAt(b.x+b.w/2, b.y+b.h/2, at); got != last {
		t.Fatalf("could not reach the last category, got %d", got)
	}
	m.selectCategory(at, 1)
	if m.settled().categoryScroll.at(at) != 1 {
		t.Fatal("changing to a hidden category should scroll it into view, even with reduced motion")
	}
}

func TestPanelPositionLeavesCompanionExposedWhenItFits(t *testing.T) {
	area := box{-1364, 0, 1364, 1024}
	for _, test := range []struct {
		name  string
		buddy box
		wantX int
		wantY int
	}{
		{"right edge", box{-150, 620, 150, 187}, -1062, 255},
		{"left edge", box{-1364, 620, 150, 187}, -1206, 255},
		{"middle near bottom", box{-755, 645, 150, 187}, -1132, 85},
		{"middle near top", box{-755, 85, 150, 187}, -1132, 280},
	} {
		x, y := panelPosition(area, test.buddy, panelWidth, panelHeight, 8)
		if x != test.wantX || y != test.wantY {
			t.Errorf("%s: expected (%d, %d), got (%d, %d)", test.name, test.wantX, test.wantY, x, y)
		}
	}
}
