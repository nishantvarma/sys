package tty

import (
	"testing"

	"sys/lib/palette"
)

// A look is one SGR, in 24-bit colour, ended with the text, and takes no
// column.
func TestPaint(t *testing.T) {
	const hit = "sh/o:24"
	colours := "38;2;106;162;242;48;2;38;38;38m" // the accent on the bar
	for _, c := range []struct{ got, want string }{
		{Paint(hit, palette.Accent, palette.Bar, true),
			"\x1b[0;1;" + colours + hit + "\x1b[0m"},
		{Underline(hit, palette.Accent, palette.Bar, false),
			"\x1b[0;4;" + colours + hit + "\x1b[0m"},
		{Paint(hit, "", palette.Ground, false),
			"\x1b[0m" + hit + "\x1b[0m"},
	} {
		if c.got != c.want || Width(c.got) != len(hit) {
			t.Errorf("%q, %d columns; want %q, %d", c.got,
				Width(c.got), c.want, len(hit))
		}
	}
}

// A rune of a text shows as itself but a tab, which runs to its stop, and a
// control rune, which shows as ?.
func TestShown(t *testing.T) {
	for _, c := range []struct {
		r    rune
		col  int
		want string
		wide int
	}{
		{'s', 0, "s", 1},
		{'\t', 0, "    ", 4},
		{'\t', 6, "  ", 2},
		{'\x1b', 0, "?", 1},
		{'😀', 0, "😀", 2},
		{'\u0301', 1, "\u0301", 0},
	} {
		if s, n := Shown(c.r, c.col); s != c.want || n != c.wide {
			t.Errorf("%q at %d: %q, %d; want %q, %d", c.r, c.col,
				s, n, c.want, c.wide)
		}
	}
}
