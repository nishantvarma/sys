//go:build linux

package vt_test

import (
	"bytes"
	"testing"

	"sys/lib/vt"
)

// sent is what the program is sent as do runs.
func sent(in *bytes.Buffer, do func()) string {
	in.Reset()
	do()
	return in.String()
}

// A key sends what st's table has it send, in the modes the program set.
func TestKeys(t *testing.T) {
	var in bytes.Buffer
	tm := vt.New(10, 2, &in)
	key := func(k vt.Key, m vt.Mod) func() {
		return func() { tm.Key(k, m) }
	}
	typed := func(r rune, m vt.Mod) func() {
		return func() { tm.Type(r, m) }
	}
	for _, c := range []struct {
		set  string // what the program set first
		do   func()
		want string
	}{
		// cursor keys, the held keys numbered
		{"", key(vt.Up, 0), csi + "A"},
		{"", key(vt.Up, vt.Shift), csi + "1;2A"},
		{"", key(vt.Up, vt.Shift|vt.Ctrl), csi + "1;6A"},
		{"", key(vt.Home, 0), csi + "H"},

		// function keys
		{"", key(vt.F1, 0), ss3 + "P"},
		{"", key(vt.F5, vt.Ctrl), csi + "15;5~"},
		{"", key(vt.F1, vt.Shift|vt.Ctrl), ""},

		// the keys with a byte of their own
		{"", key(vt.Backspace, 0), "\177"},
		{"", key(vt.Backspace, vt.Alt), esc + "\177"},
		{"", key(vt.Backspace, vt.Ctrl), "\b"},
		{"", key(vt.Tab, 0), "\t"},
		{"", key(vt.Tab, vt.Shift), csi + "Z"},
		{"", key(vt.Esc, 0), esc},
		{"", key(vt.Esc, vt.Alt), esc + esc},
		{"", key(vt.Enter, 0), "\r"},
		{"", key(vt.Enter, vt.Alt), esc + "\r"},

		// insert and delete
		{"", key(vt.Insert, 0), csi + "4h"},
		{"", key(vt.Delete, 0), csi + "P"},

		// typed runes
		{"", typed('c', 0), "c"},
		{"", typed('c', vt.Ctrl), "\x03"},
		{"", typed(' ', vt.Ctrl), "\x00"},
		{"", typed('t', vt.Alt), esc + "t"},
		{"", typed('é', vt.Alt), "é"},

		// the application modes
		{on(appCursor) + esc + "=", key(vt.Up, 0), ss3 + "A"},
		{"", key(vt.Home, 0), csi + "1~"},
		{"", key(vt.Insert, 0), csi + "2~"},
		{"", key(vt.Delete, 0), csi + "3~"},
		{"", key(vt.End, vt.Ctrl), csi + "1;5F"},

		// a locked keyboard sends nothing
		{ansiOn(keyboardLock), key(vt.Up, 0), ""},
		{"", typed('c', 0), ""},

		// Return sends a line feed too, Alt sets the eighth bit
		{ansiOff(keyboardLock) + ansiOn(newLine),
			key(vt.Enter, 0), "\r\n"},
		{ansiOff(newLine) + on(metaBit), typed('t', vt.Alt), "ô"},
	} {
		tm.Write([]byte(c.set))
		if got := sent(&in, c.do); got != c.want {
			t.Errorf("after %q a key sends %q, not %q", c.set, got,
				c.want)
		}
	}
}

// A paste goes as typed, its newlines as returns, fenced once asked; inside
// the fence it has no ESC, so no text closes it early.
func TestPaste(t *testing.T) {
	const line, end = "git log -p sh/o\n", csi + "201~"
	var in bytes.Buffer
	tm := vt.New(10, 2, &in)
	for _, c := range []struct{ set, text, want string }{
		{"", line, "git log -p sh/o\r"},
		{on(bracketPaste), line,
			csi + "200~git log -p sh/o\r" + end},
		{"", end + line, csi + "200~[201~git log -p sh/o\r" + end},
		{"", csi + "20" + end + "1~" + line,
			csi + "200~[20[201~1~git log -p sh/o\r" + end},
	} {
		tm.Write([]byte(c.set))
		got := sent(&in, func() { tm.Paste(c.text) })
		if got != c.want {
			t.Errorf("after %q a paste of %q sends %q, not %q",
				c.set, c.text, got, c.want)
		}
	}
}

// The eye gained and lost goes to a program that asked for it.
func TestFocus(t *testing.T) {
	var in bytes.Buffer
	tm := vt.New(10, 2, &in)
	for _, c := range []struct {
		set  string
		in   bool
		want string
	}{
		{"", true, ""},
		{on(focusEvents), true, csi + "I"},
		{"", false, csi + "O"},
	} {
		tm.Write([]byte(c.set))
		got := sent(&in, func() { tm.Focus(c.in) })
		if got != c.want {
			t.Errorf("after %q the eye in %v sends %q, not %q",
				c.set, c.in, got, c.want)
		}
	}
}

// The mouse goes to a program that took it, in the form its modes ask.
func TestMouse(t *testing.T) {
	var in bytes.Buffer
	tm := vt.New(300, 300, &in)
	press := func(b, x, y int, m vt.Mod) func() {
		return func() { tm.Press(b, x, y, m) }
	}
	release := func(b, x, y int, m vt.Mod) func() {
		return func() { tm.Release(b, x, y, m) }
	}
	move := func(x, y int) func() { return func() { tm.Move(x, y, 0) } }
	wheel := func(up bool, m vt.Mod) func() {
		return func() { tm.Wheel(up, 1, 1, m) }
	}
	for _, c := range []struct {
		set  string
		do   func()
		want string
	}{
		// no mouse mode: nothing, and the wheel is nothing too
		{"", press(1, 4, 2, 0), ""},
		{"", release(1, 4, 2, 0), ""},
		{"", wheel(true, 0), ""},

		// on the other screen the wheel is keys
		{on(altScreen), wheel(true, 0), ctrlY},
		{"", wheel(false, vt.Shift), csi + "6;2~"},
		{"", wheel(true, vt.Shift|vt.Ctrl), ctrlY},

		// clicks: the old form, which cannot say a column past 222
		{on(mouseClicks), press(1, 4, 2, 0), oldMouse(left, 4, 2)},
		{"", release(1, 4, 2, 0), oldMouse(noButton, 4, 2)},
		{"", press(4, 4, 2, 0), oldMouse(wheelUp, 4, 2)},
		{"", release(4, 4, 2, 0), ""},
		{"", press(1, 4, 2, vt.Alt|vt.Ctrl),
			oldMouse(left|altHeld|ctrlHeld, 4, 2)},
		{"", release(1, 4, 2, 0), oldMouse(noButton, 4, 2)},
		{"", press(1, 230, 2, 0), ""},
		{"", release(1, 230, 2, 0), ""},

		// in numbers: any column, one off the screen held to its edge
		{on(mouseSGR), press(3, 229, 0, 0), pressed(right, 229, 0)},
		{"", release(3, 229, 0, 0), released(right, 229, 0)},
		{"", press(1, 400, 2, 0), pressed(left, 299, 2)},
		{"", release(1, 400, 2, 0), released(left, 299, 2)},

		// moves, with a button down once asked, then any
		{"", move(5, 5), ""},
		{on(mouseDrag), move(6, 6), ""},
		{"", press(1, 6, 6, 0), pressed(left, 6, 6)},
		{"", move(7, 6), pressed(moving|left, 7, 6)},
		{"", move(7, 6), ""},
		{"", release(1, 7, 6, 0), released(left, 7, 6)},
		{on(mouseAny), move(8, 6), pressed(moving|noButton, 8, 6)},
		{"", wheel(true, 0), pressed(wheelUp, 1, 1)},
		{"", move(3, 3), pressed(moving|noButton, 3, 3)},
		{"", wheel(true, vt.Shift), csi + "5;2~"},

		// X10's mode: presses alone, no keys held
		{on(mouseX10), press(1, 0, 0, vt.Ctrl), pressed(left, 0, 0)},
		{"", release(1, 0, 0, vt.Ctrl), ""},
	} {
		tm.Write([]byte(c.set))
		if got := sent(&in, c.do); got != c.want {
			t.Errorf("after %q the mouse sends %q, not %q",
				c.set, got, c.want)
		}
	}
}
