package main

import (
	"image"
	"path/filepath"
	"testing"

	"gioui.org/io/event"
	"gioui.org/io/key"
)

// A key goes to a program by the name a terminal's would: ctrl and shift
// on a key that moves, or delete, ctrl on backspace, and on no other.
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

// The window's prompt edits its line by a plain editor's keys, as the
// terminal's does, and ctrl-c gives it up.
func TestPrompt(t *testing.T) {
	stand(t, nil)
	v := alone(t, "ed", "-s", filepath.Join(folder(t), "arch.txt"))
	r, until, _ := drive(v, image.Pt(760, 560))
	p := v.s.order[0]
	asked := func() string {
		if !p.asking {
			return "no prompt"
		}
		return p.asked()
	}
	for _, c := range []struct {
		what string
		ev   event.Event
		want string
	}{
		{"ed drawn", nil, "no prompt"},
		{"/", key.EditEvent{Text: "/"}, " /▏"},
		{"tree", key.EditEvent{Text: "tree"}, " /tree▏"},
		{"home", press(key.NameHome, 0), " /▏tree"},
		{"ctrl and right", press(key.NameRightArrow, key.ModCtrl),
			" /tree▏"},
		{"ctrl and backspace",
			press(key.NameDeleteBackward, key.ModCtrl), " /▏"},
		{"ctrl-c", press("C", key.ModCtrl), "no prompt"},
	} {
		if c.ev != nil {
			r.Queue(c.ev)
		}
		if !until(func() bool { return asked() == c.want }) {
			t.Fatalf("%s: %q, want %q", c.what, asked(), c.want)
		}
	}
}
