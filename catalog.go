package main

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

//go:embed assets/*.png assets/*.otf assets/*.gz assets/*.txt
var assets embed.FS

type category struct {
	ID, Label, English, Aliases string
}

var categories = []category{
	{"recent", "常用", "Recent", "最近 历史 recent"},
	{"all", "全部", "All", ""},
	{"faces", "表情", "Faces", "表情包 笑脸 情绪 face faces smileys emoji"},
	{"people", "人物手势", "People", "人物 人 手势 人体 people gesture body"},
	{"nature", "动物自然", "Nature", "动物 自然 天气 植物 宠物 animal animals nature weather"},
	{"food", "饮食", "Food & drink", "餐饮 食物 水果 food drink drinks"},
	{"travel", "交通", "Transport", "交通工具 交通出行 出行 旅行 travel transport transportation vehicles"},
	{"places", "地点建筑", "Places", "地点 建筑 地图 地标 places landmarks buildings"},
	{"activity", "活动运动", "Activities", "活动 运动 节日 体育 activities sports activity"},
	{"objects", "物品", "Objects", "物件 办公 工具 objects object"},
	{"signs", "标点记号", "Marks", "标点 记号 货币 箭头 signs punctuation arrows currency"},
	{"tech", "工程数学", "Engineering", "工程 数学 工程符号 技术 制图 单位 engineering math"},
	{"flags", "旗帜", "Flags", "旗 国旗 flags flag"},
}

var popular = []string{
	"📚", "🚄", "✨", "😂", "❤️", "✅", "🎉", "👍", "🔥", "📌", "⭐", "👀",
	"🔍", "💡", "✍️", "💻", "📷", "🌙", "→", "✓", "©", "°", "⌀", "±",
	"🚅", "🚗", "🚌", "🚇", "✈️", "🚲", "🚢", "🚀", "🌍", "📍",
	"🥺", "😊", "😎", "😭", "👋", "🙏", "🐕", "🐈", "🍯", "☕",
	"🎮", "🏆", "🛠️", "⚙️", "⌖", "⊥", "≈", "≤", "≥", "Ω",
}

type symbol struct {
	Glyph, Group, Name, English, Code string
	nameKey, englishKey, keywordKey   string
	priorityKeys                      []string
	order                             int
	atlas                             int
}

type catalog struct {
	items   []symbol
	byGlyph map[string]int
	groups  map[string][]int
}

func normalize(value string) string {
	value = strings.Map(func(r rune) rune {
		switch {
		case r >= 0xFF01 && r <= 0xFF5E:
			return unicode.ToLower(r - 0xFEE0)
		case unicode.IsSpace(r):
			return ' '
		default:
			return unicode.ToLower(r)
		}
	}, value)
	return strings.Join(strings.Fields(value), " ")
}

func codeString(glyph string) string {
	parts := make([]string, 0, len(glyph)/2)
	for _, r := range glyph {
		parts = append(parts, fmt.Sprintf("U+%04X", r))
	}
	return strings.Join(parts, " ")
}

func loadCatalog() (*catalog, error) {
	file, err := assets.Open("assets/catalog.json.gz")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	archive, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	defer archive.Close()
	var data [][6]string
	if err := json.NewDecoder(archive).Decode(&data); err != nil {
		return nil, err
	}
	c := &catalog{
		items: make([]symbol, 0, len(data)), byGlyph: make(map[string]int, len(data)),
		groups: make(map[string][]int),
	}
	order := make(map[string]int, len(popular))
	for index, glyph := range popular {
		order[glyph] = index + 1
	}
	for index, row := range data {
		rank := order[row[0]]
		if rank == 0 {
			rank = len(popular) + index
		}
		c.items = append(c.items, symbol{
			Glyph: row[0], Group: row[1], Name: row[2], English: row[3],
			Code: codeString(row[0]), nameKey: normalize(row[2]), englishKey: normalize(row[3]),
			keywordKey: normalize(row[4]), priorityKeys: strings.Split(normalize(row[5]), "|"),
			order: rank, atlas: index,
		})
		c.byGlyph[row[0]] = index
		c.groups[row[1]] = append(c.groups[row[1]], index)
		c.groups["all"] = append(c.groups["all"], index)
	}
	for _, entries := range c.groups {
		sort.SliceStable(entries, func(i, j int) bool {
			return c.items[entries[i]].order < c.items[entries[j]].order
		})
	}
	return c, nil
}

func (c *catalog) recent(history []string) []int {
	result := make([]int, 0, 24)
	seen := make(map[int]bool)
	for _, list := range [][]string{history, popular} {
		for _, glyph := range list {
			index, found := c.byGlyph[glyph]
			if found && !seen[index] {
				result = append(result, index)
				seen[index] = true
			}
			if len(result) == 24 {
				return result
			}
		}
	}
	return result
}

func (c *catalog) results(group, rawQuery string, history []string) []int {
	query := normalize(rawQuery)
	if query == "" {
		if group == "recent" {
			return c.recent(history)
		}
		return c.groups[group]
	}

	if group == "all" || group == "recent" {
		for _, section := range categories[2:] {
			if query == section.Label || query == normalize(section.English) ||
				strings.Contains(" "+section.Aliases+" ", " "+query+" ") {
				return c.groups[section.ID]
			}
		}
		group = "all"
	}
	if index, found := c.byGlyph[rawQuery]; found && c.inGroup(index, group) {
		return []int{index}
	}
	if glyph := parseCode(query); glyph != "" {
		if index, found := c.byGlyph[glyph]; found && c.inGroup(index, group) {
			return []int{index}
		}
		// A base code point can also identify the emoji presentation of a symbol.
		if index, found := c.byGlyph[glyph+"\ufe0f"]; found && c.inGroup(index, group) {
			return []int{index}
		}
		return nil
	}

	type match struct{ index, rank int }
	var matches []match
	tokens := strings.Fields(query)
	for _, index := range c.groups[group] {
		item := &c.items[index]
		if rank := item.match(query, tokens); rank > 0 {
			matches = append(matches, match{index, rank})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool {
		return matches[i].rank > matches[j].rank
	})
	result := make([]int, len(matches))
	for i, match := range matches {
		result[i] = match.index
	}
	return result
}

func (c *catalog) inGroup(index int, group string) bool {
	return group == "all" || c.items[index].Group == group
}

func (s *symbol) match(query string, tokens []string) int {
	for _, alias := range s.priorityKeys {
		if alias == query {
			return 120
		}
	}
	if query == s.nameKey || query == s.englishKey {
		return 110
	}
	if strings.HasPrefix(s.nameKey, query) || strings.HasPrefix(s.englishKey, query) {
		return 95
	}
	if strings.Contains(s.nameKey, query) || strings.Contains(s.englishKey, query) {
		return 85
	}
	for _, token := range tokens {
		if !strings.Contains(s.keywordKey, token) &&
			!strings.Contains(s.nameKey, token) && !strings.Contains(s.englishKey, token) {
			return 0
		}
	}
	for key := range strings.SplitSeq(s.keywordKey, "|") {
		if query == strings.TrimSpace(key) {
			return 65
		}
	}
	return 35
}

func parseCode(query string) string {
	if !strings.HasPrefix(query, "u+") && !strings.HasPrefix(query, "0x") {
		return ""
	}
	var result strings.Builder
	for _, part := range strings.Fields(query) {
		part = strings.TrimPrefix(strings.TrimPrefix(part, "u+"), "0x")
		n, err := strconv.ParseUint(part, 16, 32)
		if err != nil || n == 0 || n > unicode.MaxRune || (n >= 0xD800 && n <= 0xDFFF) {
			return ""
		}
		result.WriteRune(rune(n))
	}
	return result.String()
}
