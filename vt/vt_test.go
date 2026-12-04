package vt

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

// lines is the screen as text, a line each, its trailing blanks cut and
// the cells wide runes cover left out.
func lines(t *Term) []string {
	_, rows := t.Size()
	return text(t, 0, rows)
}

// text is lines from to to of the screen, hist's below 0, as lines has
// them.
func text(t *Term, from, to int) []string {
	var out []string
	for y := from; y < to; y++ {
		var b strings.Builder
		for _, c := range t.Line(y) {
			if c.Attr&Wdummy == 0 {
				b.WriteRune(c.Rune)
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return out
}

// What a program writes leaves the screen and cursor as st leaves them.
func TestScreen(t *testing.T) {
	for _, c := range []struct {
		cols, rows int
		in         string
		want       []string
		x, y       int
	}{
		{5, 2, "sh/o:24", []string{"sh/o:", "24"}, 2, 1},
		{5, 2, "sh/o\r\n24", []string{"sh/o", "24"}, 2, 1},
		{8, 2, "sh/o\n24", []string{"sh/o", "    24"}, 6, 1},
		{8, 1, "sh/o:24\b5", []string{"sh/o:25"}, 7, 0},
		{12, 1, "sh/o\t24", []string{"sh/o    24"}, 10, 0},
		{8, 2, "sh/o:23\r\nsh/o:24\r\nsh/o:25",
			[]string{"sh/o:24", "sh/o:25"}, 7, 1},
		{5, 3, "\033[2;3H24", []string{"", "  24", ""}, 4, 1},
		{5, 2, "sh/o\r\n24\033[2J", []string{"", ""}, 2, 1},
		{8, 3, "sh/o:23\r\nsh/o:24\r\nsh/o:25\033[2;5H\033[1J",
			[]string{"", "     24", "sh/o:25"}, 4, 1},
		{8, 1, "sh/o:24\033[5G\033[K", []string{"sh/o"}, 4, 0},
		{8, 1, "sh/o:24\033[5G\033[1K", []string{"     24"}, 4, 0},
		{8, 1, "sh/o:24\033[1G\033[2@", []string{"  sh/o:2"}, 0, 0},
		{8, 1, "sh/o:24\033[1G\033[3P", []string{"o:24"}, 0, 0},
		{8, 1, "sh/o:24\033[3G\033[2X", []string{"sh  :24"}, 2, 0},
		{3, 4, "23\r\n24\r\n25\r\n26\033[2;3r\033[2H\033[L",
			[]string{"23", "", "24", "26"}, 0, 1},
		{3, 4, "23\r\n24\r\n25\r\n26\033[2;3r\033[2H\033[M",
			[]string{"23", "25", "", "26"}, 0, 1},
		{5, 3, "sh/o\r\n24\033[H\033M", []string{"", "sh/o", "24"},
			0, 0},
		{5, 4, "\033[2;3r\033[?6h\033[H24", []string{"", "24", "", ""},
			2, 1},
		{5, 1, "中\r\033[Po", []string{"o"}, 1, 0},
		{8, 2, "sh/o:24\033[?1049hed\033[?1049l",
			[]string{"sh/o:24", ""}, 7, 0},
		{8, 1, "o:24\033[1G\033[4hsh/", []string{"sh/o:24"}, 3, 0},
		{4, 1, "\033[?7lsh/o:24", []string{"sh/4"}, 3, 0},
		{4, 1, "中o", []string{"中o"}, 3, 0},
		{3, 2, "sh中", []string{"sh", "中"}, 2, 1},
		{5, 1, "\033(0qx\033(Bq", []string{"─│q"}, 3, 0},
		{6, 1, "─\033[3b", []string{"────"}, 4, 0},
		{3, 2, "\033#8", []string{"EEE", "EEE"}, 0, 0},
		{6, 1, "\033[3g\to", []string{"     o"}, 5, 0},
		{5, 1, "\033]0;sh/o\a24", []string{"24"}, 2, 0},
		{5, 1, "\033]2;sh/o\033\\24", []string{"24"}, 2, 0},
		{5, 1, "\033Pq#0\033\\24", []string{"24"}, 2, 0},
		{5, 1, "\033ksh/o\033\\24", []string{"24"}, 2, 0},
	} {
		tm := New(c.cols, c.rows, io.Discard)
		tm.Write([]byte(c.in))
		got := lines(tm)
		x, y := tm.Cursor()
		if !slices.Equal(got, c.want) || x != c.x || y != c.y {
			t.Errorf("%q on %dx%d: %q at %d,%d, want %q at %d,%d",
				c.in, c.cols, c.rows, got, x, y, c.want, c.x,
				c.y)
		}
	}
}

// A sequence or a rune a Write cuts goes on with the next.
func TestCut(t *testing.T) {
	tm := New(8, 1, io.Discard)
	for _, p := range []string{"\033[1;1H\033[", "Ksh/o\xe2",
		"\x80\xa6"} {
		tm.Write([]byte(p))
	}
	x, y := tm.Cursor()
	got := fmt.Sprintf("%q at %d,%d", lines(tm), x, y)
	if want := `["sh/o…"] at 5,0`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// What a program asks the terminal, it answers as st does.
func TestReplies(t *testing.T) {
	for _, c := range []struct{ ask, answer string }{
		{"\033[c", "\033[?6c"},
		{"\033Z", "\033[?6c"},
		{"\033[5n", "\033[0n"},
		{"\033[3;4H\033[6n", "\033[3;4R"},
	} {
		var in bytes.Buffer
		New(5, 5, &in).Write([]byte(c.ask))
		if in.String() != c.answer {
			t.Errorf("%q is answered %q, not %q", c.ask,
				in.String(), c.answer)
		}
	}
}

// SGR sets what the runes after it are written with.
func TestAttrs(t *testing.T) {
	tm := New(8, 1, io.Discard)
	bar := truecolor | 28<<16 | 42<<8 | 61
	for x, c := range []struct {
		in   string
		want Cell
	}{
		{"\033[1;31ms", Cell{'s', Bold, 1, Back}},
		{"\033[0mh", Cell{'h', 0, Fore, Back}},
		{"\033[38;5;196m/", Cell{'/', 0, 196, Back}},
		{"\033[48;2;28;42;61mo", Cell{'o', 0, 196, bar}},
	} {
		tm.Write([]byte(c.in))
		if got := tm.Line(0)[x]; got != c.want {
			t.Errorf("%q writes %v, not %v", c.in, got, c.want)
		}
	}
}

// A colour is its index's, or its own red, green and blue, or the host's.
func TestColors(t *testing.T) {
	for _, c := range []struct {
		c       Color
		r, g, b uint8
		ok      bool
	}{
		{196, 0xff, 0, 0, true},
		{232, 0x08, 0x08, 0x08, true},
		{255, 0xee, 0xee, 0xee, true},
		{truecolor | 106<<16 | 162<<8 | 242, 106, 162, 242, true},
		{1, 0, 0, 0, false},
		{Fore, 0, 0, 0, false},
	} {
		r, g, b, ok := c.c.Rgb()
		if r != c.r || g != c.g || b != c.b || ok != c.ok {
			t.Errorf("colour %d is %d,%d,%d %v, want %d,%d,%d %v",
				c.c, r, g, b, ok, c.r, c.g, c.b, c.ok)
		}
	}
}

// What a program sets for its host to see, the host sees.
func TestModes(t *testing.T) {
	tm := New(5, 1, io.Discard)
	hidden := func() any { return tm.Hidden() }
	reversed := func() any { return tm.Reversed() }
	mousing := func(m Mod) func() any {
		return func() any { return tm.Mousing(m) }
	}
	shape := func() any { return tm.Shape() }
	for _, c := range []struct {
		set  string
		got  func() any
		want any
	}{
		{"\033[?25l", hidden, true},
		{"\033[?25h", hidden, false},
		{"\033[?5h", reversed, true},
		{"\033[?1000h", mousing(0), true},
		{"", mousing(Shift), false},
		{"\033[?1000l", mousing(0), false},
		{"\033[5 q", shape, 5},
	} {
		tm.Write([]byte(c.set))
		if got := c.got(); got != c.want {
			t.Errorf("after %q, %v, not %v", c.set, got, c.want)
		}
	}
}

// A screen cut short loses lines above the cursor; one widened tabs on.
func TestResize(t *testing.T) {
	for _, c := range []struct {
		from, to      [2]int // columns and rows
		before, after string
		want          []string
		x, y          int
	}{
		{[2]int{8, 3}, [2]int{8, 2}, "sh/o:23\r\nsh/o:24\r\nsh/o:25",
			"", []string{"sh/o:24", "sh/o:25"}, 7, 1},
		{[2]int{8, 1}, [2]int{20, 1}, "", "\t24",
			[]string{"        24"}, 10, 0},
	} {
		tm := New(c.from[0], c.from[1], io.Discard)
		tm.Write([]byte(c.before))
		tm.Resize(c.to[0], c.to[1])
		tm.Write([]byte(c.after))
		got := lines(tm)
		x, y := tm.Cursor()
		if !slices.Equal(got, c.want) || x != c.x || y != c.y {
			t.Errorf("%v to %v: %q at %d,%d, want %q at %d,%d",
				c.from, c.to, got, x, y, c.want, c.x, c.y)
		}
	}
}

// RIS resets the terminal's insert mode and keeps the window's cursor keys.
func TestReset(t *testing.T) {
	var in bytes.Buffer
	tm := New(8, 1, &in)
	write := func(s string) func() {
		return func() { tm.Write([]byte(s)) }
	}
	for _, c := range []struct {
		do         func()
		sent, line string
	}{
		{write("\033[?1h\033[4hsh/o\033c"), "", ""},
		{func() { tm.Key(Up, 0) }, "\033OA", ""},
		{write("o:24\rsh/"), "", "sh/4"},
	} {
		in.Reset()
		c.do()
		if in.String() != c.sent || lines(tm)[0] != c.line {
			t.Errorf("sent %q, the line %q; want %q, %q",
				in.String(), lines(tm)[0], c.sent, c.line)
		}
	}
}

// hist keeps the rows that leave the main screen's top, and no others.
func TestHist(t *testing.T) {
	var many strings.Builder
	for i := 1; i <= 20000; i++ {
		fmt.Fprintf(&many, "%d\r\n", i)
	}
	for _, c := range []struct {
		in   string
		want []string // hist, its first and last row past 3
	}{
		{"23\r\n24\r\n25\r\n26", []string{"23"}},
		{"23\r\n24\r\n25\033D", []string{"23"}},
		{"\033[2;3r\033[3H23\r\n24\r\n25", nil},
		{"\033[?1049h23\r\n24\r\n25\r\n26", nil},
		{"23\r\n24\r\n25\033[S\033[H\033[M", nil},
		{"23\r\n24\r\n25\r\n26\033[3J", nil},
		{many.String(), []string{"12289", "19998"}},
	} {
		tm := New(8, 3, io.Discard)
		tm.Write([]byte(c.in))
		got := text(tm, -tm.Kept(), 0)
		if len(got) > 3 {
			got = []string{got[0], got[len(got)-1]}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%.40q keeps %q, want %q", c.in, got, c.want)
		}
	}
}

// The view goes back into hist and holds still while rows come.
func TestView(t *testing.T) {
	tm := New(8, 2, io.Discard)
	write := func(s string) func() {
		return func() { tm.Write([]byte(s)) }
	}
	for _, c := range []struct {
		do   func()
		back int
		top  string // the view's first row
	}{
		{write("23\r\n24\r\n25\r\n26"), 0, "25"},
		{func() { tm.Scroll(1) }, 1, "24"},
		{func() { tm.Scroll(5) }, 2, "23"},
		{write("\r\n27"), 3, "23"},
		{func() { tm.Wheel(false, 0, 0, 0) }, 0, "26"},
		{func() { tm.Resize(8, 1) }, 0, "27"},
		{func() { tm.Wheel(true, 0, 0, 0) }, 3, "24"},
		{write("\033[?1049h"), 0, ""},
		{write("\033[?1049l"), 0, "27"},
		{func() { tm.Scroll(5) }, 4, "23"},
		{write("\033[3J"), 0, "27"},
	} {
		c.do()
		back := tm.Back()
		top := text(tm, -back, 1-back)[0]
		if back != c.back || top != c.top {
			t.Errorf("back %d, at %q; want %d, %q", back, top,
				c.back, c.top)
		}
	}
}

// A terminal is at least a cell, though asked for none.
func TestSmall(t *testing.T) {
	tm := New(0, 0, io.Discard)
	tm.Write([]byte("sh/o:24"))
	if cols, rows := tm.Size(); cols != 1 || rows != 1 {
		t.Errorf("asked for 0 by 0, it is %d by %d", cols, rows)
	}
}
