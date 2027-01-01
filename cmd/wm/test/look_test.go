package main

import (
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/desk"
	"sys/lib/look"
	"sys/lib/tree"
	"sys/lib/vt"
)

// The names of a group stand in a row on its band, each where the desk has it,
// all soft on the ground but the one that shows, which is bold on grey, and
// white where it has the eye.
func TestNamed(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("view  = read", "  edit    cat",
		"  read  cat"))
	g := h.group("view")
	got, want := image.NewRGBA(h.v.pic.Rect), image.NewRGBA(h.v.pic.Rect)
	h.v.names(got, g)
	fill(want, h.v.band(g), hex(look.Back))
	row := (&strip{}).
		add(" view  edit ", look.Soft, look.Back, false).
		add(" read ", look.Fore, look.Bar, true).
		pad(g.At.W-9, look.Back).
		add(" –  ⛶  × ", look.Soft, look.Back, false)
	h.v.line(want, row, h.v.body(g.At).Min)
	if !slices.Equal(got.Pix, want.Pix) {
		t.Errorf("they are not drawn as %+v", row.runs)
	}
}

// The line around a group is two pixels wide, and stands a letter outside what
// is in it, or 5 pixels above and below, in the ground, of which two that a
// shape pours have as much between them. It is blue around the one with the
// eye, grey around the group before, and else at rest. Between two tabs is a
// grey one, of one pixel, in the
// middle of what parts them; and that around a group in a group begins with
// its tag.
func TestLines(t *testing.T) {
	among := text("= _ / _ | _", "log  cat", "work  cat", "page  cat")
	apart := text("log  10,5 40x10  cat", "work  60,5 40x10  cat")
	tabs := text("log  = one | two / page", "  one  cat", "  two  cat",
		"  page  cat")
	deep := text("log", "  work", "    one  cat")
	for _, c := range []struct {
		what, text, eye string
		from, to        image.Point // where the ground has no dots
		met             string
	}{
		{"from the left", among, "work", image.Pt(0, 101),
			image.Pt(18, 101), "9 before2 7"},
		{"to the right", among, "work", image.Pt(1476, 101),
			image.Pt(1500, 101), "7 before2 15"},
		{"from the top", among, "work", image.Pt(701, 0),
			image.Pt(701, 20), "15 before2 3"},
		{"to the bottom row", among, "work", image.Pt(301, 760),
			image.Pt(301, 780), "3 blue2 15"},
		{"between two above one another", among, "work",
			image.Pt(301, 380), image.Pt(301, 400),
			"3 before2 10 blue2 3"},
		{"between two beside one another", among, "work",
			image.Pt(729, 501), image.Pt(756, 501),
			"7 blue2 9 rest2 7"},
		{"between two by hand", apart, "work", image.Pt(450, 201),
			image.Pt(540, 201), "7 before2 72 blue2 7"},
		{"under a tag", tabs, "log/one", image.Pt(701, 20),
			image.Pt(701, 380), "360"},
		{"between two tabs", tabs, "log/one", image.Pt(729, 101),
			image.Pt(756, 101), "13 grey1 13"},
		{"above one another", tabs, "log/one", image.Pt(301, 380),
			image.Pt(301, 400), "10 grey1 9"},
		{"the group before", among, "page work", image.Pt(729, 501),
			image.Pt(756, 501), "7 blue2 9 before2 7"},
		{"in a group", deep, "log/work/one", image.Pt(701, 20),
			image.Pt(701, 100), "20 blue2 58"},
	} {
		stand(t, nil)
		h := opened(t, t.TempDir(), c.text)
		for _, eye := range strings.Fields(c.eye) {
			has := func() string { return h.s.eye.run.Path() }
			h.walk([]step{{c.what, h.asks("go", eye), has, eye}})
		}
		colours := map[color.NRGBA]string{hex(look.Focus): "blue",
			hex(look.Faint): "before", hex(look.Bar): "rest",
			hex(look.Quiet): "grey"}
		by := image.Pt(1, 0)
		if c.from.X == c.to.X {
			by = image.Pt(0, 1)
		}
		var met []string
		was, n := "", 0
		for p := c.from; ; p, n = p.Add(by), n+1 {
			is := colours[color.NRGBA(h.v.pic.RGBAAt(p.X, p.Y))]
			if n > 0 && (is != was || p == c.to) {
				met, n = append(met, was+strconv.Itoa(n)), 0
			}
			if was = is; p == c.to {
				break
			}
		}
		if got := strings.Join(met, " "); got != c.met {
			t.Errorf("%s: %q, want %q", c.what, got, c.met)
		}
	}
}

// speaks is a terminal in which a shell says the lines that it is given.
const speaks = `sh -c 'while read l; do printf "\033]133;$l\a"; done'`

// cues is what the picture says of the groups that show: the colour of the
// line around each, of its name in the bottom row, and of the names on its
// tag that have one. The edge of a letter has colours of its own, which leave
// grey over all of it.
func (h *rig) cues() string {
	is := func(at image.Rectangle) string {
		var r, g, b int
		for y := at.Min.Y; y < at.Max.Y; y++ {
			for x := at.Min.X; x < at.Max.X; x++ {
				c := h.v.pic.RGBAAt(x, y)
				r, g, b = r+int(c.R), g+int(c.G), b+int(c.B)
			}
		}
		most := max(r, g, b) * 9 / 10
		switch {
		case r < most && g < most:
			return "blue"
		case g < most && b < most:
			return "red"
		case r < most && b < most:
			return "green"
		}
		return "grey"
	}
	dot := image.Pt(1, 1)
	cell, out := image.Pt(h.v.text.cell, cellH), []string{}
	for _, g := range h.s.screen.Kids {
		if g.Kids == nil || !g.Shows() {
			continue
		}
		name := g.Line.Name
		low := h.named("", name).Sub(cell.Div(2))
		line := h.v.frame(g).Min
		s := []string{name,
			is(image.Rectangle{Min: line, Max: line.Add(dot)}),
			is(image.Rectangle{Min: low, Max: low.Add(image.Pt(
				len([]rune(name))*cell.X, cell.Y))})}
		for _, w := range h.v.tag(g) {
			from := h.named(name, w.Text).Sub(cell.Div(2))
			n := len([]rune(w.Text))
			c := is(image.Rectangle{Min: from, Max: from.Add(
				image.Pt(n*cell.X, cell.Y))})
			after := h.v.pic.RGBAAt(from.X+n*cell.X+3,
				from.Y+cellH/2)
			if !slices.Contains([]color.NRGBA{hex(look.Bar),
				hex(look.Back)}, color.NRGBA(after)) {
				c = "dot"
			}
			if c != "grey" {
				s = append(s, w.Text+":"+c)
			}
		}
		out = append(out, strings.Join(s, " "))
	}
	return strings.Join(out, ", ")
}

// What a tab says is a colour on its name, on the line around its group and on
// that group's name in the bottom row, of two that say one the red, and on the
// line blue goes before both; or it is a dot after its name. A command that
// ended says it, till the eye is there or another begins, and an ed with text
// unsaved.
func TestCues(t *testing.T) {
	stand(t, nil)
	h := opened(t, folder(t), text("= log | view", "log  = one",
		"  one  "+speaks, "  two  "+speaks, "view  = edit",
		"  edit  ed arch.txt"))
	says := func(name, said string) func() {
		return h.asks("type", "-y", name, said+NL)
	}
	eye := func(name string) func() { return h.asks("go", name) }
	h.walk([]step{
		{"both have run", eye("two"), h.cues,
			"log blue grey, view grey grey"},
		{"the eye on ed", eye("edit"), h.cues,
			"log grey grey, view blue grey"},
		{"a first prompt", says("two", "D;1"), h.cues,
			"log grey grey, view blue grey"},
		{"a command runs", says("two", "C"), h.cues,
			"log grey grey, view blue grey"},
		{"it fails", says("two", "D;2"), h.cues,
			"log red red two:red, view blue grey"},
		{"a prompt after none", says("two", "D;0"), h.cues,
			"log red red two:red, view blue grey"},
		{"one that is away ends well",
			says("one", "D"+NL+"C"+NL+"D;0"), h.cues,
			"log red red one:green two:red, view blue grey"},
		{"fr names", h.asks("names"), h.answered, lines(
			"%one: sh log before ended 0",
			"%two: sh log shown ended 2", "%edit: ed view keys")},
		{"another begins", says("two", "C"), h.cues,
			"log green green one:green, view blue grey"},
		{"the eye goes there", eye("one"), h.cues,
			"log blue grey, view grey grey"},
		{"it fails beside the eye", says("two", "D;1"), h.cues,
			"log blue red two:red, view grey grey"},
		{"one fails under it", says("one", "C"+NL+"D;1"), h.cues,
			"log blue red two:red, view grey grey"},
		{"the eye on ed again", eye("edit"), h.cues,
			"log red red two:red, view blue grey"},
		{"text that is not saved", h.types("omore"), h.cues,
			"log red red two:red, view blue grey edit:dot"},
		{"fr names", h.asks("names"), h.answered, lines(
			"%one: sh log shown", "%two: sh log before ended 1",
			"%edit: ed view keys unsaved")},
	})
}

// Where you are, a name is in the colour of the text: the group with the eye,
// a group in that, and the tab. Any other is softer, and so is the sign fm.
func TestBottom(t *testing.T) {
	stand(t, nil)
	h := opened(t, t.TempDir(), text("= page | fm", "page  = one | sub",
		"  one  cat", "  sub", "    two  cat", "fm  cat"))
	white := func(group string) func() string {
		return func() string {
			on, cell := h.group(group), h.v.text.cell
			out, top := []string{}, h.v.body(on.At).Min
			for _, w := range h.v.tag(on) {
				for i := range len(w.Text) * cell * cellH {
					c := h.v.pic.RGBAAt(
						top.X+w.X*cell+i/cellH,
						top.Y+i%cellH)
					if color.NRGBA(c) == hex(look.Fore) {
						out = append(out, w.Text)
						break
					}
				}
			}
			return strings.Join(out, " ")
		}
	}
	two := h.asks("go", "page/sub/two")
	h.walk([]step{
		{"the eye on page", two, white(""), "page"},
		{"on its tag the group in it", two, white("page"), "sub"},
		{"and there the tab", two, white("page/sub"), "two"},
		{"and on fm", h.asks("go", "fm"), white(""), "fm"},
	})
}

// A tag is on the ground of what is under it, and so is the bottom row, as
// wide as the window, but for the grey under the group with the eye. What is
// wrong with a text stands there instead, however high the window is by then.
func TestBand(t *testing.T) {
	stand(t, nil)
	log, wrong := text("log  10,5 40x10  cat"), "= log"
	h := opened(t, t.TempDir(), log)
	for _, c := range []struct {
		what, text string
		high, x, y int
		want       string
	}{
		{"under the upper line", log, 800, 83, 97, look.Back},
		{"among the names", log, 800, 360, 101, look.Back},
		{"by the right line", log, 800, 456, 119, look.Back},
		{"under the left end", log, 800, 83, 120, look.Back},
		{"under the right end", log, 800, 456, 120, look.Back},
		{"the bottom row, where you are", log, 800, 0, 780,
			look.Bar},
		{"after it", log, 800, 40, 780, look.Bar},
		{"its last pixel", log, 800, 1499, 799, look.Back},
		{"what is wrong", wrong, 800, 0, 780, look.Back},
		{"in a higher window", wrong, 900, 0, 880, look.Back},
		{"over that", wrong, 900, 0, 780, look.Quiet},
	} {
		h.writes(c.text)()
		h.size.Y = c.high
		h.draw()
		got := color.NRGBA(h.v.pic.RGBAAt(c.x, c.y))
		if got != hex(c.want) {
			t.Errorf("%s: %v, want %v", c.what, got, hex(c.want))
		}
	}
}

// Where no group is there are grey dots, one pixel in eight, over and over.
func TestGround(t *testing.T) {
	on := image.NewRGBA(image.Rect(0, 0, 10, 6))
	ground(on)
	var got []string
	for y := range 6 {
		row := ""
		for x := range 10 {
			switch color.NRGBA(on.RGBAAt(x, y)) {
			case hex(look.Quiet):
				row += "#"
			case hex(look.Back):
				row += "."
			}
		}
		got = append(got, row)
	}
	want := []string{"#...#...#.", "..........", "..#...#...",
		"..........", "#...#...#.", ".........."}
	if !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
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
	one := desk.Run{Group: "shell"}
	type but []func(*window, *program)
	still := func(v *window, _ *program) {
		v.moved = v.moved.Add(-500 * time.Millisecond)
	}
	off := func(v *window, _ *program) { v.at.X = 0 }
	held := func(v *window, p *program) { v.held = p }
	slides := func(v *window, _ *program) { v.slides = true }
	another := func(v *window, _ *program) { v.held = &program{} }
	beside := func(v *window, _ *program) {
		v.s.programs[0] = &program{run: one}
	}
	cleared := func(_ *window, p *program) { p.term.Clear() }
	back := func(_ *window, p *program) { p.term.Scroll(1) }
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
		p := &program{run: one, term: vt.New(20, 2, nil), cols: 20,
			high: 2}
		p.term.Write([]byte(strings.Repeat("a line"+CRLF, 2) + both))
		d, err := desk.Read("shell  $SHELL", "")
		if err != nil {
			t.Fatal(err)
		}
		s := &host{programs: []*program{p}, eye: p}
		s.screen, _ = d.Lay(24, 6)
		v := &window{s: s, text: &typeface{cell: cell},
			moved: time.Now(), at: image.Pt(22*cell-1, 2*cellH+5)}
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
	rows, blue := "", color.RGBA(hex(look.Accent))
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
	folder := func(id string, rows ...string) *tree.Node {
		n := &tree.Node{ID: id, Kind: "folder"}
		for _, r := range rows {
			name, facts, _ := strings.Cut(r, " ")
			n.Kids = append(n.Kids, &tree.Node{ID: name,
				Tags: []string{facts}})
		}
		return n
	}
	was := folder("design", "arch.txt 146  1m", "messages   0 now")
	for _, c := range []struct {
		now  *tree.Node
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
