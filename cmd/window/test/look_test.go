package main

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/view"
	"sys/lib/vt"
)

// cut is the colours of the n pixels down the screen from at, each said once
// where it starts, and a letter's not: ground box ground.
func cut(screen *image.RGBA, at image.Point, n int) string {
	inks := map[color.RGBA]string{
		color.RGBA(hex(palette.Back)):   "ground",
		color.RGBA(hex(palette.Bar)):    "box",
		color.RGBA(hex(palette.Accent)): "blue",
		color.RGBA(hex(palette.Quiet)):  "grey",
		color.RGBA(hex(palette.Rule)):   "rule",
	}
	var out []string
	for y := range n {
		ink := inks[screen.RGBAAt(at.X, at.Y+y)]
		if ink != "" {
			out = append(out, ink)
		}
	}
	return strings.Join(slices.Compact(out), " ")
}

// A terminal's tab names what runs in it, until that ends.
func TestTabSays(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.walk([]step{
		{"` c", p.types("`c"), p.lit, "1 >2 + ×"},
		{"sleep 1", p.entered("sleep 1"), p.lit, "1 >2 >sleep + ×"},
		{"` 1, and it ends", p.types("`1"), p.lit, ">1 2 + ×"},
	})
}

// ` , asks for a terminal's label over its last row, and what a script types
// goes past it. Return keeps the label, which the tab says for what runs
// there, and fr tab after a #; esc leaves it, and an empty one takes it off.
func TestLabel(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	asked := func() string {
		if !p.term().asking {
			return ""
		}
		return textOf([]*strip{p.term().asked()})
	}
	p.walk([]step{
		{"` ,", p.types("`,"), asked, " label:"},
		{"a label", p.types("log"), asked, " label: log"},
		{"a script's ls", p.asks("type", "%1", "ls"+NL), p.shown,
			listed},
		{"the label then", nil, asked, " label: log"},
		{"return", p.hit("ENTER"), p.lit, ">1 >log +"},
		{"cat", p.entered("cat"), p.last, "$ cat"},
		{"its tab", nil, p.lit, ">1 >log +"},
		{"fr tab", p.asks("tab"), p.listed, "> panel %1 cat # log"},
		{"` , again", p.types("`,"), asked, " label: log"},
		{"more, and esc", p.send(letters("s"),
			press("ESC")), p.lit, ">1 >log +"},
		{"none", p.asks("label", "%1"), p.lit, ">1 >cat +"},
	})
}

// Each tab in sight stands in a soft box, with a blue edge at its foot where
// the keys go, and the tab that Tab goes back to has a grey line under it; one
// with no room for its name has none. The line of fm, its slot's one tab, has
// an edge over it, grey without the keys. None is blue while another window
// has them.
func TestEdges(t *testing.T) {
	stand(t, nil)
	h := framed(t, folder(t))
	// marked is the slots' lines cut down, left of each name, but for a
	// name with nothing said of it
	marked := func() string {
		var out []string
		h.draw()
		for _, b := range h.v.bars {
			chips := b.chips
			if b.slot == "fm" { // its one tab has none
				chips = []view.Chip{{Name: b.slot}}
			}
			for _, c := range chips {
				at := b.area.Min.Add(image.Pt(
					(c.From+1)*h.v.text.cell, 0))
				s := cut(h.v.pic, at, b.area.Dy())
				if s != "ground" && s != "rule ground" {
					out = append(out, c.Name+": "+s)
				}
			}
		}
		return lines(out...)
	}
	const (
		box   = ": ground box ground"
		keys  = ": ground box blue ground"
		under = ": rule ground box ground"
		there = ": rule ground box blue ground"
		came  = ": ground grey"
		fm    = "fm: ground grey ground"
	)
	f1, tab := h.hit("F1"), h.hit("TAB")
	h.walk([]step{
		{"fm drawn", nil, h.row, "page"},
		{"f1, fm alone", f1, marked,
			lines("fm: ground blue ground")},
		{"f1", f1, marked, lines("fm: ground blue ground",
			"edit"+box, "%1"+under)},
		{"on the view", h.onto(h.pane("view"), 8, 8), marked,
			lines(fm, "edit"+keys, "%1"+under)},
		{"tab", tab, marked,
			lines(fm, "edit"+came, "render"+keys, "%1"+under)},
		{"tab, back", tab, marked,
			lines(fm, "edit"+keys, "render"+came, "%1"+under)},
		{"on the shell", h.onto(h.pane("shell"), 4, 4), marked,
			lines(fm, "edit"+box, "render"+came, "%1"+there)},
		{"` %", h.types("`%"), marked, lines(fm, "edit"+box,
			"render"+came, "%1"+under, "%2"+there)},
		{"another window has the keys", h.send(press("BLUR")),
			marked, lines(fm, "edit"+box, "render"+came,
				"%1"+under, "%2"+under)},
		{"22 columns, none for render", h.wide(22), marked, lines(fm,
			"edit"+box, "%1"+under, "%2"+under)},
	})
}

// A program asks for its cursor by a number; one that asks for none has a beam
// that blinks.
func TestCaret(t *testing.T) {
	for _, c := range []struct {
		asked  int
		want   shape
		blinks bool
	}{
		{0, beam, true},
		{1, block, true},
		{2, block, false},
		{3, under, true},
		{4, under, false},
		{5, beam, true},
		{6, beam, false},
	} {
		got, blinks := caret(c.asked)
		if got != c.want || blinks != c.blinks {
			t.Errorf("%d: shape %d, blinks %v; want %d, %v",
				c.asked, got, blinks, c.want, c.blinks)
		}
	}
}

// A cursor that blinks is lit at a key, turns each half second, and rests lit
// after five blinks.
func TestDark(t *testing.T) {
	for _, c := range []struct {
		still time.Duration
		want  bool
	}{
		{0, false},
		{400 * time.Millisecond, false},
		{600 * time.Millisecond, true},
		{1100 * time.Millisecond, false},
		{4600 * time.Millisecond, true},
		{5600 * time.Millisecond, false},
	} {
		v := &window{struck: time.Now().Add(-c.still)}
		if got := v.dark(); got != c.want {
			t.Errorf("still for %v: dark %v, want %v", c.still,
				got, c.want)
		}
	}
}

// The mark of a view back in a terminal's rows, here thirty kept and ten on
// the screen, on an edge forty pixels long: at the foot as it goes back, and
// at the top at the first row. Its middle put where it is takes the view there
// again, and past an end of the edge, to that end.
func TestThumb(t *testing.T) {
	for _, c := range []struct{ kept, rows, back, high, from, to int }{
		{0, 10, 0, 40, 0, 40},
		{30, 10, 0, 40, 30, 40},
		{30, 10, 15, 40, 15, 25},
		{30, 10, 30, 40, 0, 10},
		{3000, 10, 3000, 40, 0, 8},
	} {
		from, to := thumb(c.kept, c.rows, c.back, c.high)
		if from != c.from || to != c.to {
			t.Errorf("%d back of %d: %d to %d, want %d to %d",
				c.back, c.kept, from, to, c.from, c.to)
		}
		back := slid(c.kept, c.rows, (from+to)/2, c.high)
		if back != c.back {
			t.Errorf("its middle at %d: %d back, want %d",
				(from+to)/2, back, c.back)
		}
	}
	for y, want := range map[int]int{-9: 30, 60: 0} {
		if back := slid(30, 10, y, 40); back != want {
			t.Errorf("its middle at %d: %d back, want %d", y, back,
				want)
		}
	}
}

// The mark is a column wide while the pointer is on it. Each row after the
// first is that but for one thing.
func TestWide(t *testing.T) {
	const cell = 8
	type but []func(*window, *pane)
	still := func(v *window, _ *pane) {
		v.moved = v.moved.Add(-500 * time.Millisecond)
	}
	off := func(v *window, _ *pane) { v.at.X = 0 }
	held := func(v *window, p *pane) { v.held = p }
	slides := func(v *window, _ *pane) { v.slides = true }
	another := func(v *window, _ *pane) { v.held = &pane{} }
	beside := func(v *window, _ *pane) { v.hits[0].p = &pane{} }
	cleared := func(_ *window, p *pane) { p.term.Clear() }
	back := func(_ *window, p *pane) { p.term.Scroll(1) }
	for _, c := range []struct {
		what string
		but  but
		want int
	}{
		{"the pointer on it", nil, cell},
		{"still for half a second", but{still}, 0},
		{"a drag held there", but{held}, 0},
		{"no row above", but{cleared}, 0},
		{"on another's edge", but{beside}, 0},
		{"off it", but{off}, 0},
		{"off it, the view back", but{off, back}, 3},
		{"off it, the mark held", but{off, held, slides}, cell},
		{"off it, another's held", but{off, another, slides}, 0},
	} {
		p := &pane{term: vt.New(20, 2, nil), cols: 20, high: 2}
		p.term.Write([]byte(strings.Repeat("a line"+CRLF, 2) + both))
		v := &window{text: &typeface{cell: cell}, moved: time.Now(),
			at: image.Pt(20*cell-1, 5), hits: []hit{{
				image.Rect(0, 0, 20*cell, 40), p}}}
		for _, change := range c.but {
			change(v, p)
		}
		if got := v.wide(p); got != c.want {
			t.Errorf("%s: %d wide, want %d", c.what, got, c.want)
		}
	}
}

// The underline is one line, as long as its word and two pixels thick.
func TestUnderline(t *testing.T) {
	size := image.Pt(8, 4)
	got := image.NewRGBA(image.Rectangle{Max: size})
	underline(got, image.Pt(1, size.Y), 6)
	rows, blue := "", color.RGBA(hex(palette.Accent))
	for y := range size.Y {
		row := ""
		for x := range size.X {
			if got.RGBAAt(x, y) == blue {
				row += "-"
			} else {
				row += "."
			}
		}
		rows += text(row)
	}
	want := text(
		"........",
		"........",
		".------.",
		".------.")
	if rows != want {
		t.Errorf("a word 6 wide:\n%swant\n%s", rows, want)
	}
}

// The rows of a folder that changed are those just written, new or of another
// size: not one that only grew older, nor an old one that a filter hid, and
// none in another folder.
func TestChanged(t *testing.T) {
	folder := func(id string, rows ...string) *outline.Node {
		n := &outline.Node{ID: id, Kind: "folder"}
		for _, r := range rows {
			name, facts, _ := strings.Cut(r, " ")
			n.Kids = append(n.Kids, &outline.Node{ID: name,
				Tags: []string{facts}})
		}
		return n
	}
	was := folder("design", "arch.txt 146  1m", "messages   0 now")
	for _, c := range []struct {
		now  *outline.Node
		want string
	}{
		{folder("design", "arch.txt 146  2m", "messages   0  1m"), ""},
		{folder("design", "arch.txt 146  2m", "messages   7 now"),
			"messages"},
		{folder("design", "arch.txt 146  2m", "page   0 now"), "page"},
		{folder("design", "arch.txt 146  2m", "page   3  2d"), ""},
		{folder("sh", "page   0 now"), ""},
	} {
		var names []string
		for name := range changed(was, c.now) {
			names = append(names, name)
		}
		if got := strings.Join(names, " "); got != c.want {
			t.Errorf("%q changed, want %q", got, c.want)
		}
	}
}
