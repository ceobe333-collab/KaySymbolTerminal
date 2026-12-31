package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestAntialiasColors(t *testing.T) {
	var buf [2]uint32
	resolveArtwork(buf[:], []uint32{0xFFFF0000, 0x0000ff00, 0xffffffff, 0xffffff, 0x000000ff, 0, 0xffffff, 0xffffff}, 2, 1)
	if buf != [2]uint32{0x404040, 0xffffff} {
		t.Fatalf("bad coverage %x", buf)
	}
	for _, a := range []uint32{0xff0000, 0xff00ff, 0x112233, 0x12345678, 0, 0xffffff} {
		for _, b := range []uint32{0xff0000, 0x00ff00, 0x123456, 0, 0xffffff} {
			for fraction := uint32(0); fraction <= 256; fraction++ {
				got := blendRGB(a, b, fraction)
				for i := range 3 {
					want := (((a>>(8*i))&255)*(256-fraction) + ((b>>(8*i))&255)*fraction + 128) >> 8
					if ((got >> (8 * i)) & 255) != want {
						t.Fatalf("bad channel blend %x %x at %d", a, b, fraction)
					}
				}
			}
		}
	}
}
func TestTiltFilterAndRest(t *testing.T) {
	const w, h = 904, 552
	from, to := make([]uint32, w*h), make([]uint32, w*h)
	for i := range from {
		if i%2 == 1 {
			from[i] = 0xffffff
		}
	}
	projectArtwork(to, from, w, h, panelTilt{-.000020, .000033}, 1)
	mixed := 0
	for _, p := range to {
		if p != 0 && p != 0xffffff {
			mixed++
		}
	}
	if mixed < w*h*8/10 {
		t.Fatal("not enough fractional edge samples", mixed)
	}
	projectArtwork(to, from, w, h, panelTilt{}, 1)
	if !slices.Equal(from, to) {
		t.Fatal("rest did not restore original artwork")
	}
}
func TestSmoothTravelAndTrackingScope(t *testing.T) {
	m := pickerMotion{mechanical: true}
	for i := range 120 {
		if m.step(float64(i)/120) >= m.step(float64(i+1)/120) {
			t.Fatal("stalled travel")
		}
	}
	for _, enabled := range []bool{false, true} {
		if trackingEnabled(enabled, true, false) || trackingEnabled(enabled, true, true) || trackingEnabled(enabled, false, true) || trackingEnabled(enabled, false, false) != enabled {
			t.Fatal("wrong tracking scope")
		}
	}
}
func TestSectionTargets(t *testing.T) {
	for page, count := range []int{9, 4 + hotkeyMaxVisibleRows + 1, 18, 1} {
		keys := settingsTargets(page)
		if len(keys) != count {
			t.Fatal("controls", page)
		}
		for i, key := range keys {
			if !isSettingsTarget(page, key.x, key.y) {
				t.Fatal("inactive key")
			}
			for _, other := range keys[:i] {
				if key.x < other.x+other.w && other.x < key.x+key.w && key.y < other.y+other.h && other.y < key.y+key.h {
					t.Fatal("overlap", page, key, other)
				}
			}
		}
	}
	if isSettingsTarget(keysPage, exitKey.x, exitKey.y) || isSettingsTarget(displayPage, exitKey.x, exitKey.y) || isSettingsTarget(aboutPage, followKey.x, followKey.y) {
		t.Fatal("hidden controls active")
	}
}
func BenchmarkCachedTilt(b *testing.B) {
	for _, s := range []float64{1, 1.25, 1.5, 2} {
		b.Run(fmt.Sprintf("%g", s), func(b *testing.B) {
			w, h := int(panelWidth*s), int(panelHeight*s)
			from, to := make([]uint32, w*h), make([]uint32, w*h)
			for i := range from {
				from[i] = uint32(i*10213) & 0xffffff
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				projectArtwork(to, from, w, h, panelTilt{-.000020, .000033}, s)
			}
		})
	}
}
