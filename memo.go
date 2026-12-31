package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

const memoPerPage = 4

const (
	memoTabEvents = iota
	memoTabWorld
	memoTabTimer
	memoTabDaily
)

const (
	memoViewList = iota
	memoViewDetail
	memoViewCompose
)

const (
	memoSlideDuration       = 220 * time.Millisecond
	memoCardFlashDuration   = 220 * time.Millisecond
	memoControlTweenTime    = 160 * time.Millisecond
	dailyPowerDuration      = 440 * time.Millisecond
	dailyRingDuration       = 320 * time.Millisecond
	timerRunDuration        = 220 * time.Millisecond
	timerResetDuration      = 320 * time.Millisecond
	timerModeDuration       = 180 * time.Millisecond
	timerPulseDuration      = 280 * time.Millisecond
	timerPusherDuration     = 200 * time.Millisecond
	memoDetailPulseDuration = 240 * time.Millisecond
	memoDetailHoverDuration = 130 * time.Millisecond
	memoDetailColorDuration = 240 * time.Millisecond
	memoDetailGrayDuration  = 280 * time.Millisecond
	memoDetailProgDuration  = 320 * time.Millisecond
	memoDetailFloatDuration = 650 * time.Millisecond
)

const (
	detailSlotType = iota
	detailSlotUrg
	detailSlotTitle
	detailSlotTime
	detailSlotLead
	detailSlotStatus
	detailSlotProg
	detailSlotDone
	detailSlotSnooze
	detailSlotBack
	detailSlotEdit
	detailSlotDel
	detailSlotCount
)

var memoLeftTabs = [4]struct{ zh, en, icon string }{
	{"备忘事件", "Events", "memo"},
	{"世界时钟", "World Clock", "recent"},
	{"计时/秒表", "Timer", "bell"},
	{"日常提醒", "Daily", "check"},
}

var memoFilterLabels = [4]struct{ key, zh, en string }{
	{"all", "全部", "All"},
	{"active", "进行中", "Active"},
	{"upcoming", "即将提醒", "Upcoming"},
	{"done", "已完成", "Done"},
}

const (
	memoCatVisibleOnRail = 5
	memoCatManagePerPage = 4
	memoMaxCategories    = 16
)

func defaultMemoCategories() []string {
	return []string{"日程", "工作", "生活", "学习", "重要"}
}

var defaultCategoryNamesEN = map[string]string{
	"日程": "Schedule",
	"工作": "Work",
	"生活": "Life",
	"学习": "Study",
	"重要": "Important",
}

var defaultHabitTitlesEN = map[string]string{
	"晨间补水 300ml": "Morning water 300ml",
	"起身拉伸与远眺":    "Stretch & eye break",
	"下午茶与补水":     "Afternoon tea & water",
	"今日复盘与清零":    "Daily review & reset",
}

// localizeEventCategory maps built-in Chinese category keys to English when zh == false.
// User-created or renamed categories are returned untouched.
func localizeEventCategory(name string, zh bool) string {
	if zh {
		return name
	}
	if en, ok := defaultCategoryNamesEN[name]; ok {
		return en
	}
	return name
}

// localizeDailySlot maps built-in Chinese daily time-slot keys to English when zh == false.
func localizeDailySlot(slotZH string, zh bool) string {
	if zh {
		return slotZH
	}
	for _, sl := range dailySlotLabels {
		if sl.zh == slotZH {
			return sl.en
		}
	}
	return slotZH
}

// localizeHabitTitle maps built-in default habit titles to English when zh == false.
// Custom or edited habit titles are returned verbatim.
func localizeHabitTitle(title string, zh bool) string {
	if zh {
		return title
	}
	if en, ok := defaultHabitTitlesEN[title]; ok {
		return en
	}
	return title
}

func resolveComposerTitle(raw, fallbackType string, zh bool) string {
	if t := strings.TrimSpace(raw); t != "" {
		return t
	}
	if zh {
		return fallbackType + "事项"
	}
	return localizeEventCategory(fallbackType, false) + " Event"
}

func resolveDailyTitle(raw string, slotIdx int, zh bool) string {
	if t := strings.TrimSpace(raw); t != "" {
		return t
	}
	sl := dailySlotLabels[clamp(slotIdx, 0, len(dailySlotLabels)-1)]
	if zh {
		return sl.zh + "日常提醒"
	}
	return sl.en + " Habit"
}

var dailySlotLabels = [4]struct{ zh, en string }{
	{"早间", "Morning"},
	{"午间", "Noon"},
	{"午后", "Afternoon"},
	{"晚间", "Evening"},
}

var memoUrgencyLevels = [4]struct{ code, zh, en string }{
	{"P0", "低", "Low"},
	{"P1", "常规", "Normal"},
	{"P2", "高", "High"},
	{"P3", "紧急", "Urgent"},
}

var memoLeadPresets = [4]struct {
	minutes int
	labelZH string
	labelEN string
}{
	{0, "准时", "On time"},
	{5, "提前5分", "-5m"},
	{15, "提前15分", "-15m"},
	{30, "提前30分", "-30m"},
}

type memoEvent struct {
	ID              string    `json:"id"`
	Title           string    `json:"title"`
	EventType       string    `json:"event_type"`
	Urgency         int       `json:"urgency"` // 0..3
	DueAt           time.Time `json:"due_at"`
	RemindBeforeMin int       `json:"remind_before_min"`
	Done            bool      `json:"done,omitempty"`
	CompletedAt     time.Time `json:"completed_at,omitempty"`
	PreReminded     bool      `json:"pre_reminded,omitempty"`
	DueReminded     bool      `json:"due_reminded,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type worldCity struct {
	ID        string `json:"id"`
	NameZH    string `json:"name_zh"`
	NameEN    string `json:"name_en"`
	OffsetSec int    `json:"offset_sec"`
	Tag       string `json:"tag"`
}

// worldCityCatalog covers every global UTC offset (UTC-11 through UTC+14, including UTC+5:30)
// while keeping major international hubs in shared offsets (e.g. Beijing/Shanghai, Hong Kong, Taipei, Singapore).
var worldCityCatalog = []worldCity{
	{"local", "本地时间", "Local Time", 0, "LOC"},
	{"bjs", "北京 / 上海", "Beijing", 8 * 3600, "BJS"},
	{"hkg", "中国香港", "Hong Kong", 8 * 3600, "HKG"},
	{"tpe", "中国台北", "Taipei", 8 * 3600, "TPE"},
	{"sin", "新加坡", "Singapore", 8 * 3600, "SIN"},
	{"tyo", "东京", "Tokyo", 9 * 3600, "TYO"},
	{"sel", "首尔", "Seoul", 9 * 3600, "SEL"},
	{"syd", "悉尼", "Sydney", 10 * 3600, "SYD"},
	{"mel", "墨尔本", "Melbourne", 10 * 3600, "MEL"},
	{"nou", "努美阿", "Noumea", 11 * 3600, "NOU"},
	{"akl", "奥克兰", "Auckland", 12 * 3600, "AKL"},
	{"tbu", "努库阿洛法", "Nuku'alofa", 13 * 3600, "TOT"},
	{"cxi", "圣诞岛", "Kiritimati", 14 * 3600, "LINT"},
	{"bkk", "曼谷", "Bangkok", 7 * 3600, "BKK"},
	{"jkt", "雅加达", "Jakarta", 7 * 3600, "JKT"},
	{"dac", "达卡", "Dhaka", 6 * 3600, "DAC"},
	{"del", "新德里", "New Delhi", 5*3600 + 1800, "DEL"},
	{"khi", "卡拉奇", "Karachi", 5 * 3600, "KHI"},
	{"dxb", "迪拜", "Dubai", 4 * 3600, "DXB"},
	{"mow", "莫斯科", "Moscow", 3 * 3600, "MOW"},
	{"ist", "伊斯坦布尔", "Istanbul", 3 * 3600, "IST"},
	{"ruh", "利雅得", "Riyadh", 3 * 3600, "RUH"},
	{"cai", "开罗", "Cairo", 2 * 3600, "CAI"},
	{"ath", "雅典", "Athens", 2 * 3600, "ATH"},
	{"jnb", "约翰内斯堡", "Johannesburg", 2 * 3600, "JNB"},
	{"par", "巴黎", "Paris", 1 * 3600, "PAR"},
	{"ber", "柏林", "Berlin", 1 * 3600, "BER"},
	{"zrh", "苏黎世", "Zurich", 1 * 3600, "ZRH"},
	{"lon", "伦敦", "London", 0, "LON"},
	{"lis", "里斯本", "Lisbon", 0, "LIS"},
	{"utc", "世界协调时", "UTC", 0, "UTC"},
	{"pdl", "亚速尔群岛", "Azores", -1 * 3600, "AZO"},
	{"fen", "迪诺罗尼亚", "Noronha", -2 * 3600, "FNT"},
	{"sao", "圣保罗", "Sao Paulo", -3 * 3600, "SAO"},
	{"bue", "布宜诺斯艾利斯", "Buenos Aires", -3 * 3600, "BUE"},
	{"scl", "圣地亚哥", "Santiago", -4 * 3600, "SCL"},
	{"nyc", "纽约", "New York", -5 * 3600, "NYC"},
	{"yyz", "多伦多", "Toronto", -5 * 3600, "YYZ"},
	{"chi", "芝加哥", "Chicago", -6 * 3600, "CHI"},
	{"mex", "墨西哥城", "Mexico City", -6 * 3600, "MEX"},
	{"den", "丹佛", "Denver", -7 * 3600, "DEN"},
	{"lax", "洛杉矶", "Los Angeles", -8 * 3600, "LAX"},
	{"sfo", "旧金山", "San Francisco", -8 * 3600, "SFO"},
	{"yvr", "温哥华", "Vancouver", -8 * 3600, "YVR"},
	{"anc", "安克雷奇", "Anchorage", -9 * 3600, "ANC"},
	{"hnl", "檀香山", "Honolulu", -10 * 3600, "HNL"},
	{"ppg", "帕果帕果", "Pago Pago", -11 * 3600, "PPG"},
}

func defaultWorldCities() []worldCity {
	ids := []string{"local", "bjs", "hkg", "tyo", "lon", "nyc", "sfo"}
	out := make([]worldCity, 0, len(ids))
	for _, id := range ids {
		for _, c := range worldCityCatalog {
			if c.ID == id {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

type dailyHabit struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	SlotZH   string `json:"slot_zh"`
	Hour     int    `json:"hour"`
	Minute   int    `json:"minute"`
	Streak   int    `json:"streak"`
	LastDone string `json:"last_done,omitempty"` // YYYY-MM-DD
	Reminded string `json:"reminded,omitempty"`  // YYYY-MM-DD
}

type memoDiskData struct {
	Items             []memoEvent  `json:"items"`
	Habits            []dailyHabit `json:"habits,omitempty"`
	Cities            []worldCity  `json:"cities,omitempty"`
	Categories        []string     `json:"categories,omitempty"`
	PrimaryCityID     string       `json:"primary_city_id,omitempty"`
	DailyDisabledDate string       `json:"daily_disabled_date,omitempty"` // YYYY-MM-DD when user turned today's daily reminders OFF
}

type memoModalDraft struct {
	dueAt   time.Time
	typeIdx int
	urgency int
	leadIdx int
}

type dailyHabitDraft struct {
	hour    int
	minute  int
	slotIdx int
}

var timerPresetsSec = [4]int{30, 5 * 60, 15 * 60, 25 * 60}

func formatDurationPreset(secs int) string {
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	if secs%60 == 0 {
		return fmt.Sprintf("%dm", secs/60)
	}
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}

func formatTimerClock(d time.Duration) string {
	secs := int(math.Ceil(d.Seconds()))
	if secs < 0 {
		secs = 0
	}
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, (secs%3600)/60, secs%60)
	}
	return fmt.Sprintf("%02d:%02d", secs/60, secs%60)
}

type timerState struct {
	stopwatchMode bool
	presetSec     int
	presetMin     int
	totalDuration time.Duration
	remaining     time.Duration
	elapsed       time.Duration
	running       bool
	lastTick      time.Time
	laps          []time.Duration
	completedCnt  int
}

type memoStore struct {
	subTab             int // 0: Events, 1: World Clock, 2: Timer/Stopwatch, 3: Daily
	rightView          int // 0: List, 1: Detail, 2: Compose
	rightSlide         panelTween
	listPageTween      panelTween
	listPageDir        int
	items              []memoEvent
	habits             []dailyHabit
	filterIdx          int
	filterDropdownOpen bool
	selected           int
	page               int
	filtered           []int

	cities        []worldCity
	primaryCityID string
	citySelected  int
	cityPage      int
	worldAddOpen  bool
	worldAddPage  int

	dailySelected     int
	dailyPage         int
	dailyDisabledDate string
	dailyPowerTween   panelTween
	dailyRingTween    panelTween
	dailyEditOpen     bool
	editingHabitID    string
	habitDraft        dailyHabitDraft

	timer                 timerState
	draggingTimer         bool
	draggingTimerRing     int // 0: none, 1: inner minute ring, 2: outer second ring
	timerRunTween         panelTween
	timerModeTween        panelTween
	timerResetTween       panelTween
	timerResetFromFrac    float64
	timerResetToFrac      float64
	timerResetFromMinFrac float64
	timerResetToMinFrac   float64
	timerResetFromSecFrac float64
	timerResetToSecFrac   float64
	timerResetFromDur     time.Duration
	timerResetToDur       time.Duration
	timerPulseAt          time.Time
	timerPulseUrgent      bool
	timerPusherFlash      [2]time.Time

	categories    []string
	catPage       int
	catManageOpen bool
	catManagePage int
	catEditIdx    int // -1: add new, >=0: rename existing
	draftTitle    string
	calendarOpen  bool
	calendarYear  int
	calendarMonth time.Month

	editingEventID   string
	draft            memoModalDraft
	draggingDial     bool
	draggingSlider   bool
	draggingKnob     int // 0: none, 1: urgency, 2: reminder lead
	dragKnobStartY   int
	dragKnobStartVal int
	dragKnobMoved    bool

	typeRailTween panelTween
	urgKnobTween  panelTween
	leadKnobTween panelTween

	cardFlashTab int
	cardFlashIdx int
	cardFlashAt  time.Time

	detailItemID        string
	detailPrevDone      bool
	detailPrevUrg       int
	detailPrevOverdue   bool
	detailPrevDueAt     time.Time
	detailGrayTween     panelTween
	detailColorTween    panelTween
	detailUrgRGBFrom    uint32
	detailUrgRGBTo      uint32
	detailBarRGBFrom    uint32
	detailBarRGBTo      uint32
	detailStatusRGBFrom uint32
	detailStatusRGBTo   uint32
	detailProgTween     panelTween
	detailProgFrom      float64
	detailProgTo        float64
	detailLastProg      float64
	detailFloatAt       time.Time
	detailFloatTextZH   string
	detailFloatTextEN   string
	detailPressSlot     int
	detailPulseAt       [detailSlotCount]time.Time
	detailHover         [detailSlotCount]panelTween
	detailHoverTarget   [detailSlotCount]bool

	activeAlert string
	alertUntil  time.Time
}

func memosPath() string {
	if path, err := os.UserConfigDir(); err == nil {
		return filepath.Join(path, previewDir, "memos.json")
	}
	return ""
}

func defaultHabits() []dailyHabit {
	return []dailyHabit{
		{ID: "h1", Title: "晨间补水 300ml", SlotZH: "早间", Hour: 9, Minute: 0, Streak: 3},
		{ID: "h2", Title: "起身拉伸与远眺", SlotZH: "午间", Hour: 14, Minute: 30, Streak: 5},
		{ID: "h3", Title: "下午茶与补水", SlotZH: "午后", Hour: 16, Minute: 30, Streak: 2},
		{ID: "h4", Title: "今日复盘与清零", SlotZH: "晚间", Hour: 21, Minute: 0, Streak: 4},
	}
}

func loadMemos() memoStore {
	s := memoStore{
		habits:          defaultHabits(),
		cities:          defaultWorldCities(),
		categories:      defaultMemoCategories(),
		catEditIdx:      -1,
		primaryCityID:   "local",
		cardFlashTab:    -1,
		cardFlashIdx:    -1,
		detailPressSlot: -1,
		timer: timerState{
			presetSec:     25 * 60,
			presetMin:     25,
			totalDuration: 25 * time.Minute,
			remaining:     25 * time.Minute,
		},
	}
	s.rightSlide.jump(1)
	s.listPageTween.jump(1)
	s.timerRunTween.jump(0)
	s.timerModeTween.jump(0)
	s.timerResetTween.jump(1)
	s.detailGrayTween.jump(0)
	s.detailColorTween.jump(1)
	s.detailProgTween.jump(1)
	s.detailProgFrom, s.detailProgTo, s.detailLastProg = 1, 1, 1
	p := memosPath()
	if p != "" {
		if data, err := os.ReadFile(p); err == nil {
			var disk memoDiskData
			if json.Unmarshal(data, &disk) == nil {
				s.items = disk.Items
				if len(disk.Habits) > 0 {
					s.habits = disk.Habits
				}
				if len(disk.Cities) > 0 {
					s.cities = disk.Cities
				}
				if len(disk.Categories) > 0 {
					s.categories = disk.Categories
				}
				if disk.PrimaryCityID != "" {
					s.primaryCityID = disk.PrimaryCityID
				}
				s.dailyDisabledDate = disk.DailyDisabledDate
			}
		}
	}
	now := time.Now()
	if s.isDailyEnabled(now) {
		s.dailyPowerTween.jump(1)
	} else {
		s.dailyPowerTween.jump(0)
	}
	done, total, _ := s.dailyProgress(now)
	if total > 0 {
		s.dailyRingTween.jump(float64(done) / float64(total))
	} else {
		s.dailyRingTween.jump(0)
	}
	s.ensureCategoriesValid()
	s.ensureCitiesValid()
	s.filter()
	return s
}

func (s *memoStore) ensureCategoriesValid() {
	clean := make([]string, 0, len(s.categories))
	seen := make(map[string]bool, len(s.categories))
	for _, raw := range s.categories {
		name := strings.TrimSpace(raw)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		clean = append(clean, name)
	}
	if len(clean) == 0 {
		clean = defaultMemoCategories()
	}
	s.categories = clean
	s.draft.typeIdx = clamp(s.draft.typeIdx, 0, len(s.categories)-1)
	maxRailPage := max(0, (len(s.categories)-1)/memoCatVisibleOnRail)
	s.catPage = clamp(s.catPage, 0, maxRailPage)
	maxMgrPage := max(0, (len(s.categories)-1)/memoCatManagePerPage)
	s.catManagePage = clamp(s.catManagePage, 0, maxMgrPage)
	if s.catEditIdx >= len(s.categories) {
		s.catEditIdx = -1
	}
}

func (s *memoStore) eventCategories() []string {
	s.ensureCategoriesValid()
	return s.categories
}

func (s *memoStore) addEventCategory(name string) bool {
	s.ensureCategoriesValid()
	name = strings.TrimSpace(name)
	if name == "" || len(s.categories) >= memoMaxCategories {
		return false
	}
	for _, existing := range s.categories {
		if existing == name {
			return false
		}
	}
	s.categories = append(s.categories, name)
	s.draft.typeIdx = len(s.categories) - 1
	s.catPage = s.draft.typeIdx / memoCatVisibleOnRail
	s.catManagePage = (len(s.categories) - 1) / memoCatManagePerPage
	s.typeRailTween.jump(float64(s.draft.typeIdx % memoCatVisibleOnRail))
	return true
}

func (s *memoStore) renameEventCategory(idx int, newName string) (string, bool) {
	s.ensureCategoriesValid()
	newName = strings.TrimSpace(newName)
	if idx < 0 || idx >= len(s.categories) || newName == "" {
		return "", false
	}
	oldName := s.categories[idx]
	if oldName == newName {
		return oldName, true
	}
	for i, existing := range s.categories {
		if i != idx && existing == newName {
			return "", false
		}
	}
	s.categories[idx] = newName
	for i := range s.items {
		if s.items[i].EventType == oldName {
			s.items[i].EventType = newName
		}
	}
	return oldName, true
}

func (s *memoStore) removeEventCategory(idx int) (string, bool) {
	s.ensureCategoriesValid()
	if len(s.categories) <= 1 || idx < 0 || idx >= len(s.categories) {
		return "", false
	}
	removed := s.categories[idx]
	s.categories = append(s.categories[:idx], s.categories[idx+1:]...)
	if s.draft.typeIdx >= len(s.categories) {
		s.draft.typeIdx = len(s.categories) - 1
	} else if idx < s.draft.typeIdx {
		s.draft.typeIdx--
	}
	if s.catEditIdx == idx {
		s.catEditIdx = -1
	} else if s.catEditIdx > idx {
		s.catEditIdx--
	}
	s.ensureCategoriesValid()
	s.typeRailTween.jump(float64(s.draft.typeIdx % memoCatVisibleOnRail))
	return removed, true
}

// calendarMonthDays builds a 6x7 ISO (Monday-first) calendar grid for (year, month).
func calendarMonthDays(year int, month time.Month, loc *time.Location) [42]time.Time {
	if loc == nil {
		loc = time.Local
	}
	first := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	lead := (int(first.Weekday()) + 6) % 7
	start := first.AddDate(0, 0, -lead)
	var grid [42]time.Time
	for i := range 42 {
		grid[i] = start.AddDate(0, 0, i)
	}
	return grid
}

func (s *memoStore) shiftCalendarMonth(delta int) {
	if s.calendarYear <= 0 || s.calendarMonth < 1 || s.calendarMonth > 12 {
		s.calendarYear = s.draft.dueAt.Year()
		s.calendarMonth = s.draft.dueAt.Month()
	}
	t := time.Date(s.calendarYear, s.calendarMonth, 1, 0, 0, 0, 0, time.Local).AddDate(0, delta, 0)
	s.calendarYear = t.Year()
	s.calendarMonth = t.Month()
}

func (s *memoStore) setDraftDateKeepTime(day time.Time) {
	loc := s.draft.dueAt.Location()
	if loc == nil {
		loc = time.Local
	}
	s.draft.dueAt = time.Date(day.Year(), day.Month(), day.Day(), s.draft.dueAt.Hour(), s.draft.dueAt.Minute(), 0, 0, loc)
	s.calendarYear = day.Year()
	s.calendarMonth = day.Month()
}

func (s *memoStore) ensureCitiesValid() {
	if len(s.cities) == 0 {
		s.cities = defaultWorldCities()
	}
	found := -1
	for i, c := range s.cities {
		if c.ID == s.primaryCityID {
			found = i
			break
		}
	}
	if found < 0 {
		s.primaryCityID = s.cities[0].ID
		found = 0
	}
	if s.citySelected < 0 || s.citySelected >= len(s.cities) {
		s.citySelected = found
	}
	// Never overwrite user's browsed cityPage from citySelected; only clamp to valid page bounds.
	maxPage := max(0, (len(s.cities)-1)/memoPerPage)
	s.cityPage = clamp(s.cityPage, 0, maxPage)
}

func (s *memoStore) save() {
	p := memosPath()
	s.ensureCategoriesValid()
	saveDocument(p, memoDiskData{
		Items:             s.items,
		Habits:            s.habits,
		Cities:            s.cities,
		Categories:        s.categories,
		PrimaryCityID:     s.primaryCityID,
		DailyDisabledDate: s.dailyDisabledDate,
	})
}

func (s *memoStore) isDailyEnabled(now time.Time) bool {
	return s.dailyDisabledDate != now.Format("2006-01-02")
}

func (s *memoStore) toggleDailyEnabled(now time.Time, reduced bool) bool {
	today := now.Format("2006-01-02")
	if s.dailyDisabledDate == today {
		s.dailyDisabledDate = ""
		if reduced {
			s.dailyPowerTween.jump(1)
		} else {
			s.dailyPowerTween.jump(0)
			s.dailyPowerTween.move(now, 1, dailyPowerDuration)
		}
		return true
	}
	s.dailyDisabledDate = today
	if reduced {
		s.dailyPowerTween.jump(0)
	} else {
		s.dailyPowerTween.move(now, 0, 200*time.Millisecond)
	}
	return false
}

func (s *memoStore) syncDailyRing(now time.Time, reduced bool) {
	done, total, _ := s.dailyProgress(now)
	ratio := 0.0
	if total > 0 {
		ratio = float64(done) / float64(total)
	}
	if reduced {
		s.dailyRingTween.jump(ratio)
	} else {
		s.dailyRingTween.move(now, ratio, dailyRingDuration)
	}
}

func slotIndexForHour(hour int) int {
	switch {
	case hour < 11:
		return 0
	case hour < 15:
		return 1
	case hour < 19:
		return 2
	default:
		return 3
	}
}

func slotIndexFromZH(slotZH string, hour int) int {
	for i, sl := range dailySlotLabels {
		if sl.zh == slotZH {
			return i
		}
	}
	return slotIndexForHour(hour)
}

func (s *memoStore) openDailyEditor(habit *dailyHabit, now time.Time, reduced bool) {
	s.subTab = memoTabDaily
	s.dailyEditOpen = true
	if habit != nil {
		s.editingHabitID = habit.ID
		s.habitDraft = dailyHabitDraft{
			hour:    clamp(habit.Hour, 0, 23),
			minute:  clamp(habit.Minute, 0, 59),
			slotIdx: slotIndexFromZH(habit.SlotZH, habit.Hour),
		}
	} else {
		s.editingHabitID = ""
		t := now.Add(30 * time.Minute).Truncate(time.Minute)
		s.habitDraft = dailyHabitDraft{
			hour:    t.Hour(),
			minute:  t.Minute(),
			slotIdx: slotIndexForHour(t.Hour()),
		}
	}
	s.typeRailTween.jump(float64(s.habitDraft.slotIdx))
	if reduced {
		s.rightSlide.jump(1)
	} else {
		s.rightSlide.jump(0)
		s.rightSlide.move(now, 1, memoSlideDuration)
	}
}

func (s *memoStore) setHabitDraftSlot(idx int, now time.Time, reduced bool) {
	idx = clamp(idx, 0, len(dailySlotLabels)-1)
	if idx == s.habitDraft.slotIdx {
		return
	}
	s.habitDraft.slotIdx = idx
	if reduced {
		s.typeRailTween.jump(float64(idx))
	} else {
		s.typeRailTween.move(now, float64(idx), memoControlTweenTime)
	}
}

func (s *memoStore) commitDailyEditor(title string, now time.Time, reduced bool) *dailyHabit {
	title = strings.TrimSpace(title)
	slot := dailySlotLabels[clamp(s.habitDraft.slotIdx, 0, len(dailySlotLabels)-1)].zh
	if title == "" {
		title = slot + "日常提醒"
	}
	var saved *dailyHabit
	if s.editingHabitID != "" {
		for i := range s.habits {
			if s.habits[i].ID == s.editingHabitID {
				s.habits[i].Title = title
				s.habits[i].SlotZH = slot
				s.habits[i].Hour = clamp(s.habitDraft.hour, 0, 23)
				s.habits[i].Minute = clamp(s.habitDraft.minute, 0, 59)
				s.habits[i].Reminded = ""
				s.dailySelected = i
				s.dailyPage = i / memoPerPage
				saved = &s.habits[i]
				break
			}
		}
	}
	if saved == nil {
		h := dailyHabit{
			ID:     fmt.Sprintf("h-%d", now.UnixNano()),
			Title:  title,
			SlotZH: slot,
			Hour:   clamp(s.habitDraft.hour, 0, 23),
			Minute: clamp(s.habitDraft.minute, 0, 59),
		}
		s.habits = append(s.habits, h)
		s.dailySelected = len(s.habits) - 1
		s.dailyPage = s.dailySelected / memoPerPage
		saved = &s.habits[len(s.habits)-1]
	}
	s.dailyEditOpen = false
	s.editingHabitID = ""
	s.syncDailyRing(now, reduced)
	if reduced {
		s.rightSlide.jump(1)
	} else {
		s.rightSlide.jump(0)
		s.rightSlide.move(now, 1, memoSlideDuration)
	}
	return saved
}

func (s *memoStore) deleteEditingHabit(now time.Time, reduced bool) bool {
	if s.editingHabitID == "" {
		return false
	}
	for i := range s.habits {
		if s.habits[i].ID == s.editingHabitID {
			s.habits = append(s.habits[:i], s.habits[i+1:]...)
			s.dailySelected = clamp(s.dailySelected, 0, max(0, len(s.habits)-1))
			s.dailyPage = clamp(s.dailyPage, 0, max(0, (len(s.habits)-1)/memoPerPage))
			s.dailyEditOpen = false
			s.editingHabitID = ""
			s.syncDailyRing(now, reduced)
			if reduced {
				s.rightSlide.jump(1)
			} else {
				s.rightSlide.jump(0)
				s.rightSlide.move(now, 1, memoSlideDuration)
			}
			return true
		}
	}
	return false
}

func (s *memoStore) primaryCity() worldCity {
	s.ensureCitiesValid()
	for _, c := range s.cities {
		if c.ID == s.primaryCityID {
			return c
		}
	}
	return s.cities[0]
}

func (s *memoStore) buddyClockDisplay(now time.Time) (hm, sec, tag string) {
	c := s.primaryCity()
	ct, _ := cityLocalTime(c, now)
	hm = ct.Format("15:04")
	sec = ct.Format("05")
	if c.Tag != "LOC" {
		tag = c.Tag
	}
	return hm, sec, tag
}

func (s *memoStore) availableCitiesToAdd() []worldCity {
	s.ensureCitiesValid()
	existing := make(map[string]bool, len(s.cities))
	for _, c := range s.cities {
		existing[c.ID] = true
	}
	out := make([]worldCity, 0, len(worldCityCatalog))
	for _, c := range worldCityCatalog {
		if !existing[c.ID] {
			out = append(out, c)
		}
	}
	return out
}

func (s *memoStore) addWorldCity(id string) bool {
	s.ensureCitiesValid()
	for _, c := range s.cities {
		if c.ID == id {
			return false
		}
	}
	for _, c := range worldCityCatalog {
		if c.ID == id {
			s.cities = append(s.cities, c)
			s.citySelected = len(s.cities) - 1
			s.cityPage = s.citySelected / memoPerPage
			return true
		}
	}
	return false
}

func (s *memoStore) removeWorldCity(idx int) bool {
	s.ensureCitiesValid()
	if len(s.cities) <= 1 || idx < 0 || idx >= len(s.cities) {
		return false
	}
	removedID := s.cities[idx].ID
	s.cities = append(s.cities[:idx], s.cities[idx+1:]...)
	if s.primaryCityID == removedID {
		s.primaryCityID = s.cities[0].ID
	}
	s.citySelected = clamp(s.citySelected, 0, len(s.cities)-1)
	s.cityPage = clamp(s.cityPage, 0, max(0, (len(s.cities)-1)/memoPerPage))
	return true
}

func (s *memoStore) setPrimaryCity(idx int) bool {
	s.ensureCitiesValid()
	if idx < 0 || idx >= len(s.cities) {
		return false
	}
	s.primaryCityID = s.cities[idx].ID
	s.citySelected = idx
	return true
}

func (s *memoStore) triggerCardFlash(tab, idx int, now time.Time) {
	s.cardFlashTab = tab
	s.cardFlashIdx = idx
	s.cardFlashAt = now
}

func (s *memoStore) cardFlashStrength(tab, idx int, now time.Time, reduced bool) float64 {
	if reduced || s.cardFlashTab != tab || s.cardFlashIdx != idx || s.cardFlashAt.IsZero() {
		return 0
	}
	p := uiProgress(now, s.cardFlashAt, 0, memoCardFlashDuration)
	if p >= 1 {
		return 0
	}
	return 1.0 - uiEase(p)
}

func memoApproachingWarn(it memoEvent, now time.Time) bool {
	if it.Done || it.Urgency < 2 {
		return false
	}
	warnWindow := 30 * time.Minute
	if it.RemindBeforeMin > 0 {
		if lead := time.Duration(it.RemindBeforeMin) * time.Minute; lead > warnWindow {
			warnWindow = lead
		}
	}
	return it.DueAt.Sub(now) <= warnWindow
}

func nextDailyDuration(h dailyHabit, now time.Time) time.Duration {
	target := time.Date(now.Year(), now.Month(), now.Day(), clamp(h.Hour, 0, 23), clamp(h.Minute, 0, 59), 0, 0, now.Location())
	if !target.After(now) {
		target = target.AddDate(0, 0, 1)
	}
	return target.Sub(now)
}

func detailControlBox(slot int) box {
	switch slot {
	case detailSlotType:
		return memoDetailTypeKey
	case detailSlotUrg:
		return memoDetailUrgKey
	case detailSlotTitle:
		return memoDetailTitleKey
	case detailSlotTime:
		return memoDetailTimeKey
	case detailSlotLead:
		return memoDetailLeadKey
	case detailSlotDone:
		return memoDetailDoneKey
	case detailSlotSnooze:
		return memoDetailSnoozeKey
	case detailSlotBack:
		return memoDetailBackKey
	case detailSlotEdit:
		return memoDetailEditKey
	case detailSlotDel:
		return memoDetailDelKey
	default:
		return box{}
	}
}

func eventProgress(it memoEvent, now time.Time) float64 {
	if it.Done {
		return 1.0
	}
	if !it.CreatedAt.IsZero() && it.DueAt.After(it.CreatedAt) {
		total := it.DueAt.Sub(it.CreatedAt).Seconds()
		elapsed := now.Sub(it.CreatedAt).Seconds()
		return max(0.05, min(1.0, elapsed/total))
	}
	return 1.0
}

func (s *memoStore) resetDetailMotion() {
	s.detailItemID = ""
	s.detailPressSlot = -1
	s.detailFloatAt = time.Time{}
	s.detailFloatTextZH = ""
	s.detailFloatTextEN = ""
	s.detailGrayTween.jump(0)
	s.detailColorTween.jump(1)
	s.detailProgTween.jump(1)
	s.detailProgFrom, s.detailProgTo, s.detailLastProg = 1, 1, 1
	clear(s.detailPulseAt[:])
	clear(s.detailHoverTarget[:])
	for i := range s.detailHover {
		s.detailHover[i].jump(0)
	}
}

func (s *memoStore) triggerDetailPulse(slot int, now time.Time, reduced bool) {
	if reduced || slot < 0 || slot >= detailSlotCount {
		return
	}
	s.detailPulseAt[slot] = now
}

func (s *memoStore) detailPulseStrength(slot int, now time.Time, reduced bool) float64 {
	if reduced || slot < 0 || slot >= detailSlotCount || s.detailPulseAt[slot].IsZero() {
		return 0
	}
	p := uiProgress(now, s.detailPulseAt[slot], 0, memoDetailPulseDuration)
	if p >= 1 {
		return 0
	}
	return 1.0 - uiEase(p)
}

func (s *memoStore) triggerDetailFloat(zh, en string, now time.Time, reduced bool) {
	if reduced {
		return
	}
	s.detailFloatTextZH = zh
	s.detailFloatTextEN = en
	s.detailFloatAt = now
}

func (s *memoStore) detailFloatProgress(now time.Time, reduced bool) float64 {
	if reduced || s.detailFloatAt.IsZero() {
		return -1
	}
	p := uiProgress(now, s.detailFloatAt, 0, memoDetailFloatDuration)
	if p >= 1 {
		return -1
	}
	return p
}

func (s *memoStore) updateDetailHover(x, y int, now time.Time, reduced bool) bool {
	changed := false
	for slot := 0; slot < detailSlotCount; slot++ {
		b := detailControlBox(slot)
		hov := b.w > 0 && b.inside(x, y)
		if hov != s.detailHoverTarget[slot] {
			s.detailHoverTarget[slot] = hov
			changed = true
			target := 0.0
			if hov {
				target = 1.0
			}
			if reduced {
				s.detailHover[slot].jump(target)
			} else {
				s.detailHover[slot].move(now, target, memoDetailHoverDuration)
			}
		}
	}
	return changed
}

func (s *memoStore) detailHoverLevel(slot int, hovered bool, now time.Time, reduced bool) float64 {
	if reduced {
		if hovered {
			return 1.0
		}
		return 0.0
	}
	if slot < 0 || slot >= detailSlotCount {
		return 0
	}
	return clamp01(s.detailHover[slot].at(now))
}

func (s *memoStore) startDetailColorTransition(urgFrom, urgTo, barFrom, barTo, statusFrom, statusTo uint32, now time.Time, reduced bool) {
	s.detailUrgRGBFrom, s.detailUrgRGBTo = urgFrom, urgTo
	s.detailBarRGBFrom, s.detailBarRGBTo = barFrom, barTo
	s.detailStatusRGBFrom, s.detailStatusRGBTo = statusFrom, statusTo
	if reduced {
		s.detailColorTween.jump(1)
		return
	}
	s.detailColorTween.jump(0)
	s.detailColorTween.move(now, 1, memoDetailColorDuration)
}

func (s *memoStore) startDetailProgTransition(from, to float64, now time.Time, reduced bool) {
	s.detailProgFrom = clamp01(from)
	s.detailProgTo = clamp01(to)
	if reduced {
		s.detailProgTween.jump(1)
		s.detailLastProg = s.detailProgTo
		return
	}
	s.detailProgTween.jump(0)
	s.detailProgTween.move(now, 1, memoDetailProgDuration)
}

func (s *memoStore) detailProgValue(target float64, now time.Time, reduced bool) float64 {
	target = clamp01(target)
	if reduced {
		s.detailLastProg = target
		return target
	}
	if s.detailProgTween.active(now) {
		v := mix(s.detailProgFrom, s.detailProgTo, clamp01(s.detailProgTween.at(now)))
		s.detailLastProg = v
		return v
	}
	s.detailLastProg = target
	return target
}

func (s *memoStore) detailGrayLevel(it memoEvent, now time.Time, reduced bool) float64 {
	if reduced || s.detailItemID != it.ID {
		if it.Done {
			return 1.0
		}
		return 0.0
	}
	return clamp01(s.detailGrayTween.at(now))
}

func (s *memoStore) animating(now time.Time, reduced bool) bool {
	if s.subTab == memoTabTimer && s.timer.running {
		return true
	}
	if !reduced && s.subTab == memoTabEvents {
		if _, cur := s.currentItem(); cur != nil && memoApproachingWarn(*cur, now) {
			return true
		}
	}
	if s.rightSlide.active(now) || s.listPageTween.active(now) {
		return true
	}
	if reduced {
		return false
	}
	if !s.cardFlashAt.IsZero() && now.Sub(s.cardFlashAt) < memoCardFlashDuration {
		return true
	}
	if !s.timerPulseAt.IsZero() && now.Sub(s.timerPulseAt) < timerPulseDuration {
		return true
	}
	for _, ft := range s.timerPusherFlash {
		if !ft.IsZero() && now.Sub(ft) < timerPusherDuration {
			return true
		}
	}
	if !s.detailFloatAt.IsZero() && now.Sub(s.detailFloatAt) < memoDetailFloatDuration {
		return true
	}
	for _, pt := range s.detailPulseAt {
		if !pt.IsZero() && now.Sub(pt) < memoDetailPulseDuration {
			return true
		}
	}
	for i := range s.detailHover {
		if s.detailHover[i].active(now) {
			return true
		}
	}
	return s.typeRailTween.active(now) || s.urgKnobTween.active(now) || s.leadKnobTween.active(now) ||
		s.dailyPowerTween.active(now) || s.dailyRingTween.active(now) ||
		s.timerRunTween.active(now) || s.timerModeTween.active(now) || s.timerResetTween.active(now) ||
		s.detailGrayTween.active(now) || s.detailColorTween.active(now) || s.detailProgTween.active(now)
}

func (s *memoStore) setRightView(view int, now time.Time, reduced bool) {
	s.rightView = view
	s.filterDropdownOpen = false
	s.draggingDial = false
	s.draggingSlider = false
	s.draggingTimer = false
	s.draggingTimerRing = 0
	s.draggingKnob = 0
	s.calendarOpen = false
	s.catManageOpen = false
	s.catEditIdx = -1
	s.listPageTween.jump(1)
	s.listPageDir = 0
	s.resetDetailMotion()
	if view != memoViewCompose {
		s.editingEventID = ""
		s.draftTitle = ""
	}
	if reduced {
		s.rightSlide.jump(1)
		return
	}
	s.rightSlide.jump(0)
	s.rightSlide.move(now, 1, memoSlideDuration)
}

func (s *memoStore) triggerListPage(dir int, now time.Time, reduced bool) {
	if dir == 0 {
		return
	}
	if dir > 0 {
		s.listPageDir = 1
	} else {
		s.listPageDir = -1
	}
	if reduced {
		s.listPageTween.jump(1)
		return
	}
	s.listPageTween.jump(0)
	s.listPageTween.move(now, 1, memoSlideDuration)
}

func (s *memoStore) listPageOffsetX(now time.Time, reduced bool) int {
	if reduced || s.listPageDir == 0 {
		return 0
	}
	p := clamp01(s.listPageTween.at(now))
	if p >= 0.999 {
		return 0
	}
	return int(math.Round(float64(s.listPageDir) * (1.0 - p) * 28.0))
}

func (s *memoStore) setWorldAddOpen(open bool, now time.Time, reduced bool) {
	s.worldAddOpen = open
	s.worldAddPage = 0
	if reduced {
		s.rightSlide.jump(1)
		return
	}
	s.rightSlide.jump(0)
	s.rightSlide.move(now, 1, memoSlideDuration)
}

func (s *memoStore) openComposer(now time.Time, reduced bool) {
	s.subTab = memoTabEvents
	s.worldAddOpen = false
	s.dailyEditOpen = false
	s.editingEventID = ""
	rounded := now.Add(30 * time.Minute).Truncate(time.Minute)
	s.ensureCategoriesValid()
	s.calendarOpen = false
	s.calendarYear = rounded.Year()
	s.calendarMonth = rounded.Month()
	s.catManageOpen = false
	s.catEditIdx = -1
	s.catPage = 0
	s.draftTitle = ""
	s.draft = memoModalDraft{
		dueAt:   rounded,
		typeIdx: 0,
		urgency: 1,
		leadIdx: 1,
	}
	s.typeRailTween.jump(0)
	s.urgKnobTween.jump(float64(s.draft.urgency))
	s.leadKnobTween.jump(float64(s.draft.leadIdx))
	s.setRightView(memoViewCompose, now, reduced)
}

func (s *memoStore) openEventEditor(now time.Time, reduced bool) *memoEvent {
	_, cur := s.currentItem()
	if cur == nil {
		return nil
	}
	s.subTab = memoTabEvents
	s.worldAddOpen = false
	s.dailyEditOpen = false
	s.editingEventID = cur.ID
	s.ensureCategoriesValid()
	typeIdx := 0
	for i, t := range s.categories {
		if t == cur.EventType {
			typeIdx = i
			break
		}
	}
	leadIdx := 0
	for i, lp := range memoLeadPresets {
		if lp.minutes == cur.RemindBeforeMin {
			leadIdx = i
			break
		}
	}
	s.calendarOpen = false
	s.calendarYear = cur.DueAt.Year()
	s.calendarMonth = cur.DueAt.Month()
	s.catManageOpen = false
	s.catEditIdx = -1
	s.catPage = typeIdx / memoCatVisibleOnRail
	s.draftTitle = cur.Title
	s.draft = memoModalDraft{
		dueAt:   cur.DueAt,
		typeIdx: typeIdx,
		urgency: clamp(cur.Urgency, 0, 3),
		leadIdx: leadIdx,
	}
	s.typeRailTween.jump(float64(s.draft.typeIdx % memoCatVisibleOnRail))
	s.urgKnobTween.jump(float64(s.draft.urgency))
	s.leadKnobTween.jump(float64(s.draft.leadIdx))
	s.setRightView(memoViewCompose, now, reduced)
	return cur
}

func (s *memoStore) setDraftType(idx int, now time.Time, reduced bool) {
	s.ensureCategoriesValid()
	idx = clamp(idx, 0, len(s.categories)-1)
	page := idx / memoCatVisibleOnRail
	localIdx := float64(idx % memoCatVisibleOnRail)
	pageChanged := page != s.catPage
	s.catPage = page
	if idx == s.draft.typeIdx && !pageChanged {
		return
	}
	s.draft.typeIdx = idx
	if reduced || pageChanged {
		s.typeRailTween.jump(localIdx)
	} else {
		s.typeRailTween.move(now, localIdx, memoControlTweenTime)
	}
}

func (s *memoStore) setDraftUrgency(val int, now time.Time, reduced bool) {
	val = clamp(val, 0, len(memoUrgencyLevels)-1)
	if val == s.draft.urgency {
		return
	}
	s.draft.urgency = val
	if reduced {
		s.urgKnobTween.jump(float64(val))
	} else {
		s.urgKnobTween.move(now, float64(val), memoControlTweenTime)
	}
}

func (s *memoStore) setDraftLead(val int, now time.Time, reduced bool) {
	val = clamp(val, 0, len(memoLeadPresets)-1)
	if val == s.draft.leadIdx {
		return
	}
	s.draft.leadIdx = val
	if reduced {
		s.leadKnobTween.jump(float64(val))
	} else {
		s.leadKnobTween.move(now, float64(val), memoControlTweenTime)
	}
}

func (s *memoStore) commitComposer(title string, now time.Time, reduced bool) (*memoEvent, bool) {
	title = strings.TrimSpace(title)
	s.ensureCategoriesValid()
	evType := s.categories[clamp(s.draft.typeIdx, 0, len(s.categories)-1)]
	if title == "" {
		title = evType + "事项"
	}
	editID := s.editingEventID
	if editID != "" {
		for i := range s.items {
			if s.items[i].ID == editID {
				changedDue := !s.items[i].DueAt.Equal(s.draft.dueAt)
				s.items[i].Title = title
				s.items[i].EventType = evType
				s.items[i].Urgency = clamp(s.draft.urgency, 0, 3)
				s.items[i].DueAt = s.draft.dueAt
				s.items[i].RemindBeforeMin = memoLeadPresets[clamp(s.draft.leadIdx, 0, len(memoLeadPresets)-1)].minutes
				if changedDue {
					s.items[i].DueReminded = false
					s.items[i].PreReminded = false
				}
				s.filterKeepID(editID)
				s.setRightView(memoViewDetail, now, reduced)
				_, updated := s.currentItem()
				return updated, true
			}
		}
	}
	item := memoEvent{
		ID:              fmt.Sprintf("m-%d", now.UnixNano()),
		Title:           title,
		EventType:       evType,
		Urgency:         clamp(s.draft.urgency, 0, 3),
		DueAt:           s.draft.dueAt,
		RemindBeforeMin: memoLeadPresets[clamp(s.draft.leadIdx, 0, len(memoLeadPresets)-1)].minutes,
		CreatedAt:       now,
	}
	s.items = append([]memoEvent{item}, s.items...)
	s.selected = 0
	s.page = 0
	s.filter()
	s.setRightView(memoViewList, now, reduced)
	return &s.items[0], false
}

// parseDateTimeInput parses "YYYY-MM-DD HH:MM", "MM-DD HH:MM", or "HH:MM"
// relative to base, returning the parsed time if valid.
func parseDateTimeInput(raw string, base time.Time) (time.Time, bool) {
	s := strings.TrimSpace(strings.ReplaceAll(raw, "：", ":"))
	s = strings.ReplaceAll(s, "/", "-")
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{"2006-01-02 15:04", "2006-1-2 15:04"} {
		if t, err := time.ParseInLocation(layout, s, base.Location()); err == nil {
			return t, true
		}
	}
	parts := strings.Fields(s)
	if len(parts) == 2 {
		md := strings.Split(parts[0], "-")
		hm := strings.Split(parts[1], ":")
		if len(md) == 2 && len(hm) == 2 {
			mon, e1 := strconv.Atoi(md[0])
			day, e2 := strconv.Atoi(md[1])
			hr, e3 := strconv.Atoi(hm[0])
			minu, e4 := strconv.Atoi(hm[1])
			if e1 == nil && e2 == nil && e3 == nil && e4 == nil &&
				mon >= 1 && mon <= 12 && day >= 1 && day <= 31 && hr >= 0 && hr <= 23 && minu >= 0 && minu <= 59 {
				return time.Date(base.Year(), time.Month(mon), day, hr, minu, 0, 0, base.Location()), true
			}
		}
	}
	if len(parts) == 1 {
		hm := strings.Split(parts[0], ":")
		if len(hm) == 2 {
			hr, e1 := strconv.Atoi(hm[0])
			minu, e2 := strconv.Atoi(hm[1])
			if e1 == nil && e2 == nil && hr >= 0 && hr <= 23 && minu >= 0 && minu <= 59 {
				return time.Date(base.Year(), base.Month(), base.Day(), hr, minu, 0, 0, base.Location()), true
			}
		}
	}
	return time.Time{}, false
}

func dialAngleForHM(hour, minute int) float64 {
	mins := float64(hour*60 + minute)
	return math.Mod(mins/1440.0*360.0+90.0, 360.0)
}

// setTimeFromDialPoint updates t's hour & minute with exact 1-minute precision from pointer (x, y) around (lensX, lensY).
func setTimeFromDialPoint(t time.Time, x, y int) time.Time {
	deg := math.Atan2(float64(y-lensY), float64(x-lensX)) * 180.0 / math.Pi
	norm := math.Mod(deg-90.0+360.0, 360.0)
	mins := int(math.Round(norm / 360.0 * 1440.0))
	mins = ((mins % 1440) + 1440) % 1440
	return time.Date(t.Year(), t.Month(), t.Day(), mins/60, mins%60, 0, 0, t.Location())
}

// timerMinutesFromDialPoint maps pointer around (lensX, lensY) clockwise from top (-90deg) into 1..60 minutes.
func timerMinutesFromDialPoint(x, y int) int {
	deg := math.Atan2(float64(y-lensY), float64(x-lensX)) * 180.0 / math.Pi
	norm := math.Mod(deg+90.0+360.0, 360.0)
	mins := int(math.Round(norm / 360.0 * 60.0))
	if mins <= 0 {
		mins = 60
	}
	return clamp(mins, 1, 60)
}

// timerSecondsFromDialPoint maps pointer clockwise around the 60-unit dial.
// When in second-scale mode (total <= 60s or forceSec), maps directly to 1..60s.
// Otherwise maps to 1..60m in exact 1-minute increments (60..3600s).
func timerSecondsFromDialPoint(x, y int, currentTotal time.Duration, forceSec bool) int {
	deg := math.Atan2(float64(y-lensY), float64(x-lensX)) * 180.0 / math.Pi
	norm := math.Mod(deg+90.0+360.0, 360.0)
	units := int(math.Round(norm / 360.0 * 60.0))
	if units <= 0 {
		units = 60
	}
	units = clamp(units, 1, 60)
	if forceSec || currentTotal <= time.Minute {
		return units
	}
	return units * 60
}

func (s *memoStore) ensureTimerPreset() {
	t := &s.timer
	if t.presetSec <= 0 {
		if t.presetMin > 0 {
			t.presetSec = t.presetMin * 60
		} else {
			t.presetSec = 25 * 60
		}
	}
	if t.totalDuration <= 0 {
		t.totalDuration = time.Duration(t.presetSec) * time.Second
	}
}

func (s *memoStore) setTimerDurationSeconds(secs int) {
	secs = clamp(secs, 1, 180*60)
	t := &s.timer
	t.presetSec = secs
	t.presetMin = max(1, (secs+30)/60)
	t.totalDuration = time.Duration(secs) * time.Second
	t.remaining = t.totalDuration
	t.running = false
}

func (s *memoStore) setTimerDurationMinutes(mins int) {
	s.setTimerDurationSeconds(clamp(mins, 1, 180) * 60)
}

func (s *memoStore) adjustTimerSeconds(deltaSec int) {
	t := &s.timer
	if t.running || t.stopwatchMode {
		return
	}
	s.ensureTimerPreset()
	curSec := int(math.Round(t.remaining.Seconds()))
	if curSec < 1 {
		curSec = t.presetSec
	}
	s.setTimerDurationSeconds(curSec + deltaSec)
}

func (s *memoStore) currentTimerRings() (minFrac, secFrac float64) {
	t := &s.timer
	if t.stopwatchMode {
		totalSec := max(0.0, t.elapsed.Seconds())
		return math.Mod(totalSec/60.0, 60.0) / 60.0, math.Mod(totalSec, 60.0) / 60.0
	}
	s.ensureTimerPreset()
	remSec := max(0.0, t.remaining.Seconds())
	minFrac = clamp01(remSec / 3600.0)
	secFrac = math.Mod(remSec, 60.0) / 60.0
	return minFrac, secFrac
}

func (s *memoStore) currentTimerFrac() float64 {
	minF, secF := s.currentTimerRings()
	if s.timer.stopwatchMode || s.timer.totalDuration <= time.Minute {
		return secF
	}
	return minF
}

// setTimerFromRingPoint sets minutes (ring==1, inner ring) or seconds (ring==2, outer ring)
// independently from pointer angle clockwise from 12 o'clock (-90deg).
func (s *memoStore) setTimerFromRingPoint(x, y, ring int) {
	s.ensureTimerPreset()
	deg := math.Atan2(float64(y-lensY), float64(x-lensX)) * 180.0 / math.Pi
	norm := math.Mod(deg+90.0+360.0, 360.0)
	units := int(math.Round(norm / 360.0 * 60.0))
	curTotal := int(math.Round(s.timer.remaining.Seconds()))
	if curTotal < 0 {
		curTotal = 0
	}
	curMin := curTotal / 60
	curSec := curTotal % 60
	if ring == 1 {
		// Inner minute ring: 0..60 min (keep seconds)
		mins := clamp(units%60, 0, 59)
		if units == 60 {
			mins = 60
		}
		next := mins*60 + curSec
		if next < 1 {
			next = 60
		}
		s.setTimerDurationSeconds(next)
	} else {
		// Outer second ring: 0..59 sec (keep minutes)
		secs := units % 60
		next := curMin*60 + secs
		if next < 1 {
			next = 1
		}
		s.setTimerDurationSeconds(next)
	}
}

func (s *memoStore) setTimerMode(stopwatch bool, now time.Time, reduced bool) {
	s.timer.stopwatchMode = stopwatch
	s.timer.running = false
	target := 0.0
	if stopwatch {
		target = 1.0
	}
	if reduced {
		s.timerModeTween.jump(target)
		s.timerRunTween.jump(0)
		s.timerResetTween.jump(1)
	} else {
		s.timerModeTween.move(now, target, timerModeDuration)
		s.timerRunTween.move(now, 0, timerRunDuration)
		s.timerResetTween.jump(1)
	}
}

func (s *memoStore) toggleTimerStartPause(now time.Time, reduced bool) {
	t := &s.timer
	s.ensureTimerPreset()
	if !t.stopwatchMode && t.remaining <= 0 {
		t.remaining = t.totalDuration
	}
	t.running = !t.running
	t.lastTick = now
	s.timerResetTween.jump(1)
	s.timerPusherFlash[0] = now
	s.timerPulseAt = now
	s.timerPulseUrgent = !t.running
	target := 0.0
	if t.running {
		target = 1.0
	}
	if reduced {
		s.timerRunTween.jump(target)
	} else {
		s.timerRunTween.move(now, target, timerRunDuration)
	}
}

func (s *memoStore) startRestartTimer(now time.Time, reduced bool) {
	t := &s.timer
	s.ensureTimerPreset()
	t.stopwatchMode = false
	t.remaining = t.totalDuration
	t.running = true
	t.lastTick = now
	s.timerResetTween.jump(1)
	s.timerPulseAt = now
	s.timerPulseUrgent = false
	if reduced {
		s.timerModeTween.jump(0)
		s.timerRunTween.jump(1)
	} else {
		s.timerModeTween.move(now, 0, timerModeDuration)
		s.timerRunTween.move(now, 1, timerRunDuration)
	}
}

func (s *memoStore) triggerTimerResetOrLap(now time.Time, reduced bool) (lapped bool) {
	t := &s.timer
	s.timerPusherFlash[1] = now
	if t.stopwatchMode && t.running {
		t.laps = append([]time.Duration{t.elapsed}, t.laps...)
		s.timerPulseAt = now
		s.timerPulseUrgent = false
		return true
	}
	fromMinF, fromSecF := s.currentTimerRings()
	fromFrac := s.currentTimerFrac()
	var fromDur, toDur time.Duration
	var toFrac, toMinF, toSecF float64
	if t.stopwatchMode {
		fromDur = t.elapsed
		toDur = 0
		toFrac, toMinF, toSecF = 0, 0, 0
		t.elapsed = 0
		t.laps = nil
	} else {
		fromDur = t.remaining
		s.ensureTimerPreset()
		toDur = t.totalDuration
		t.remaining = toDur
		toMinF, toSecF = s.currentTimerRings()
		toFrac = s.currentTimerFrac()
	}
	t.running = false
	s.timerPulseAt = now
	s.timerPulseUrgent = true
	if reduced {
		s.timerRunTween.jump(0)
		s.timerResetTween.jump(1)
	} else {
		s.timerRunTween.move(now, 0, timerRunDuration)
		s.timerResetFromFrac = fromFrac
		s.timerResetToFrac = toFrac
		s.timerResetFromMinFrac = fromMinF
		s.timerResetToMinFrac = toMinF
		s.timerResetFromSecFrac = fromSecF
		s.timerResetToSecFrac = toSecF
		s.timerResetFromDur = fromDur
		s.timerResetToDur = toDur
		s.timerResetTween.jump(0)
		s.timerResetTween.move(now, 1, timerResetDuration)
	}
	return false
}

func (s *memoStore) filter() {
	fKey := memoFilterLabels[clamp(s.filterIdx, 0, len(memoFilterLabels)-1)].key
	now := time.Now()
	active := make([]int, 0, len(s.items))
	done := make([]int, 0, len(s.items))
	for i, it := range s.items {
		switch fKey {
		case "active":
			if it.Done {
				continue
			}
		case "upcoming":
			if it.Done || it.DueAt.Sub(now) > 2*time.Hour {
				continue
			}
		case "done":
			if !it.Done {
				continue
			}
		}
		if it.Done {
			done = append(done, i)
		} else {
			active = append(active, i)
		}
	}
	slices.SortStableFunc(active, func(a, b int) int {
		if s.items[a].Urgency != s.items[b].Urgency {
			if s.items[a].Urgency > s.items[b].Urgency {
				return -1
			}
			return 1
		}
		return s.items[a].DueAt.Compare(s.items[b].DueAt)
	})
	s.filtered = append(active, done...)
	if len(s.filtered) == 0 {
		s.selected, s.page = 0, 0
		return
	}
	s.selected = clamp(s.selected, 0, len(s.filtered)-1)
	s.page = s.selected / memoPerPage
}

// filterKeepID re-runs filter() and keeps s.selected/s.page locked to the event
// with the given ID when it remains visible in the active filter view.
func (s *memoStore) filterKeepID(id string) bool {
	s.filter()
	if id == "" {
		return false
	}
	for pos, rawIdx := range s.filtered {
		if s.items[rawIdx].ID == id {
			s.selected = pos
			s.page = pos / memoPerPage
			return true
		}
	}
	return false
}

func (s *memoStore) currentItem() (int, *memoEvent) {
	if s.selected < 0 || s.selected >= len(s.filtered) {
		return -1, nil
	}
	idx := s.filtered[s.selected]
	if idx < 0 || idx >= len(s.items) {
		return -1, nil
	}
	return idx, &s.items[idx]
}

func (s *memoStore) toggleDoneSelected(now time.Time) (done bool, ok bool) {
	idx, it := s.currentItem()
	if it == nil {
		return false, false
	}
	s.items[idx].Done = !s.items[idx].Done
	if s.items[idx].Done {
		s.items[idx].CompletedAt = now
	} else {
		s.items[idx].CompletedAt = time.Time{}
	}
	return s.items[idx].Done, true
}

func (s *memoStore) cycleSelectedType() (string, bool) {
	idx, it := s.currentItem()
	if it == nil {
		return "", false
	}
	s.ensureCategoriesValid()
	pos := 0
	for i, t := range s.categories {
		if t == it.EventType {
			pos = i
			break
		}
	}
	next := s.categories[(pos+1)%len(s.categories)]
	s.items[idx].EventType = next
	return next, true
}

func (s *memoStore) cycleSelectedUrgency() (int, bool) {
	idx, it := s.currentItem()
	if it == nil {
		return 0, false
	}
	next := (it.Urgency + 1) % len(memoUrgencyLevels)
	s.items[idx].Urgency = next
	return next, true
}

func (s *memoStore) cycleSelectedLead() (int, bool) {
	idx, it := s.currentItem()
	if it == nil {
		return 0, false
	}
	curPos := 0
	for i, lp := range memoLeadPresets {
		if lp.minutes == it.RemindBeforeMin {
			curPos = i
			break
		}
	}
	next := memoLeadPresets[(curPos+1)%len(memoLeadPresets)].minutes
	s.items[idx].RemindBeforeMin = next
	s.items[idx].PreReminded = false
	return next, true
}

func (s *memoStore) snoozeSelected(d time.Duration, now time.Time) bool {
	idx, it := s.currentItem()
	if it == nil || it.Done {
		return false
	}
	base := it.DueAt
	if base.Before(now) {
		base = now
	}
	s.items[idx].DueAt = base.Add(d)
	s.items[idx].DueReminded = false
	s.items[idx].PreReminded = false
	return true
}

func (s *memoStore) deleteSelected() bool {
	idx, it := s.currentItem()
	if it == nil {
		return false
	}
	s.items = append(s.items[:idx], s.items[idx+1:]...)
	return true
}

func (s *memoStore) toggleDailyHabit(idx int, now time.Time, reduced bool) (doneToday bool, allDone bool, ok bool) {
	if idx < 0 || idx >= len(s.habits) {
		return false, false, false
	}
	today := now.Format("2006-01-02")
	h := &s.habits[idx]
	if h.LastDone == today {
		h.LastDone = ""
		if h.Streak > 0 {
			h.Streak--
		}
		doneToday = false
	} else {
		h.LastDone = today
		h.Streak++
		doneToday = true
	}
	s.syncDailyRing(now, reduced)
	completed := 0
	for _, item := range s.habits {
		if item.LastDone == today {
			completed++
		}
	}
	return doneToday, completed == len(s.habits) && len(s.habits) > 0, true
}

func (s *memoStore) dailyProgress(now time.Time) (done, total, maxStreak int) {
	today := now.Format("2006-01-02")
	total = len(s.habits)
	for _, h := range s.habits {
		if h.LastDone == today {
			done++
		}
		if h.Streak > maxStreak {
			maxStreak = h.Streak
		}
	}
	return
}

func (s *memoStore) advanceTimer(now time.Time) (timerFinished bool) {
	t := &s.timer
	if !t.running {
		return false
	}
	if t.lastTick.IsZero() {
		t.lastTick = now
		return false
	}
	dt := now.Sub(t.lastTick)
	t.lastTick = now
	if dt <= 0 {
		return false
	}
	if t.stopwatchMode {
		t.elapsed += dt
		return false
	}
	t.remaining -= dt
	if t.remaining <= 0 {
		t.remaining = 0
		t.running = false
		t.completedCnt++
		return true
	}
	return false
}

func (s *memoStore) checkReminders(now time.Time) (preDue *memoEvent, onDue *memoEvent, dailyDue *dailyHabit) {
	for i := range s.items {
		it := &s.items[i]
		if it.Done {
			continue
		}
		if !it.DueReminded && !now.Before(it.DueAt) {
			it.DueReminded = true
			it.PreReminded = true
			onDue = it
			continue
		}
		if it.RemindBeforeMin > 0 && !it.PreReminded && now.Before(it.DueAt) {
			leadAt := it.DueAt.Add(-time.Duration(it.RemindBeforeMin) * time.Minute)
			if !now.Before(leadAt) {
				it.PreReminded = true
				preDue = it
			}
		}
	}
	if !s.isDailyEnabled(now) {
		return preDue, onDue, nil
	}
	today := now.Format("2006-01-02")
	for i := range s.habits {
		h := &s.habits[i]
		if h.LastDone == today || h.Reminded == today {
			continue
		}
		if now.Hour() == h.Hour && now.Minute() == h.Minute {
			h.Reminded = today
			dailyDue = h
		}
	}
	return preDue, onDue, dailyDue
}

func (s *memoStore) pageCount() int {
	switch s.subTab {
	case memoTabWorld:
		if s.worldAddOpen {
			return max(1, (len(s.availableCitiesToAdd())+memoPerPage-1)/memoPerPage)
		}
		return max(1, (len(s.cities)+memoPerPage-1)/memoPerPage)
	case memoTabDaily:
		return max(1, (len(s.habits)+memoPerPage-1)/memoPerPage)
	default:
		return max(1, (len(s.filtered)+memoPerPage-1)/memoPerPage)
	}
}

// cityLocalTime returns the city's current time and its offset difference from local time in minutes.
var cityAreas = map[string]string{
	"bjs": "Asia/Shanghai",
	"hkg": "Asia/Hong_Kong",
	"tpe": "Asia/Taipei",
	"sin": "Asia/Singapore",
	"tyo": "Asia/Tokyo",
	"sel": "Asia/Seoul",
	"syd": "Australia/Sydney",
	"mel": "Australia/Melbourne",
	"nou": "Pacific/Noumea",
	"akl": "Pacific/Auckland",
	"tbu": "Pacific/Tongatapu",
	"cxi": "Pacific/Kiritimati",
	"bkk": "Asia/Bangkok",
	"jkt": "Asia/Jakarta",
	"dac": "Asia/Dhaka",
	"del": "Asia/Kolkata",
	"khi": "Asia/Karachi",
	"dxb": "Asia/Dubai",
	"mow": "Europe/Moscow",
	"ist": "Europe/Istanbul",
	"ruh": "Asia/Riyadh",
	"cai": "Africa/Cairo",
	"ath": "Europe/Athens",
	"jnb": "Africa/Johannesburg",
	"par": "Europe/Paris",
	"ber": "Europe/Berlin",
	"zrh": "Europe/Zurich",
	"lon": "Europe/London",
	"lis": "Europe/Lisbon",
	"utc": "UTC",
	"pdl": "Atlantic/Azores",
	"fen": "America/Noronha",
	"sao": "America/Sao_Paulo",
	"bue": "America/Argentina/Buenos_Aires",
	"scl": "America/Santiago",
	"nyc": "America/New_York",
	"yyz": "America/Toronto",
	"chi": "America/Chicago",
	"mex": "America/Mexico_City",
	"den": "America/Denver",
	"lax": "America/Los_Angeles",
	"sfo": "America/Los_Angeles",
	"yvr": "America/Vancouver",
	"anc": "America/Anchorage",
	"hnl": "Pacific/Honolulu",
	"ppg": "Pacific/Pago_Pago",
}
var cityZones sync.Map

func cityLocalTime(c worldCity, now time.Time) (time.Time, int) {
	if c.Tag == "LOC" {
		return now, 0
	}
	_, localOff := now.Zone()
	if name, ok := cityAreas[c.ID]; ok {
		zone, ok := cityZones.Load(name)
		if !ok {
			if loc, err := time.LoadLocation(name); err == nil {
				zone, _ = cityZones.LoadOrStore(name, loc)
			}
		}
		if loc, ok := zone.(*time.Location); ok {
			t := now.In(loc)
			_, off := t.Zone()
			return t, (off - localOff) / 60
		}
	}
	return now.In(time.FixedZone(c.Tag, c.OffsetSec)), (c.OffsetSec - localOff) / 60
}

func formatCityDiffShort(diffMin int) string {
	if diffMin == 0 {
		return "+0h"
	}
	sign := "+"
	absMin := diffMin
	if diffMin < 0 {
		sign = "-"
		absMin = -diffMin
	}
	if absMin%60 == 0 {
		return fmt.Sprintf("%s%dh", sign, absMin/60)
	}
	return fmt.Sprintf("%s%.1fh", sign, float64(absMin)/60.0)
}

func formatCityDiffLong(diffMin int, dateStr string, zh bool) string {
	if diffMin == 0 {
		if zh {
			return "与本地同步 · " + dateStr
		}
		return "Same as local · " + dateStr
	}
	absMin := diffMin
	faster := true
	if diffMin < 0 {
		absMin = -diffMin
		faster = false
	}
	var span string
	if absMin%60 == 0 {
		if zh {
			span = fmt.Sprintf("%d 小时", absMin/60)
		} else {
			span = fmt.Sprintf("%dh", absMin/60)
		}
	} else {
		if zh {
			span = fmt.Sprintf("%.1f 小时", float64(absMin)/60.0)
		} else {
			span = fmt.Sprintf("%.1fh", float64(absMin)/60.0)
		}
	}
	if zh {
		if faster {
			return fmt.Sprintf("快 %s · %s", span, dateStr)
		}
		return fmt.Sprintf("慢 %s · %s", span, dateStr)
	}
	if faster {
		return fmt.Sprintf("+%s · %s", span, dateStr)
	}
	return fmt.Sprintf("-%s · %s", span, dateStr)
}

func formatCountdown(d time.Duration, zh bool) string {
	if d <= 0 {
		if zh {
			return "已到时"
		}
		return "OVERDUE"
	}
	secs := int(d.Seconds())
	h := secs / 3600
	m := (secs % 3600) / 60
	s := secs % 60
	if h > 0 {
		if zh {
			return fmt.Sprintf("剩余 %02d:%02d:%02d", h, m, s)
		}
		return fmt.Sprintf("LEFT %02d:%02d:%02d", h, m, s)
	}
	if zh {
		return fmt.Sprintf("剩余 %02d:%02d", m, s)
	}
	return fmt.Sprintf("LEFT %02d:%02d", m, s)
}

func formatCountdownDigits(d time.Duration) string {
	if d <= 0 {
		return "00:00"
	}
	secs := int(d.Seconds())
	h := secs / 3600
	m := (secs % 3600) / 60
	s := secs % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

func formatStopwatch(d time.Duration) string {
	ms := int(max(0, d.Milliseconds()))
	return fmt.Sprintf("%02d:%02d.%02d", (ms/60000)%100, (ms/1000)%60, (ms%1000)/10)
}

// Single-source-of-truth geometry for Today's Moments.
func memoCardBox(slot int) box {
	return box{496, 122 + slot*80, 392, 72}
}

func worldAddCardBox(slot int) box {
	return box{496, 160 + slot*68, 392, 60}
}

// Square icon-only tactical buttons for multi-section cards (Requirement 3).
func worldCityPrimaryBtn(slot int) box {
	b := memoCardBox(slot)
	return box{b.x + b.w - 84, b.y + (b.h-34)/2, 34, 34}
}

func worldCityDeleteBtn(slot int) box {
	b := memoCardBox(slot)
	return box{b.x + b.w - 44, b.y + (b.h-34)/2, 34, 34}
}

func worldAddActionBtn(slot int) box {
	b := worldAddCardBox(slot)
	return box{b.x + b.w - 44, b.y + (b.h-34)/2, 34, 34}
}

func dailyHabitEditBtn(slot int) box {
	b := memoCardBox(slot)
	return box{b.x + b.w - 48, b.y + (b.h-38)/2, 38, 38}
}

func memoEventDetailBtn(slot int) box {
	b := memoCardBox(slot)
	return box{b.x + b.w - 48, b.y + (b.h-38)/2, 38, 38}
}

func memoCalCellBox(row, col int) box {
	return box{601 + col*40, 226 + row*27, 38, 25}
}

func memoCatRowBox(slot int) box {
	return box{508, 214 + slot*44, 368, 38}
}

func memoCatRenameBtn(slot int) box {
	r := memoCatRowBox(slot)
	return box{r.x + r.w - 110, r.y + 7, 50, 24}
}

func memoCatDeleteBtn(slot int) box {
	r := memoCatRowBox(slot)
	return box{r.x + r.w - 54, r.y + 7, 46, 24}
}

func memoFilterOptionBox(i int) box {
	return box{772, 113 + i*28, 116, 28}
}

// Clean enlarged right-side Endfield chronograph pushers hugging the dial rim (h=88, w=84).
func timerStartPusher() arcCard {
	y := 168
	x := orbitX(y+44, 1)
	lean := (orbitX(y+80, 1) - orbitX(y+8, 1)) / 2
	return arcCard{box{x, y, 84, 88}, lean}
}

func timerResetPusher() arcCard {
	y := 298
	x := orbitX(y+44, 1)
	lean := (orbitX(y+80, 1) - orbitX(y+8, 1)) / 2
	return arcCard{box{x, y, 84, 88}, lean}
}

// Optimized right panel geometry in Timer/Stopwatch mode (x = 602..888, w = 286, clear of pushers).
func timerPresetBox(i int) box {
	return box{602 + i*73, 184, 67, 30}
}

// Precision 1-second stepper bar buttons flanking central MM:SS readout (x=602..888, y=244, h=36).
func timerAdjustBox(i int) box {
	switch i {
	case 0:
		return box{606, 249, 34, 26} // -1m
	case 1:
		return box{642, 249, 36, 26} // -10s
	case 2:
		return box{680, 249, 32, 26} // -1s
	case 3:
		return box{778, 249, 32, 26} // +1s
	case 4:
		return box{812, 249, 36, 26} // +10s
	default:
		return box{850, 249, 34, 26} // +1m
	}
}

func memoComposeQuickPill(i int) box {
	switch i {
	case 0:
		return box{694, 132, 42, 24} // -1m
	case 1:
		return box{740, 132, 42, 24} // +1m
	case 2:
		return box{786, 132, 48, 24} // +15m / 09:00
	default:
		return box{838, 132, 42, 24} // +1h / 21:00
	}
}

func (s *memoStore) railWindow() (start, count int, paged bool) {
	s.ensureCategoriesValid()
	n := len(s.categories)
	if n <= memoCatVisibleOnRail {
		return 0, n, false
	}
	maxPage := (n - 1) / memoCatVisibleOnRail
	s.catPage = clamp(s.catPage, 0, maxPage)
	start = s.catPage * memoCatVisibleOnRail
	count = min(memoCatVisibleOnRail, n-start)
	return start, count, true
}

func memoComposeTypeSegPaged(slot, visibleCount int, paged bool) box {
	if visibleCount < 1 {
		visibleCount = 1
	}
	leftPad := 4
	rightPad := 4
	if paged {
		leftPad = 28
		rightPad = 28
	}
	innerX := memoComposeSliderBox.x + leftPad
	innerW := memoComposeSliderBox.w - leftPad - rightPad
	segW := innerW / visibleCount
	return box{innerX + slot*segW, memoComposeSliderBox.y + 4, segW - 2, memoComposeSliderBox.h - 8}
}

func dailyEditorSlotSeg(i int) box {
	innerX := memoComposeSliderBox.x + 4
	innerW := memoComposeSliderBox.w - 8
	segW := innerW / len(dailySlotLabels)
	return box{innerX + i*segW, memoComposeSliderBox.y + 4, segW - 2, memoComposeSliderBox.h - 8}
}

var (
	memoFilterBtn      = box{772, 83, 116, 28}
	memoDailyToggleBtn = box{744, 83, 144, 28}
	memoDialAddBtn     = box{lensX - 22, 455, 44, 44} // Centered on footerBtnY+footerBtnH/2 = 477

	// Timer / Stopwatch recessed segmented mode switcher bar + stepper container
	timerModeBar       = box{602, 122, 286, 36}
	timerModeCountdown = box{606, 126, 138, 28}
	timerModeStopwatch = box{746, 126, 138, 28}
	timerStepperBar    = box{602, 244, 286, 36}

	// Right-side Detail Panel geometry (unified spGap=8, footerBtnY=458, h=38)
	memoDetailBackKey   = box{496, 122, 92, 30}
	memoDetailEditKey   = box{596, 122, 88, 30}
	memoDetailTypeKey   = box{512, 174, 96, 24}
	memoDetailUrgKey    = box{616, 174, 96, 24}
	memoDetailTitleKey  = box{512, 204, 360, 36}
	memoDetailTimeKey   = box{512, 256, 174, 98}
	memoDetailLeadKey   = box{512, 368, 360, 48}
	memoDetailDoneKey   = box{496, footerBtnY, 125, footerBtnH}
	memoDetailSnoozeKey = box{629, footerBtnY, 125, footerBtnH}
	memoDetailDelKey    = box{762, footerBtnY, 126, footerBtnH}

	// Right-side Composer & Daily Editor Panel geometry (unified spGap=8, footerBtnY=458, h=38)
	memoComposeTimeFrame  = box{496, 122, 392, 42}
	memoComposeTimeEdit   = box{508, 139, 276, 21}
	dailyEditTimeEdit     = box{508, 139, 180, 21}
	memoComposeCalBtn     = box{792, 128, 88, 30}
	memoComposeTitleFrame = box{496, 172, 392, 42}

	// Calendar Dropdown Picker geometry (overlays composer cleanly when open)
	memoCalDropBox     = box{592, 166, 296, 268}
	memoCalPrevBtn     = box{602, 174, 28, 24}
	memoCalNextBtn     = box{850, 174, 28, 24}
	memoCalTodayBtn    = box{602, 398, 80, 26}
	memoCalTomorrowBtn = box{688, 398, 80, 26}
	memoCalCloseBtn    = box{812, 398, 66, 26}

	// Custom Event Category Rail arrows & Manager Panel geometry
	memoComposeCatManageBtn = box{832, 221, 56, 20}
	memoComposeCatPrevBtn   = box{500, 248, 22, 28}
	memoComposeCatNextBtn   = box{862, 248, 22, 28}
	memoCatPanelBox         = box{496, 122, 392, 314}
	memoCatDoneBtn          = box{796, 130, 80, 26}
	memoCatInputFrame       = box{508, 166, 264, 36}
	memoCatInputEdit        = box{518, 174, 244, 20}
	memoCatSubmitBtn        = box{780, 166, 96, 36}
	memoCatPrevBtn          = box{788, 398, 28, 24}
	memoCatNextBtn          = box{848, 398, 28, 24}
	memoComposeTitleEdit    = box{508, 189, 368, 21}
	memoComposeSliderBox    = box{496, 244, 392, 36}
	memoComposeUrgKnob      = box{496, 294, 192, 142}
	memoComposeLeadKnob     = box{696, 294, 192, 142}
	memoComposeCancelKey    = box{496, footerBtnY, 192, footerBtnH}
	memoComposeConfirmKey   = box{696, footerBtnY, 192, footerBtnH}
	dailyEditCancelKey      = box{496, footerBtnY, 125, footerBtnH}
	dailyEditDelKey         = box{629, footerBtnY, 125, footerBtnH}
	dailyEditConfirmKey     = box{762, footerBtnY, 126, footerBtnH}
)

// Single-source-of-truth geometry for SLOT 01 2x2 expansion bay cards.
func slotToolCardBox(slot int) box {
	col := slot % 2
	row := slot / 2
	const (
		startX = 104
		startY = 172
		cardW  = 340
		cardH  = 80
		gapX   = 16
		gapY   = 12
	)
	return box{startX + col*(cardW+gapX), startY + row*(cardH+gapY), cardW, cardH}
}
