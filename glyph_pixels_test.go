package main

import (
	"encoding/binary"
	"testing"
)

func TestEveryGlyphDecodes(t *testing.T) {
	cat, err := loadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(glyphData) < 12 || int(binary.LittleEndian.Uint32([]byte(glyphData[8:12]))) != len(cat.items) {
		t.Fatal("mismatched glyph index")
	}
	var dec glyphDecoder
	for _, item := range cat.items {
		p := dec.load(item.atlas)
		ok := false
		for i := 3; i < len(p); i += 4 {
			if p[i] > 128 {
				ok = true
				break
			}
		}
		if !ok {
			t.Fatalf("missing glyph %s at %d", item.Glyph, item.atlas)
		}
	}
	if dec.load(-1) != nil || dec.load(len(cat.items)) != nil {
		t.Fatal("index overflow")
	}
	if !paleSymbol(dec.load(cat.items[cat.byGlyph["±"]].atlas)) || paleSymbol(dec.load(cat.items[cat.byGlyph["📚"]].atlas)) {
		t.Fatal("unexpected symbol luminance")
	}
}

func TestRenderedGlyphEdges(t *testing.T) {
	var dec glyphDecoder
	src := dec.load(0)
	for _, size := range []int{31, 35, 62, 70, 98, 132, 196, 245, 294, 392} {
		b := make([]byte, size*size*4)
		sizeGlyph(b, src, size)
		opaque, soft := 0, 0
		for i := 0; i < len(b); i += 4 {
			a := b[i+3]
			if max(b[i], b[i+1], b[i+2]) > a {
				t.Fatal("premultiplication broken", size)
			}
			if a == 255 {
				opaque++
			} else if a != 0 {
				soft++
			}
		}
		if opaque < size*size/4 || soft < size/2 {
			t.Fatal("lost covered pixels or smoothing", size, opaque, soft)
		}
	}
}
