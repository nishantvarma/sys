package main

import (
	"fmt"
	"image"
	"testing"
)

// asks is what was asked of the desktop, a line each.
func (h *host) asks() string { return lines(h.w.asked...) }

// The pointer follows the eye, as tmux's does (sh/warp): into the pane a
// key gave it to, a cell and a half in, and not into the one it is in.
func TestWarp(t *testing.T) {
	stand(t, nil)
	h := framed(t, folder(t))
	said := h.asks
	fm, ed := h.pane("fm"), h.pane("view")
	into := func(p *pane) string {
		in := image.Pt(h.v.text.cell*3/2, cellH*3/2)
		return fmt.Sprint("point ", corner(h.v, p).Add(in))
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

// f11 turns full screen, the same each time.
func TestFullscreen(t *testing.T) {
	stand(t, nil)
	h := alone(t, t.TempDir(), "sleep 9")
	said, f11 := h.asks, h.hit("F11")
	const once = "full"
	h.walk([]step{
		{"the window drawn", nil, said, ""},
		{"f11", f11, said, once},
		{"f11", f11, said, lines(once, once)},
	})
}

// While another window has the keys, no pane here has them, and a bell asks
// for a look; one rung in sight asks nothing.
func TestAway(t *testing.T) {
	stand(t, nil)
	h := alone(t, t.TempDir(), "sleep 9")
	said := h.asks
	ring := func() { h.s.rang = true }
	focus := func(on bool) func() {
		if on {
			return h.hit("FOCUS")
		}
		return h.hit("BLUR")
	}
	keys := func() string {
		if h.v.keys(h.s.order[0]) {
			return "here"
		}
		return "away"
	}
	const once = "alert"
	h.walk([]step{
		{"the window drawn", nil, keys, "here"},
		{"a bell", ring, said, ""},
		{"another window's keys", focus(false), keys, "away"},
		{"a bell", ring, said, once},
		{"the keys back", focus(true), keys, "here"},
		{"a bell", ring, said, once},
	})
}
