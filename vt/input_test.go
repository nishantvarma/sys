package vt

import (
	"bytes"
	"testing"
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
	tm := New(10, 2, &in)
	key := func(k Key, m Mod) func() { return func() { tm.Key(k, m) } }
	typed := func(r rune, m Mod) func() {
		return func() { tm.Type(r, m) }
	}
	for _, c := range []struct {
		set  string // what the program set first
		do   func()
		want string
	}{
		{"", key(Up, 0), "\033[A"},
		{"", key(Up, Shift), "\033[1;2A"},
		{"", key(Up, Shift|Ctrl), "\033[1;6A"},
		{"", key(Home, 0), "\033[H"},
		{"", key(F1, 0), "\033OP"},
		{"", key(F5, Ctrl), "\033[15;5~"},
		{"", key(F1, Shift|Ctrl), ""},
		{"", key(Backspace, 0), "\177"},
		{"", key(Backspace, Alt), "\033\177"},
		{"", key(Backspace, Ctrl), "\b"},
		{"", key(Tab, 0), "\t"},
		{"", key(Tab, Shift), "\033[Z"},
		{"", key(Esc, 0), "\033"},
		{"", key(Esc, Alt), "\033\033"},
		{"", key(Enter, 0), "\r"},
		{"", key(Enter, Alt), "\033\r"},
		{"", key(Insert, 0), "\033[4h"},
		{"", key(Delete, 0), "\033[P"},
		{"", typed('c', 0), "c"},
		{"", typed('c', Ctrl), "\x03"},
		{"", typed(' ', Ctrl), "\x00"},
		{"", typed('t', Alt), "\033t"},
		{"", typed('é', Alt), "é"},
		{"\033[?1h\033=", key(Up, 0), "\033OA"},
		{"", key(Home, 0), "\033[1~"},
		{"", key(Insert, 0), "\033[2~"},
		{"", key(Delete, 0), "\033[3~"},
		{"", key(End, Ctrl), "\033[1;5F"},
		{"\033[2h", key(Up, 0), ""},
		{"", typed('c', 0), ""},
		{"\033[2l\033[20h", key(Enter, 0), "\r\n"},
		{"\033[20l\033[?1034h", typed('t', Alt), "ô"},
	} {
		tm.Write([]byte(c.set))
		if got := sent(&in, c.do); got != c.want {
			t.Errorf("after %q a key sends %q, not %q", c.set, got,
				c.want)
		}
	}
}

// A paste goes as typed, its newlines returns, fenced once asked.
func TestPaste(t *testing.T) {
	var in bytes.Buffer
	tm := New(10, 2, &in)
	paste := func() { tm.Paste("git log -p sh/o\n") }
	for _, c := range []struct{ set, want string }{
		{"", "git log -p sh/o\r"},
		{"\033[?2004h", "\033[200~git log -p sh/o\r\033[201~"},
	} {
		tm.Write([]byte(c.set))
		if got := sent(&in, paste); got != c.want {
			t.Errorf("after %q a paste sends %q, not %q", c.set,
				got, c.want)
		}
	}
}

// The eye gained and lost goes to a program that asked for it.
func TestFocus(t *testing.T) {
	var in bytes.Buffer
	tm := New(10, 2, &in)
	for _, c := range []struct {
		set  string
		in   bool
		want string
	}{
		{"", true, ""},
		{"\033[?1004h", true, "\033[I"},
		{"", false, "\033[O"},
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
	tm := New(300, 300, &in)
	press := func(b, x, y int, m Mod) func() {
		return func() { tm.Press(b, x, y, m) }
	}
	release := func(b, x, y int, m Mod) func() {
		return func() { tm.Release(b, x, y, m) }
	}
	move := func(x, y int) func() { return func() { tm.Move(x, y, 0) } }
	wheel := func(up bool, m Mod) func() {
		return func() { tm.Wheel(up, 1, 1, m) }
	}
	for _, c := range []struct {
		set  string
		do   func()
		want string
	}{
		{"", press(1, 4, 2, 0), ""},
		{"", release(1, 4, 2, 0), ""},
		{"", wheel(true, 0), ""},
		{"\033[?1049h", wheel(true, 0), "\031"},
		{"", wheel(false, Shift), "\033[6;2~"},
		{"", wheel(true, Shift|Ctrl), "\031"},
		{"\033[?1000h", press(1, 4, 2, 0), "\033[M %#"},
		{"", release(1, 4, 2, 0), "\033[M#%#"},
		{"", press(4, 4, 2, 0), "\033[M`%#"},
		{"", release(4, 4, 2, 0), ""},
		{"", press(1, 4, 2, Alt|Ctrl), "\033[M8%#"},
		{"", release(1, 4, 2, 0), "\033[M#%#"},
		{"", press(1, 230, 2, 0), ""},
		{"", release(1, 230, 2, 0), ""},
		{"\033[?1006h", press(3, 229, 0, 0), "\033[<2;230;1M"},
		{"", release(3, 229, 0, 0), "\033[<2;230;1m"},
		{"", press(1, 400, 2, 0), "\033[<0;300;3M"},
		{"", release(1, 400, 2, 0), "\033[<0;300;3m"},
		{"", move(5, 5), ""},
		{"\033[?1002h", move(6, 6), ""},
		{"", press(1, 6, 6, 0), "\033[<0;7;7M"},
		{"", move(7, 6), "\033[<32;8;7M"},
		{"", move(7, 6), ""},
		{"", release(1, 7, 6, 0), "\033[<0;8;7m"},
		{"\033[?1003h", move(8, 6), "\033[<35;9;7M"},
		{"", wheel(true, 0), "\033[<64;2;2M"},
		{"", move(3, 3), "\033[<35;4;4M"},
		{"", wheel(true, Shift), "\033[5;2~"},
		{"\033[?9h", press(1, 0, 0, Ctrl), "\033[<0;1;1M"},
		{"", release(1, 0, 0, Ctrl), ""},
	} {
		tm.Write([]byte(c.set))
		if got := sent(&in, c.do); got != c.want {
			t.Errorf("after %q the mouse sends %q, not %q",
				c.set, got, c.want)
		}
	}
}
