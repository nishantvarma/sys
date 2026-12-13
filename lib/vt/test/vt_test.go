//go:build linux

package vt_test

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"sys/lib/vt"
)

// shown is the screen as text, a line a row, its trailing blanks cut and
// the cells wide runes cover left out.
func shown(t *vt.Term) []string {
	_, rows := t.Size()
	return between(t, 0, rows)
}

// between is rows from to to of the screen, hist's below 0, as shown has
// them.
func between(t *vt.Term, from, to int) []string {
	var out []string
	for y := from; y < to; y++ {
		var b strings.Builder
		for _, c := range t.Line(y) {
			if c.Attr&vt.Wdummy == 0 {
				b.WriteRune(c.Rune)
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return out
}

// screen is a screen drawn, a string a row.
type screen = []string

// drawn is shown with ▮ just before the cell the cursor is on, ▯ when
// that cell is a wide rune's right half.
func drawn(t *vt.Term) []string {
	out := shown(t)
	x, y := t.Cursor()
	i := 0 // the runes left of the cursor
	for _, c := range t.Line(y)[:x] {
		if c.Attr&vt.Wdummy == 0 {
			i++
		}
	}
	r := []rune(fmt.Sprintf("%-*s", i, out[y]))
	mark := '▮'
	if t.Line(y)[x].Attr&vt.Wdummy != 0 {
		mark = '▯'
	}
	out[y] = string(slices.Insert(r, i, mark))
	return out
}

// What a program writes leaves the screen and cursor as st leaves them.
func TestScreen(t *testing.T) {
	for _, c := range []struct {
		cols, rows int
		in         string
		want       screen
	}{
		// ==== control characters ====

		// a full row wraps to the next
		{5, 2, "sh/o:24",
			screen{
				"sh/o:",
				"24▮",
			}},

		// return and line feed start the next row
		{5, 2, "sh/o\r\n24",
			screen{
				"sh/o",
				"24▮",
			}},

		// line feed alone keeps the column
		{8, 2, "sh/o\n24",
			screen{
				"sh/o",
				"    24▮",
			}},

		// backspace goes left, and the next rune writes over
		{8, 1, "sh/o:24\b5",
			screen{"sh/o:25▮"}},

		// tab goes to the next stop, every 8th column
		{12, 1, "sh/o\t24",
			screen{"sh/o    24▮"}},

		// a line feed on the bottom row scrolls
		{8, 2, printed("sh/o:23", "sh/o:24", "sh/o:25"),
			screen{
				"sh/o:24",
				"sh/o:25▮",
			}},

		// ==== cursor ====

		// the cursor goes where it is put
		{5, 3, at(2, 3) + "24",
			screen{
				"",
				"  24▮",
				"",
			}},

		// a restored cursor is where it was saved; ?s saves none
		{8, 1, "sh/o" + csi + "s:24" + csi + "?s" + csi + "u",
			screen{"sh/o▮:24"}},

		// ==== erase ====

		// all of the screen, the cursor staying
		{5, 2, printed("sh/o", "24") + csi + "2J",
			screen{
				"",
				"  ▮",
			}},

		// from the top through the cursor
		{8, 3, printed("sh/o:23", "sh/o:24", "sh/o:25") +
			at(2, 5) + csi + "1J",
			screen{
				"",
				"    ▮ 24",
				"sh/o:25",
			}},

		// from the cursor to the row's end
		{8, 1, "sh/o:24" + atColumn(5) + csi + "K",
			screen{"sh/o▮"}},

		// from the row's start through the cursor
		{8, 1, "sh/o:24" + atColumn(5) + csi + "1K",
			screen{"    ▮ 24"}},

		// two cells from the cursor, nothing moving
		{8, 1, "sh/o:24" + atColumn(3) + csi + "2X",
			screen{"sh▮  :24"}},

		// ==== edit ====

		// blanks push the row right, off its end
		{8, 1, "sh/o:24" + atColumn(1) + csi + "2@",
			screen{"▮  sh/o:2"}},

		// deleted cells pull the row left
		{8, 1, "sh/o:24" + atColumn(1) + csi + "3P",
			screen{"▮o:24"}},

		// an inserted line pushes down, inside the region
		{3, 4, printed("23", "24", "25", "26") +
			region(2, 3) + atRow(2) + csi + "L",
			screen{
				"23",
				"▮",
				"24",
				"26",
			}},

		// a deleted line pulls up, inside the region
		{3, 4, printed("23", "24", "25", "26") +
			region(2, 3) + atRow(2) + deleteLine,
			screen{
				"23",
				"▮25",
				"",
				"26",
			}},

		// ==== scroll ====

		// up from the top row scrolls the screen down
		{5, 3, printed("sh/o", "24") + home + esc + "M",
			screen{
				"▮",
				"sh/o",
				"24",
			}},

		// ==== modes ====

		// in origin mode, home is the region's top
		{5, 4, region(2, 3) + on(origin) + home + "24",
			screen{
				"",
				"24▮",
				"",
				"",
			}},

		// the other screen leaves the main one as it was
		{8, 2, "sh/o:24" + on(altScreen) + "ed" + off(altScreen),
			screen{
				"sh/o:24▮",
				"",
			}},

		// insert mode pushes the row right as it writes
		{8, 1, "o:24" + atColumn(1) + ansiOn(insert) + "sh/",
			screen{"sh/▮o:24"}},

		// without wrap, the last column is written over
		{4, 1, off(autowrap) + "sh/o:24",
			screen{"sh/▮4"}},

		// ==== character sets and widths ====

		// line drawing, and back
		{5, 1, esc + "(0qx" + esc + "(Bq",
			screen{"─│q▮"}},

		// repeat writes the last rune again
		{6, 1, "─" + csi + "3b",
			screen{"────▮"}},

		// a wide rune takes two cells
		{4, 1, "中o",
			screen{"中o▮"}},

		// a wide rune that does not fit wraps whole
		{3, 2, "sh中",
			screen{
				"sh",
				"中▮",
			}},

		// deleting half a wide rune takes all of it
		{5, 1, "中\r" + csi + "Po",
			screen{"o▮"}},

		// the alignment test fills the screen
		{3, 2, esc + "#8",
			screen{
				"▮EEE",
				"EEE",
			}},

		// with no tab stops, tab goes to the last column
		{6, 1, csi + "3g\to",
			screen{"     ▮o"}},

		// ==== strings and private sequences, none of them shown ====

		// the title and icon
		{5, 1, osc + "0;sh/o\a24",
			screen{"24▮"}},

		// the title
		{5, 1, osc + "2;sh/o" + strEnd + "24",
			screen{"24▮"}},

		// a sixel image
		{5, 1, esc + "Pq#0" + strEnd + "24",
			screen{"24▮"}},

		// tmux's window name
		{5, 1, esc + "ksh/o" + strEnd + "24",
			screen{"24▮"}},

		// asks kitty's keys
		{8, 1, "sh/o" + csi + "?u:24",
			screen{"sh/o:24▮"}},
	} {
		tm := vt.New(c.cols, c.rows, io.Discard)
		tm.Write([]byte(c.in))
		if got := drawn(tm); !slices.Equal(got, c.want) {
			t.Errorf("%q on %dx%d: %q, want %q",
				c.in, c.cols, c.rows, got, c.want)
		}
	}
}

// A sequence or a rune a Write cuts goes on with the next.
func TestCut(t *testing.T) {
	tm := vt.New(8, 1, io.Discard)
	for _, p := range []string{
		at(1, 1) + csi, // cut after a sequence's start
		"Ksh/o\xe2",    // its end, then a rune's first byte
		"\x80\xa6",     // the rest of …
	} {
		tm.Write([]byte(p))
	}
	got, want := drawn(tm), screen{"sh/o…▮"}
	if !slices.Equal(got, want) {
		t.Errorf("cut: %q, want %q", got, want)
	}
}

// What a program asks the terminal, it answers as st does.
func TestReplies(t *testing.T) {
	for _, c := range []struct{ ask, answer string }{
		{csi + "c", iAm},
		{esc + "Z", iAm},
		{csi + "5n", csi + "0n"},
		{at(3, 4) + csi + "6n", csi + "3;4R"},
	} {
		var in bytes.Buffer
		vt.New(5, 5, &in).Write([]byte(c.ask))
		if in.String() != c.answer {
			t.Errorf("%q is answered %q, not %q", c.ask,
				in.String(), c.answer)
		}
	}
}

// rgb is the colour a program names by its red, green and blue, as a
// terminal keeps it.
func rgb(r, g, b uint8) vt.Color {
	tm := vt.New(1, 1, io.Discard)
	tm.Write([]byte(backRGB(r, g, b) + " "))
	return tm.Line(0)[0].Bg
}

// SGR sets what the runes after it are written with.
func TestAttrs(t *testing.T) {
	tm := vt.New(8, 1, io.Discard)
	bar := rgb(28, 42, 61)
	// a row writes one cell, left to right
	for x, c := range []struct {
		in     string
		r      rune
		attr   vt.Attr
		fg, bg vt.Color
	}{
		{csi + "1;31ms", 's', vt.Bold, 1, vt.Back},
		{csi + "0mh", 'h', 0, vt.Fore, vt.Back},
		{csi + "38;5;196m/", '/', 0, 196, vt.Back},
		{backRGB(28, 42, 61) + "o", 'o', 0, 196, bar},
	} {
		tm.Write([]byte(c.in))
		want := vt.Cell{Rune: c.r, Attr: c.attr, Fg: c.fg, Bg: c.bg}
		if got := tm.Line(0)[x]; got != want {
			t.Errorf("%q writes %v, not %v", c.in, got, want)
		}
	}
}

// A colour is its index's, or its own red, green and blue, or the host's.
func TestColors(t *testing.T) {
	for _, c := range []struct {
		c       vt.Color
		r, g, b uint8
		ok      bool
	}{
		// the 6x6x6 cube
		{196, 0xff, 0, 0, true},

		// the greys
		{232, 0x08, 0x08, 0x08, true},
		{255, 0xee, 0xee, 0xee, true},

		// its own
		{rgb(106, 162, 242), 106, 162, 242, true},

		// the host's: the first 16 and the default
		{1, 0, 0, 0, false},
		{vt.Fore, 0, 0, 0, false},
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
	tm := vt.New(5, 1, io.Discard)
	hidden := func() any { return tm.Hidden() }
	reversed := func() any { return tm.Reversed() }
	mousing := func(m vt.Mod) func() any {
		return func() any { return tm.Mousing(m) }
	}
	shape := func() any { return tm.Shape() }
	rang := func() any { return tm.Rang() }
	for _, c := range []struct {
		set  string
		got  func() any
		want any
	}{
		// the cursor hidden and shown
		{off(cursorShown), hidden, true},
		{on(cursorShown), hidden, false},

		// the screen reversed
		{on(reverseVideo), reversed, true},

		// the mouse taken, but not with Shift, and given back
		{on(mouseClicks), mousing(0), true},
		{"", mousing(vt.Shift), false},
		{off(mouseClicks), mousing(0), false},

		// the cursor's shape
		{csi + "5 q", shape, 5},

		// the bell, rung once, and not by a BEL that ends a title
		{"\a", rang, true},
		{"", rang, false},
		{osc + "0;make\a", rang, false},
	} {
		tm.Write([]byte(c.set))
		if got := c.got(); got != c.want {
			t.Errorf("after %q, %v, not %v", c.set, got, c.want)
		}
	}
}

// A screen cut short loses lines above the cursor; one widened has tab
// stops past its old end.
func TestResize(t *testing.T) {
	for _, c := range []struct {
		from, to      [2]int // columns and rows
		before, after string
		want          screen
	}{
		// a row lost above the cursor
		{[2]int{8, 3}, [2]int{8, 2},
			printed("sh/o:23", "sh/o:24", "sh/o:25"), "",
			screen{
				"sh/o:24",
				"sh/o:25▮",
			}},

		// a tab stop past the old end
		{[2]int{8, 1}, [2]int{20, 1}, "", "\t24",
			screen{"        24▮"}},
	} {
		tm := vt.New(c.from[0], c.from[1], io.Discard)
		tm.Write([]byte(c.before))
		tm.Resize(c.to[0], c.to[1])
		tm.Write([]byte(c.after))
		if got := drawn(tm); !slices.Equal(got, c.want) {
			t.Errorf("%v to %v: %q, want %q", c.from, c.to, got,
				c.want)
		}
	}
}

// RIS resets the terminal's insert mode and keeps the window's cursor keys.
func TestReset(t *testing.T) {
	var in bytes.Buffer
	tm := vt.New(8, 1, &in)
	write := func(s string) func() {
		return func() { tm.Write([]byte(s)) }
	}
	for _, c := range []struct {
		do         func()
		sent, line string
	}{
		// set both modes, write, reset
		{write(on(appCursor) + ansiOn(insert) + "sh/o" + esc + "c"),
			"", ""},

		// the cursor keys are as they were
		{func() { tm.Key(vt.Up, 0) }, ss3 + "A", ""},

		// writing no longer inserts
		{write("o:24\rsh/"), "", "sh/4"},
	} {
		in.Reset()
		c.do()
		if in.String() != c.sent || shown(tm)[0] != c.line {
			t.Errorf("sent %q, the line %q; want %q, %q",
				in.String(), shown(tm)[0], c.sent, c.line)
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
		// a row scrolled off by a line feed is kept
		{printed("23", "24", "25", "26"), []string{"23"}},
		// and by IND
		{printed("23", "24", "25") + esc + "D", []string{"23"}},
		// one leaving a region below the top is not
		{region(2, 3) + atRow(3) + printed("23", "24", "25"), nil},
		// nor one leaving the other screen
		{on(altScreen) + printed("23", "24", "25", "26"), nil},
		// nor one scrolled or deleted by name
		{printed("23", "24", "25") + csi + "S" + home + deleteLine,
			nil},
		// ED 3 drops what was kept
		{printed("23", "24", "25", "26") + eraseHist, nil},
		// only the newest are kept
		{many.String(), []string{"12289", "19998"}},
	} {
		tm := vt.New(8, 3, io.Discard)
		tm.Write([]byte(c.in))
		got := between(tm, -tm.Kept(), 0)
		if len(got) > 3 {
			got = []string{got[0], got[len(got)-1]}
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%.40q keeps %q, want %q", c.in, got, c.want)
		}
	}
}

// Clear drops hist and the rows above the cursor's, none with the cursor on
// top, and on the other screen hist alone.
func TestClear(t *testing.T) {
	for _, c := range []struct {
		in   string
		want screen // once cleared
	}{
		// hist goes, and the rows above the cursor's
		{printed("23", "24", "25", "26"), screen{
			"26▮",
			"",
			"",
		}},

		// none, with the cursor on top
		{printed("23", "24") + home, screen{
			"▮23",
			"24",
			"",
		}},

		// on the other screen, hist alone
		{printed("23", "24", "25", "26") + on(altScreen) + atRow(2),
			screen{
				"",
				"▮",
				"",
			}},
	} {
		tm := vt.New(8, 3, io.Discard)
		tm.Write([]byte(c.in))
		tm.Clear()
		got, kept := drawn(tm), tm.Kept()
		if !slices.Equal(got, c.want) || kept != 0 {
			t.Errorf("%q cleared: %q, %d kept; want %q, 0", c.in,
				got, kept, c.want)
		}
	}
}

// The view goes back into hist and holds still while rows come.
func TestView(t *testing.T) {
	tm := vt.New(8, 2, io.Discard)
	write := func(s string) func() {
		return func() { tm.Write([]byte(s)) }
	}
	for _, c := range []struct {
		do   func()
		back int
		top  string // the view's first row
	}{
		// four rows on two: the view is the screen
		{write(printed("23", "24", "25", "26")), 0, "25"},

		// back a row, then past the oldest
		{func() { tm.Scroll(1) }, 1, "24"},
		{func() { tm.Scroll(5) }, 2, "23"},

		// a row comes, the view holds still
		{write("\r\n27"), 3, "23"},

		// the wheel down ends it
		{func() { tm.Wheel(false, 0, 0, 0) }, 0, "26"},

		// a shorter screen keeps one more row
		{func() { tm.Resize(8, 1) }, 0, "27"},

		// the wheel up goes back
		{func() { tm.Wheel(true, 0, 0, 0) }, 3, "24"},

		// the other screen has no hist
		{write(on(altScreen)), 0, ""},
		{write(off(altScreen)), 0, "27"},

		// dropping hist ends the view
		{func() { tm.Scroll(5) }, 4, "23"},
		{write(eraseHist), 0, "27"},
	} {
		c.do()
		back := tm.Back()
		top := between(tm, -back, 1-back)[0]
		if back != c.back || top != c.top {
			t.Errorf("back %d, at %q; want %d, %q", back, top,
				c.back, c.top)
		}
	}
}

// A terminal is at least a cell, though asked for none.
func TestSmall(t *testing.T) {
	tm := vt.New(0, 0, io.Discard)
	tm.Write([]byte("sh/o:24"))
	if cols, rows := tm.Size(); cols != 1 || rows != 1 {
		t.Errorf("asked for 0 by 0, it is %d by %d", cols, rows)
	}
}
