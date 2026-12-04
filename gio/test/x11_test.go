//go:build linux

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gioapp "gioui.org/app"
	"gioui.org/io/key"

	"sys/palette"
)

// f11 asks the window manager to turn full screen, the same each time.
func TestFullscreen(t *testing.T) {
	asked := filepath.Join(t.TempDir(), "asked")
	// wmctrl writes down what it is asked, and nothing turns
	stand(t, map[string]string{"wmctrl": `echo "$@" >>` + asked})
	pr, pw := io.Pipe() // a program that draws nothing
	defer pw.Close()
	v, err := newWindow(piped(pr, io.Discard), false)
	if err != nil {
		t.Fatal(err)
	}
	v.view = gioapp.X11ViewEvent{Window: 0x2a00003}
	r, until, _ := drive(v, image.Pt(760, 560))
	said := func() string { b, _ := os.ReadFile(asked); return string(b) }
	f11 := send(r, press(key.NameF11, 0))
	const once = "-i -r 0x2a00003 -b toggle,fullscreen\n"
	walk(t, until, []step{
		{"the window drawn", nil, said, ""},
		{"f11", f11, said, once},
		{"f11", f11, said, once + once},
	})
}

// The pointer follows the eye, as tmux's does (sh/warp): into the pane a
// key gave it to, a cell and a half in, and not into the one it is in.
func TestWarp(t *testing.T) {
	asked := filepath.Join(t.TempDir(), "asked")
	// xdotool writes down what it is asked, and the pointer stays
	stand(t, map[string]string{"xdotool": `echo "$@" >>` + asked})
	s, v := framed(t, folder(t))
	v.view = gioapp.X11ViewEvent{Window: 0x2a00003}
	r, until, _ := drive(v, image.Pt(1500, 800))
	fm, ed := s.panes["fm"], s.panes["view"]
	row := func() string { return cursor(&fm.app) }
	said := func() string {
		b, _ := os.ReadFile(asked)
		return strings.TrimSpace(string(b))
	}
	into := func(p *pane) string {
		c := corner(v, p)
		return fmt.Sprintf("mousemove --window 0x2a00003 %d %d",
			c.X+v.text.cell*3/2, c.Y+cellH*3/2)
	}
	walk(t, until, []step{{"fm drawn", nil, row, "page"}})
	// where a warp into each pane goes, once the frame is drawn
	toFm, toView, toShell := into(fm), into(ed), into(s.panes["shell"])
	next := types(r, "`o")
	onFm := send(r, move(at(corner(v, fm), v.text.cell, 8, 8)))
	onView := send(r, move(at(corner(v, ed), v.text.cell, 8, 8)))
	walk(t, until, []step{
		{"the pointer on fm", onFm, said, ""},
		{"` o", next, said, toView},
		{"the pointer on the view", onView, said, toView},
		{"` o", next, said, toView + "\n" + toShell},
		{"` o", next, said, toView + "\n" + toShell + "\n" + toFm},
		{"` o", next, said, toView + "\n" + toShell + "\n" + toFm},
	})
}

// The icon, at each size the window gives it, is the picture grown square.
func TestIcon(t *testing.T) {
	type picture struct {
		w, h int
		px   []uint32 // 0xAARRGGBB, a row at a time
	}
	var pictures []picture
	for c := netwmicon(); len(c) > 0; { // a width, a height, the pixels
		w, h := int(c[0]), int(c[1])
		pictures = append(pictures, picture{w, h, c[2 : 2+w*h]})
		c = c[2+w*h:]
	}
	var b bytes.Buffer
	if err := writeicon(&b); err != nil {
		t.Fatal(err)
	}
	m, err := png.Decode(&b)
	if err != nil {
		t.Fatal(err)
	}
	entry := picture{w: m.Bounds().Dx(), h: m.Bounds().Dy()}
	for i := range entry.w * entry.h {
		c := m.At(i%entry.w, i/entry.w)
		px := color.NRGBAModel.Convert(c).(color.NRGBA)
		entry.px = append(entry.px, argb(px))
	}
	pictures = append(pictures, entry)
	ink := map[uint32]rune{}
	for r, c := range inks {
		ink[argb(hex(c))] = r
	}
	// art is a picture, a rune a square, ? where no rune's ink fills one
	art := func(p picture) string {
		g := max(1, p.w/len(icon))
		var rows []string
		for y := 0; y < p.h; y += g {
			var row []rune
			for x := 0; x < p.w; x += g {
				c := p.px[y*p.w+x]
				r, ok := ink[c]
				for i := range g * g {
					ok = ok && p.px[(y+i/g)*p.w+x+i%g] == c
				}
				if !ok {
					r = '?'
				}
				row = append(row, r)
			}
			rows = append(rows, string(row))
		}
		return strings.Join(rows, "\n")
	}
	// said is a picture's size, the colours of its corner and of the
	// cursor's edge, at the left of its row, and its art
	said := func(w, h int, corner, edge uint32, art string) string {
		return fmt.Sprintf("%dx%d %#x %#x\n%s", w, h, corner, edge,
			art)
	}
	ground, accent := argb(hex(palette.Back)), argb(hex(palette.Accent))
	sides, drawing := []int{16, 32, 64, 128}, strings.Join(icon, "\n")
	if len(pictures) != len(sides) {
		t.Fatalf("%d pictures, want %d", len(pictures), len(sides))
	}
	for i, side := range sides {
		p := pictures[i]
		got := said(p.w, p.h, p.px[0], p.px[7*p.h/16*p.w], art(p))
		want := said(side, side, ground, accent, drawing)
		if got != want {
			t.Errorf("%d a side:\n%s\nwant\n%s", side, got, want)
		}
	}
}
