package main

import (
	"testing"

	"gioui.org/io/key"
)

// A key goes to a program by the name a terminal's would: ctrl and shift
// on a key that moves, or delete, and on no other.
func TestKeyName(t *testing.T) {
	for _, c := range []struct {
		e    key.Event
		want string
	}{
		{press(key.NameLeftArrow, key.ModShift), "S-LEFT"},
		{press(key.NameHome, key.ModCtrl|key.ModShift), "C-S-HOME"},
		{press(key.NameDeleteForward, 0), "DELETE"},
		{press(key.NameReturn, key.ModShift), "ENTER"},
		{press("X", key.ModCtrl), "C-x"},
	} {
		if got := keyName(c.e); got != c.want {
			t.Errorf("%s %v: %q, want %q", c.e.Name, c.e.Modifiers,
				got, c.want)
		}
	}
}
