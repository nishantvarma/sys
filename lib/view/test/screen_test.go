package view

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"sys/lib/lang"
	"sys/lib/look"
	"sys/lib/tree"
	"sys/lib/tty"
)

// TestBehind: a program down a pipe draws each move late; a draw on a row
// the view's moves went through keeps the cursor where they went, one on
// their last, or on another, is the program's.
func TestBehind(t *testing.T) {
	v := drawn(list(0), 40, 20)
	pressed(v, "↓↓↓")
	for _, c := range []struct {
		drawn int
		want  string
	}{
		{1, "/sys/fr"}, // the program has heard the first move
		{2, "/sys/fr"},
		{3, "/sys/fr"},     // and all three
		{5, "/sys/README"}, // a move of its own
	} {
		v.Draw(list(c.drawn), "", nil)
		if got := v.cursor(v.rows()).ID; got != c.want {
			t.Errorf("drawn on %d: %s, want %s", c.drawn, got,
				c.want)
		}
	}
}

// TestSmall: a view draws no more rows than it has, the bottom line first to
// stay, each cut to its width.
func TestSmall(t *testing.T) {
	colour := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	for _, c := range []struct {
		w, h int
		want []string
	}{
		{20, 0, nil},
		{20, 1, []string{" hi             1/6 "}},
		{20, 2, []string{" /sys / design      ",
			" hi             1/6 "}},
		{20, 3, []string{" /sys / design      ",
			" +6                 ",
			" hi             1/6 "}},
		{2, 3, []string{" …", " …", "1…"}},
	} {
		var got []string
		for _, l := range drawn(list(0), c.w, c.h).page("hi") {
			got = append(got,
				colour.ReplaceAllString(l.text(), ""))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%d by %d: %q, want %q", c.w, c.h, got,
				c.want)
		}
	}
}

// TestLines: a host that is no terminal gets the screen as runs, the bottom
// line last, the cursor's row on the bar.
func TestLines(t *testing.T) {
	v := drawn(list(0), 40, 13)
	v.home = "/sys"
	same(t, v, `
 design
────────────────────────────────────────

  design/
  ed/
  fm/
  fr/
  view/
  README



 hi                                 1/6`)
	_, y := place(t, v, "design/")
	if got := v.Lines()[y][0].Ground; got != look.Bar {
		t.Errorf("the cursor's row on %q, not the bar", got)
	}
}

// TestAt: a cell names what is drawn there: a part of the head's path, a row
// anywhere on its line; nothing else.
func TestAt(t *testing.T) {
	const w, h = 40, 12
	v := drawn(list(0), w, h)
	_, ed := place(t, v, "ed/")
	_, blank := place(t, v, "")
	path, _ := place(t, v, "design")
	for _, c := range []struct {
		x, y int
		want string
	}{
		{0, 0, "/sys"},
		{path - 1, 0, "/sys"},
		{path, 0, "/sys/design"},
		{0, ed, "/sys/ed"},
		{w - 1, ed, "/sys/ed"},
		{0, blank, ""},
		{0, h - 1, ""},
		{0, h, ""},
	} {
		if got := v.At(c.x, c.y); got != c.want {
			t.Errorf("%d,%d: %q, want %q", c.x, c.y, got, c.want)
		}
	}
}

// TestWord: in the outline as it starts, a click on a part's text says the
// word under it, an address whole, a table's cell's too, and a link where it
// points; on a row, which a click names whole, none, nor on the head, whose
// words are places.
func TestWord(t *testing.T) {
	v := drawn(read(t, note, 12), 36, 42)
	for _, c := range []struct{ on, want string }{
		{"program says", "program"},
		{"lib/view does", "lib/view"},
		{"view does", "lib/view"},
		{"does.", "does."},
		{"lib/view      in", "lib/view"},
		{"in runes", "in"},
		{"html", "whatwg.org"},
		{"Messages", ""},
		{"/n", ""},
	} {
		x, y := place(t, v, c.on)
		if got := v.word(x, y); got != c.want {
			t.Errorf("on %q: %q, want %q", c.on, got, c.want)
		}
	}
}

// TestWordWide: a word is found by its columns, and a wide rune takes two.
func TestWordWide(t *testing.T) {
	rows := slices.Clone(note)
	rows[2] = strings.Replace(rows[2], "what", "何を", 1)
	v := drawn(read(t, rows, 12), 36, 42)
	for _, c := range []struct{ on, want string }{
		{"を", "何を"},
		{"to show", "to"},
		{"lib/view does", "lib/view"},
	} {
		x, y := place(t, v, c.on)
		if got := v.word(x, y); got != c.want {
			t.Errorf("on %q: %q, want %q", c.on, got, c.want)
		}
	}
}

// TestLink: shown as its names, a part's row underlines its link, and a click
// on it is where it points, elsewhere on the row nothing.
func TestLink(t *testing.T) {
	v := names(drawn(read(t, note, 10), 60, 26))
	link := Run{Text: "program", Color: look.Link, Under: true,
		To: "design/view"}
	if got := run(t, v, "2) key", "program"); got != link {
		t.Errorf("the link: %+v, want %+v", got, link)
	}
	x, y := place(t, v, "key, to the program")
	for _, c := range []struct{ before, want string }{
		{"", ""},
		{"key, to the ", "design/view"},
	} {
		if got := v.word(x+len(c.before), y); got != c.want {
			t.Errorf("after %q: %q, want %q", c.before, got,
				c.want)
		}
	}
}

// TestHead: the head says the parts that the cursor is in, each a place, and
// what does not fit goes from the left; a line of its text it does not say.
func TestHead(t *testing.T) {
	for _, c := range []struct {
		at, w int
		want  string
	}{
		{10, 40, " /d / n : view / Who holds what"},
		{8, 40, " /d / n : view / Who holds what"},
		{10, 31, " … / n : view / Who holds what"},
		{10, 30, " … : view / Who holds what"},
		{10, 24, " … / Who holds what"},
		{10, 12, " … / Who ho…"},
		{3, 40, " /d / n : view"},
	} {
		n := read(t, note, c.at)
		n.ID = "/d/n"
		n.Kids = []*tree.Node{{ID: "/d/n:2", Kind: "section",
			Text: "view", Kids: n.Kids}}
		v := drawn(n, c.w, 23)
		if got := shown(v)[0]; got != c.want {
			t.Errorf("at %d: %q, want %q", c.at, got, c.want)
		}
	}
	v := drawn(read(t, note, 10), 40, 23)
	x, y := place(t, v, "Who holds")
	if got := clicked(v, tty.MLeft, x, y); got != "c/n:8" {
		t.Errorf("a click on a part: %q, want c/n:8", got)
	}
}

// TestAside: a word the program has beside its tree ends the head, at most
// half of it, and the path and its label give way.
func TestAside(t *testing.T) {
	for _, c := range []struct {
		beside string
		w      int
		want   string
	}{
		{"- view:3", 40, " /n : Who holds what           - view:3"},
		{"- view:3", 20, " … : Who …  - view:…"},
	} {
		n := read(t, note, 10)
		n.Tags = []string{c.beside}
		if got := shown(drawn(n, c.w, 23))[0]; got != c.want {
			t.Errorf("%d wide: %q, want %q", c.w, got, c.want)
		}
	}
}

// TestPlace: in a diff the head says the file, and the hunk that the cursor is
// in, on a line kept as on one removed, which names no place.
func TestPlace(t *testing.T) {
	const file = "/sys/design/view"
	hunk := &tree.Node{ID: "diff#1", Kind: "hunk", Text: "@@ 1  +0 −1",
		Kids: []*tree.Node{
			{ID: file + ":1", Kind: "same", Text: " " + note[0]},
			{ID: "diff#2", Kind: "del", Text: "-cells, not nodes",
				Cur: true}}}
	v := drawn(&tree.Node{ID: "/sys", Kind: "outline", Kids: []*tree.Node{
		{ID: file, Kind: "file", Text: "M design/view",
			Kids: []*tree.Node{hunk}}}}, 40, 12)
	for _, c := range []struct{ key, want string }{
		{"", " /sys / design / view : @@ 1"},
		{"↑", " /sys / design / view : @@ 1"},
		{"↑↑", " /sys / design / view"},
	} {
		pressed(v, c.key)
		if got := shown(v)[0]; got != c.want {
			t.Errorf("%q: head %q, want %q", c.key, got, c.want)
		}
	}
}

// TestFolder: a folder, design in small, of a second note and the canonical
// one, reads as all its files hold, each whole.
func TestFolder(t *testing.T) {
	keys, err := lang.Parts(strings.NewReader(text(
		"keys: a plain editor's",
		"",
		"A key means one thing.",
		"",
		"The name is the message",
		"  a view names a key",
	)), "/k")
	if err != nil {
		t.Fatal(err)
	}
	v := drawn(&tree.Node{ID: "/d", Kind: "outline",
		Kids: []*tree.Node{
			{ID: "/k", Kind: "file", Text: "keys", Kids: keys},
			{ID: "/n", Kind: "file", Text: "view",
				Kids: read(t, note, 10).Kids},
		}}, 60, 60)
	want := "▾/k /k:1 /k:3 ▾/k:5 /k:6 ▾/n " +
		"1 3 ▾5 6 7 ▾8 9 ▌10 ▾11 12 14 19 ▾20 21 23 25 26 27"
	if got := rows(v); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestLine: the lines of a text no reader knows are set as written, their
// spaces kept and a long one cut at the edge, as a diff's are.
func TestLine(t *testing.T) {
	v := drawn(&tree.Node{ID: "/n", Kind: "text",
		Kids: []*tree.Node{
			{ID: "/n:1", Kind: "line", Text: "name    size"},
			{ID: "/n:2", Kind: "line",
				Text: "view     12   a long line cut here"},
		}}, 24, 6)
	want := []string{"  name    size", "  view     12   a long…"}
	if got := shown(v)[1:3]; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestFacts: a folder's facts stand in one column: from 46, past the
// longest name that has them, else left enough to fit, the name then
// cut; none where no name would fit beside them.
func TestFacts(t *testing.T) {
	long := "messages-are-plain-data-and-kinds-are-never-a-look"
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
		n := list(0)
		n.Kids[1].Text, n.Kids[1].Tags = c.name, []string{"640   1h"}
		_, ed := place(t, drawn(list(0), 60, 13), "ed/")
		got := shown(drawn(n, c.w, 13))[ed]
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

// TestPrintable: a control character in a name is drawn as ?, moving
// nothing.
func TestPrintable(t *testing.T) {
	n := list(0)
	n.Kids[5].Text = "READ\x1b[2JME"
	place(t, drawn(n, 30, 13), "  READ?[2JME")
}
