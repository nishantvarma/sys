package main

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"sys/lib/palette"
)

// What freetype draws reaches the screen pixel for pixel.
func TestSharp(t *testing.T) {
	v, err := newWindow(&studio{}, false)
	if err != nil {
		t.Fatal(err)
	}
	words := []string{"page/", "arch.txt", "messages", "programs",
		"ed types"} // fm's rows of the folder, and arch.txt's words
	size := image.Pt(120, len(words)*cellH)
	gpu, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.Release()
	var ops op.Ops
	gtx := layout.Context{Ops: &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(size)}
	fill(gtx, image.Rectangle{Max: size}, hex(palette.Back))
	for i, w := range words {
		v.line(gtx, (&strip{}).add(w, palette.Fore, "", false),
			image.Pt(0, i*cellH))
	}
	if err := gpu.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	got := image.NewRGBA(image.Rectangle{Max: size})
	if err := gpu.Screenshot(got); err != nil {
		t.Fatal(err)
	}
	off := func(a, b uint8) int { // one channel's distance from another
		return max(int(a)-int(b), int(b)-int(a))
	}
	ground := color.RGBA(hex(palette.Back))
	for i, w := range words {
		want := v.text.image(w, hex(palette.Fore), hex(palette.Back),
			false, cellH)
		worst, inked, fringed, top := 0, 0, 0, i*cellH
		for y := range cellH {
			for x := range want.Rect.Dx() {
				a, b := want.RGBAAt(x, y), got.RGBAAt(x, top+y)
				worst = max(worst, off(a.R, b.R),
					off(a.G, b.G), off(a.B, b.B))
				if b != ground {
					inked++
				}
				if b != ground && off(b.R, b.B) > 40 {
					fringed++
				}
			}
		}
		t.Logf("%s: a channel %d/255 off at worst; %d of %d inked "+
			"pixels fringed", w, worst, fringed, inked)
		if worst > 2 {
			t.Errorf("%s: a channel %d/255 off, want 2 at most", w,
				worst)
		}
	}
}
