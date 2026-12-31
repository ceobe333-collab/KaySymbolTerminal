package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestTwelveDirections(t *testing.T) {
	forms := [4]string{"軟件與鼠標在這裏，爲你說話。", "軟件與滑鼠在這裏，為你説話。", "軟體與滑鼠在這裡，為你說話。", "软件与鼠标在这里，为你说话。"}
	for i, in := range forms {
		for j, want := range forms {
			got, err := convert(in, direction{variant(i), variant(j)})
			if err != nil || got.text != want {
				t.Errorf("%d→%d: %s vs %s (%v)", i, j, got.text, want, err)
			}
		}
	}
}
func TestContext(t *testing.T) {
	for in, want := range map[string]string{
		"头发发展，皇后以后，干杯、干活。":         "頭髮發展，皇后以後，乾杯、幹活。",
		"🍯 😁 e\u0301\nA/B\t🎵  33!": "🍯 😁 e\u0301\nA/B\t🎵  33!", "": "",
	} {
		got, e := convert(in, direction{mainland, common})
		if e != nil || got.text != want {
			t.Errorf("%q => %q (%v)", in, got.text, e)
		}
	}
}
func TestChangedRuns(t *testing.T) {
	c, e := convert("🍯软件ABC内存\n这里", direction{mainland, taiwan})
	if e != nil || c.text != "🍯軟體ABC記憶體\n這裡" || !reflect.DeepEqual(c.marks, []changeSpan{{1, 3}, {6, 9}, {10, 12}}) {
		t.Fatalf("%+v %v", c, e)
	}
	c, _ = convert("简体，里！\n🥰\\{\\rtf1}", direction{mainland, common})
	s := string(c.rtf(true, false, "Microsoft YaHei UI"))
	if strings.Count(s, "\\highlight2") != 2 || !strings.Contains(s, "\\u-10178?\\u-8848?") || !strings.Contains(s, "\\\\\\{\\\\rtf1\\}") {
		t.Error(s)
	}
	if strings.Contains(string(c.rtf(false, true, "Microsoft YaHei UI")), "\\highlight") {
		t.Error("formatting leaked")
	}
	if windowsLines(normalizeLines("a\r\nb\nc\rd")) != "a\r\nb\r\nc\r\nd" {
		t.Fatal("lines")
	}
}
func TestSelectors(t *testing.T) {
	d := direction{mainland, common}
	if d.selectSide(mainland, false) != d.reverse() || d.selectSide(common, true) != d.reverse() {
		t.Fatal("same-side selection")
	}
	if d.selectSide(taiwan, false).selectSide(hongKong, true) != (direction{hongKong, taiwan}) {
		t.Fatal("pair")
	}
}
func TestLongMixedText(t *testing.T) {
	c, e := convert(strings.Repeat("X🍯内存ABC，软件\n", 5000), direction{mainland, taiwan})
	if e != nil || c.text != strings.Repeat("X🍯記憶體ABC，軟體\n", 5000) || c.changed != 25000 {
		t.Fatal(e, c.changed)
	}
}

func TestPreserveNamesLatinCodeAndLineBreaks(t *testing.T) {
	input := "Kay 33  |  粘贴 A+B\n  https://example.com/abc?q=123\n陈列：🍯👨‍👩‍👦\t\n\n"
	for i := range scripts {
		result, e := convert(input, direction{mainland, variant(i)})
		if e != nil || !strings.HasPrefix(result.text, "Kay 33  |  ") || !strings.Contains(result.text, " A+B\n  https://example.com/abc?q=123\n") || !strings.HasSuffix(result.text, "🍯👨‍👩‍👦\t\n\n") {
			t.Fatal(i, e, result.text)
		}
	}
}
func TestRegionAndProtection(t *testing.T) {
	for _, test := range []struct {
		in, out  string
		from, to variant
	}{
		{"滑鼠、軟體、印表機、記憶體", "鼠标、软件、打印机、内存", taiwan, mainland},
		{"軟件與鼠標在這裏", "軟體與滑鼠在這裡", common, taiwan},
		{"的士、手提電腦、單車", "出租车、笔记本电脑、自行车", hongKong, mainland},
		{"出租车、笔记本电脑、自行车", "的士、手提電腦、單車", mainland, hongKong},
		{"開啟軟體，使用滑鼠。", "打開軟件，使用滑鼠。", taiwan, hongKong},
		{"皇后与头发", "皇后與頭髮", mainland, common},
	} {
		got, err := convert(test.in, direction{test.from, test.to})
		if err != nil || got.text != test.out {
			t.Errorf("%s => %s, expected %s (%v)", test.in, got.text, test.out, err)
		}
	}
}
func TestChangedPartsOfWords(t *testing.T) {
	for _, p := range []struct {
		value string
		dest  variant
		mark  []changeSpan
	}{
		{"皇后", common, nil}, {"皇后以后", common, []changeSpan{{3, 4}}},
		{"头发和发展", common, []changeSpan{{0, 2}, {3, 4}}},
		{"X🍯内存\nABC", taiwan, []changeSpan{{2, 5}}},
	} {
		v, _ := convert(p.value, direction{mainland, p.dest})
		if !reflect.DeepEqual(v.marks, p.mark) {
			t.Errorf("%s => %s (%+v)", p.value, v.text, v.marks)
		}
	}
}

func TestTermsCanBeDisabled(t *testing.T) {
	for _, tc := range []struct {
		in, out  string
		from, to variant
	}{
		{"滑鼠與軟體在這裡", "滑鼠与软体在这里", taiwan, mainland},
		{"这里的软件", "這裡的軟件", mainland, taiwan},
		{"鼠标和出租车", "鼠標和出租車", mainland, hongKong},
		{"的士與滑鼠", "的士与滑鼠", hongKong, mainland},
	} {
		c, e := convertTerms(tc.in, direction{tc.from, tc.to}, false)
		if e != nil || c.text != tc.out {
			t.Errorf("%s => %s, expected %s", tc.in, c.text, tc.out)
		}
	}
}
func TestIntermediateTermsAreNotChanges(t *testing.T) {
	c, e := convert("記憶體與軟體", direction{taiwan, hongKong})
	if e != nil || c.text != "記憶體與軟件" || !reflect.DeepEqual(c.marks, []changeSpan{{5, 6}}) {
		t.Error(c, e)
	}
}
