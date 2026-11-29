//go:build linux

package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	gioapp "gioui.org/app"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"sys/tty"
)

// TestFullscreen: f11 asks the window manager to turn the window's full
// screen, the window named by its id, and the second f11 asks the same,
// for the window keeps nothing of it. A wmctrl on $PATH that writes down
// what it is asked stands in for the real one; what it gets wrong is that
// nothing turns, so whether the window comes back at its size is the
// window manager's to show
func TestFullscreen(t *testing.T) {
	bin := t.TempDir()
	asked := filepath.Join(bin, "asked")
	wmctrl := []byte("#!/bin/sh\necho \"$@\" >>" + asked + "\n")
	if err := os.WriteFile(bin+"/wmctrl", wmctrl, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	r, w := io.Pipe()
	defer w.Close()
	v, err := newWindow(piped(r, io.Discard), false)
	if err != nil {
		t.Fatal(err)
	}
	v.view = gioapp.X11ViewEvent{Window: 0x2a00003}
	var router input.Router
	var ops op.Ops
	frame := func() {
		ops.Reset()
		v.draw(layout.Context{Ops: &ops, Source: router.Source(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(760, 560))})
		router.Frame(&ops)
	}
	// f11 presses it and waits, five seconds at most, for wmctrl to have
	// been asked n times: what it was asked, a line an ask
	f11 := func(n int) string {
		router.Queue(key.Event{Name: key.NameF11, State: key.Press})
		frame()
		for end := time.Now().Add(5 * time.Second); ; {
			b, _ := os.ReadFile(asked)
			if strings.Count(string(b), "\n") >= n ||
				time.Now().After(end) {
				return string(b)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	frame()
	const want = "-i -r 0x2a00003 -b toggle,fullscreen\n"
	if got := f11(1); got != want {
		t.Fatalf("f11: asked %q, want %q", got, want)
	}
	if got := f11(2); got != want+want {
		t.Fatalf("f11 again: asked %q, want %q twice", got, want)
	}
}

// TestIcon: the window's icon as _NET_WM_ICON holds it is the icon at 16,
// 32 and 64 pixels a side, each of its pixels grown square, and as a
// desktop's entry takes it a PNG, 128 a side: each size's width and
// height, the ground at its corner and the cursor's edge, in the accent,
// at the left of its row. That the window puts it on itself, and a
// window manager or GNOME's dock shows it, is seen by hand.
func TestIcon(t *testing.T) {
	cards, at := netwmicon(), 0
	if len(cards) != 6+16*16+32*32+64*64 {
		t.Fatalf("the icon is %d numbers", len(cards))
	}
	ground, edge := argb(hex(groundHex)), argb(hex(tty.Accent))
	for _, side := range []int{16, 32, 64} {
		px := cards[at+2 : at+2+side*side]
		row := 7 * side / 16 // the cursor's row, grown
		if cards[at] != uint32(side) || cards[at+1] != uint32(side) ||
			px[0] != ground || px[row*side] != edge {
			t.Errorf("at %d: %d by %d, corner %#x, edge %#x", side,
				cards[at], cards[at+1], px[0], px[row*side])
		}
		at += 2 + side*side
	}
	var b bytes.Buffer
	if err := writeicon(&b); err != nil {
		t.Fatal(err)
	}
	m, err := png.Decode(&b)
	if err != nil {
		t.Fatal(err)
	}
	px := func(x, y int) uint32 {
		return argb(color.NRGBAModel.Convert(m.At(x, y)).(color.NRGBA))
	}
	if m.Bounds().Dx() != 128 || px(0, 0) != ground ||
		px(0, 7*8) != edge {
		t.Errorf("the icon's file: %v, corner %#x, edge %#x",
			m.Bounds(), px(0, 0), px(0, 7*8))
	}
}
