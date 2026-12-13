//go:build linux

package main

import (
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gioapp "gioui.org/app"
	"gioui.org/io/key"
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
