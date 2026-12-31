package main

import (
	"testing"
	"unicode/utf8"
)

func TestBilingualSearchAndBrowse(t *testing.T) {
	c, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ group, query, first string }{
		{"recent", "book", "📚"}, {"all", "书", "📚"},
		{"all", "ＢＯＯＫ", "📚"}, {"all", "U+1F4DA", "📚"},
		{"all", "交通", "🚄"}, {"travel", "", "🚄"},
		{"travel", "high speed rail", "🚄"}, {"all", "高铁", "🚄"},
		{"tech", "直径", "⌀"}, {"all", "0x2300", "⌀"},
		{"all", "红心", "❤️"}, {"all", "📚", "📚"},
	}
	for _, tc := range cases {
		found := c.results(tc.group, tc.query, nil)
		if len(found) == 0 || c.items[found[0]].Glyph != tc.first {
			t.Errorf("%s %q: first match should be %q", tc.group, tc.query, tc.first)
		}
	}
	if found := c.results("travel", "book", nil); len(found) != 0 {
		t.Errorf("non-travel results leaked into category: %v", found)
	}
	for _, glyph := range []string{"🔥", "⭐", "🌙", "🌍"} {
		if found := c.results("travel", glyph, nil); len(found) != 0 {
			t.Errorf("non-transport glyph included in transport: %q", glyph)
		}
	}
	if found := c.results("all", "qrzxyznoresults", nil); len(found) != 0 {
		t.Errorf("unexpected results: %v", found)
	}
}

func TestCatalogIntegrity(t *testing.T) {
	c, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.items) != len(c.byGlyph) {
		t.Fatal("duplicate glyphs")
	}
	for _, category := range categories[2:] {
		if len(c.groups[category.ID]) < 10 {
			t.Errorf("category %s has very few entries", category.ID)
		}
	}
	for _, item := range c.items {
		if item.Name == "" || item.English == "" || item.Glyph == "" || !utf8.ValidString(item.Glyph) {
			t.Errorf("invalid catalog row: %+v", item)
		}
	}
	recent := c.recent([]string{"⌀", "📚", "⌀"})
	if len(recent) != 24 || c.items[recent[0]].Glyph != "⌀" {
		t.Fatal("recently inserted item not promoted")
	}
	for _, query := range []string{"u+d800", "0x110000", "u+", "u+0000"} {
		if parseCode(query) != "" {
			t.Errorf("invalid scalar accepted: %q", query)
		}
	}
}
