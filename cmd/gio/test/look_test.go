package main

import (
	"image"
	"image/color"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"

	"sys/lib/outline"
	"sys/lib/palette"
)

// inked is whether a cell the window draws has any of the colour ink on its
// rows from to to, counted in pixels from its top.
func (h *host) inked(cell image.Point, ink string, from, to int) bool {
	v := h.v
	screen := pixels(h.t, frame, func(gtx layout.Context) { v.draw(gtx) })
	for y := from; y < to; y++ {
		for x := range v.text.cell {
			at := screen.RGBAAt(cell.X+x, cell.Y+y)
			if at == color.RGBA(hex(ink)) {
				return true
			}
		}
	}
	return false
}

// A terminal's tab names what runs in it, and has a dot from when it prints
// out of sight until it is seen.
func TestTabSays(t *testing.T) {
	stand(t, nil)
	p := onPanel(t)
	p.walk([]step{
		{"` c", p.types("`c"), p.lit, "1 >2 + ×"},
		{"sleep 1", p.entered("sleep 1; echo made"), p.lit,
			"1 >2 >sleep + ×"},
		{"` 1, before it ends", p.types("`1"), p.lit, ">1 2 • + ×"},
		{"` 2", p.types("`2"), p.lit, "1 >2 + ×"},
	})
}

// While the panel is hidden, a dot in the window's corner says that a terminal
// there printed. A shell's first prompt is no news.
func TestCorner(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	corner := func() string {
		at := frame.Sub(image.Pt(h.v.text.cell, cellH))
		if h.inked(at, palette.Accent, 0, cellH) {
			return "a dot"
		}
		return ""
	}
	f12 := h.hit(key.NameF12, 0)
	shell := h.pane("shell")
	prompted := func() string { return textOf(screen(shell.term)) }
	h.walk([]step{
		{"the frame, as it starts", nil, prompted, "$"},
		{"its corner", nil, corner, ""},
		{"make, by p %shell", func() { shell.sent(text("echo hi")) },
			corner, "a dot"},
		{"f12, and it is seen", f12, h.seen, shellEye},
		{"f12", f12, corner, ""},
	})
}

// A grey line is under the tab that Tab goes back to.
func TestCame(t *testing.T) {
	stand(t, nil)
	h := started(t, folder(t))
	came := func() string {
		var under []string
		for _, b := range h.v.bars {
			for _, c := range b.chips {
				at := b.area.Min.Add(image.Pt(
					(c.From+1)*h.v.text.cell, 0))
				high := b.area.Dy()
				if b.slot == "view" && h.inked(at,
					palette.Quiet, high-2, high) {
					under = append(under, c.Name)
				}
			}
		}
		return strings.Join(under, " ")
	}
	tab := h.hit(key.NameTab, 0)
	h.walk([]step{
		{"the lens view", nil, came, ""},
		{"the pointer on it", h.onto(h.pane("view"), 8, 8),
			h.seen, viewHidden},
		{"tab", tab, came, "edit"},
		{"tab, back", tab, came, "render"},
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
	v := &window{struck: time.Unix(100, 0)}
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
		gtx := layout.Context{Ops: new(op.Ops),
			Now: v.struck.Add(c.still)}
		if got := v.dark(gtx); got != c.want {
			t.Errorf("still for %v: dark %v, want %v", c.still,
				got, c.want)
		}
	}
}

// The mark of a view back in a terminal's rows, here thirty kept and ten on
// the screen, on an edge forty pixels long: at the foot as it goes back, and
// at the top at the first row.
func TestThumb(t *testing.T) {
	for _, c := range []struct{ kept, rows, back, high, from, to int }{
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
	}
}

// The underline is one line, as long as its word and two pixels thick.
func TestUnderline(t *testing.T) {
	size := image.Pt(8, 4)
	got := pixels(t, size, func(gtx layout.Context) {
		fill(gtx, image.Rectangle{Max: size}, hex(palette.Back))
		underline(gtx, image.Pt(1, size.Y), 6)
	})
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
		n := &outline.Node{ID: id, Kind: "dir"}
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
		got := strings.Join(slices.Sorted(maps.Keys(
			changed(was, c.now))), " ")
		if got != c.want {
			t.Errorf("%q changed, want %q", got, c.want)
		}
	}
}
