package tty

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

// What a terminal sends, where a name says more than the bytes.
const (
	escByte = "\x1b" // esc is the package's own
	csi     = escByte + "["
	ss3     = escByte + "O"
)

// The letter a cursor key ends with, and the keys held with it, added up.
const (
	upKey   = "A"
	downKey = "B"
	leftKey = "D"
	endKey  = "F"
	homeKey = "H"

	shift = 1
	alt   = 2
	ctrl  = 4
)

// A mouse report's button.
const (
	leftButton  = 0
	rightButton = 2
	noButton    = 3
)

// held is a cursor key with keys held.
func held(mods int, key string) string {
	return fmt.Sprintf(csi+"1;%d%s", mods+1, key)
}

// The mouse reports take the column and row from 1, as a Key has them:
// oldMouse as a byte each, pressed and released in numbers.
func oldMouse(button, col, row int) string {
	b := []byte{byte(32 + button), byte(32 + col), byte(32 + row)}
	return csi + "M" + string(b)
}

func pressed(button, col, row int) string {
	return fmt.Sprintf(csi+"<%d;%d;%dM", button, col, row)
}

func released(button, col, row int) string {
	return fmt.Sprintf(csi+"<%d;%d;%dm", button, col, row)
}

// named is a key of each name, in order.
func named(names ...string) []Key {
	var ks []Key
	for _, n := range names {
		ks = append(ks, Key{Name: n})
	}
	return ks
}

// A hold given up is Esc O's two keys, a paste as far as it came, or none.
func TestFlushRest(t *testing.T) {
	for _, c := range []struct {
		rest string
		want []Key
	}{
		{ss3, []Key{{Name: KEsc}, {Rune: 'O'}}},
		{csi + "200~sh/o:24",
			[]Key{{Name: KPaste, Text: "sh/o:24"}}},
		{csi + "1;2", nil}, // a key cut short
	} {
		term := &Term{rest: []byte(c.rest)}
		term.flushRest()
		if !reflect.DeepEqual(term.queue, c.want) || term.rest != nil {
			t.Errorf("%q: queue %+v rest %q, want %+v", c.rest,
				term.queue, term.rest, c.want)
		}
	}
}

// The bytes a terminal sends decode to the keys a person pressed.
func TestParseKeys(t *testing.T) {
	escape, o := Key{Name: KEsc}, func(r rune) Key { return Key{Rune: r} }
	for _, c := range []struct {
		in   string
		want []Key
		rest string
	}{
		// application mode, and Esc O that is no key
		{ss3 + upKey, named(KUp), ""},
		{ss3 + "xy", []Key{escape, o('O'), o('x'), o('y')}, ""},
		{ss3, nil, ss3}, // held for the rest

		// the mouse, in numbers and in bytes
		{pressed(leftButton, 10, 5),
			[]Key{{Name: KMouse, X: 10, Y: 5}}, ""},
		{released(rightButton, 3, 4),
			[]Key{{Name: KMouseUp, X: 3, Y: 4, Button: 2}}, ""},
		{oldMouse(leftButton, 10, 5),
			[]Key{{Name: KMouse, X: 10, Y: 5}}, ""},
		{oldMouse(noButton, 10, 5),
			[]Key{{Name: KMouseUp, X: 10, Y: 5, Button: 3}}, ""},
		{csi + "M *", nil, csi + "M *"}, // cut short, so held

		// bytes of their own
		{"\x12\x03\r\t",
			named("C-r", KInt, KEnter, KTab), ""},

		// cursor keys, alone and with keys held
		{csi + upKey, named(KUp), ""},
		{held(shift, upKey) + held(shift, downKey) +
			held(shift, leftKey),
			named(KShiftUp, KShiftDown, KShiftLeft), ""},
		{held(ctrl, upKey) + held(ctrl+shift, leftKey),
			named("C-UP", "C-S-LEFT"), ""},
		{held(alt, upKey), named(KUp), ""},

		// home, end and the keys beside them, however spelt
		{csi + homeKey + ss3 + endKey +
			csi + "1~" + csi + "4~",
			named(KHome, KEnd, KHome, KEnd), ""},
		{held(shift, homeKey) + csi + "5;2~" +
			csi + "3~",
			named("S-HOME", "S-PGUP", KDel), ""},
	} {
		got, rest := parseKeys([]byte(c.in), false)
		if !reflect.DeepEqual(got, c.want) || string(rest) != c.rest {
			t.Errorf("%q: %+v rest %q, want %+v rest %q", c.in,
				got, rest, c.want, c.rest)
		}
	}
}

// Backspace is the terminal's erase, ^? on most and ^H on a few, and the
// other of the two is ctrl and backspace.
func TestBackspace(t *testing.T) {
	for _, c := range []struct {
		backH bool
		want  []Key
	}{
		{false, []Key{{Name: KBack}, {Name: "C-" + KBack}}},
		{true, []Key{{Name: "C-" + KBack}, {Name: KBack}}},
	} {
		got, _ := parseKeys([]byte("\177\b"), c.backH)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("^H backspace %t: %+v, want %+v", c.backH,
				got, c.want)
		}
	}
}

// Presses on one cell, each soon after the last, are a first, a double click
// and a triple one, and a fourth is a first.
func TestClicks(t *testing.T) {
	var c Clicks
	now := time.Now()
	for _, p := range []struct {
		what  string
		x, y  int
		after time.Duration // the press before, in milliseconds
		want  string
	}{
		{"a first", 5, 1, 0, ""},
		{"a second", 5, 1, 399, KDouble},
		{"a third", 5, 1, 399, KTriple},
		{"a fourth", 5, 1, 1, ""},
		{"one late", 5, 1, 400, ""},
		{"one on it again", 5, 1, 1, KDouble},
		{"one beside it", 6, 1, 1, ""},
		{"one below that", 6, 2, 1, ""},
	} {
		now = now.Add(p.after * time.Millisecond)
		if got := c.Press(p.x, p.y, now); got != p.want {
			t.Errorf("%s: %q, want %q", p.what, got, p.want)
		}
	}
}
