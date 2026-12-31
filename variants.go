package main

import (
	"bufio"
	"compress/gzip"
	"fmt"
	"strings"
	"sync"
	"unicode/utf16"
)

type variant uint8

const (
	common variant = iota
	hongKong
	taiwan
	mainland
)

func (v variant) valid() bool { return v <= mainland }

var scripts = [...]struct{ zh, en, code, short string }{
	{"通用繁体", "Traditional", "TC", "繁"},
	{"香港繁体", "Hong Kong", "HK", "港"},
	{"台湾繁体", "Taiwan", "TW", "台"},
	{"大陆简体", "Mainland", "CN", "简"},
}

type direction struct{ From, To variant }

func (d direction) reverse() direction { return direction{d.To, d.From} }

// The selectors change the interpretation of the original, never the text.
// Only the explicit exchange button promotes the result into the source editor.
func (d direction) selectSide(v variant, source bool) direction {
	if !v.valid() {
		return d
	}
	if source {
		if d.To == v {
			return d.reverse()
		}
		d.From = v
	} else {
		if d.From == v {
			return d.reverse()
		}
		d.To = v
	}
	return d
}

type lexeme struct {
	next map[rune]*lexeme
	out  []rune
}

func (n *lexeme) add(key, value string) {
	for _, r := range key {
		if n.next == nil {
			n.next = make(map[rune]*lexeme)
		}
		if n.next[r] == nil {
			n.next[r] = &lexeme{}
		}
		n = n.next[r]
	}
	n.out = []rune(value)
}

type dictionary struct{ st, ts, hk, tw, twTerms, fromHK, fromTW, hkTerms, hkGlyphs, twGlyphs lexeme }

var dictionaries = sync.OnceValues(func() (*dictionary, error) {
	f, err := assets.Open("assets/variants.tsv.gz")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	d := new(dictionary)
	tables := map[string]*lexeme{"st": &d.st, "ts": &d.ts, "hk": &d.hk, "tw": &d.tw, "twTerms": &d.twTerms, "fromHK": &d.fromHK, "fromTW": &d.fromTW, "twGlyphs": &d.twGlyphs}
	s := bufio.NewScanner(z)
	for s.Scan() {
		parts := strings.Split(s.Text(), "\t")
		if len(parts) != 3 || tables[parts[0]] == nil || parts[1] == "" || parts[2] == "" {
			return nil, fmt.Errorf("invalid dictionary entry")
		}
		tables[parts[0]].add(parts[1], parts[2])
		if parts[0] == "fromHK" {
			d.hkGlyphs.add(parts[1], parts[2])
		}
	}
	if err = s.Err(); err != nil {
		return nil, err
	}
	// Regional terms supplement the OpenCC Hong Kong glyph table. Avoid
	// single-character vocabulary substitutions that change unrelated words.
	for _, p := range [][2]string{
		{"鼠標", "滑鼠"}, {"出租車", "的士"}, {"公共汽車", "巴士"},
		{"公交車", "巴士"}, {"自行車", "單車"}, {"電梯", "升降機"}, {"空調機", "冷氣機"},
		{"筆記本電腦", "手提電腦"}, {"移動電話", "流動電話"},
		{"視頻", "影片"}, {"搜索引擎", "搜尋器"}, {"文件夾", "資料夾"},
		{"硬盤", "硬碟"}, {"內存", "記憶體"}, {"服務器", "伺服器"}, {"數據庫", "資料庫"},
		{"因特網", "互聯網"}, {"回收站", "資源回收筒"},
	} {
		d.hkTerms.add(p[0], p[1])
		d.fromHK.add(p[1], p[0])
	}
	return d, nil
})

// Retain origins through all conversion stages, including length changes.
// This avoids doing a quadratic diff or treating a whole paragraph as changed.
type tracedRune struct {
	r            rune
	first, limit int32
}

func (n *lexeme) apply(in []tracedRune) []tracedRune {
	out := make([]tracedRune, 0, len(in))
	for len(in) > 0 {
		var preferred []rune
		consumed := 0
		node := n
		for i, t := range in {
			node = node.next[t.r]
			if node == nil {
				break
			}
			if len(node.out) != 0 {
				preferred, consumed = node.out, i+1
			}
		}
		if consumed == 0 {
			out = append(out, in[0])
			in = in[1:]
			continue
		}
		part := in[:consumed]
		in = in[consumed:]
		if len(preferred) != len(part) {
			for len(part) > 0 && len(preferred) > 0 && part[0].r == preferred[0] {
				out = append(out, part[0])
				part = part[1:]
				preferred = preferred[1:]
			}
			end := 0
			for end < min(len(part), len(preferred)) && part[len(part)-1-end].r == preferred[len(preferred)-1-end] {
				end++
			}
			var first, limit int32 = -1, -1
			if len(part) > end {
				first = part[0].first
				limit = part[len(part)-end-1].limit
			}
			for _, r := range preferred[:len(preferred)-end] {
				out = append(out, tracedRune{r, first, limit})
			}
			out = append(out, part[len(part)-end:]...)
		} else {
			for i, r := range preferred {
				out = append(out, tracedRune{r, part[i].first, part[i].limit})
			}
		}
	}
	return out
}

type changeSpan struct{ start, end int } // Unicode code points, half-open
type converted struct {
	text                             string
	marks                            []changeSpan
	inputCount, outputCount, changed int
}

func convert(value string, dir direction) (converted, error) { return convertTerms(value, dir, true) }
func convertTerms(value string, dir direction, regional bool) (converted, error) {
	if !dir.From.valid() || !dir.To.valid() {
		return converted{}, fmt.Errorf("invalid conversion")
	}
	dict, err := dictionaries()
	if err != nil {
		return converted{}, err
	}
	original := []rune(value)
	units := make([]tracedRune, len(original))
	for i, r := range original {
		units[i] = tracedRune{r, int32(i), int32(i + 1)}
	}
	var result converted
	result.inputCount = len(units)
	if dir.From != dir.To {
		switch dir.From {
		case mainland:
			units = dict.st.apply(units)
		case hongKong:
			if regional {
				units = dict.fromHK.apply(units)
			} else {
				units = dict.hkGlyphs.apply(units)
			}
		case taiwan:
			if regional {
				units = dict.fromTW.apply(units)
			} else {
				units = dict.twGlyphs.apply(units)
			}
		}
		switch dir.To {
		case mainland:
			units = dict.ts.apply(units)
		case hongKong:
			if regional {
				units = dict.hkTerms.apply(units)
			}
			units = dict.hk.apply(units)
		case taiwan:
			if regional {
				units = dict.twTerms.apply(units)
			}
			units = dict.tw.apply(units)
		}
	}
	var b strings.Builder
	b.Grow(len(value))
	// Phrases can shrink then expand on a cross-region route. Compare
	// against original positions so an unchanged phrase is never highlighted
	// merely because its intermediate spelling differed.
	first, last := 0, 0
	for i, u := range units {
		if i >= last {
			first, last = i, i+1
			for last < len(units) && u.first == units[last].first && u.limit == units[last].limit {
				last++
			}
		}
		b.WriteRune(u.r)
		same := u.first >= 0 && last-first == int(u.limit-u.first) && u.r == original[int(u.first)+i-first]
		if !same {
			result.changed++
			if last := len(result.marks) - 1; last >= 0 && result.marks[last].end == i {
				result.marks[last].end++
			} else {
				result.marks = append(result.marks, changeSpan{i, i + 1})
			}
		}
	}
	result.outputCount = len(units)
	result.text = b.String()
	return result, nil
}

func normalizeLines(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
}
func windowsLines(text string) string { return strings.ReplaceAll(text, "\n", "\r\n") }

// Each user character is encoded as literal Unicode. RTF control sequences,
// pasted braces and backslashes are data, never document instructions.
func (c converted) rtf(highlight, light bool, family string) []byte {
	var b strings.Builder
	b.Grow(256 + len(c.text)*3)
	b.WriteString("{\\rtf1\\ansi\\ansicpg1252\\uc1\\deff0{\\fonttbl{\\f0\\fnil ")
	b.WriteString(family)
	b.WriteString(";}}{\\colortbl;")
	if light {
		b.WriteString("\\red32\\green36\\blue38;\\red255\\green208\\blue167;\\red103\\green34\\blue5;")
	} else {
		b.WriteString("\\red240\\green243\\blue238;\\red255\\green222\\blue99;\\red29\\green33\\blue37;")
	}
	b.WriteString("}\\viewkind4\\pard\\plain\\f0\\fs26\\cf1 ")
	i, span := 0, 0
	marked := false
	for _, r := range c.text {
		if highlight {
			if marked && i == c.marks[span].end {
				b.WriteString("\\highlight0\\cf1 ")
				marked = false
				span++
			}
			if span < len(c.marks) && i == c.marks[span].start {
				b.WriteString("\\highlight2\\cf3 ")
				marked = true
			}
		}
		switch r {
		case '\n':
			b.WriteString("\\par\n")
		case '\t':
			b.WriteString("\\tab ")
		case '\\', '{', '}':
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			if r >= 32 && r < 127 {
				b.WriteRune(r)
			} else if r <= 0xffff {
				fmt.Fprintf(&b, "\\u%d?", int16(r))
			} else {
				h, l := utf16.EncodeRune(r)
				fmt.Fprintf(&b, "\\u%d?\\u%d?", int16(h), int16(l))
			}
		}
		i++
	}
	b.WriteByte('}')
	return []byte(b.String())
}
