//go:build linux

package main

import (
	"fmt"
	"testing"

	gioapp "gioui.org/app"
	"gioui.org/io/key"
)

// shown is what gio says of a window X11 shows, and id its name there.
var shown = gioapp.X11ViewEvent{Window: 0x2a00003}

const id = "0x2a00003"

// The pointer follows the eye, as tmux's does (sh/warp): into the pane a
// key gave it to, a cell and a half in, and not into the one it is in.
func TestWarp(t *testing.T) {
	asked, said := said(t)
	stand(t, map[string]string{"xdotool": teller(asked)})
	h := framed(t, folder(t))
	h.v.view = shown
	fm, ed := h.pane("fm"), h.pane("view")
	into := func(p *pane) string {
		c := corner(h.v, p)
		return fmt.Sprintf("mousemove --window "+id+" %d %d",
			c.X+h.v.text.cell*3/2, c.Y+cellH*3/2)
	}
	h.walk([]step{{"fm drawn", nil, h.row, "page"}})
	// where a warp into each pane goes, once the frame is drawn
	toFm, toView, toShell := into(fm), into(ed), into(h.pane("shell"))
	next := h.types("`o")
	onFm := h.onto(fm, 8, 8)
	onView := h.onto(ed, 8, 8)
	h.walk([]step{
		{"the pointer on fm", onFm, said, ""},
		{"` o", next, said, toView},
		{"the pointer on the view", onView, said, toView},
		{"` o", next, said, lines(toView, toShell)},
		{"` o", next, said, lines(toView, toShell, toFm)},
		{"` o", next, said, lines(toView, toShell, toFm)},
	})
}

// f11 asks the window manager to turn full screen, the same each time.
func TestFullscreen(t *testing.T) {
	asked, said := said(t)
	stand(t, map[string]string{"wmctrl": teller(asked)})
	h := alone(t, t.TempDir(), "sleep 9")
	h.v.view = shown
	f11 := h.hit(key.NameF11, 0)
	const once = "-i -r " + id + " -b toggle,fullscreen"
	h.walk([]step{
		{"the window drawn", nil, said, ""},
		{"f11", f11, said, once},
		{"f11", f11, said, lines(once, once)},
	})
}

// While another window has the keys, no pane here has them, and a bell asks
// the window manager for a look; one rung in sight asks nothing.
func TestAway(t *testing.T) {
	asked, said := said(t)
	stand(t, map[string]string{"wmctrl": teller(asked)})
	h := alone(t, t.TempDir(), "sleep 9")
	h.v.view = shown
	ring := func() { h.s.rang = true }
	focus := func(on bool) func() {
		return h.send(key.FocusEvent{Focus: on})
	}
	keys := func() string {
		if h.v.keys(h.s.order[0]) {
			return "here"
		}
		return "away"
	}
	const once = "-i -r " + id + " -b add,demands_attention"
	h.walk([]step{
		{"the window drawn", nil, keys, "here"},
		{"a bell", ring, said, ""},
		{"another window's keys", focus(false), keys, "away"},
		{"a bell", ring, said, once},
		{"the keys back", focus(true), keys, "here"},
		{"a bell", ring, said, once},
	})
}
