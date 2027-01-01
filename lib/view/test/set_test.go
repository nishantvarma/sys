package view

import (
	"slices"
	"strings"
	"testing"

	"sys/lib/look"
	"sys/lib/tree"
)

// TestRight: set lines run to the view's last column but one, however wide
// the view.
func TestRight(t *testing.T) {
	for _, w := range []int{36, 80, 200} {
		if got := (&setter{w: w}).right(); got != w-2 {
			t.Errorf("%d wide: lines end at %d, want %d", w, got,
				w-2)
		}
	}
}

// TestWhole: the outline as it starts, every part whole, as read sets
// it: text filled from its column, a row's value hung past its name, code
// every line, a table in columns.
func TestWhole(t *testing.T) {
	same(t, drawn(read(t, note, 12), 36, 42), `
 /n : Kinds, never looks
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
    sys's window  in pixels, as
                  troff does
    the page      in html



 hi                           10/15`)
}

// TestLooks: in the outline as it starts, an address is underlined, in the
// link's colour, in a table's cell too, pointing to itself, and a link's text
// where that does; a word stressed is bold, and so is a table's head, ruled
// off quiet; the cursor's text is soft, on the bar.
func TestLooks(t *testing.T) {
	v := drawn(read(t, note, 12), 36, 42)
	for _, c := range []struct {
		line string
		want Run
	}{
		{"as lib/view does.", Run{Text: "lib/view",
			Color: look.Link, Under: true, To: "lib/view"}},
		{"a node says what it is", Run{Text: "node",
			Color:  look.Soft,
			Ground: look.Bar}},
		{"2) key", Run{Text: "key", Color: look.Fore, Bold: true}},
		{"draws a kind", Run{Text: "view", Color: look.Fore,
			Bold: true}},
		{"────  ────", Run{Text: "────────────",
			Color: look.Quiet}},
		{"in runes", Run{Text: "lib/view", Color: look.Link,
			Under: true, To: "lib/view"}},
		{"in html", Run{Text: "html", Color: look.Link,
			Under: true, To: "whatwg.org"}},
	} {
		if got := run(t, v, c.line, c.want.Text); got != c.want {
			t.Errorf("%q: %+v, want %+v", c.line, got, c.want)
		}
	}
}

// TestUnder: underline is SGR's 4, in what a terminal is sent.
func TestUnder(t *testing.T) {
	v := drawn(read(t, note, 12), 36, 42)
	_, y := place(t, v, "as lib/view does.")
	if l := v.drew[y].text(); !strings.Contains(l, "\x1b[0;4;") {
		t.Errorf("no underline in %q", l) // the rest is the palette's
	}
}

// TestMarked: an item stands by its number, its text hung past it, and an item
// holding items stands apart.
func TestMarked(t *testing.T) {
	same(t, drawn(read(t, note[18:21], 0), 30, 7), `
 /n
▌   1. draw, the tree, to
▌      the view

  ▾ 2) key, to the program
      • a click, too
 hi                       1/3`)
}

// TestWrap: with every part shown as its names, its row wraps as its text
// would: the title, a row under what is said of it, an item under its text
// past its sign, a table's head; a code is cut, as set code is.
func TestWrap(t *testing.T) {
	same(t, names(drawn(read(t, note, 20), 26, 34)), `
 … : 2) key, to the progr…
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



 hi                 10/12`)
}

// TestLeaf: a code starts set whole, on its own lines, and ← leaves it so; H
// shows its row, which cuts it short, and → sets it again. A second → has no
// more to show.
func TestLeaf(t *testing.T) {
	row := []string{"▌    type View interface …  3 lines"}
	set := []string{"▌    type View interface {",
		"▌        Key() (Key, bool)", "▌    }"}
	for _, c := range []struct {
		keys string
		want []string // the lines the cursor's row is set on
	}{
		{"", set},
		{"←", set},
		{"H", row},
		{"H→", set},
		{"H→→", set},
		{"H←", row},
	} {
		v := drawn(read(t, note, 14), 36, 30)
		pressed(v, c.keys)
		var on []string
		for _, l := range shown(v) {
			if strings.HasPrefix(l, "▌") {
				on = append(on, l)
			}
		}
		if !slices.Equal(on, c.want) {
			t.Errorf("%q: got %q, want %q", c.keys, on, c.want)
		}
	}
}

// TestLit: a part selected, Sel, as what an act would take, is lit faint on
// the rule's ground, its row and the leaves it holds alike, as the cursor's
// leaf is lit on the bar; a part not selected keeps none.
func TestLit(t *testing.T) {
	n := read(t, note, 10)
	var sel func(ns []*tree.Node, in bool)
	sel = func(ns []*tree.Node, in bool) {
		for _, k := range ns {
			k.Sel = in || k.ID == "/n:8"
			sel(k.Kids, k.Sel)
		}
	}
	sel(n.Kids, false)
	v := drawn(n, 36, 42)
	for _, c := range []struct{ text, ground string }{
		{"Messages", ""},
		{"▾ Who holds what", look.Rule},
		{"program  the data", look.Rule},
		{"between  ideas", look.Bar},
	} {
		name, _, _ := strings.Cut(strings.TrimPrefix(c.text, "▾ "),
			"  ")
		if got := run(t, v, c.text, name); got.Ground != c.ground {
			t.Errorf("%s: %+v, want it on %q", name, got, c.ground)
		}
	}
}
