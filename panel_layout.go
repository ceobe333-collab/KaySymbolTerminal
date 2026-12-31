package main

import "math"

const (
	panelWidth  = 904
	panelHeight = 552
	cornerCut   = 19

	cardTop    = 127
	cardHeight = 68
	rowPitch   = 78
	tileW      = 58
	tileStepX  = 62
	categoryW  = 130
	columns    = 6
	rows       = 4
	perPage    = columns * rows

	lensX         = 334
	lensY         = 278
	lensRadius    = 146
	rimPortRadius = 155
	orbitRadius    = 174
	settingsX      = 240
	spEdge         = 16
	spSection      = 12
	spGap          = 8
	spTight        = 6
	panelRightEdge = panelWidth - spEdge // 888
	footerLineY    = 448
	footerBtnY     = 458
	footerBtnH     = 38
)

type box struct{ x, y, w, h int }

func (b box) inside(x, y int) bool {
	return x >= b.x && x < b.x+b.w && y >= b.y && y < b.y+b.h
}

func rimPortX(y, side int) int {
	dy := min(rimPortRadius, int(math.Abs(float64(y-lensY))))
	return lensX + side*int(math.Round(math.Sqrt(float64(rimPortRadius*rimPortRadius-dy*dy))))
}

type arcCard struct {
	box
	lean int
}

func (b arcCard) leftAt(row int) int {
	return b.x + int(math.Round(float64(b.lean)*(float64(row)/float64(b.h)-.5)))
}

func (b arcCard) onKey(x, y int) bool {
	line := y - b.y
	if line < 0 || line >= b.h {
		return false
	}
	left := b.leftAt(line)
	return x >= left && x < left+b.w
}

var (
	symbolTab       = box{232, 18, 88, 39}
	convertTab      = box{328, 18, 42, 39}
	standbyKey      = box{378, 18, 42, 39}
	standbyBackKey  = box{363, 358, 178, 38}
	searchFrame     = box{428, 18, 366, 39}
	searchEdit      = box{459, 26, 295, 24}
	clearKey        = box{759, 23, 28, 28}
	settingsKey     = box{802, 18, 42, 39}
	closeKey        = box{852, 18, 36, 39}
	categoryFrame   = box{12, 121, 222, 317}
	categoryWheel   = box{12, 86, 222, 417}
	categoryPrev    = box{32, footerBtnY, 36, footerBtnH}
	categoryNext    = box{160, footerBtnY, 36, footerBtnH}
	gridFrame       = box{428, 116, 464, 326}
	previousKey     = box{752, footerBtnY, 36, footerBtnH}
	nextKey         = box{panelRightEdge - 36, footerBtnY, 36, footerBtnH}
	copyKey         = box{206, footerBtnY, 120, footerBtnH}
	insertKey       = box{334, footerBtnY, 120, footerBtnH}
	clickMode       = box{settingsX, 150, 320, 62}
	hoverMode       = box{568, 150, 320, 62}
	topmostKey      = box{settingsX, 242, 320, 58}
	edgeHideKey     = box{568, 242, 320, 58}
	startupOption   = box{settingsX, 308, 320, 58}
	fullscreenKey   = box{568, 308, 320, 58}
	alertRow        = box{settingsX, 376, 648, 56}
	alertToastKey   = box{628, 386, 120, 36}
	alertSystemKey  = box{756, 386, 120, 36}
	displayThemeRow    = box{settingsX, 126, 648, 52}
	displayOpenDeckKey = box{736, 134, 140, 36}
	displayNavOrderRow = box{settingsX, 188, 648, 66}
	motionKey          = box{settingsX, 264, 210, 52}
	followKey          = box{settingsX + 219, 264, 210, 52}
	buddyLyricKey      = box{settingsX + 438, 264, 210, 52}
	languageRow        = box{settingsX, 326, 648, 52}
	chineseKey         = box{628, 334, 122, 36}
	englishKey         = box{752, 334, 122, 36}
	launchRow          = box{settingsX, 388, 648, 52}
	launchLastKey      = box{468, 396, 98, 36}
	launchSymbolKey    = box{568, 396, 98, 36}
	launchMemoKey      = box{668, 396, 102, 36}
	launchDeckKey      = box{772, 396, 104, 36}
	shortcutRow     = box{settingsX, 137, 648, 105}
	shortcutKey     = box{254, 171, 438, 35}
	shortcutReset   = box{707, 171, 162, 35}
	licensesKey     = box{settingsX, footerBtnY, 256, footerBtnH}
	exitKey         = box{panelRightEdge - 164, footerBtnY, 164, footerBtnH}
)

const (
	basicPage = iota
	keysPage
	displayPage
	aboutPage
)

var settingsSections = [4]struct{ zh, en, icon string }{
	{"基础设置", "General", "settings"},
	{"快捷键", "Shortcuts", "keyboard"},
	{"界面", "Appearance", "screen"},
	{"许可", "Licenses", "document"},
}

const hotkeyMaxVisibleRows = 5

func settingsTargets(page int) []box {
	switch page {
	case basicPage:
		return []box{clickMode, hoverMode, topmostKey, edgeHideKey, startupOption, fullscreenKey, alertToastKey, alertSystemKey, exitKey}
	case keysPage:
		targets := make([]box, 0, 4+hotkeyMaxVisibleRows+1)
		for i := 0; i < 4; i++ {
			targets = append(targets, hotkeyScopeTabBox(i))
		}
		for i := 0; i < hotkeyMaxVisibleRows; i++ {
			targets = append(targets, hotkeyButtonBox(i))
		}
		return append(targets, hotkeyResetAll)
	case displayPage:
		return displaySettingsTargets()
	case aboutPage:
		return []box{licensesKey}
	}
	return nil
}

// Nav-order cards inside displayNavOrderRow (y=188..254):
// Slots 0..2 sit left of the dashed divider (Pinned 3), Slot 3 sits right (Drawer).
func navOrderCardBox(slot int) box {
	x := settingsX + 12 + slot*152
	if slot >= 3 {
		x += 24 // Extra visual gap across the Pinned(3) | Drawer divider
	}
	return box{x, 214, 144, 32}
}

func navOrderLeftBtn(slot int) box {
	c := navOrderCardBox(slot)
	return box{c.x + 4, c.y + 4, 22, 24}
}

func navOrderRightBtn(slot int) box {
	c := navOrderCardBox(slot)
	return box{c.x + c.w - 26, c.y + 4, 22, 24}
}

func displaySettingsTargets() []box {
	list := make([]box, 0, 17)
	list = append(list, displayOpenDeckKey)
	for i := 0; i < 4; i++ {
		list = append(list, navOrderLeftBtn(i), navOrderRightBtn(i))
	}
	list = append(list,
		motionKey, followKey, buddyLyricKey,
		chineseKey, englishKey,
		launchLastKey, launchSymbolKey, launchMemoKey, launchDeckKey,
	)
	return list
}

func isSettingsTarget(page, x, y int) bool {
	for _, b := range settingsTargets(page) {
		if b.inside(x, y) {
			return true
		}
	}
	return false
}

func lensOpening(amount float64) box {
	rx := int(lensRadius * (.37 + .63*amount))
	ry := int(lensRadius * (.14 + .86*amount))
	return box{lensX - rx, lensY + int(53*(1-amount)) - ry, rx * 2, ry * 2}
}

func orbitX(y, side int) int {
	// Only the visible part of the rail curves around the lens. Entries just
	// outside the viewport keep that endpoint while waiting to scroll in.
	dy := max(-137, min(137, y-lensY))
	reach := math.Sqrt(float64(orbitRadius*orbitRadius - dy*dy))
	return lensX + side*int(math.Round(reach))
}

func cardOnOrbit(row float64, width, side int) arcCard {
	y := cardTop + int(math.Round(row*rowPitch))
	x := orbitX(y+cardHeight/2, side)
	if side < 0 {
		x -= width
	}
	lean := (orbitX(y+cardHeight-8, side) - orbitX(y+8, side)) / 2
	return arcCard{box{x, y, width, cardHeight}, lean}
}

func gridItem(index int, page float64) arcCard {
	b := cardOnOrbit(float64(index/columns)-page*rows, tileW, 1)
	b.x += index % columns * tileStepX
	return b
}

func (b arcCard) candidateSlope(x int) int {
	return int(math.Round(-.17 * float64(x-b.x-b.w/2)))
}

func (b arcCard) onCandidate(x, y int) bool {
	return b.onKey(x, y-b.candidateSlope(x))
}

func categoryItem(index int, scroll float64) arcCard {
	return cardOnOrbit(float64(index)-scroll, categoryW, -1)
}

func firstGridItem(page float64) int {
	return max(0, int(math.Floor(page))*perPage)
}

func panelPosition(area, buddy box, width, height, gap int) (int, int) {
	const margin = 4
	left, top := area.x+margin, area.y+margin
	right, bottom := area.x+area.w-margin, area.y+area.h-margin
	leftOf, rightOf := buddy.x-width-gap, buddy.x+buddy.w+gap
	clampPosition := func(value, minValue, maxValue int) int {
		return min(max(value, minValue), max(minValue, maxValue))
	}
	y := clampPosition(buddy.y+buddy.h-height, top, bottom-height)
	if leftOf >= left {
		return leftOf, y
	}
	if rightOf+width <= right {
		return rightOf, y
	}
	x := clampPosition(buddy.x+(buddy.w-width)/2, left, right-width)
	if above := buddy.y - height - gap; above >= top {
		return x, above
	}
	if below := buddy.y + buddy.h + gap; below+height <= bottom {
		return x, below
	}
	if buddy.x-left >= right-(buddy.x+buddy.w) {
		return left, y
	}
	return right - width, y
}

var (
	regionalKey  = box{514, 18, 151, 39}
	exchangeKey  = box{229, footerBtnY, 210, footerBtnH}
	highlightKey = box{504, footerBtnY, 160, footerBtnH}
	copyTextKey  = box{672, footerBtnY, 216, footerBtnH}
	clearTextKey = box{830, 128, 50, 26}
	pasteTextKey = box{768, 128, 54, 26}
	inputFrame   = box{504, 122, 384, 152}
	outputFrame  = box{504, 286, 384, 152}
	inputEditor  = box{516, 160, 360, 105}
	outputEditor = box{516, 324, 360, 105}
)

func sourceKey(index int) box { return box{564 + index*82, 82, 78, 30} }

func hotkeyScopeTabBox(index int) box {
	return box{settingsX + index*164, 132, 156, 30}
}

func hotkeyRowBox(index int) box {
	return box{settingsX, 178 + index*48, 648, 40}
}

func hotkeyButtonBox(index int) box {
	return box{settingsX + 424, 184 + index*48, 214, 28}
}

// Keep hotkeyResetAll right-aligned at panelRightEdge (888) and narrower than exitKey (164px)
// so TestSectionTargets verifies exitKey.x (724) is inactive on keysPage.
var hotkeyResetAll = box{panelRightEdge - 148, footerBtnY, 148, footerBtnH}

type headerMetrics struct {
	pinned   [3]box
	expand   box
	search   box
	edit     box
	clear    box
	settings box
}

// computeHeaderLayout sizes the 3 pinned tactical slots + 1 expand drawer trigger
// + right-anchored settings button, letting the center capsule expand cleanly.
func computeHeaderLayout(expand [5]float64, pinnedExpandedW [3]int) headerMetrics {
	const (
		leftStart      = 232
		rightEnd       = panelRightEdge - 36 - spGap // 844
		gap            = spGap                       // 8
		topY           = 18
		height         = 39
		pinCollapsed   = 42
		moreCollapsed  = 32
		moreExpanded   = 98
		setCollapsed   = 42
		setExpanded    = 88
	)
	var pinned [3]box
	x := leftStart
	for i := range 3 {
		t := max(0, min(1, expand[i]))
		expW := pinnedExpandedW[i]
		if expW < pinCollapsed {
			expW = 92
		}
		w := int(math.Round(float64(pinCollapsed) + float64(expW-pinCollapsed)*t))
		pinned[i] = box{x, topY, w, height}
		x += w + gap
	}
	tMore := max(0, min(1, expand[3]))
	moreW := int(math.Round(float64(moreCollapsed) + float64(moreExpanded-moreCollapsed)*tMore))
	expandBtn := box{x, topY, moreW, height}

	_ = setExpanded
	// Top-right Settings button stays fixed 42px (no hover expansion or search-bar shift).
	setBtn := box{rightEnd - setCollapsed, topY, setCollapsed, height}

	sx := expandBtn.x + expandBtn.w + gap
	sw := max(110, setBtn.x-gap-sx)
	search := box{sx, topY, sw, height}
	edit := box{sx + 31, 26, max(40, sw-71), 24}
	clear := box{sx + sw - 35, 23, 28, 28}
	return headerMetrics{
		pinned:   pinned,
		expand:   expandBtn,
		search:   search,
		edit:     edit,
		clear:    clear,
		settings: setBtn,
	}
}

// Unified dropdown drawer geometry supporting:
//   - navDrawerModeExpand: overflow primary modules (excluding slot) + direct SLOT secondary tools + reorder link
//   - navDrawerModeSlot:   direct SLOT secondary tools anchored right below a pinned SLOT 01 header button
const (
	navDrawerClosed = iota
	navDrawerExpand
	navDrawerSlot
)

func navDrawerBox(anchor box, primaryCount int, includeSlotTools bool, includeReorder bool) box {
	const w = 212
	h := 8
	if primaryCount > 0 {
		h += primaryCount*34 + 6
	}
	if includeSlotTools {
		h += 18 + len(slotSecondaryTools)*34 + 4
	}
	if includeReorder {
		h += 10 + 30
	}
	h += 6
	x := clamp(anchor.x, 16, panelRightEdge-w)
	return box{x, anchor.y + anchor.h + 5, w, h}
}

func navDrawerPrimaryItemBox(drawer box, idx int) box {
	return box{drawer.x + 8, drawer.y + 8 + idx*34, drawer.w - 16, 30}
}

func navDrawerSlotHeaderY(drawer box, primaryCount int) int {
	y := drawer.y + 8
	if primaryCount > 0 {
		y += primaryCount*34 + 6
	}
	return y
}

func navDrawerSlotToolBox(drawer box, primaryCount int, toolIdx int) box {
	y0 := navDrawerSlotHeaderY(drawer, primaryCount) + 18
	return box{drawer.x + 8, y0 + toolIdx*34, drawer.w - 16, 30}
}

func navDrawerReorderBox(drawer box) box {
	return box{drawer.x + 8, drawer.y + drawer.h - 36, drawer.w - 16, 28}
}

// headerRegionalBox places the Convert-mode "Local terms" toggle strictly inside
// the dynamic header search span so it never overlaps any expanded button.
func headerRegionalBox(hdr headerMetrics) box {
	const prefW = 151
	if hdr.search.w >= 268 {
		w := min(prefW, hdr.search.w-78)
		return box{hdr.search.x + hdr.search.w - w, hdr.search.y, w, hdr.search.h}
	}
	w := min(prefW, max(92, hdr.search.w))
	return box{hdr.search.x + max(0, (hdr.search.w-w)/2), hdr.search.y, w, hdr.search.h}
}

func headerCtrlTabBox(hdr headerMetrics) (box, bool) {
	if hdr.search.w < 268 {
		return box{}, false
	}
	return box{hdr.search.x, hdr.search.y, 70, hdr.search.h}, true
}
