package main

import (
	"image"
	"image/png"
	"os"
	"testing"
)

func TestCompanionSpriteHasTightSilhouette(t *testing.T) {
	file, err := os.Open("assets/kay.png")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	sprite, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	var silhouette image.Rectangle
	for y := 0; y < sprite.Bounds().Dy(); y++ {
		for x := 0; x < sprite.Bounds().Dx(); x++ {
			_, _, _, alpha := sprite.At(x, y).RGBA()
			if alpha >= 0x0C0C {
				silhouette = silhouette.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if silhouette.Dx()*100 < sprite.Bounds().Dx()*96 {
		t.Fatalf("the character fills only %d of %d source pixels horizontally",
			silhouette.Dx(), sprite.Bounds().Dx())
	}
}
