package main

import (
	"image"
	"image/color"
	"os/exec"
	"slices"
	"testing"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/view"
	"sys/lib/vt"
)

// A rune the face lacks is drawn by a font that holds it, and by the
// face, as its box, when none does.
func TestFont(t *testing.T) {
	v, err := newWindow(&studio{}, false)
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
	v, err := newWindow(&studio{}, false)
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
