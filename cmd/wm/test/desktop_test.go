package main

import (
	"fmt"
	"image"
	"testing"
)

// asked is what was asked of the desktop, a line each.
func (h *rig) asked() string { return lines(h.w.asked...) }

// The pointer follows the eye, as tmux's does (sh/warp): into the program that
// a key gave it to, a cell and a half in, and not into the one it is in, or on
// the tag of. X tells of that move late, maybe after the next key, and it
// gives no eye. A click moves the eye and no pointer.
func TestWarp(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), work)
	said, next, fm := h.asked, h.types("`o"), h.on("fm")
	h.walk([]step{{"fm drawn", nil, h.row, "page"}})
	into := func(p *program) image.Point {
		in := image.Pt(h.v.text.cell*3/2, cellH*3/2)
		return h.v.bodyOf(p).Min.Add(in)
	}
	onView := into(h.on("view"))
	toFm := fmt.Sprint("point ", into(fm))
	toView := fmt.Sprint("point ", onView)
	toShell := fmt.Sprint("point ", into(h.on("shell")))
	name := func(group, name string) func() {
		return func() { h.came(mouse(0, h.named(group, name))) }
	}
	late := func() {
		h.v.take(letters("`o"))
		h.v.take(mouse(0, onView))
	}
	h.walk([]step{
		{"the pointer on fm", h.onto(fm, 8, 8), said, ""},
		{"` o", next, said, toView},
		{"the pointer on fm", h.onto(fm, 8, 8), said, toView},
		{"` o", next, said, lines(toView, toView)},
		{"` o, then the move told", late, h.seen, shellEye},
		{"and one more", nil, said, lines(toView, toView, toShell)},
		{"the pointer on fm's tag", name("fm", "fm"), h.seen,
			shellEye},
		{"` o", next, h.seen, fmEye},
		{"to where it is", nil, said, lines(toView, toView, toShell)},
		{"` o", next, said, lines(toView, toView, toShell, toView)},
		{"the terminal away", h.writes(away), h.seen, viewAlone},
		{"the pointer in the bottom row", name("", "shell"), h.seen,
			viewAlone},
		{"` o", next, said, lines(toView, toView, toShell, toView,
			toFm)},
		{"view clicked there", h.clickAt(1, "", "view"), h.seen,
			viewAlone},
		{"the pointer left", nil, said, lines(toView, toView, toShell,
			toView, toFm)},
	})
}

// f11 turns full screen, the same each time.
func TestFullscreen(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), alone("sleep 9"))
	said, f11 := h.asked, h.hit("F11")
	const once = "full"
	h.walk([]step{
		{"the window drawn", nil, said, ""},
		{"f11", f11, said, once},
		{"f11", f11, said, lines(once, once)},
	})
}

// While another window has the keys, no program here has them, and a bell asks
// for a look; one rung in sight asks nothing.
func TestBlur(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), alone("sleep 9"))
	said := h.asked
	ring := func() { h.s.rang = true }
	focus := func(on bool) func() {
		if on {
			return h.hit("FOCUS")
		}
		return h.hit("BLUR")
	}
	keys := func() string {
		if h.v.keys(h.on("one")) {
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
