package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Test-only renderer for layout reviews. Uses the same drawing list as Win32.
// Font metrics are approximate. Never used for timing or runtime rendering.
func renderDeskProof(m deskVM) string {
	var out strings.Builder
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" font-family="'Microsoft YaHei UI','Noto Sans CJK SC','Noto Sans CJK JP',sans-serif"><rect fill="#0e1115" width="100%%" height="100%%"/>`, m.w, m.h)
	for _, layer := range deskUI(m) {
		fmt.Fprintf(&out, `<g transform="translate(%d,%d)">`, layer.bounds.x, layer.bounds.y)
		for _, op := range layer.paint {
			c := op.c
			col := fmt.Sprintf("#%02x%02x%02x", c&255, (c>>8)&255, (c>>16)&255)
			x, y, w, h := op.b.x, op.b.y, op.b.w, op.b.h
			switch op.kind {
			case 'o':
				buf := glassPreview()
				fmt.Fprintf(&out, `<image xmlns:xlink="http://www.w3.org/1999/xlink" x="%d" y="%d" width="%d" height="%d" xlink:href="data:image/png;base64,%s"/>`, x, y, w, h, buf)
			case 't':
				size := op.font
				if size > 23 {
					size = int(float64(size) * .94)
				}
				fmt.Fprintf(&out, `<text x="%d" y="%.1f" font-size="%d" font-weight="%d" fill="%s" text-anchor="%s" xml:space="preserve">%s</text>`, x+w*op.side/2, float64(y+h/2)+float64(size)*.33, size, op.weight, col, []string{"start", "middle", "end"}[op.side], html.EscapeString(op.txt))
			case 'l':
				fmt.Fprintf(&out, `<path d="M%d %d L%d %d" fill="none" stroke="%s" stroke-width="%.2f" stroke-linecap="round"/>`, x, y, w, h, col, op.amount)
			case 'r':
				fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, x, y, w, h, col)
			case 'c':
				fmt.Fprintf(&out, `<circle cx="%d" cy="%d" r="%d" fill="%s"/>`, x, y, w, col)
			case 'a':
				fmt.Fprintf(&out, `<circle cx="%d" cy="%d" r="%d" transform="rotate(-90 %d %d)" fill="none" stroke="%s" stroke-width="%d" stroke-dasharray="%.3f %.3f"/>`, x, y, w, x, y, col, h, op.amount*math.Pi*2*float64(w), math.Pi*2*float64(w))
			}
		}
		out.WriteString("</g>")
	}
	out.WriteString("</svg>")
	return out.String()
}
func TestLayoutProofs(t *testing.T) {
	now, d, m, p := sampleDesk()
	d.timerAction(&m, "timer", now.Add(-385*time.Second), true)
	m.advanceTimer(now)
	v := d.snapshot(&m, p, now)
	v.track = "本地试听文件"
	v.artist = "LOCAL AUDIO"
	v.hasTrack = true
	v.pos = 90000
	v.lenMS = 238000
	v.playing = true
	for _, test := range []struct {
		name       string
		w, h, tab  int
		bar, small bool
	}{
		{"wide", 1640, 880, 0, false, false}, {"medium", 1280, 712, 1, false, false}, {"music", 1280, 712, 2, false, false}, {"narrow", 960, 582, 0, false, false}, {"focus", 960, 582, 1, false, false}, {"audio", 960, 582, 2, false, false}, {"bar", 370, 298, 0, true, false}, {"compact", 342, 190, 0, true, true}, {"empty", 1640, 880, 0, false, false},
	} {
		if test.name == "empty" {
			v = deskVM{now: now, timerText: "25:00", task: "自由专注", preset: 1500, shortcut: defaultShortcut.String()}
		}
		v.w, v.h, v.tab, v.bar, v.small = test.w, test.h, test.tab, test.bar, test.small
		svg := renderDeskProof(v)
		if !strings.Contains(svg, "END-01") || strings.Contains(svg, "莱茵") {
			t.Fatal(test.name)
		}
		if root := os.Getenv("KAY_LAYOUT_DIR"); root != "" {
			if err := os.WriteFile(filepath.Join(root, test.name+".svg"), []byte(svg), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

var glassPreview = sync.OnceValue(func() string {
	im := image.NewRGBA(image.Rect(0, 0, 768, 768))
	makeGlass(im.Pix, 768, 1.112)
	for i := 0; i < len(im.Pix); i += 4 {
		im.Pix[i], im.Pix[i+2] = im.Pix[i+2], im.Pix[i]
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		panic(err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
})
