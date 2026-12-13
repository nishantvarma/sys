package main

import (
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"
)

// A key goes to a program by the name a terminal gives it: with ctrl and
// shift on a key that moves or on delete, with ctrl on backspace, and with
// neither on any other key.
func TestKeyName(t *testing.T) {
	for _, c := range []struct {
		e    key.Event
		want string
	}{
		{press(key.NameLeftArrow, key.ModShift), "S-LEFT"},
		{press(key.NameHome, key.ModCtrl|key.ModShift), "C-S-HOME"},
		{press(key.NameDeleteForward, 0), "DELETE"},
		{press(key.NameDeleteBackward, key.ModCtrl), "C-BACKSPACE"},
		{press(key.NameReturn, key.ModShift), "ENTER"},
		{press("X", key.ModCtrl), "C-x"},
	} {
		if got := keyName(c.e); got != c.want {
			t.Errorf("%s %v: %q, want %q", c.e.Name, c.e.Modifiers,
				got, c.want)
		}
	}
}

// fm, at the other end of the window's pipe, takes its keys from gio:
// the view's, a move and a search, whose line the window asks, and fm's
// own, enter and w, which asks for one key, though it be the view's own.
func TestPiped(t *testing.T) {
	stand(t, nil)
	h := alone(t, folder(t), "fm -s .")
	p := h.s.order[0]
	where := func() string { // fm's folder and its row, and a prompt
		s := head(&p.app, h.dir) + "/" + cursor(&p.app)
		if p.asking || p.one {
			drawn := shows(p)
			s += " asks" + drawn[len(drawn)-1]
		}
		return s
	}
	h.walk([]step{
		{"fm drawn", nil, where, "./page"},
		{"j", h.types("j"), where, "./arch.txt"},
		{"up", h.hit(key.NameUpArrow, 0), where, "./page"},
		{"/", h.types("/"), where, "./page asks /"},
		{"mess, return", h.entered("mess"), where, "./messages"},
		{"/", h.types("/"), where, "./messages asks /"},
		{"esc", h.hit(key.NameEscape, 0), where, "./messages"},
		{"w", h.types("w"), where, "./messages asks wipe?"},
		{"/, which is no", h.types("/"), where, "./messages"},
		{"w", h.types("w"), where, "./messages asks wipe?"},
		{"a notch, a down, so no", h.send(notch(f32.Pt(100, 100),
			time.Second)), where, "./messages"},
		{"up, up", h.send(press(key.NameUpArrow, 0),
			press(key.NameUpArrow, 0)), where, "./page"},
		{"return", h.hit(key.NameReturn, 0), where, "page/.."},
	})
}

// The window's prompt edits its line by a plain editor's keys, as the
// terminal's does, and ctrl-c gives it up. The caret is a beam on the
// cell it stands before, shown here in brackets, and takes no cell of
// its own, so the text stays where it is as the caret moves.
func TestPrompt(t *testing.T) {
	stand(t, nil)
	h := alone(t, folder(t), "ed -s arch.txt")
	p := h.s.order[0]
	asked := func() string {
		if !p.asking {
			return "no prompt"
		}
		return bracketed(p.asked())
	}
	h.walk([]step{
		{"ed drawn", nil, asked, "no prompt"},
		{"/", h.types("/"), asked, " /[ ]"},
		{"tree", h.types("tree"), asked, " /tree[ ]"},
		{"left", h.hit(key.NameLeftArrow, 0), asked, " /tre[e]"},
		{"home", h.hit(key.NameHome, 0), asked, " /[t]ree"},
		{"ctrl and right", h.hit(key.NameRightArrow,
			key.ModCtrl), asked, " /tree[ ]"},
		{"ctrl and backspace", h.hit(key.NameDeleteBackward,
			key.ModCtrl), asked, " /[ ]"},
		{"ctrl-c", h.hit("C", key.ModCtrl), asked, "no prompt"},
	})
}

// bracketed is a strip as text, without the blanks at its end and the cell
// a beam stands before in brackets.
func bracketed(k *strip) string {
	s := ""
	for _, r := range k.runs {
		if c := []rune(r.text); r.cur == beam {
			r.text = "[" + string(c[:1]) + "]" + string(c[1:])
		}
		s += r.text
	}
	return strings.TrimRight(s, " ")
}
