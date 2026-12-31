package main

import (
	"testing"
	"time"
)

func TestDateTimeDirectInputAndDialSync(t *testing.T) {
	base := time.Date(2026, 12, 24, 10, 0, 0, 0, time.Local)
	got, ok := parseDateTimeInput("2026-12-25 18:30", base)
	if !ok || got.Month() != 12 || got.Day() != 25 || got.Hour() != 18 || got.Minute() != 30 {
		t.Fatalf("full datetime parse failed: %v %v", got, ok)
	}
	got2, ok := parseDateTimeInput("12-26 09:15", base)
	if !ok || got2.Day() != 26 || got2.Hour() != 9 || got2.Minute() != 15 {
		t.Fatalf("short datetime parse failed: %v %v", got2, ok)
	}
	dialNoon := setTimeFromDialPoint(base, lensX, lensY-100)
	if dialNoon.Hour() != 12 || dialNoon.Minute() != 0 {
		t.Fatalf("expected 12:00 at top of dial, got %s", dialNoon.Format("15:04"))
	}
	dialEve := setTimeFromDialPoint(base, lensX+100, lensY)
	if dialEve.Hour() != 18 || dialEve.Minute() != 0 {
		t.Fatalf("expected 18:00 at right of dial, got %s", dialEve.Format("15:04"))
	}
	if m := timerMinutesFromDialPoint(lensX+100, lensY); m != 15 {
		t.Fatalf("expected 15 min at 3 o'clock on timer dial, got %d", m)
	}
	if m := timerMinutesFromDialPoint(lensX, lensY+100); m != 30 {
		t.Fatalf("expected 30 min at 6 o'clock on timer dial, got %d", m)
	}
}

func TestMemoComposerEditAndReminders(t *testing.T) {
	base := time.Date(2026, 12, 24, 10, 0, 0, 0, time.Local)
	s := memoStore{habits: defaultHabits()}
	s.openComposer(base, true)
	s.draft.dueAt = base.Add(20 * time.Minute)
	s.setDraftType(1, base, true)
	s.setDraftUrgency(3, base, true)
	s.setDraftLead(2, base, true) // 15m before
	item, wasEdit := s.commitComposer("版本发布评审", base, true)
	if item == nil || wasEdit || item.Title != "版本发布评审" || item.EventType != "工作" || item.Urgency != 3 {
		t.Fatalf("unexpected committed item: %+v edit=%v", item, wasEdit)
	}
	// Inline cycle type & urgency
	if nt, ok := s.cycleSelectedType(); !ok || nt != "生活" {
		t.Fatalf("cycleSelectedType failed: %q %v", nt, ok)
	}
	if nu, ok := s.cycleSelectedUrgency(); !ok || nu != 0 {
		t.Fatalf("cycleSelectedUrgency failed: %d %v", nu, ok)
	}
	// Full edit mode preserves ID and updates title/due
	s.openEventEditor(base, true)
	s.draft.dueAt = base.Add(40 * time.Minute)
	s.setDraftUrgency(2, base, true)
	updated, wasEdit2 := s.commitComposer("发布复盘会议", base, true)
	if !wasEdit2 || updated == nil || updated.Title != "发布复盘会议" || updated.Urgency != 2 || len(s.items) != 1 {
		t.Fatalf("edit commit failed: %+v count=%d", updated, len(s.items))
	}
	pre, due, _ := s.checkReminders(base.Add(26 * time.Minute))
	if pre == nil || due != nil {
		t.Fatalf("expected pre-reminder at +26m, got pre=%v due=%v", pre, due)
	}
	pre2, due2, _ := s.checkReminders(base.Add(40 * time.Minute))
	if pre2 != nil || due2 == nil {
		t.Fatalf("expected due reminder at +40m, got pre=%v due=%v", pre2, due2)
	}
}

func TestWorldClockPaginationAndGlobalZones(t *testing.T) {
	s := memoStore{cities: defaultWorldCities(), primaryCityID: "local"}
	s.ensureCitiesValid()
	// Select city on page 2, then browse back to page 1: ensureCitiesValid MUST NOT snap cityPage back to page 2!
	s.citySelected = 5
	s.cityPage = 1
	s.ensureCitiesValid()
	s.cityPage = 0
	s.ensureCitiesValid()
	if s.cityPage != 0 {
		t.Fatalf("ensureCitiesValid overwrote cityPage back to %d", s.cityPage)
	}
	// Verify every whole-hour UTC offset -11..+14 has at least one city in worldCityCatalog
	covered := make(map[int]bool)
	for _, c := range worldCityCatalog {
		if c.Tag != "LOC" && c.OffsetSec%3600 == 0 {
			covered[c.OffsetSec/3600] = true
		}
	}
	for h := -11; h <= 14; h++ {
		if !covered[h] {
			t.Fatalf("UTC%+d missing from worldCityCatalog", h)
		}
	}
	// Verify Hong Kong & Beijing both exist in UTC+8
	hasBJS, hasHKG := false, false
	for _, c := range worldCityCatalog {
		if c.ID == "bjs" {
			hasBJS = true
		}
		if c.ID == "hkg" {
			hasHKG = true
		}
	}
	if !hasBJS || !hasHKG {
		t.Fatalf("expected both Beijing and Hong Kong in catalog")
	}
}

func TestDailyToggleEditAndReminders(t *testing.T) {
	base := time.Date(2026, 12, 24, 9, 0, 0, 0, time.Local)
	s := memoStore{habits: defaultHabits()}
	if !s.isDailyEnabled(base) {
		t.Fatal("daily reminders should default enabled")
	}
	// Turn OFF today -> daily reminders suppressed
	if on := s.toggleDailyEnabled(base, true); on {
		t.Fatal("expected daily reminders OFF")
	}
	_, _, dDue := s.checkReminders(base)
	if dDue != nil {
		t.Fatalf("expected no daily reminder when OFF, got %+v", dDue)
	}
	// Turn ON today -> daily reminder fires
	if on := s.toggleDailyEnabled(base, true); !on {
		t.Fatal("expected daily reminders ON")
	}
	_, _, dDue2 := s.checkReminders(base)
	if dDue2 == nil {
		t.Fatal("expected daily reminder when ON")
	}
	// Add new daily habit & edit it
	s.openDailyEditor(nil, base, true)
	s.habitDraft.hour, s.habitDraft.minute, s.habitDraft.slotIdx = 22, 15, 3
	added := s.commitDailyEditor("睡前阅读", base, true)
	if added == nil || added.Hour != 22 || added.Minute != 15 || len(s.habits) != 5 {
		t.Fatalf("unexpected added habit: %+v", added)
	}
	s.openDailyEditor(added, base, true)
	s.habitDraft.hour = 23
	edited := s.commitDailyEditor("睡前冥想", base, true)
	if edited == nil || edited.Title != "睡前冥想" || edited.Hour != 23 || len(s.habits) != 5 {
		t.Fatalf("unexpected edited habit: %+v", edited)
	}
}

func TestMemoV4LayoutsNoOverlap(t *testing.T) {
	check := func(name string, boxes []box) {
		for i := 0; i < len(boxes); i++ {
			for j := i + 1; j < len(boxes); j++ {
				a, b := boxes[i], boxes[j]
				if a.x < b.x+b.w && a.x+a.w > b.x && a.y < b.y+b.h && a.y+a.h > b.y {
					t.Fatalf("%s boxes %d (%+v) and %d (%+v) overlap", name, i, a, j, b)
				}
			}
		}
	}
	check("detail", []box{
		memoDetailBackKey, memoDetailEditKey, memoDetailTypeKey, memoDetailUrgKey,
		memoDetailTitleKey, memoDetailTimeKey, memoDetailLeadKey,
		memoDetailDoneKey, memoDetailSnoozeKey, memoDetailDelKey,
	})
	check("timerRight", []box{
		timerStartPusher().box, timerResetPusher().box,
		timerModeCountdown, timerModeStopwatch,
		timerPresetBox(0), timerPresetBox(1), timerPresetBox(2), timerPresetBox(3),
		timerAdjustBox(0), timerAdjustBox(1), timerAdjustBox(2), timerAdjustBox(3),
	})
	check("dailyEdit", []box{
		memoComposeTimeFrame, memoComposeTitleFrame, memoComposeSliderBox,
		dailyEditCancelKey, dailyEditDelKey, dailyEditConfirmKey,
	})
}

func TestOneMinutePrecisionAndTimerTransitions(t *testing.T) {
	base := time.Date(2026, 12, 24, 10, 0, 0, 0, time.Local)
	// Verify setTimeFromDialPoint resolves exact 1-minute increments (not snapped to 5m)
	gotMinutes := make(map[int]bool)
	for deg := 0.0; deg < 360.0; deg += 0.25 {
		rad := deg * 3.141592653589793 / 180.0
		x := lensX + int(120.0*float64(cosApprox(rad)))
		y := lensY + int(120.0*float64(sinApprox(rad)))
		dt := setTimeFromDialPoint(base, x, y)
		gotMinutes[dt.Minute()%5] = true
	}
	if len(gotMinutes) < 5 {
		t.Fatalf("expected 1-minute precision covering all mod-5 residues, got %v", gotMinutes)
	}
	// Timer transitions: start -> pause -> flyback reset -> mode switch
	s := loadMemos()
	s.subTab = memoTabTimer
	s.setTimerDurationSeconds(95) // 1m35s exact second-level precision!
	if s.timer.presetSec != 95 || s.timer.remaining != 95*time.Second {
		t.Fatalf("expected 95s timer, got presetSec=%d rem=%v", s.timer.presetSec, s.timer.remaining)
	}
	s.adjustTimerSeconds(7)
	if s.timer.presetSec != 102 {
		t.Fatalf("expected 102s after +7s, got %d", s.timer.presetSec)
	}
	if sec := timerSecondsFromDialPoint(lensX+100, lensY, 30*time.Second, false); sec != 15 {
		t.Fatalf("expected 15s at 3 o'clock in second dial mode, got %d", sec)
	}
	if s.timer.presetSec == 0 || timerPresetsSec != [4]int{30, 300, 900, 1500} {
		t.Fatalf("unexpected timer presets: %+v", timerPresetsSec)
	}
	s.setTimerDurationMinutes(17)
	s.toggleTimerStartPause(base, false)
	if !s.timer.running || !s.animating(base.Add(50*time.Millisecond), true) {
		t.Fatal("running timer must stay animating even with reduced motion / mouse follow")
	}
	s.advanceTimer(base.Add(3 * time.Minute))
	s.triggerTimerResetOrLap(base.Add(3*time.Minute), false)
	if s.timer.running || s.timer.remaining != 17*time.Minute || !s.timerResetTween.active(base.Add(3*time.Minute+50*time.Millisecond)) {
		t.Fatal("reset should restore 17m and activate flyback tween")
	}
}

func cosApprox(r float64) float64 {
	// simple Taylor helper only for unit test angle sampling
	for r > 3.141592653589793 {
		r -= 2 * 3.141592653589793
	}
	for r < -3.141592653589793 {
		r += 2 * 3.141592653589793
	}
	r2 := r * r
	return 1 - r2/2 + r2*r2/24 - r2*r2*r2/720
}

func sinApprox(r float64) float64 {
	return cosApprox(r - 1.5707963267948966)
}

func TestDaDaWavSynthesisHeader(t *testing.T) {
	for _, wav := range [][]byte{alertWavUrgent, alertWavGentle} {
		if len(wav) <= 44 || string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
			t.Fatalf("invalid synthesized WAV header: len=%d", len(wav))
		}
	}
}

func TestV270DualRingCategoriesAndCalendar(t *testing.T) {
	// 1. Custom categories CRUD + rename event migration + min-1 guard
	s := loadMemos()
	baseCount := len(s.eventCategories())
	if !s.addEventCategory("差旅") || len(s.eventCategories()) != baseCount+1 {
		t.Fatalf("expected adding custom category to succeed")
	}
	if s.addEventCategory("差旅") {
		t.Fatalf("duplicate category should be rejected")
	}
	s.items = []memoEvent{{ID: "e1", Title: "出差", EventType: "差旅", DueAt: time.Now()}}
	if _, ok := s.renameEventCategory(len(s.categories)-1, "出行"); !ok || s.items[0].EventType != "出行" {
		t.Fatalf("rename failed to migrate event type: %q", s.items[0].EventType)
	}
	for len(s.categories) > 1 {
		if _, ok := s.removeEventCategory(len(s.categories) - 1); !ok {
			t.Fatal("removeEventCategory failed unexpectedly")
		}
	}
	if _, ok := s.removeEventCategory(0); ok {
		t.Fatal("should keep at least 1 category")
	}

	// 2. Calendar Monday-first 6x7 grid & date update keeping time
	dec2026 := calendarMonthDays(2026, time.December, time.UTC)
	if dec2026[0].Weekday() != time.Monday {
		t.Fatalf("expected Monday-first grid, got %v", dec2026[0].Weekday())
	}
	s.draft.dueAt = time.Date(2026, 12, 24, 15, 37, 0, 0, time.UTC)
	s.setDraftDateKeepTime(time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC))
	if s.draft.dueAt.Year() != 2027 || s.draft.dueAt.Month() != 1 || s.draft.dueAt.Day() != 5 || s.draft.dueAt.Hour() != 15 || s.draft.dueAt.Minute() != 37 {
		t.Fatalf("date picker did not preserve time: %v", s.draft.dueAt)
	}

	// 3. Dual-ring timer (inner=minutes, outer=seconds)
	s.setTimerDurationSeconds(10*60 + 25)
	minF, secF := s.currentTimerRings()
	if minF <= 0.16 || minF >= 0.18 || secF <= 0.40 || secF >= 0.43 {
		t.Fatalf("unexpected dual ring fractions: min=%v sec=%v", minF, secF)
	}
	s.setTimerFromRingPoint(lensX+118, lensY, 2) // 3 o'clock outer ring -> 15s (keeps 10m!)
	if int(s.timer.remaining.Seconds()) != 10*60+15 {
		t.Fatalf("outer ring should adjust only seconds: got %v", s.timer.remaining)
	}
	s.setTimerFromRingPoint(lensX, lensY+98, 1) // 6 o'clock inner ring -> 30m (keeps 15s!)
	if int(s.timer.remaining.Seconds()) != 30*60+15 {
		t.Fatalf("inner ring should adjust only minutes: got %v", s.timer.remaining)
	}

	// 4. Grayscale luminance helper produces equal R=G=B channels
	g := toGrayscale(rgb(251, 217, 62))
	if (g&255) != ((g>>8)&255) || (g&255) != ((g>>16)&255) {
		t.Fatalf("toGrayscale did not produce neutral gray: %#x", g)
	}
}

func TestV270CalendarAndCategoryLayoutsNoOverlap(t *testing.T) {
	check := func(name string, boxes []box) {
		for i := 0; i < len(boxes); i++ {
			for j := i + 1; j < len(boxes); j++ {
				a, b := boxes[i], boxes[j]
				if a.x < b.x+b.w && a.x+a.w > b.x && a.y < b.y+b.h && a.y+a.h > b.y {
					t.Fatalf("%s overlap %d (%+v) vs %d (%+v)", name, i, a, j, b)
				}
			}
		}
	}
	check("eventTimeRow", []box{memoComposeTimeEdit, memoComposeCalBtn})
	calCells := []box{memoCalPrevBtn, memoCalNextBtn, memoCalTodayBtn, memoCalTomorrowBtn, memoCalCloseBtn}
	for r := 0; r < 6; r++ {
		for c := 0; c < 7; c++ {
			calCells = append(calCells, memoCalCellBox(r, c))
		}
	}
	check("calendarDropdown", calCells)
	catBoxes := []box{memoCatDoneBtn, memoCatInputFrame, memoCatSubmitBtn, memoCatPrevBtn, memoCatNextBtn}
	for s := 0; s < memoCatManagePerPage; s++ {
		catBoxes = append(catBoxes, memoCatRenameBtn(s), memoCatDeleteBtn(s))
	}
	check("categoryManager", catBoxes)
	check("eventCardV280", []box{
		{496 + 26, 122 + 10, 186, 24},
		{496 + 14, 122 + 40, 42, 22},
		{496 + 56, 122 + 40, 156, 22},
		{496 + 222, 122 + 10, 112, 16},
		{496 + 222, 122 + 27, 112, 34},
		memoEventDetailBtn(0),
	})
	check("worldCardV280", []box{
		{496 + 14, 122 + 10, 174, 24},
		{496 + 14, 122 + 40, 174, 22},
		{496 + 196, 122 + 10, 102, 16},
		{496 + 196, 122 + 27, 102, 34},
		worldCityPrimaryBtn(0),
		worldCityDeleteBtn(0),
	})
	check("dailyCardV280", []box{
		{496 + 14, 122 + 10, 198, 24},
		{496 + 14, 122 + 40, 42, 22},
		{496 + 56, 122 + 40, 156, 22},
		{496 + 222, 122 + 10, 112, 16},
		{496 + 222, 122 + 27, 112, 34},
		dailyHabitEditBtn(0),
	})
}

func TestV280UrgencyWarnGlowAndFontHelpers(t *testing.T) {
	now := time.Date(2026, 12, 24, 16, 0, 0, 0, time.UTC)
	lowSoon := memoEvent{Urgency: 0, DueAt: now.Add(5 * time.Minute)}
	normSoon := memoEvent{Urgency: 1, DueAt: now.Add(5 * time.Minute)}
	highFar := memoEvent{Urgency: 2, DueAt: now.Add(2 * time.Hour)}
	highSoon := memoEvent{Urgency: 2, DueAt: now.Add(15 * time.Minute)}
	urgSoon := memoEvent{Urgency: 3, DueAt: now.Add(15 * time.Minute)}
	urgDone := memoEvent{Urgency: 3, DueAt: now.Add(5 * time.Minute), Done: true}
	if memoApproachingWarn(lowSoon, now) || memoApproachingWarn(normSoon, now) {
		t.Fatal("low/normal urgency events must never trigger edge vignette glow")
	}
	if memoApproachingWarn(highFar, now) {
		t.Fatal("far-away high event should not trigger approaching glow")
	}
	if !memoApproachingWarn(highSoon, now) || !memoApproachingWarn(urgSoon, now) {
		t.Fatal("approaching high/urgent events should trigger edge vignette glow")
	}
	if memoApproachingWarn(urgDone, now) {
		t.Fatal("completed urgent event must not trigger glow")
	}
	// Verify custom remind-before lead extends the warning window
	customLead := memoEvent{Urgency: 2, DueAt: now.Add(45 * time.Minute), RemindBeforeMin: 60}
	if !memoApproachingWarn(customLead, now) {
		t.Fatal("high event inside custom RemindBeforeMin window should trigger glow")
	}
	// Verify ASCII detection used for Manrope-like Latin font routing
	if !isASCII("17:15  P2 // 2026-12-24") || isASCII("备忘事件") || isASCII("剩余 12:00") {
		t.Fatal("isASCII routing mismatch")
	}
	// Verify nextDailyDuration rolls over to tomorrow once passed today
	h := dailyHabit{Hour: 15, Minute: 0}
	if d := nextDailyDuration(h, now); d != 23*time.Hour {
		t.Fatalf("expected 23h rollover, got %v", d)
	}
}

func TestV281EnglishLocalizationMappings(t *testing.T) {
	// Built-in event categories localize in English, stay original in Chinese
	wantCats := map[string]string{
		"日程": "Schedule",
		"工作": "Work",
		"生活": "Life",
		"学习": "Study",
		"重要": "Important",
	}
	for zh, en := range wantCats {
		if got := localizeEventCategory(zh, false); got != en {
			t.Fatalf("localizeEventCategory(%q, false) = %q, want %q", zh, got, en)
		}
		if got := localizeEventCategory(zh, true); got != zh {
			t.Fatalf("localizeEventCategory(%q, true) = %q, want %q", zh, got, zh)
		}
	}
	// Custom categories must pass through verbatim
	if got := localizeEventCategory("Project Alpha", false); got != "Project Alpha" {
		t.Fatalf("custom EN category altered: %q", got)
	}
	if got := localizeEventCategory("差旅", false); got != "差旅" {
		t.Fatalf("custom CJK category altered: %q", got)
	}
	// Built-in daily slots & default habit titles
	if got := localizeDailySlot("早间", false); got != "Morning" {
		t.Fatalf("localizeDailySlot got %q, want Morning", got)
	}
	if got := localizeHabitTitle("晨间补水 300ml", false); got != "Morning water 300ml" {
		t.Fatalf("localizeHabitTitle got %q", got)
	}
	if got := localizeHabitTitle("My Custom Habit", false); got != "My Custom Habit" {
		t.Fatalf("custom habit altered: %q", got)
	}
	// Fallback titles honor language
	if got := resolveComposerTitle("   ", "重要", false); got != "Important Event" {
		t.Fatalf("resolveComposerTitle EN got %q", got)
	}
	if got := resolveComposerTitle("", "重要", true); got != "重要事项" {
		t.Fatalf("resolveComposerTitle ZH got %q", got)
	}
	if got := resolveDailyTitle("", 3, false); got != "Evening Habit" {
		t.Fatalf("resolveDailyTitle EN got %q", got)
	}
}


func TestEventDetailMotionAndIDLock(t *testing.T) {
	now := time.Date(2026, 12, 24, 18, 0, 0, 0, time.Local)
	s := memoStore{
		categories:      defaultMemoCategories(),
		catEditIdx:      -1,
		detailPressSlot: -1,
		items: []memoEvent{
			{ID: "ev-a", Title: "Alpha", EventType: "工作", Urgency: 1, CreatedAt: now.Add(-60 * time.Minute), DueAt: now.Add(60 * time.Minute)},
			{ID: "ev-b", Title: "Beta", EventType: "学习", Urgency: 3, CreatedAt: now.Add(-60 * time.Minute), DueAt: now.Add(20 * time.Minute)},
		},
	}
	s.resetDetailMotion()
	s.filter()
	// Sorted by urgency desc: ev-b first, ev-a second
	if !s.filterKeepID("ev-a") {
		t.Fatal("filterKeepID failed to locate ev-a")
	}
	if _, cur := s.currentItem(); cur == nil || cur.ID != "ev-a" {
		t.Fatalf("expected locked item ev-a, got %+v", cur)
	}
	// Raising ev-a urgency reorders list, filterKeepID stays locked on ev-a
	s.items[0].Urgency = 3
	s.items[0].DueAt = now.Add(5 * time.Minute)
	if !s.filterKeepID("ev-a") {
		t.Fatal("filterKeepID lost ev-a after reorder")
	}
	if _, cur := s.currentItem(); cur == nil || cur.ID != "ev-a" || s.selected != 0 {
		t.Fatalf("expected ev-a at selected=0 after reorder, got sel=%d cur=%+v", s.selected, cur)
	}
	// Verify ReduceMotion skips pulse/hover/float animations cleanly
	s.triggerDetailPulse(detailSlotType, now, true)
	if p := s.detailPulseStrength(detailSlotType, now, true); p != 0 {
		t.Fatalf("expected 0 pulse under ReduceMotion, got %v", p)
	}
	s.triggerDetailFloat("+15分", "+15m", now, true)
	if fp := s.detailFloatProgress(now, true); fp >= 0 {
		t.Fatalf("expected inactive float under ReduceMotion, got %v", fp)
	}
	// Normal motion activates and decays cleanly
	s.triggerDetailPulse(detailSlotLead, now, false)
	if !s.animating(now.Add(50*time.Millisecond), false) {
		t.Fatal("expected animating() true during detail pulse")
	}
	if p := s.detailPulseStrength(detailSlotLead, now.Add(memoDetailPulseDuration), false); p != 0 {
		t.Fatalf("expected pulse decayed to 0 after duration, got %v", p)
	}
	s.triggerDetailFloat("+15分", "+15m", now, false)
	if !s.animating(now.Add(100*time.Millisecond), false) {
		t.Fatal("expected animating() true during detail float")
	}
	if fp := s.detailFloatProgress(now.Add(memoDetailFloatDuration), false); fp >= 0 {
		t.Fatalf("expected float expired after duration, got %v", fp)
	}
	// Verify hover tween transitions & reports change
	if !s.updateDetailHover(memoDetailTypeKey.x+5, memoDetailTypeKey.y+5, now, false) {
		t.Fatal("expected hover change entering memoDetailTypeKey")
	}
	if !s.animating(now.Add(20*time.Millisecond), false) {
		t.Fatal("expected animating() true during detail hover tween")
	}
	// Verify eventProgress bounds
	if p := eventProgress(memoEvent{Done: true}, now); p != 1.0 {
		t.Fatalf("expected completed eventProgress=1.0, got %v", p)
	}
	if p := eventProgress(s.items[1], now); p < 0.05 || p > 1.0 {
		t.Fatalf("eventProgress out of bounds: %v", p)
	}
}
