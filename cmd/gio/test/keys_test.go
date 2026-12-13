package main

import (
	"image"
	"path/filepath"
	"testing"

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
	walk(t, until, []step{
		{"ed drawn", nil, asked, "no prompt"},
		{"/", types(r, "/"), asked, " /▏"},
		{"tree", types(r, "tree"), asked, " /tree▏"},
		{"home", send(r, press(key.NameHome, 0)), asked, " /▏tree"},
		{"ctrl and right", send(r, press(key.NameRightArrow,
			key.ModCtrl)), asked, " /tree▏"},
		{"ctrl and backspace", send(r, press(key.NameDeleteBackward,
			key.ModCtrl)), asked, " /▏"},
		{"ctrl-c", send(r, press("C", key.ModCtrl)), asked,
			"no prompt"},
	})
}
