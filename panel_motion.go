package main

import (
	"math"
	"time"
)

const (
	openDuration       = 455 * time.Millisecond
	pageDuration       = 270 * time.Millisecond
	categoryDuration   = 195 * time.Millisecond
	categoryScrollTime = 230 * time.Millisecond
	inspectDuration    = 175 * time.Millisecond
	linkDuration       = 235 * time.Millisecond
	pointerDuration    = 155 * time.Millisecond
	tileHoverDuration  = 130 * time.Millisecond
	tileFlashDuration    = 360 * time.Millisecond
	headerExpandDuration = 160 * time.Millisecond
	dialSwitchDuration   = 260 * time.Millisecond
	modeSlideDuration    = 240 * time.Millisecond
	tileLiftHeight     = 4
)

type panelTween struct {
	from, target float64
	since        time.Time
	duration     time.Duration
}

func (t panelTween) at(now time.Time) float64 {
	if t.since.IsZero() {
		return t.target
	}
	return mix(t.from, t.target, uiEase(uiProgress(now, t.since, 0, t.duration)))
}

func (t *panelTween) move(now time.Time, target float64, duration time.Duration) {
	if target != t.target {
		*t = panelTween{t.at(now), target, now, duration}
	}
}

func (t *panelTween) jump(target float64) { *t = panelTween{target: target} }

func (t panelTween) active(now time.Time) bool {
	return !t.since.IsZero() && now.Sub(t.since) < t.duration
}

type pickerMotion struct {
	mechanical                  bool
	opened, switched, inspected time.Time
	page, rail                  panelTween
	categoryScroll              panelTween
	previous, symbol            int
	pointerX, pointerY          panelTween
	hoveredTile                 int
	headerHovered               int
	headerExpand                [5]panelTween
	dialSwitch, modeSlide       panelTween
	feedback                    map[int]tileFeedback
}

// Panel points are projected from a plane whose depth varies around the lens.
type panelTilt struct{ x, y float64 }

func (t panelTilt) project(x, y float64) (float64, float64) {
	dx, dy := x-lensX, y-lensY
	depth := 1 + t.x*dx + t.y*dy
	return lensX + dx/depth, lensY + dy/depth
}

func (t panelTilt) logical(x, y int, scale float64) (int, int) {
	dx, dy := (float64(x)+.5)/scale-lensX, (float64(y)+.5)/scale-lensY
	depth := 1 - t.x*dx - t.y*dy
	return int(math.Ceil(lensX+dx/depth)) - 1, int(math.Ceil(lensY+dy/depth)) - 1
}

type tileFeedback struct {
	hover         panelTween
	inputAt       time.Time
	awaitingPaint bool
	suppressTint  bool
}

func (m *pickerMotion) begin(now time.Time) {
	*m = pickerMotion{opened: now, previous: -1, symbol: -1, hoveredTile: -1, headerHovered: -1}
	m.headerExpand[0].jump(1)
	m.dialSwitch.jump(1)
	m.modeSlide.jump(1)
}

func (m *pickerMotion) triggerDialSwitch(now time.Time, reduced bool) {
	if reduced {
		m.dialSwitch.jump(1)
		return
	}
	m.dialSwitch.jump(0)
	m.dialSwitch.move(now, 1, dialSwitchDuration)
}

func (m *pickerMotion) triggerModeSwitch(now time.Time, reduced bool) {
	m.triggerDialSwitch(now, reduced)
	if reduced {
		m.modeSlide.jump(1)
		return
	}
	m.modeSlide.jump(0)
	m.modeSlide.move(now, 1, modeSlideDuration)
	m.switched = now
}

func (m *pickerMotion) followPointer(now time.Time, x, y float64, reduced bool) {
	var dx, dy float64
	if x >= 0 && x < panelWidth && y >= 0 && y < panelHeight {
		dx = -.000026 * (x - lensX) / max(lensX, panelWidth-lensX)
		dy = -.000046 * (y - lensY) / max(lensY, panelHeight-lensY)
	}
	if reduced {
		m.pointerX.jump(dx)
		m.pointerY.jump(dy)
		return
	}
	m.pointerX.move(now, dx, pointerDuration)
	m.pointerY.move(now, dy, pointerDuration)
}

func (m pickerMotion) pointerTilt(now time.Time) panelTilt {
	return panelTilt{m.pointerX.at(now), m.pointerY.at(now)}
}

func (m *pickerMotion) holdPointer(tilt panelTilt) {
	m.pointerX.jump(tilt.x)
	m.pointerY.jump(tilt.y)
}

func (m *pickerMotion) resetTiles() {
	m.hoveredTile, m.feedback = -1, nil
}

func (m *pickerMotion) hoverTile(now time.Time, index int) {
	if index == m.hoveredTile {
		return
	}
	if m.hoveredTile >= 0 {
		feedback := m.feedback[m.hoveredTile]
		feedback.hover.move(now, 0, tileHoverDuration)
		m.feedback[m.hoveredTile] = feedback
	}
	m.hoveredTile = index
	if index >= 0 {
		feedback := m.feedback[index]
		feedback.suppressTint = false
		feedback.hover.move(now, 1, tileHoverDuration)
		m.saveTileFeedback(index, feedback)
	}
}

func (m *pickerMotion) flashTile(now time.Time, index int) {
	feedback := m.feedback[index]
	feedback.inputAt, feedback.awaitingPaint, feedback.suppressTint = now, true, true
	m.saveTileFeedback(index, feedback)
}

func (m *pickerMotion) visibleTileFeedback(now time.Time, index int) tileFeedback {
	feedback := m.feedback[index]
	if feedback.awaitingPaint {
		feedback.awaitingPaint = false
		feedback.inputAt = now
		m.feedback[index] = feedback
	}
	return feedback
}

func (m *pickerMotion) saveTileFeedback(index int, feedback tileFeedback) {
	if m.feedback == nil {
		m.feedback = make(map[int]tileFeedback)
	}
	m.feedback[index] = feedback
}

func (m *pickerMotion) tilesAnimating(now time.Time, reduced bool) bool {
	active := false
	for index, feedback := range m.feedback {
		if now.Sub(feedback.inputAt) < tileFlashDuration ||
			feedback.awaitingPaint && now.Sub(feedback.inputAt) < time.Second ||
			!reduced && feedback.hover.active(now) {
			active = true
		} else if index != m.hoveredTile {
			delete(m.feedback, index)
		}
	}
	return active
}

func (m pickerMotion) tileLift(index int, now time.Time, reduced bool) int {
	if reduced {
		return 0
	}
	f := m.feedback[index].hover.at(now)

	return int(math.Round(tileLiftHeight * f))
}

func (m *pickerMotion) browse(now time.Time, page int) {
	if math.Abs(float64(page)-m.page.at(now)) > 2 {
		// A distant keyboard jump should not roll past every intervening page.
		m.page.jump(float64(page))
		m.switched = now
		return
	}
	m.page.move(now, float64(page), pageDuration)
}

func (m *pickerMotion) inspect(now time.Time, id int) {
	if id != m.symbol {
		m.previous, m.symbol, m.inspected = m.symbol, id, now
	}
}

func (m *pickerMotion) scrollCategories(now time.Time, first int) {
	m.categoryScroll.move(now, float64(max(0, min(first, len(categories)-rows))), categoryScrollTime)
}

func (m *pickerMotion) selectCategory(now time.Time, index int) {
	if m.rail.target == float64(index) {
		return
	}
	m.rail.move(now, float64(index), categoryDuration)
	first := int(m.categoryScroll.target)
	if index < first {
		m.scrollCategories(now, index)
	} else if index >= first+rows {
		m.scrollCategories(now, index-rows+1)
	}
}

func (m pickerMotion) active(now time.Time) bool {
	return now.Sub(m.opened) < openDuration || now.Sub(m.switched) < categoryDuration ||
		now.Sub(m.inspected) < linkDuration || m.page.active(now) || m.rail.active(now) || m.categoryScroll.active(now) ||
		m.pointerX.active(now) || m.pointerY.active(now) || m.headerActive(now) || m.dialSwitch.active(now) || m.modeSlide.active(now)
}

func uiProgress(now, start time.Time, delay, duration time.Duration) float64 {
	if start.IsZero() {
		return 1
	}
	return min(1, max(0, float64(now.Sub(start)-delay)/float64(duration)))
}

// Industrial mechanical damping curve parameterized by activeTheme.
// Preserves full layered animation duration with crisp launch and taut settle.
func uiEase(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	bias, tail := activeTheme.easeBias, activeTheme.easeTail
	if bias+tail == 0 {
		bias, tail = 0.65, 0.35
	}
	inv := 1 - t
	return 1 - inv*inv*inv*inv*(bias+tail*inv)
}

func (m pickerMotion) step(t float64) float64 {
	if m.mechanical {
		return t * (.88 + .12*t) // continuous key travel, no frame quantization
	}
	return t
}
func (m pickerMotion) ring(now time.Time) float64 {
	return m.step(uiEase(uiProgress(now, m.opened, 15*time.Millisecond, 350*time.Millisecond)))
}

type projectionMotion struct {
	pilot, rim, glass, detail, sockets float64
}

func (m pickerMotion) projection(now time.Time) projectionMotion {
	return projectionMotion{
		pilot:   uiEase(uiProgress(now, m.opened, 0, 176*time.Millisecond)),
		rim:     m.ring(now),
		glass:   uiEase(uiProgress(now, m.opened, 112*time.Millisecond, 221*time.Millisecond)),
		detail:  uiEase(uiProgress(now, m.opened, 204*time.Millisecond, 209*time.Millisecond)),
		sockets: uiEase(uiProgress(now, m.opened, 126*time.Millisecond, 204*time.Millisecond)),
	}
}

func (m pickerMotion) linkProgress(now time.Time) float64 {
	return uiProgress(now, m.inspected, 0, linkDuration)
}

func (m pickerMotion) actions(now time.Time) float64 {
	return uiEase(uiProgress(now, m.opened, 215*time.Millisecond, 170*time.Millisecond))
}

func (m pickerMotion) railItem(index int, now time.Time) (arcCard, float64) {
	scroll := m.categoryScroll.at(now)
	b := categoryItem(index, scroll)
	slot := max(0, min(rows-1, index-int(scroll)))
	t := uiEase(uiProgress(now, m.opened, time.Duration(77+slot*24)*time.Millisecond, 157*time.Millisecond))
	b.x -= int(math.Round(31 * (1 - m.step(t))))
	return b, t
}

func (m pickerMotion) categoryAt(x, y int, now time.Time) int {
	if !categoryFrame.inside(x, y) {
		return -1
	}
	for i := range categories {
		if b, fade := m.railItem(i, now); fade >= .42 && b.onKey(x, y) {
			return i
		}
	}
	return -1
}

func (m pickerMotion) tile(index int, now time.Time) (arcCard, float64) {
	b := gridItem(index, m.page.at(now))
	b.lean = 13 + b.lean/4
	slot := index % perPage
	intro := uiEase(uiProgress(now, m.opened, time.Duration(114+(slot/columns)*26+(slot%columns)*8)*time.Millisecond, 171*time.Millisecond))
	incoming := uiEase(uiProgress(now, m.switched, time.Duration(slot/columns*11)*time.Millisecond, 150*time.Millisecond))
	t := min(intro, incoming)
	b.x += int(math.Round(20 * (1 - m.step(intro))))
	b.y += int(math.Round(11 * (1 - m.step(incoming))))
	return b, t
}

func (m pickerMotion) tileAt(x, y, count int, now time.Time, reduced bool) int {
	if !gridFrame.inside(x, y) {
		return -1
	}
	first := firstGridItem(m.page.at(now))
	for i := first; i < min(count, first+2*perPage); i++ {
		b, fade := m.tile(i, now)
		if fade < .42 {
			continue
		}
		if b.onCandidate(x, y) {
			return i
		}
		// The raised face remains clickable while the original footprint
		// keeps hover stable along its bottom edge.
		b.y -= m.tileLift(i, now, reduced)
		if b.onCandidate(x, y) {
			return i
		}
	}
	return -1
}

func (m pickerMotion) settled() pickerMotion {
	m.opened, m.switched, m.inspected = time.Time{}, time.Time{}, time.Time{}
	m.page.jump(m.page.target)
	m.rail.jump(m.rail.target)
	m.categoryScroll.jump(m.categoryScroll.target)
	m.pointerX.jump(0)
	m.pointerY.jump(0)
	for i := range m.headerExpand {
		m.headerExpand[i].jump(m.headerExpand[i].target)
	}
	m.dialSwitch.jump(1)
	m.modeSlide.jump(1)
	return m
}

// Both editor modules follow the same stagger and easing as the symbol bank.
// Only their position changes. A scale animation would blur text and rewrap it.
func (m pickerMotion) editorOffsets(now time.Time) (offset [2]int) {
	for i := range offset {
		t := m.step(uiEase(uiProgress(now, m.opened, time.Duration(114+i*26)*time.Millisecond, 171*time.Millisecond)))
		offset[i] = int(math.Round(12 * (1 - t)))
	}
	return
}

// This temporary restriction must not overwrite the user's saved preference.
func trackingEnabled(enabled, converter, settings bool) bool {
	return enabled && !converter && !settings
}

func (m *pickerMotion) updateHeader(now time.Time, activeIdx, hoveredIdx int, reduced bool) bool {
	changed := false
	m.headerHovered = hoveredIdx
	for i := range m.headerExpand {
		target := 0.0
		if i == activeIdx || i == hoveredIdx {
			target = 1.0
		}
		if m.headerExpand[i].target != target {
			changed = true
			if reduced {
				m.headerExpand[i].jump(target)
			} else {
				m.headerExpand[i].move(now, target, headerExpandDuration)
			}
		}
	}
	return changed
}

func (m pickerMotion) headerFactors(now time.Time) [5]float64 {
	var f [5]float64
	for i := range f {
		f[i] = m.headerExpand[i].at(now)
	}
	return f
}

func (m pickerMotion) headerActive(now time.Time) bool {
	for i := range m.headerExpand {
		if m.headerExpand[i].active(now) {
			return true
		}
	}
	return false
}
