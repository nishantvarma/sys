package view

import (
	"slices"
	"strings"
	"testing"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/tty"
)

// note is the canonical case, doc/design/view in small, line n note[n-1]:
// 1 a title, 3 a paragraph, 5 a section, 6 its lead, 7 a row, 8 a section
// of rows 9 and 10, 11 a part holding text alone, 12, 14 a code, 19 to 21
// a list, its second item holding the third, and 23 a table, its lines
// 25 to 27, an address in a cell and a link in another.
var note = []string{
	"view: a program and its view",
	"",
	"A program says what to show, as `lib/view` does.",
	"",
	"Messages",
	"  plain data, a line each",
	"  to the view  draw, ask",
	"Who holds what",
	"  program  the data and the cursor",
	"  between  ideas, by name",
	"Kinds, never looks",
	"  a node says what it is, and never how it looks",
	"",
	"```",
	"type View interface {",
	"    Key() (Key, bool)",
	"}",
	"```",
	"1. draw, the tree, to the view",
	"2) **key**, to the [program](design/view)",
	"   - a click, too",
	"",
	"| view           | draws a kind             |",
	"|----------------|--------------------------|",
	"| `lib/view`     | in runes, as nroff does  |",
	"| gio's window   | in pixels, as troff does |",
	"| the page       | in [html](whatwg.org)    |",
}

var src = strings.Join(note, "\n") + "\n"

// read is text as a tree of kind, by the note reader, the cursor on the
// deepest part at line at, as the lens marks it
// (`cmd/ol/3-tree/03-mark.go`): a row's lead, a table's last cell.
func read(t *testing.T, kind, text string, at int) *outline.Node {
	t.Helper()
	parts, err := outline.Parts(strings.NewReader(text), "/n")
	if err != nil {
		t.Fatal(err)
	}
	var cur *outline.Node
	var mark func(ns []*outline.Node)
	mark = func(ns []*outline.Node) {
		for _, n := range ns {
			if n.ID == outline.At("/n", at) {
				cur = n
			}
			mark(n.Kids)
		}
	}
	mark(parts)
	if cur != nil {
		cur.Cur = true
	}
	return &outline.Node{ID: "/n", Kind: kind, Kids: parts}
}

func drawn(t *testing.T, kind, text string, at, w, h int) *Term {
	t.Helper()
	v := New(nil, "")
	v.In(0, 0, w, h)
	v.Draw(read(t, kind, text, at), "hi", nil)
	return v
}

// shown is the lines a view draws, each its text with the blanks at its
// right dropped.
func shown(v *Term) []string {
	var out []string
	for _, l := range v.Lines() {
		var b strings.Builder
		for _, r := range l {
			b.WriteString(r.Text)
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return out
}

// screen is shown as one text, a line a line, a newline first.
func screen(v *Term) string {
	return "\n" + strings.Join(shown(v), "\n")
}

func run(v *Term, y int, text string) Run {
	for _, r := range v.Lines()[y] {
		if r.Text == text {
			return r
		}
	}
	return Run{}
}

// rows is an outline's rows, a word each: the line it starts on in the
// note, after its caret, and ▌ before the cursor's.
func rows(v *Term) string {
	_, h := v.Size()
	top, _ := v.chrome(h)
	lines, last := shown(v), ""
	var out []string
	for i := top; i < len(v.drew); i++ {
		s := v.drew[i].spots
		if len(s) != 1 || s[0].id == last {
			continue // a blank, a count, or a leaf's later line
		}
		last = s[0].id
		row := strings.TrimPrefix(last, "/n:")
		text := strings.TrimLeft(lines[i], " ▌")
		if c, _, _ := strings.Cut(text, " "); c == "▸" || c == "▾" {
			row = c + row
		}
		if strings.HasPrefix(lines[i], "▌") {
			row = "▌" + row
		}
		out = append(out, row)
	}
	return strings.Join(out, " ")
}

// whole is the note's rows as an outline starts, every part whole; the
// cursor on line 10.
const whole = "1 3 ▾5 6 7 ▾8 9 ▌10 ▾11 12 14 19 ▾20 21 23 25 26 27"

// named shows every part of the note as its names, as h leaves one that
// was whole.
func named(v *Term) {
	for _, p := range []string{"/n", "/n:5", "/n:8", "/n:11", "/n:20"} {
		v.whole[p] = false
	}
}

// TestOutline: with every part shown as its names, a link on a row is
// underlined, a click on it where it points, elsewhere on the row
// nothing.
func TestOutline(t *testing.T) {
	v := drawn(t, "outline", src, 10, 60, 26)
	named(v)
	link := Run{Text: "program", Color: palette.Link, Under: true,
		To: "design/view"}
	if got := run(v, 18, "program"); got != link {
		t.Errorf("the link: %+v, want %+v", got, link)
	}
	for _, c := range []struct {
		x    int
		want string
	}{
		{8, ""},
		{20, "design/view"},
	} {
		if got := v.word(c.x, 18); got != c.want {
			t.Errorf("%d,18: %q, want %q", c.x, got, c.want)
		}
	}
}

// TestWrap: at 26 columns each part's row wraps as its text would: the
// title, a row under what is said of it, an item under its text past its
// sign, a table's head; a code is cut, as set code is.
func TestWrap(t *testing.T) {
	v := drawn(t, "outline", src, 20, 26, 34)
	named(v)
	want := `
 /n : 2) key, to t…
──────────────────────────

    view: a program and
    its view

  ▾ Messages
      to the view  draw,
                   ask

  ▾ Who holds what
      program  the data
               and the
               cursor
      between  ideas, by
               name

  ▸ Kinds, never looks

     type View …  3 lines

    1. draw, the tree,
       to the view

▌ ▾ 2) key, to the
▌      program
      • a click, too

    view  draws   4 lines
    a kind



 hi                 10/12`
	if got := screen(v); got != want {
		t.Errorf("got:%s\nwant:%s", got, want)
	}
}

// TestFold: keys from the start, every part whole, the cursor on line
// at, and the rows after: ← and → show one part less and more, a leaf
// too, and ← on a top part that shows no less is the program's.
func TestFold(t *testing.T) {
	keys := map[rune]tty.Key{'←': {Name: tty.KLeft},
		'→': {Name: tty.KRight}}
	for _, c := range []struct {
		at    int
		keys  string
		heard string // the key or the line the program hears last
		rows  string
	}{
		{10, "", "", whole},
		{3, "", "", "1 ▌3 ▾5 6 7 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{5, "←", "", "1 3 ▌▾5 7 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{5, "←→", "", "1 3 ▌▾5 6 7 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{5, "→", "6", "1 3 ▾5 ▌6 7 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{5, "←←", "", "1 3 ▌▸5 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{5, "←←←", tty.KLeft, "1 3 ▌▸5 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{7, "←", "5", "1 3 ▌▾5 7 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{11, "←", "", "1 3 ▾5 6 7 ▾8 9 10 ▌▸11 14 19 ▾20 21" +
			" 23 25 26 27"},
		{11, "→", "12", "1 3 ▾5 6 7 ▾8 9 10 ▾11 ▌12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{7, "H", "5", "1 ▌▸5 ▸8 ▸11 14 19 ▸20 23"},
		{7, "HL", "", "1 3 ▌▾5 6 7 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{12, "H", "11", "1 ▸5 ▸8 ▌▸11 14 19 ▸20 23"},
		{26, "", "", "1 3 ▾5 6 7 ▾8 9 10 ▾11 12 14 19 ▾20 21" +
			" ▌23 ▌25 ▌26 ▌27"},
	} {
		v := drawn(t, "outline", src, c.at, 60, 40)
		heard := ""
		for _, r := range c.keys {
			k, ok := keys[r]
			if !ok {
				k = tty.Key{Rune: r}
			}
			ev, theirs := v.Handle(k)
			heard = ""
			if theirs {
				at := strings.TrimPrefix(ev.Node, "/n:")
				heard = ev.Name + at
			}
		}
		if got := rows(v); heard != c.heard || got != c.rows {
			t.Errorf("%d %q: heard %q, rows %q; want %q, %q", c.at,
				c.keys, heard, got, c.heard, c.rows)
		}
	}
}

// TestHeading: } goes to the next part that folds among the rows shown, and {
// to the one before, from a part's row to its own head; past the first or the
// last the cursor stays, and the program hears nothing.
func TestHeading(t *testing.T) {
	for _, c := range []struct {
		at          int
		keys, heard string // heard: the row the program hears last
	}{
		{3, "}", "5"},
		{3, "}}", "8"},
		{7, "{", "5"},
		{12, "{", "11"},
		{5, "{", ""},
		{20, "}", ""},
		{7, "H}", "8"},
	} {
		v := drawn(t, "outline", src, c.at, 60, 40)
		heard := ""
		for _, r := range c.keys {
			ev, theirs := v.Handle(tty.Key{Rune: r})
			heard = ""
			if theirs {
				heard = strings.TrimPrefix(ev.Node, "/n:")
			}
		}
		if heard != c.heard {
			t.Errorf("%d %q: heard %q, want %q", c.at, c.keys,
				heard, c.heard)
		}
	}
}

// TestWhole: the outline as it starts, every part whole, as the render
// sets it: text filled, soft, from its column, a row's value hung past
// its name, code every line, a table in columns; the cursor's text lit.
func TestWhole(t *testing.T) {
	v := drawn(t, "outline", src, 12, 36, 42)
	want := `
 /n : a node says what …
────────────────────────────────────

    view: a program and its view

    A program says what to show,
    as lib/view does.

  ▾ Messages
      plain data, a line each

      to the view  draw, ask

  ▾ Who holds what
      program  the data and the
               cursor
      between  ideas, by name

  ▾ Kinds, never looks
▌     a node says what it is, and
▌     never how it looks

     type View interface {
         Key() (Key, bool)
     }

    1. draw, the tree, to the view

  ▾ 2) key, to the program
      • a click, too

    view          draws a kind
    ────────────  ────────────────
    lib/view      in runes, as
                  nroff does
    gio's window  in pixels, as
                  troff does
    the page      in html



 hi                           10/15`
	if got := screen(v); got != want {
		t.Errorf("got:%s\nwant:%s", got, want)
	}
	r := run(v, 19, "node")
	if r.Color != palette.Soft || r.Ground != palette.Bar {
		t.Errorf("the cursor's text: %+v, want soft on the bar", r)
	}
}

// TestFoldBehind: a fold made while the program is behind stays through
// its late draw, the cursor on the part folded.
func TestFoldBehind(t *testing.T) {
	v := drawn(t, "outline", src, 9, 60, 23)
	v.Handle(tty.Key{Name: tty.KDown}) // to line 10
	v.Handle(tty.Key{Name: tty.KLeft}) // up to line 8, folded
	v.Draw(read(t, "outline", src, 10), "hi", nil)
	if got := rows(v); got != "3 ▾5 6 7 ▌▸8 ▾11 12 14" {
		t.Errorf("got %q", got)
	}
}

// TestRight: set lines run to the view's last column but one, however
// wide the view.
func TestRight(t *testing.T) {
	for _, w := range []int{36, 80, 200} {
		if got := (&setter{w: w}).right(); got != w-2 {
			t.Errorf("%d wide: lines end at %d, want %d", w, got,
				w-2)
		}
	}
}

// TestLooks: in the outline as it starts, as TestWhole draws it, an
// address underlined, in the link's colour, in a table's cell too, a
// link's text pointing where it does; a table's head bold, ruled off
// quiet; underline is SGR's 4.
func TestLooks(t *testing.T) {
	v := drawn(t, "outline", src, 12, 36, 42)
	for _, c := range []struct {
		y    int
		text string
		want Run
	}{
		{6, "lib/view", Run{Text: "lib/view",
			Color: palette.Link, Under: true}},
		{31, "view", Run{Text: "view", Color: palette.Fore,
			Bold: true}},
		{32, "────────────", Run{Text: "────────────",
			Color: palette.Quiet}},
		{33, "lib/view", Run{Text: "lib/view",
			Color: palette.Link, Under: true}},
		{37, "html", Run{Text: "html", Color: palette.Link,
			Under: true, To: "whatwg.org"}},
	} {
		if got := run(v, c.y, c.text); got != c.want {
			t.Errorf("%q: %+v, want %+v", c.text, got, c.want)
		}
	}
	if l := v.page("hi")[6].text(); !strings.Contains(l, "\x1b[0;4;") {
		t.Errorf("no underline in %q", l) // the rest is the palette's
	}
}

// TestWord: in the outline as it starts, as TestWhole draws it, a click
// on a part's text set whole says the word under it, an address whole, a
// table's cell's too, and a link where it points; on a row, which a
// click names whole, none, and on the head, whose words are places, none.
func TestWord(t *testing.T) {
	v := drawn(t, "outline", src, 12, 36, 42)
	shown(v)
	for _, c := range []struct {
		x, y int
		want string
	}{
		{8, 5, "program"},
		{7, 6, "lib/view"},
		{14, 6, "lib/view"},
		{16, 6, "does."},
		{6, 33, "lib/view"},
		{19, 33, "in"},
		{22, 37, "whatwg.org"},
		{6, 8, ""},
		{3, 0, ""},
	} {
		if got := v.word(c.x, c.y); got != c.want {
			t.Errorf("%d,%d: %q, want %q", c.x, c.y, got, c.want)
		}
	}
}

// TestHead: the head names the cursor's part, its label cut to half the
// line.
func TestHead(t *testing.T) {
	for _, c := range []struct {
		at, w int
		want  string
	}{
		{10, 40, " /n : between"},
		{3, 36, " /n : A program says wh…"},
	} {
		v := drawn(t, "outline", src, c.at, c.w, 23)
		if got := shown(v)[0]; got != c.want {
			t.Errorf("at %d: %q, want %q", c.at, got, c.want)
		}
	}
}

// TestMarked: an item stands by its number, its text hung past it, a word
// stressed bold; an item holding items stands apart.
func TestMarked(t *testing.T) {
	list := strings.Join(note[18:21], "\n")
	v := drawn(t, "outline", list, 0, 30, 7)
	if got, want := screen(v), `
 /n : 1. draw, the t…
    1. draw, the tree, to
       the view

  ▾ 2) key, to the program
      • a click, too
 hi                       1/3`; got != want {
		t.Errorf("got:%s\nwant:%s", got, want)
	}
	if r := run(v, 4, "key"); !r.Bold {
		t.Errorf("key: %+v, want bold", r)
	}
}

// TestLeaf: on a code, a leaf set whole on its own lines, as it starts,
// ← shows its row, which cuts it short, and → sets it again; a second →
// has no more to show, and a second ←, its part a top one, is the program's.
func TestLeaf(t *testing.T) {
	keys := map[rune]tty.Key{'←': {Name: tty.KLeft},
		'→': {Name: tty.KRight}}
	const row = "▌    type View interface …  3 lines"
	const set = "▌    type View interface {|▌        Key() (Key, bool)|" +
		"▌    }"
	for _, c := range []struct{ keys, want string }{
		{"", set},
		{"←", row},
		{"←→", set},
		{"←→→", set},
		{"←←", row},
	} {
		v := drawn(t, "outline", src, 14, 36, 30)
		for _, r := range c.keys {
			v.Handle(keys[r])
		}
		var on []string // the lines the cursor's row is set on
		for _, l := range shown(v) {
			if strings.HasPrefix(l, "▌") {
				on = append(on, l)
			}
		}
		if got := strings.Join(on, "|"); got != c.want {
			t.Errorf("%q: got %q, want %q", c.keys, got, c.want)
		}
	}
}

// TestLit: a part selected, Sel, as what an act would take, is lit faint
// on the rule's ground, its row and the leaves it holds alike, as the
// cursor's leaf is lit on the bar; a part not selected keeps none.
func TestLit(t *testing.T) {
	n := read(t, "outline", src, 10)
	var sel func(ns []*outline.Node, in bool)
	sel = func(ns []*outline.Node, in bool) {
		for _, k := range ns {
			k.Sel = in || k.ID == "/n:8"
			sel(k.Kids, k.Sel)
		}
	}
	sel(n.Kids, false)
	v := New(nil, "")
	v.In(0, 0, 36, 42)
	v.Draw(n, "hi", nil)
	for _, c := range []struct {
		y            int
		text, ground string
	}{
		{8, "Messages", ""},
		{13, "Who holds what", palette.Rule},
		{14, "program", palette.Rule},
		{16, "between", palette.Bar},
	} {
		if r := run(v, c.y, c.text); r.Text != c.text ||
			r.Ground != c.ground {
			t.Errorf("%s: %+v, want it on %q", c.text, r, c.ground)
		}
	}
}

// TestFolder: a folder, design in small, two files, a note and the
// canonical note, reads as all its files hold, each whole.
func TestFolder(t *testing.T) {
	const text = "keys: a plain editor's\n\nA key means one thing.\n\n" +
		"The name is the message\n  a view names a key\n"
	second, err := outline.Parts(strings.NewReader(text), "/k")
	if err != nil {
		t.Fatal(err)
	}
	folder := func(at int) *outline.Node {
		files := []*outline.Node{
			{ID: "/k", Kind: "file", Text: "keys", Kids: second},
			{ID: "/n", Kind: "file", Text: "view",
				Kids: read(t, "", src, at).Kids},
		}
		return &outline.Node{ID: "/d", Kind: "outline", Kids: files}
	}
	for _, c := range []struct {
		at         int
		keys, want string
	}{
		{10, "", "▾/k /k:1 /k:3 ▾/k:5 /k:6 ▾/n " + whole},
	} {
		v := New(nil, "")
		v.In(0, 0, 60, 60)
		v.Draw(folder(c.at), "hi", nil)
		for _, r := range c.keys {
			v.Handle(tty.Key{Rune: r})
		}
		if got := rows(v); got != c.want {
			t.Errorf("%d %q: got %q, want %q", c.at, c.keys, got,
				c.want)
		}
	}
}

// TestLine: the lines of a text no reader knows are set as written, their
// spaces kept and a long one cut at the edge, as a diff's are.
func TestLine(t *testing.T) {
	n := &outline.Node{ID: "/n", Kind: "text", Kids: []*outline.Node{
		{ID: "/n:1", Kind: "line", Text: "name    size"},
		{ID: "/n:2", Kind: "line",
			Text: "view     12   a long line cut here"}}}
	v := New(nil, "")
	v.In(0, 0, 24, 6)
	v.Draw(n, "", nil)
	want := []string{"  name    size", "  view     12   a long…"}
	if got := shown(v)[1:3]; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
