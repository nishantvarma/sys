//go:build linux

package vt_test

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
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

// draws is what a program writes on a blank screen of so many columns, and the
// screen it leaves, as st leaves it.
type draws []struct {
	rule string
	cols int
	in   string
	want screen
}

// try writes each on a screen of its own.
func (ds draws) try(t *testing.T) {
	t.Helper()
	for _, d := range ds {
		tm := vt.New(d.cols, len(d.want), io.Discard)
		tm.Write([]byte(d.in))
		if got := drawn(tm); !slices.Equal(got, d.want) {
			t.Errorf("%s: %q, want %q", d.rule, got, d.want)
		}
	}
}

func TestText(t *testing.T) {
	draws{
		{"a full row wraps to the next", 5,
			"sh/o:24",
			screen{
				"sh/o:",
				"24▮",
			}},
		{"return and line feed start the next row", 5,
			printed("sh/o", "24"),
			screen{
				"sh/o",
				"24▮",
			}},
		{"line feed alone keeps the column", 8,
			"sh/o" + NL + "24",
			screen{
				"sh/o",
				"    24▮",
			}},
		{"a line feed on the bottom row scrolls", 8,
			printed("sh/o:23", "sh/o:24", "sh/o:25"),
			screen{
				"sh/o:24",
				"sh/o:25▮",
			}},
		{"backspace goes left, the next rune writes over", 8,
			"sh/o:24" + backspace + "5",
			screen{"sh/o:25▮"}},
		{"tab goes to the next stop, every 8th column", 12,
			"sh/o" + TAB + "24",
			screen{"sh/o    24▮"}},
		{"or with no stops, to the last column", 6,
			clearTabs + TAB + "o",
			screen{"     ▮o"}},
		{"repeat writes the last rune again", 6,
			"─" + repeat(3),
			screen{"────▮"}},
		{"line drawing, and back", 5,
			lineDrawing + "qx" + ascii + "q",
			screen{"─│q▮"}},
		{"the alignment test fills the screen", 3,
			alignment,
			screen{
				"▮EEE",
				"EEE",
			}},
	}.try(t)
}

func TestCursor(t *testing.T) {
	draws{
		{"it goes where it is put", 5,
			at(2, 3) + "24",
			screen{
				"",
				"  24▮",
				"",
			}},
		{"it is restored where saved, and saving modes is not that", 8,
			"sh/o" + saveCursor + ":24" + saveModes +
				restoreCursor,
			screen{"sh/o▮:24"}},
	}.try(t)
}

func TestErase(t *testing.T) {
	draws{
		{"all of the screen, the cursor staying", 5,
			printed("sh/o", "24") + eraseScreen,
			screen{
				"",
				"  ▮",
			}},
		{"from the top through the cursor", 8,
			printed("sh/o:23", "sh/o:24", "sh/o:25") + at(2, 5) +
				eraseAbove,
			screen{
				"",
				"    ▮ 24",
				"sh/o:25",
			}},
		{"from the cursor to the row's end", 8,
			"sh/o:24" + atColumn(5) + eraseRight,
			screen{"sh/o▮"}},
		{"from the row's start through the cursor", 8,
			"sh/o:24" + atColumn(5) + eraseLeft,
			screen{"    ▮ 24"}},
		{"two cells from the cursor, nothing moving", 8,
			"sh/o:24" + atColumn(3) + eraseCells(2),
			screen{"sh▮  :24"}},
	}.try(t)
}

func TestEdit(t *testing.T) {
	draws{
		{"blanks push the row right, off its end", 8,
			"sh/o:24" + atColumn(1) + insertCells(2),
			screen{"▮  sh/o:2"}},
		{"deleted cells pull the row left", 8,
			"sh/o:24" + atColumn(1) + deleteCells(3),
			screen{"▮o:24"}},
		{"an inserted line pushes down, inside the region", 3,
			printed("23", "24", "25", "26") + region(2, 3) +
				atRow(2) + insertLine,
			screen{
				"23",
				"▮",
				"24",
				"26",
			}},
		{"a deleted line pulls up, inside the region", 3,
			printed("23", "24", "25", "26") + region(2, 3) +
				atRow(2) + deleteLine,
			screen{
				"23",
				"▮25",
				"",
				"26",
			}},
		{"up from the top row scrolls the screen down", 5,
			printed("sh/o", "24") + home + reverseIndex,
			screen{
				"▮",
				"sh/o",
				"24",
			}},
	}.try(t)
}

func TestScreenModes(t *testing.T) {
	draws{
		{"in origin mode, home is the region's top", 5,
			region(2, 3) + on(origin) + home + "24",
			screen{
				"",
				"24▮",
				"",
				"",
			}},
		{"the other screen leaves the main one as it was", 8,
			"sh/o:24" + on(altScreen) + "ed" + off(altScreen),
			screen{
				"sh/o:24▮",
				"",
			}},
		{"insert mode pushes the row right as it writes", 8,
			"o:24" + atColumn(1) + ansiOn(insert) + "sh/",
			screen{"sh/▮o:24"}},
		{"without wrap, the last column is written over", 4,
			off(autowrap) + "sh/o:24",
			screen{"sh/▮4"}},
	}.try(t)
}

func TestWide(t *testing.T) {
	draws{
		{"a wide rune takes two cells", 4,
			"中o",
			screen{"中o▮"}},
		{"one that does not fit wraps whole", 3,
			"sh中",
			screen{
				"sh",
				"中▮",
			}},
		{"deleting half of one takes all of it", 5,
			"中" + home + deleteCells(1) + "o",
			screen{"o▮"}},
	}.try(t)
}

// What is said to the window, not written, shows nothing.
func TestUnseen(t *testing.T) {
	draws{
		{"the title and icon", 5,
			title("sh/o") + "24",
			screen{"24▮"}},
		{"the title", 5,
			osc + "2;sh/o" + strEnd + "24",
			screen{"24▮"}},
		{"a sixel image", 5,
			esc + "Pq#0" + strEnd + "24",
			screen{"24▮"}},
		{"tmux's window name", 5,
			esc + "ksh/o" + strEnd + "24",
			screen{"24▮"}},
		{"a question about kitty's keys", 8,
			"sh/o" + askKittyKeys + ":24",
			screen{"sh/o:24▮"}},
	}.try(t)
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
	for _, c := range []struct{ what, ask, answer string }{
		{"what it is", csi + "c", iAm},
		{"what it is, the old way", esc + "Z", iAm},
		{"whether it is well", csi + "5n", csi + "0n"},
		{"where its cursor is", at(3, 4) + csi + "6n", csi + "3;4R"},
	} {
		var in bytes.Buffer
		vt.New(5, 5, &in).Write([]byte(c.ask))
		if in.String() != c.answer {
			t.Errorf("%s: %q, want %q", c.what, in.String(),
				c.answer)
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
		set    string
		r      rune
		attr   vt.Attr
		fg, bg vt.Color
	}{
		{sgr("1;31"), 's', vt.Bold, 1, vt.Back},
		{sgr("0"), 'h', 0, vt.Fore, vt.Back},
		{sgr("38;5;196"), '/', 0, 196, vt.Back},
		{backRGB(28, 42, 61), 'o', 0, 196, bar},
	} {
		tm.Write([]byte(c.set + string(c.r)))
		want := vt.Cell{Rune: c.r, Attr: c.attr, Fg: c.fg, Bg: c.bg}
		if got := tm.Line(0)[x]; got != want {
			t.Errorf("%c is %v, not %v", c.r, got, want)
		}
	}
}

// A row's last cell says whether its line goes on in the next row, so lines
// can be read back as they were written.
func TestWrap(t *testing.T) {
	for _, c := range []struct {
		rule, in string
		want     []string
	}{
		{"a line that wraps is one", "sh/o:24", []string{"sh/o:24"}},
		{"two that fill their rows are two", printed("sh/o:", "24"),
			[]string{"sh/o:", "24"}},
		{"a wide rune may fill the last cells", "sh/世24",
			[]string{"sh/世24"}},
		{"a last cell written over says nothing",
			"sh/o:24" + at(1, 5) + ":",
			[]string{"sh/o:", "24"}},
		{"off the top, a row says so still", printed("sh/o:24", "25"),
			[]string{"sh/o:24", "25"}},
	} {
		tm := vt.New(5, 2, io.Discard)
		tm.Write([]byte(c.in))
		got := []string{""}
		for y := -tm.Kept(); y < 2; y++ {
			got[len(got)-1] += between(tm, y, y+1)[0]
			if tm.Line(y)[4].Attr&vt.Wrap == 0 {
				got = append(got, "")
			}
		}
		got = got[:len(got)-1] // the last row ends its line
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", c.rule, got, c.want)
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
	told := func() any { return strings.Join(tm.Told(), " ") }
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
		{cursorShape(5), shape, 5},

		// the bell, rung once, and not by a BEL that ends a title
		{bell, rang, true},
		{"", rang, false},
		{title("make"), rang, false},

		// a command begun and ended, told once, and no other string is
		{osc + "133;C" + bell + osc + "133;D;1" + strEnd, told,
			"C D;1"},
		{title("133;C"), told, ""},
	} {
		tm.Write([]byte(c.set))
		if got := c.got(); got != c.want {
			t.Errorf("after %q, %v, not %v", c.set, got, c.want)
		}
	}
}

// A screen cut short loses lines above the cursor, and has them back as it
// grows; one widened has tab stops past its old end.
func TestResize(t *testing.T) {
	type size struct{ cols, rows int }
	for _, c := range []struct {
		from, to      size
		before, after string
		want          screen
	}{
		// a row lost above the cursor
		{size{8, 3}, size{8, 2},
			printed("sh/o:23", "sh/o:24", "sh/o:25"), "",
			screen{
				"sh/o:24",
				"sh/o:25▮",
			}},

		// three that had gone off the top, and room to spare
		{size{8, 2}, size{8, 6}, printed("22", "23", "24", "25", "26"),
			printed("", "27"),
			screen{
				"22",
				"23",
				"24",
				"25",
				"26",
				"27▮",
			}},

		// the last two of them
		{size{8, 2}, size{8, 4}, printed("22", "23", "24", "25", "26"),
			"",
			screen{
				"23",
				"24",
				"25",
				"26▮",
			}},

		// none on the other screen
		{size{8, 2}, size{8, 3}, printed("23", "24", "25") +
			on(altScreen) + atRow(2) + "sh/o", "",
			screen{
				"",
				"sh/o▮",
				"",
			}},

		// a tab stop past the old end
		{size{8, 1}, size{20, 1}, "", TAB + "24",
			screen{"        24▮"}},
	} {
		tm := vt.New(c.from.cols, c.from.rows, io.Discard)
		tm.Write([]byte(c.before))
		tm.Resize(c.to.cols, c.to.rows)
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
		{write(on(appCursor) + ansiOn(insert) + "sh/o" + reset),
			"", ""},

		// the cursor keys are as they were
		{func() { tm.Key(vt.Up, 0) }, ss3 + "A", ""},

		// writing no longer inserts
		{write("o:24" + home + "sh/"), "", "sh/4"},
	} {
		in.Reset()
		c.do()
		if in.String() != c.sent || shown(tm)[0] != c.line {
			t.Errorf("sent %q, the line %q; want %q, %q",
				in.String(), shown(tm)[0], c.sent, c.line)
		}
	}
}

// hist keeps the rows that leave the main screen's top, and no others, and
// Gone counts them, though hist drops them since.
func TestHist(t *testing.T) {
	var many []string
	for i := range 20000 {
		many = append(many, fmt.Sprint(i+1))
	}
	for _, c := range []struct {
		rule, in string
		want     []string // hist, its first and last row past 3
		gone     int
	}{
		{"a row scrolled off by a line feed is kept",
			printed("23", "24", "25", "26"), []string{"23"}, 1},
		{"and by an index",
			printed("23", "24", "25") + index, []string{"23"}, 1},
		{"one leaving a region below the top is not",
			region(2, 3) + atRow(3) + printed("23", "24", "25"),
			nil, 0},
		{"nor one leaving the other screen",
			on(altScreen) + printed("23", "24", "25", "26"), nil,
			0},
		{"nor one scrolled by name",
			printed("23", "24", "25") + scrollUp, nil, 0},
		{"nor one deleted",
			printed("23", "24", "25") + home + deleteLine, nil,
			0},
		{"erasing hist drops what was kept",
			printed("23", "24", "25", "26") + eraseHist, nil, 1},
		{"only the newest are kept",
			printed(many...), []string{"12289", "19997"}, 19997},
	} {
		tm := vt.New(8, 3, io.Discard)
		tm.Write([]byte(c.in))
		got := between(tm, -tm.Kept(), 0)
		if len(got) > 3 {
			got = []string{got[0], got[len(got)-1]}
		}
		if !slices.Equal(got, c.want) || tm.Gone() != c.gone {
			t.Errorf("%s: %q, %d gone; want %q, %d", c.rule, got,
				tm.Gone(), c.want, c.gone)
		}
	}
}

// Clear drops hist and the rows above the cursor's, none with the cursor on
// top, and on the other screen hist alone.
func TestClear(t *testing.T) {
	for _, c := range []struct {
		rule, in string
		want     screen // once cleared
	}{
		{"hist goes, and the rows above the cursor's",
			printed("23", "24", "25", "26"),
			screen{
				"26▮",
				"",
				"",
			}},
		{"no rows, with the cursor on top",
			printed("23", "24") + home,
			screen{
				"▮23",
				"24",
				"",
			}},
		{"on the other screen, hist alone",
			printed("23", "24", "25", "26") + on(altScreen) +
				atRow(2),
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
			t.Errorf("%s: %q, %d kept; want %q, 0", c.rule, got,
				kept, c.want)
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
		what string
		do   func()
		back int
		top  string // the view's first row
	}{
		{"four rows on two", write(printed("23", "24", "25", "26")),
			0, "25"},
		{"back a row", func() { tm.Scroll(1) }, 1, "24"},
		{"back past the oldest", func() { tm.Scroll(5) }, 2, "23"},
		{"a row comes, it holds still", write(printed("", "27")),
			3, "23"},
		{"the wheel down ends it",
			func() { tm.Wheel(false, 0, 0, 0) }, 0, "26"},
		{"a shorter screen keeps one more row",
			func() { tm.Resize(8, 1) }, 0, "27"},
		{"the wheel up goes back",
			func() { tm.Wheel(true, 0, 0, 0) }, 3, "24"},
		{"a taller one holds still, two rows nearer",
			func() { tm.Resize(8, 3) }, 1, "24"},
		{"and shorter again", func() { tm.Resize(8, 1) }, 3, "24"},
		{"the other screen has no hist", write(on(altScreen)), 0, ""},
		{"nor a way back", func() { tm.Scroll(5) }, 0, ""},
		{"and the main one is as it was", write(off(altScreen)),
			0, "27"},
		{"back to the oldest", func() { tm.Scroll(5) }, 4, "23"},
		{"dropping hist ends it", write(eraseHist), 0, "27"},
	} {
		c.do()
		back := tm.Back()
		top := between(tm, -back, 1-back)[0]
		if back != c.back || top != c.top {
			t.Errorf("%s: back %d, at %q; want %d, %q", c.what,
				back, top, c.back, c.top)
		}
	}
}

// Shift moves the view, by a page, which keeps a row of the last, with page up
// and down, and to hist's first row or live with home and end. Any other key
// is the program's, as each of these is with ctrl held, and on the other
// screen.
func TestPaged(t *testing.T) {
	tm := vt.New(8, 3, io.Discard)
	tm.Write([]byte(printed("20", "21", "22", "23", "24", "25", "26")))
	for _, c := range []struct {
		set   string // what the program set first
		key   vt.Key
		mods  vt.Mod
		moves bool
		back  int
	}{
		{"", vt.PageUp, vt.Shift, true, 2},
		{"", vt.PageUp, vt.Shift, true, 4},
		{"", vt.PageUp, vt.Shift, true, 4},
		{"", vt.PageDown, vt.Shift, true, 2},
		{"", vt.Home, vt.Shift, true, 4},
		{"", vt.End, vt.Shift, true, 0},
		{"", vt.PageUp, 0, false, 0},
		{"", vt.PageUp, vt.Shift | vt.Ctrl, false, 0},
		{"", vt.Up, vt.Shift, false, 0},
		{on(altScreen), vt.PageUp, vt.Shift, false, 0},
	} {
		tm.Write([]byte(c.set))
		moves := tm.Paged(c.key, c.mods)
		if moves != c.moves || tm.Back() != c.back {
			t.Errorf("after %q, key %d, held %d: moves %v, "+
				"back %d; want %v, %d", c.set, c.key, c.mods,
				moves, tm.Back(), c.moves, c.back)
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
