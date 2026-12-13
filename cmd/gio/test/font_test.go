package main

import (
	"image"
	"image/color"
	"os/exec"
	"slices"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/view"
	"sys/lib/vt"
)

// pixels is what draw puts on a screen of size.
func pixels(t *testing.T, size image.Point,
	draw func(layout.Context)) *image.RGBA {
	gpu, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Fatal(err)
	}
	defer gpu.Release()
	var ops op.Ops
	draw(layout.Context{Ops: &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(size)})
	if err := gpu.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	got := image.NewRGBA(image.Rectangle{Max: size})
	if err := gpu.Screenshot(got); err != nil {
		t.Fatal(err)
	}
	return got
}

// A rune the face lacks is drawn by a font that holds it, and by the
// face, as its box, when none does.
func TestFont(t *testing.T) {
	v, err := newWindow(&fr{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		// in arch.txt's words, or as a shell might print there
		r    rune
		want string
	}{
		{'→', "the face"},
		{'😀', "another font"}, // DejaVu Sans holds it, not its Mono
		{'͸', "the face"},     // unassigned in Unicode
	} {
		for bold, face := range v.text.faces {
			got := "another font"
			if v.text.font(c.r, bold) == face {
				got = "the face"
			}
			if got != c.want {
				t.Errorf("%c, bold %d: %s, want %s", c.r, bold,
					got, c.want)
			}
		}
	}
}

// 😀 then →, as each source of a line gives them: 😀, which another font
// holds, is drawn in its own colours across its two columns, and → in the
// text's. Drawn in red and in green, cell by cell, 😀's cells are the same
// and →'s are not.
func TestEmoji(t *testing.T) {
	noto, _ := exec.Command("fc-list", "Noto Color Emoji").Output()
	if len(noto) == 0 {
		t.Skip("no Noto Color Emoji")
	}
	v, err := newWindow(&fr{})
	if err != nil {
		t.Fatal(err)
	}
	shell := func(printed string) *strip {
		term := vt.New(5, 1, nil)
		term.Write([]byte(printed))
		return row(term.Line(0), false, 0, 0)
	}
	ed := func(off int) *strip { // scrolled off columns right
		p := &pane{cols: gutter + 3, off: off}
		p.rows = []*outline.Node{{Text: "😀→"}}
		return p.line(0)
	}
	back := color.RGBA(hex(palette.Back))
	looks := func(k *strip) []string { // each cell's
		run := textOf([]*strip{k})
		drawn := func(fg string) *image.RGBA {
			return v.text.image(run, hex(fg), hex(palette.Back),
				false, cellH)
		}
		red, green := drawn("#ff0000"), drawn("#00ff00")
		got := slices.Repeat([]string{"ground"}, len([]rune(run)))
		for y := range cellH {
			for x := range red.Rect.Dx() {
				i := x / v.text.cell
				a, b := red.RGBAAt(x, y), green.RGBAAt(x, y)
				switch {
				case a != b:
					got[i] = "text's"
				case a != back && got[i] == "ground":
					got[i] = "own"
				}
			}
		}
		return got
	}
	for _, c := range []struct {
		name string
		k    *strip
		want []string
	}{
		{"a shell prints them", shell("😀→"),
			[]string{"own", "own", "text's"}},
		{"a shell deletes a 😀 between them",
			shell("😀😀→\x1b[1;3H\x1b[P"),
			[]string{"own", "own", "ground", "text's"}},
		{"fm lists them", stripOf([]view.Run{{Text: "😀→"}}),
			[]string{"own", "own", "text's"}},
		{"ed shows them", ed(0),
			[]string{"ground", "own", "own", "text's"}},
		{"ed shows them, 😀 half off the left", ed(1),
			[]string{"ground", "ground", "text's"}},
	} {
		if got := looks(c.k); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// What freetype draws reaches the screen pixel for pixel.
func TestSharp(t *testing.T) {
	v, err := newWindow(&fr{})
	if err != nil {
		t.Fatal(err)
	}
	words := []string{"page/", "arch.txt", "messages", "programs",
		"ed types"} // fm's rows of the folder, and arch.txt's words
	size := image.Pt(120, len(words)*cellH)
	got := pixels(t, size, func(gtx layout.Context) {
		fill(gtx, image.Rectangle{Max: size}, hex(palette.Back))
		for i, w := range words {
			v.line(gtx, (&strip{}).add(w, palette.Fore, "", false),
				image.Pt(0, i*cellH))
		}
	})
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
