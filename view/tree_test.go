package view

import (
	"strings"
	"testing"

	"sys/outline"
	"sys/tty"
)

// note is the canonical case, design/view in small, line n note[n-1]:
// 1 a title, 3 a paragraph, 5 a section, 6 its lead, 7 a row, 8 a section
// of rows 9 and 10, 11 a part holding text alone, 12, 14 a code, 19 to 21
// a list, its second item holding the third, and 23 a table, its lines
// 25 to 27, an address in a cell and a link in another.
var note = []string{
	"view: a program and its view",
	"",
	"A program says what to show, as `view/term.go` does.",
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
	"| `view/term.go` | in runes, as nroff does  |",
	"| gio's window   | in pixels, as troff does |",
	"| the page       | in [html](whatwg.org)    |",
}

// src is the note as its text.
var src = strings.Join(note, "\n") + "\n"

// read is text as a tree of kind, by the note reader, the cursor on the
// deepest part at line at, as the lens marks it
// (`studio/4-lens/15-mark.go`): a row's lead, a table's last cell.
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

// drawn is text read and drawn in a view w by h.
func drawn(t *testing.T, kind, text string, at, w, h int) *Term {
	t.Helper()
	v := New(nil, "")
	v.In(0, 0, w, h)
	v.Draw(read(t, kind, text, at), "hi", nil)
	return v
}

// shown is the lines a view draws, each its text, its blanks at the right
// let go.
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

// run is the run of text on line y as the view draws it.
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

// TestOutline: the outline as it starts, every part unfolded to its
// names, its text folded; a link on a row underlined, a click on it where
// it points, elsewhere on the row nothing.
func TestOutline(t *testing.T) {
	v := drawn(t, "outline", src, 10, 60, 26)
	want := `
 /n : between                                     t  layout
────────────────────────────────────────────────────────────

 rows  thumbs

    view: a program and its view

  ▾ Messages
      to the view  draw, ask

  ▾ Who holds what
      program  the data and the cursor
▌     between  ideas, by name

  ▸ Kinds, never looks

     type View interface { …                        3 lines

    1. draw, the tree, to the view

  ▾ 2) key, to the program
      • a click, too

    view  draws a kind                              4 lines

 hi                                                    6/12`
	if got := screen(v); got != want {
		t.Errorf("got:%s\nwant:%s", got, want)
	}
	link := Run{Text: "program", Color: tty.Link, Under: true,
		To: "design/view"}
	if got := run(v, 20, "program"); got != link {
		t.Errorf("the link: %+v, want %+v", got, link)
	}
	for _, c := range []struct {
		x    int
		want string
	}{
		{8, ""},
		{20, "design/view"},
	} {
		if got := v.word(c.x, 20); got != c.want {
			t.Errorf("%d,20: %q, want %q", c.x, got, c.want)
		}
	}
}

// TestFold: keys from the start, the cursor on line at, and the rows
// after: ← and → show one part less and more, e c o z every part.
func TestFold(t *testing.T) {
	keys := map[rune]tty.Key{'←': {Name: tty.KLeft},
		'→': {Name: tty.KRight}}
	for _, c := range []struct {
		at    int
		keys  string
		heard string // the key or the line the program hears last
		rows  string
	}{
		{10, "", "", "1 ▾5 7 ▾8 9 ▌10 ▸11 14 19 ▾20 21 23"},
		{3, "", "", "▌1 ▾5 7 ▾8 9 10 ▸11 14 19 ▾20 21 23"},
		{5, "←", "", "1 ▌▸5 ▾8 9 10 ▸11 14 19 ▾20 21 23"},
		{5, "←→", "", "1 ▌▾5 7 ▾8 9 10 ▸11 14 19 ▾20 21 23"},
		{5, "→", "", "1 ▌▾5 6 7 ▾8 9 10 ▸11 14 19 ▾20 21 23"},
		{5, "→→", "6", "1 ▾5 ▌6 7 ▾8 9 10 ▸11 14 19 ▾20 21 23"},
		{5, "→→←", "5", "1 ▌▾5 7 ▾8 9 10 ▸11 14 19 ▾20 21 23"},
		{7, "←", "5", "1 ▌▸5 ▾8 9 10 ▸11 14 19 ▾20 21 23"},
		{5, "←←", "1", "▌1 ▸5 ▾8 9 10 ▸11 14 19 ▾20 21 23"},
		{11, "→", "", "1 ▾5 7 ▾8 9 10 ▌▾11 12 14 19 ▾20 21 23"},
		{11, "→→", "12", "1 ▾5 7 ▾8 9 10 ▾11 ▌12 14 19 ▾20 21 23"},
		{26, "", "", "1 ▾5 7 ▾8 9 10 ▸11 14 19 ▾20 21 ▌23"},
		{10, "e", "", "1 3 ▾5 6 7 ▾8 9 ▌10 ▾11 12 14 19 ▾20 21" +
			" 23 25 26 27"},
		{10, "c", "8", "1 ▸5 ▌▸8 ▸11 14 19 ▸20 23"},
		{10, "co", "", "1 ▾5 7 ▌▾8 9 10 ▸11 14 19 ▾20 21 23"},
		{10, "z", "", "1 ▸5 ▾8 9 ▌10 ▸11 14 19 ▸20 23"},
		{10, "t→", "11", ""}, // as thumbs, a card on, and no rows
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

// TestWhole: e sets every part whole, as the render sets it: text filled,
// soft, from its column, a row's value hung past its name, code every
// line, a table in columns; the cursor's text lit.
func TestWhole(t *testing.T) {
	v := drawn(t, "outline", src, 12, 36, 42)
	v.Handle(tty.Key{Rune: 'e'})
	want := `
 /n : a node says what …
────────────────────────────────────

 rows  thumbs

    view: a program and its view

    A program says what to show,
    as view/term.go does.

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
    view/term.go  in runes, as
                  nroff does
    gio's window  in pixels, as
                  troff does
    the page      in html

 hi                           10/15`
	if got := screen(v); got != want {
		t.Errorf("got:%s\nwant:%s", got, want)
	}
	r := run(v, 21, "node")
	if r.Color != tty.Soft || r.Ground != tty.Bar {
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
	if got := rows(v); got != "1 ▾5 7 ▌▸8 ▸11 14 19 ▾20 21" {
		t.Errorf("got %q", got)
	}
}

// TestDoc: the note set for the eye: prose filled, a row's value beside
// its name, code on the panel, an item's text hung past its mark, a table
// in columns, its head ruled off, its last column filled beside the rest
// when the view is too narrow.
func TestDoc(t *testing.T) {
	v := drawn(t, "doc", src, 10, 36, 44)
	want := `
 /n : between
────────────────────────────────────

  view: a program and its view
  ────────────────────────────

  A program says what to show, as
  view/term.go does.

  Messages
  ────────
    plain data, a line each

    to the view  draw, ask

  Who holds what
  ──────────────
    program  the data and the
             cursor
▌   between  ideas, by name

  Kinds, never looks
  ──────────────────
    a node says what it is, and
    never how it looks

   type View interface {
       Key() (Key, bool)
   }

  1. draw, the tree, to the view

  2) key, to the program
    • a click, too

  view          draws a kind
  ────────────  ──────────────────
  view/term.go  in runes, as nroff
                does
  gio's window  in pixels, as
                troff does
  the page      in html

 hi`
	if got := screen(v); got != want {
		t.Errorf("got:%s\nwant:%s", got, want)
	}
}

// TestMeasure: past the measure a wider view sets the doc no wider.
func TestMeasure(t *testing.T) {
	body := func(w int) string {
		return strings.Join(shown(drawn(t, "doc", src, 10, w, 36))[3:],
			"\n")
	}
	if a, b := body(80), body(120); a != b {
		t.Errorf("80 wide:\n%s\n120 wide:\n%s", a, b)
	}
}

// TestDocLooks: an address underlined, in the link's colour, in a table's
// cell too, a link's text pointing where it does; a row's name bold, and a table's head, ruled off quiet; the
// cursor's part on the bar; underline is SGR's 4.
func TestDocLooks(t *testing.T) {
	v := drawn(t, "doc", src, 10, 36, 44)
	for _, c := range []struct {
		y    int
		text string
		want Run
	}{
		{7, "view/term.go", Run{Text: "view/term.go", Color: tty.Link,
			Under: true}},
		{17, "program", Run{Text: "program", Color: tty.Fore,
			Bold: true}},
		{19, "between", Run{Text: "between", Color: tty.Fore,
			Ground: tty.Bar, Bold: true}},
		{35, "view", Run{Text: "view", Color: tty.Fore, Bold: true}},
		{36, "────────────", Run{Text: "────────────",
			Color: tty.Quiet}},
		{37, "view/term.go", Run{Text: "view/term.go", Color: tty.Link,
			Under: true}},
		{41, "html", Run{Text: "html", Color: tty.Link, Under: true,
			To: "whatwg.org"}},
	} {
		if got := run(v, c.y, c.text); got != c.want {
			t.Errorf("%q: %+v, want %+v", c.text, got, c.want)
		}
	}
	if l := v.page("hi")[7].text(); !strings.Contains(l, "\x1b[0;4;") {
		t.Errorf("no underline in %q", l) // the rest is the palette's
	}
}

// TestDocWord: a click on a doc's part says the word under it, an address
// whole, a table's cell's too, and a link where it points; on the head, whose words are places, none.
func TestDocWord(t *testing.T) {
	v := drawn(t, "doc", src, 10, 36, 44)
	shown(v)
	for _, c := range []struct {
		x, y int
		want string
	}{
		{4, 6, "program"},
		{4, 7, "view/term.go"},
		{13, 7, "view/term.go"},
		{15, 7, "does."},
		{4, 37, "view/term.go"},
		{17, 41, "in"},
		{20, 41, "whatwg.org"},
		{3, 0, ""},
	} {
		if got := v.word(c.x, c.y); got != c.want {
			t.Errorf("%d,%d: %q, want %q", c.x, c.y, got, c.want)
		}
	}
}

// TestDocScroll: g and G go to the doc's first and last page, and a line
// down shows the next line, the page's last a count of those below.
func TestDocScroll(t *testing.T) {
	v := drawn(t, "doc", src, 10, 36, 12)
	shown(v) // drawn once, at the cursor
	for _, c := range []struct {
		key  tty.Key
		want string
	}{
		{tty.Key{Rune: 'g'}, `
  view: a program and its view
  ────────────────────────────

  A program says what to show, as
  view/term.go does.

 +33`},
		{tty.Key{Name: tty.KDown}, `
  ────────────────────────────

  A program says what to show, as
  view/term.go does.

  Messages
 +32`},
		{tty.Key{Rune: 'G'}, `
  view          draws a kind
  ────────────  ──────────────────
  view/term.go  in runes, as nroff
                does
  gio's window  in pixels, as
                troff does
  the page      in html`},
	} {
		v.Handle(c.key)
		got := "\n" + strings.Join(shown(v)[3:10], "\n")
		if got != c.want {
			t.Errorf("%s:%s\nwant:%s", c.key.Token(), got, c.want)
		}
	}
}

// TestDocSeek: a doc shows the cursor's part from the first line of the
// block above it, the doc's top a block's first line too; on a table's
// line, its cell, the line lit and the table shown from its head.
func TestDocSeek(t *testing.T) {
	for _, c := range []struct {
		at, w, h int
		want     string
	}{
		{3, 36, 12, `
  view: a program and its view
  ────────────────────────────

▌ A program says what to show, as
▌ view/term.go does.

 +33`},
		{12, 30, 14, `
  Who holds what
  ──────────────
    program  the data and
             the cursor
    between  ideas, by name

▌ Kinds, never looks
▌ ──────────────────
 +21`},
		{26, 36, 12, `
  view          draws a kind
  ────────────  ──────────────────
  view/term.go  in runes, as nroff
                does
▌ gio's window  in pixels, as
▌               troff does
  the page      in html`},
	} {
		v := drawn(t, "doc", src, c.at, c.w, c.h)
		got := "\n" + strings.Join(shown(v)[3:c.h-2], "\n")
		if got != c.want {
			t.Errorf("at %d:%s\nwant:%s", c.at, got, c.want)
		}
	}
}

// TestHead: the head names the cursor's part, its label cut to half the
// line, and, while the view lays out rows, its key.
func TestHead(t *testing.T) {
	for _, c := range []struct {
		kind  string
		at, w int
		want  string
	}{
		{"outline", 10, 40, " /n : between                 t  layout"},
		{"doc", 10, 36, " /n : between"},
		{"doc", 3, 36, " /n : A program says wh…"},
	} {
		v := drawn(t, c.kind, src, c.at, c.w, 23)
		if got := shown(v)[0]; got != c.want {
			t.Errorf("%s at %d: %q, want %q", c.kind, c.at, got,
				c.want)
		}
	}
}

// TestMarked: an item stands by its number, its text hung past it, a word
// stressed bold; an item holding items stands apart; the outline's row
// says the number too.
func TestMarked(t *testing.T) {
	list := strings.Join(note[18:21], "\n")
	doc := drawn(t, "doc", list, 0, 30, 7)
	if got, want := screen(doc), `
 /n
  1. draw, the tree, to the
     view

  2) key, to the program
    • a click, too
 hi`; got != want {
		t.Errorf("doc:%s\nwant:%s", got, want)
	}
	if r := run(doc, 4, "key"); !r.Bold {
		t.Errorf("key: %+v, want bold", r)
	}
	rows := drawn(t, "outline", list, 0, 30, 6)
	if got, want := screen(rows), `
 /n : 1. draw, the t…
    1. draw, the tree, to th…

  ▾ 2) key, to the program
      • a click, too
 hi                       1/3`; got != want {
		t.Errorf("outline:%s\nwant:%s", got, want)
	}
}

// TestDocDeclared: a declaration stands on the panel, its name bold, its
// doc hung four columns under it, the summary bright and the rest soft.
func TestDocDeclared(t *testing.T) {
	src := "package view\n\n// Key reads the next key.\n//\n" +
		"// The view does what is its own.\nfunc Key() {}\n"
	parts, err := outline.Go(strings.NewReader(src), "view.go")
	if err != nil {
		t.Fatal(err)
	}
	v := New(nil, "")
	v.In(0, 0, 40, 9)
	v.Draw(&outline.Node{ID: "view.go", Kind: "doc", Kids: parts}, "", nil)
	if got, want := screen(v), `
 view.go
  package view
  ────────────

  func Key()
      Key reads the next key.

      The view does what is its own.
`; got != want {
		t.Errorf("got:%s\nwant:%s", got, want)
	}
	for _, c := range []struct {
		y    int
		text string
		want Run
	}{
		{4, "Key", Run{Text: "Key", Color: tty.Fore, Ground: tty.Panel,
			Bold: true}},
		{5, "reads", Run{Text: "reads", Color: tty.Fore}},
		{7, "does", Run{Text: "does", Color: tty.Soft}},
	} {
		if got := run(v, c.y, c.text); got != c.want {
			t.Errorf("%q: %+v, want %+v", c.text, got, c.want)
		}
	}
}
