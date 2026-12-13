package view

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/tty"
)

// folder is the folder case, as fm sends one: sys's top level, the cursor
// on its entry cur.
func folder(cur int) *outline.Node {
	n := &outline.Node{ID: "/sys", Kind: "dir", Text: "sys"}
	for i, name := range []string{"design", "ed", "fm", "studio", "view",
		"README"} {
		n.Kids = append(n.Kids, &outline.Node{ID: "/sys/" + name,
			Text: name, Kind: "dir", Cur: i == cur})
	}
	n.Kids[5].Kind = "file"
	return n
}

// figure is the picture case: fm, in the program's lane, says draw to
// term, in the view's.
func figure() *outline.Node {
	src := "messages\nprogram\n  fm\n    → term  draw\nview\n  term\n"
	return &outline.Node{ID: "n", Kind: "picture",
		Kids: outline.Text(strings.NewReader(src), "n")}
}

// sgr matches a colour's escape code; plain is a drawing without its
// colours.
var sgr = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plain(s string) string { return sgr.ReplaceAllString(s, "") }

// region is a view of n alone in a region w by h at the terminal's top
// left, drawn: what it wrote, and the view.
func region(n *outline.Node, w, h int) (string, *Term) {
	v := New(nil, "")
	v.In(0, 0, w, h)
	v.last = n
	return v.drawn("hi"), v
}

// placed is a region's drawing as its rows: where each is put, and its
// text between bars.
func placed(out string) []string {
	var rows []string
	for _, r := range strings.Split(out, "\x1b[")[1:] {
		at, text, ok := strings.Cut(r, "H")
		if ok && strings.Contains(at, ";") {
			rows = append(rows, at+"|"+plain(text)+"|")
		} else if len(rows) > 0 { // a colour, inside the row
			last := len(rows) - 1
			rows[last] = rows[last][:len(rows[last])-1] +
				plain("\x1b["+r) + "|"
		}
	}
	return rows
}

// TestRegion: a region is drawn in its place alone, each row at its own
// corner, padded to its width.
func TestRegion(t *testing.T) {
	v := New(nil, "")
	v.In(10, 2, 20, 6)
	v.last = folder(0)
	want := []string{
		"3;11| /sys / design      |",
		"4;11|  design/           |",
		"5;11|  ed/               |",
		"6;11|  fm/               |",
		"7;11| +3                 |",
		"8;11| hi             1/6 |",
	}
	if got := placed(v.drawn("hi")); !equal(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"),
			strings.Join(want, "\n"))
	}
}

func equal(a, b []string) bool {
	return strings.Join(a, "\n") == strings.Join(b, "\n")
}

// TestSmall: a region draws no more rows than it has, the bottom line
// first to stay, each cut to its width.
func TestSmall(t *testing.T) {
	for _, c := range []struct {
		w, h int
		want []string
	}{
		{20, 0, nil},
		{20, 1, []string{"1;1| hi             1/6 |"}},
		{20, 2, []string{"1;1| /sys / design      |",
			"2;1| hi             1/6 |"}},
		{20, 3, []string{"1;1| /sys / design      |",
			"2;1| +6                 |",
			"3;1| hi             1/6 |"}},
		{2, 3, []string{"1;1| …|", "2;1| …|", "3;1|1…|"}},
	} {
		out, _ := region(folder(0), c.w, c.h)
		if got := placed(out); !equal(got, c.want) {
			t.Errorf("%d by %d: %q, want %q", c.w, c.h, got,
				c.want)
		}
	}
}

// TestPrintable: a control character in a name is drawn as ?, moving
// nothing.
func TestPrintable(t *testing.T) {
	n := folder(0)
	n.Kids[5].Text = "READ\x1b[2JME"
	_, v := region(n, 30, 13)
	if got := shown(v)[8]; got != "  READ?[2JME" {
		t.Errorf("got %q", got)
	}
}

// TestBar: the bar names each tab in a chip from its left, the one shown
// bold, and says where each chip stands; a chip that does not fit is left
// off.
func TestBar(t *testing.T) {
	names := []string{"source", "render", "diff"}
	for _, c := range []struct {
		w     int
		text  string
		chips []Chip
	}{
		{40, "  source    render    diff  " + strings.Repeat(" ", 12),
			[]Chip{{0, 10, "source"}, {10, 20, "render"},
				{20, 28, "diff"}}},
		{24, "  source    render      ",
			[]Chip{{0, 10, "source"}, {10, 20, "render"}}},
	} {
		runs, at := Bar(names, 0, c.w)
		text := ""
		for _, r := range runs {
			text += r.Text
		}
		lit := Run{Text: "  source  ", Color: palette.Fore, Bold: true}
		if text != c.text || fmt.Sprint(at) != fmt.Sprint(c.chips) ||
			!slices.Contains(runs, lit) {
			t.Errorf("%d wide: %q %v, the tab shown %+v; want %q"+
				" %v", c.w, text, at, runs, c.text, c.chips)
		}
	}
}

// TestBurst: a move moves the view's own cursor, so j j is two rows on;
// the program's tree is never written.
func TestBurst(t *testing.T) {
	n := folder(0)
	_, v := region(n, 20, 8)
	v.Handle(tty.Key{Rune: 'j'})
	if ev, _ := v.Handle(tty.Key{Rune: 'j'}); ev.Node != "/sys/fm" {
		t.Errorf("j j: %q, want /sys/fm", ev.Node)
	}
	if !n.Kids[0].Cur || n.Kids[2].Cur {
		t.Error("a move wrote the cursor into the program's tree")
	}
}

// TestScroll: in a picture j g G scroll it, G to its last page; t, a
// digit and ← are the program's.
func TestScroll(t *testing.T) {
	_, v := region(figure(), 20, 6)
	for _, c := range []struct {
		key    tty.Key
		top    int
		theirs bool
	}{
		{tty.Key{Rune: 'j'}, 1, false},
		{tty.Key{Rune: 't'}, 1, true},
		{tty.Key{Rune: '3'}, 1, true},
		{tty.Key{Name: tty.KLeft}, 1, true},
		{tty.Key{Rune: 'g'}, 0, false},
		{tty.Key{Rune: 'G'}, 9, false}, // 13 lines, 4 shown
	} {
		ev, ok := v.Handle(c.key)
		v.drawn("")
		if ok != c.theirs || v.top != c.top ||
			ok && ev.Name != c.key.Token() {
			t.Errorf("%s: %+v %v top %d, want top %d",
				c.key.Token(), ev, ok, v.top, c.top)
		}
	}
}

// TestTop: a picture scrolled stays where it is when drawn again, and
// starts at its top when the tree is another.
func TestTop(t *testing.T) {
	_, v := region(figure(), 20, 6)
	v.Handle(tty.Key{Rune: 'j'})
	other := figure()
	other.ID = "m"
	for _, c := range []struct {
		tree *outline.Node
		top  int
	}{
		{figure(), 1},
		{other, 0},
	} {
		if v.Draw(c.tree, "", nil); v.top != c.top {
			t.Errorf("%s: top %d, want %d", c.tree.ID, v.top,
				c.top)
		}
	}
}

// TestAt: a cell names what is drawn there: a part of the head's path, a
// row anywhere on its line, a picture's box and a message's word; nothing
// else.
func TestAt(t *testing.T) {
	_, list := region(folder(0), 40, 12)
	_, fig := region(figure(), 20, 22)
	for _, c := range []struct {
		v    *Term
		x, y int
		want string
	}{
		{list, 0, 0, "/sys"},
		{list, 3, 0, "/sys"},
		{list, 8, 0, "/sys/design"},
		{list, 3, 2, ""},
		{list, 3, 3, "/sys/design"},
		{list, 39, 4, "/sys/ed"},
		{list, 3, 11, ""},
		{list, 3, 30, ""},
		{fig, 0, 0, "n"},
		{fig, 12, 5, "n:3"},
		{fig, 17, 9, "n:4"},
		{fig, 15, 8, ""},
	} {
		if got := c.v.At(c.x, c.y); got != c.want {
			t.Errorf("%d,%d: %q, want %q", c.x, c.y, got, c.want)
		}
	}
}

// TestFacts: a folder's facts stand in one column: from 46, past the
// longest name that has them, else left enough to fit, the name then
// cut; none where no name would fit beside them.
func TestFacts(t *testing.T) {
	long := strings.Repeat("n", 50)
	for _, c := range []struct {
		w     int
		name  string
		at    int
		whole bool
	}{
		{60, "ed", 46, true},
		{40, "ed", 31, true},
		{90, long, 55, true}, // past its name and mark
		{60, long, 51, false},
		{20, "ed", -1, true},
	} {
		n := folder(0)
		n.Kids[1].Text, n.Kids[1].Tags = c.name, []string{"640   1h"}
		v := New(nil, "")
		v.In(0, 0, c.w, 13)
		v.Draw(n, "hi", nil)
		got := shown(v)[4]
		at := strings.Index(got, "640   1h")
		if at >= 0 {
			at = tty.Width(got[:at]) // a column, not a byte
		}
		if at != c.at || strings.Contains(got, c.name) != c.whole {
			t.Errorf("%d wide, %d long: facts at %d in %q", c.w,
				len(c.name), at, got)
		}
	}
}

// TestLines: a host that is no terminal gets the screen as runs, the
// bottom line last, the cursor's row on the bar.
func TestLines(t *testing.T) {
	v := New(nil, "/sys")
	v.In(0, 0, 40, 13)
	v.Draw(folder(0), "hi", nil)
	want := `
 design
────────────────────────────────────────

  design/
  ed/
  fm/
  studio/
  view/
  README



 hi                                 1/6`
	if got := screen(v); got != want {
		t.Errorf("got:%s\nwant:%s", got, want)
	}
	if bg := v.Lines()[3][0].Ground; bg != palette.Bar {
		t.Errorf("the cursor's row on %q, not the bar", bg)
	}
}

// TestRead: the keys every view reads alike, on the folder: g and G go to
// the first row and the last; / to the first row after the cursor's that
// holds what it is given, as typed, and the foot says it; n on to the
// next, round, and N back. A search that finds nothing stays, and y
// stays, the row's address on the clipboard.
func TestRead(t *testing.T) {
	// an xclip that writes down what it is given
	bin, clip := t.TempDir(), filepath.Join(t.TempDir(), "clip")
	xclip := "#!/bin/sh\ncat >" + clip + "\n"
	os.WriteFile(filepath.Join(bin, "xclip"), []byte(xclip), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("DISPLAY", "none:0")
	_, v := region(folder(1), 40, 12)
	for _, c := range []struct {
		key        tty.Key
		heard      string // the row the program hears, "" for none
		foot, clip string
	}{
		{tty.Key{Name: "G"}, "/sys/README", "6/6", ""},
		{tty.Key{Name: "g"}, "/sys/design", "1/6", ""},
		{tty.Key{Name: "/", Text: "e"}, "/sys/ed", "/e  2/6", ""},
		{tty.Key{Name: "n"}, "/sys/view", "/e  5/6", ""},
		{tty.Key{Name: "n"}, "/sys/design", "/e  1/6", ""},
		{tty.Key{Name: "N"}, "/sys/view", "/e  5/6", ""},
		{tty.Key{Name: "/", Text: "E"}, "/sys/README", "/E  6/6", ""},
		{tty.Key{Name: "/", Text: "lens"}, "", "/lens  6/6", ""},
		{tty.Key{Name: "y"}, "", "/lens  6/6", "/sys/README"},
	} {
		ev, said := v.Handle(c.key)
		lines := shown(v)
		foot := strings.TrimSpace(lines[len(lines)-1])
		b, _ := os.ReadFile(clip)
		if ev.Node != c.heard || said != (c.heard != "") ||
			foot != c.foot || string(b) != c.clip {
			t.Errorf("%s %s: heard %q %v, foot %q, clip %q;"+
				" want %q, %q, %q", c.key.Name, c.key.Text,
				ev.Node, said, foot, b, c.heard, c.foot,
				c.clip)
		}
	}
}

// TestVi: h j k l are the arrows: j and k move the view's cursor and hand
// the program where it landed, and rows have no left or right, so the
// program hears h and l as ← and →; any other key is the program's, t
// too.
func TestVi(t *testing.T) {
	_, v := region(folder(0), 40, 12)
	for _, c := range []struct{ key, name, node string }{
		{"j", "", "/sys/ed"},
		{"k", "", "/sys/design"},
		{"h", tty.KLeft, ""},
		{"l", tty.KRight, ""},
		{"2", "2", ""},
		{"t", "t", ""},
	} {
		ev, ok := v.Handle(tty.Key{Name: c.key})
		if !ok || ev.Name != c.name || ev.Node != c.node {
			t.Errorf("%s: %+v %v, want %q %q, theirs", c.key, ev,
				ok, c.name, c.node)
		}
	}
}

// TestMouse: a left press names what it falls on, a second soon after on
// its cell is enter, as a right press is, but on the head's path; a
// middle press hands it to the shell; the wheel moves; a press on
// nothing says nothing.
func TestMouse(t *testing.T) {
	t.Setenv("PATH", "") // no p to send anything with
	v := New(nil, "")
	v.In(0, 2, 40, 12)
	v.last = folder(0)
	v.drawn("")
	at := func(b, x, y int) tty.Key {
		return tty.Key{Name: tty.KMouse, Button: b, X: x, Y: y}
	}
	move := func(id string) outline.Key { return outline.Key{Node: id} }
	enter := func(id string) outline.Key {
		return outline.Key{Name: tty.KEnter, Node: id}
	}
	for i, c := range []struct {
		k    tty.Key
		said bool
		ev   outline.Key
	}{
		{at(tty.MLeft, 4, 7), true, move("/sys/ed")},
		{at(tty.MLeft, 4, 7), true, enter("/sys/ed")},
		{at(tty.MRight, 4, 6), true, enter("/sys/design")},
		{at(tty.MRight, 3, 3), true, move("/sys")},
		{at(tty.MMiddle, 4, 7), false, move("")},
		{at(tty.MWheelDown, 0, 0), true, move("/sys/ed")},
		{at(tty.MLeft, 3, 5), false, move("")}, // under the rule
	} {
		ev, said := v.Handle(c.k)
		v.drawn("")
		if said != c.said || ev != c.ev {
			t.Errorf("%d: %v %+v; want %v %+v", i, said, ev,
				c.said, c.ev)
		}
	}
}

// TestBehind: a program down a pipe draws each move late; a draw on a row
// the view's moves went through keeps the cursor where they went, one on
// their last, or on another, is the program's.
func TestBehind(t *testing.T) {
	v := New(nil, "")
	v.In(0, 0, 40, 20)
	v.Draw(folder(0), "", nil)
	for range 3 {
		v.Handle(tty.Key{Name: tty.KDown})
	}
	for _, c := range []struct {
		drawn int
		want  string
	}{
		{1, "/sys/studio"}, // the program has heard the first move
		{2, "/sys/studio"},
		{3, "/sys/studio"}, // and all three
		{5, "/sys/README"}, // a move of its own
	} {
		v.Draw(folder(c.drawn), "", nil)
		if got := v.cursor(v.rows()).ID; got != c.want {
			t.Errorf("drawn on %d: %s, want %s", c.drawn, got,
				c.want)
		}
	}
}

// TestPlace: on a row that names no place, a diff's removed line, the head
// names the file; on a line kept, that line.
func TestPlace(t *testing.T) {
	n := &outline.Node{ID: "/sys/design/view", Text: "/sys/design/view",
		Kids: []*outline.Node{
			{ID: "/sys/design/view:1", Kind: "same",
				Text: " view: a program and its view"},
			{ID: "diff#2", Kind: "del", Text: "-cells, not nodes",
				Cur: true}}}
	v := New(nil, "")
	v.In(0, 0, 40, 12)
	v.Draw(n, "", nil)
	for _, c := range []struct {
		key  string
		want string
	}{
		{"", " /sys / design / view"},
		{tty.KUp, " … / view :  view: a program an…"},
	} {
		if c.key != "" {
			v.Handle(tty.Key{Name: c.key})
		}
		if got := shown(v)[0]; got != c.want {
			t.Errorf("%q: head %q, want %q", c.key, got, c.want)
		}
	}
}
