package view

import (
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/format"
	"sys/lib/outline"
	"sys/lib/tty"
)

// note is the canonical case, doc/design/view.md in small, line n note[n-1]:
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
	"| sys's window   | in pixels, as troff does |",
	"| the page       | in [html](whatwg.org)    |",
}

// list is the folder case, as fm sends one: sys's top level, the cursor on
// its entry cur.
func list(cur int) *outline.Node {
	n := &outline.Node{ID: "/sys", Kind: "folder", Text: "sys"}
	for i, name := range []string{"design", "ed", "fm", "fr", "view",
		"README"} {
		n.Kids = append(n.Kids, &outline.Node{ID: "/sys/" + name,
			Text: name, Kind: "folder", Cur: i == cur})
	}
	n.Kids[5].Kind = "file"
	return n
}

// read is the lines of a note as an outline, by the note reader, the cursor
// on the deepest part at line at, as the lens marks it
// (`cmd/ol/3-tree/03-mark.go`): a row's lead, a table's last cell.
func read(t *testing.T, rows []string, at int) *outline.Node {
	t.Helper()
	parts, err := format.Parts(strings.NewReader(text(rows...)), "/n")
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
	return &outline.Node{ID: "/n", Kind: "outline", Kids: parts}
}

// drawn is a view of n, w by h, its foot saying hi.
func drawn(n *outline.Node, w, h int) *Term {
	v := New(nil, "")
	v.In(w, h)
	v.Draw(n, "hi", nil)
	return v
}

// names shows every part of the note as its names, as h leaves one that was
// whole.
func names(v *Term) *Term {
	for _, p := range []string{"/n", "/n:5", "/n:8", "/n:11", "/n:20"} {
		v.whole[p] = false
	}
	return v
}

// pressed is what the program hears of the last of these keys, a rune each:
// a key's name, or the row the cursor went to, by its line in the note; ""
// when it hears nothing.
func pressed(v *Term, keys string) string {
	arrows := map[rune]tty.Key{'←': {Name: tty.KLeft},
		'→': {Name: tty.KRight}, '↑': {Name: tty.KUp},
		'↓': {Name: tty.KDown}}
	heard := ""
	for _, r := range keys {
		k, ok := arrows[r]
		if !ok {
			k = tty.Key{Rune: r}
		}
		ev, theirs := v.Handle(k)
		heard = ""
		if theirs {
			heard = ev.Name + strings.TrimPrefix(ev.Node, "/n:")
		}
	}
	return heard
}

// clicked is what the program hears of button b pressed on cell x, y, as
// pressed says it.
func clicked(v *Term, b, x, y int) string {
	ev, theirs := v.Handle(tty.Key{Name: tty.KMouse, Button: b, X: x + 1,
		Y: y + 1})
	if !theirs {
		return ""
	}
	return ev.Name + ev.Node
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

// rows is an outline's rows, a word each: the line it starts on in the note,
// after its caret, and ▌ before the cursor's.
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

// same is that v draws want, a line a line, which starts with a newline.
func same(t *testing.T, v *Term, want string) {
	t.Helper()
	if got := NL + strings.Join(shown(v), NL); got != want {
		t.Errorf("got:%s\nwant:%s", got, want)
	}
}

// place is the cell where text is drawn first; for "", the first blank row.
func place(t *testing.T, v *Term, text string) (x, y int) {
	t.Helper()
	for y, l := range shown(v) {
		before, _, ok := strings.Cut(l, text)
		if ok && (text != "" || l == "") {
			return tty.Width(before), y
		}
	}
	t.Fatalf("%q is not drawn", text)
	return 0, 0
}

// run is how text is drawn in the first line that holds line.
func run(t *testing.T, v *Term, line, text string) Run {
	t.Helper()
	_, y := place(t, v, line)
	for _, r := range v.Lines()[y] {
		if r.Text == text {
			return r
		}
	}
	t.Fatalf("%q is no run of the line of %q", text, line)
	return Run{}
}

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }
