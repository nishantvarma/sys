// Package desk_test is what a text of names comes to: what its lines say,
// where the names go, what a tag has, what a word changes and what runs.
package desk_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/desk"
	"sys/lib/state"
	"sys/lib/vt"
)

// work is the case carried through: a group that is its own text, one of three
// names, and the terminals.
var work = text(
	"= work",
	"fm",
	"view    = read",
	"  edit  ed",
	"  read  ol read",
	"shell",
	"  1     $SHELL",
)

// shared is what all desks share: two shapes, and four kinds.
var shared = text(
	"side     = _:25 | _",
	"work     = _:25 | (_ / _:12)",
	"desk",
	"  fm",
	"  keys   9,9 9x9  cat",
	"    a    ed",
	"*.md     = read",
	"  read   ol read $card",
	"$SHELL   = _>30+",
	"  again  echo !! | p $card",
	"*",
	"  –      fr away",
	"  ×      fr close",
)

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }

// path is where the programs of this computer are.
var path = os.Getenv("PATH")

// TestMain has the programs that a text names be there, and no other, for a
// text is a sentence only where its first word is one.
func TestMain(m *testing.M) {
	bin, err := os.MkdirTemp("", "desk")
	if err != nil {
		panic(err)
	}
	for _, p := range []string{"cat", "echo", "ed", "fm", "fr", "ol"} {
		os.WriteFile(filepath.Join(bin, p), nil, 0o755)
	}
	os.Setenv("PATH", bin)
	os.Setenv("HOME", "/home")
	m.Run()
	os.RemoveAll(bin)
}

// read reads a desk that has to be right.
func read(t *testing.T, text string) *desk.Desk {
	t.Helper()
	d, err := desk.Read(text, shared)
	if err != nil {
		t.Fatalf("%v, of\n%s", err, text)
	}
	return d
}

// same fails t, saying what it was and got and want, where they differ.
func same(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got\n%s\nwant\n%s", what, got, want)
	}
}

// A line is a name, a mark, a place, a shape and a text, two blanks between
// them. The whole of one that a list of sys has is its text.
func TestLine(t *testing.T) {
	for _, c := range []struct {
		line, name, mark, place, shape, text string
	}{
		{"fm", "fm", "", "", "", ""},
		{"my notes  cat  a", "my notes", "", "", "", "cat  a"},
		{"fm  -", "fm", "-", "", "", ""},
		{"fm  3,4 25x9  ed", "fm", "", "3,4 25x9", "", "ed"},
		{"fm  + 3,4 25x9  = a | b  ed", "fm", "+", "3,4 25x9", "a | b",
			"ed"},
		{"fm  - ed", "fm", "-", "", "", "ed"},
		{"fm  =ed", "fm", "", "", "", "=ed"},
		{"= a | b", "", "", "", "a | b", ""},
		{"a.md:3: TODO  x", "a.md:3", "", "", "", "a.md:3: TODO  x"},
		{"a.go:3:" + TAB + "x()", "a.go:3", "", "", "",
			"a.go:3:" + TAB + "x()"},
		{"my notes: x", "my notes", "", "", "", "my notes: x"},
		{"1  a.md:3: x", "1", "", "", "", "a.md:3: x"},
	} {
		l := read(t, c.line).Kids[0]
		place := ""
		if l.At != nil {
			place = l.At.String()
		}
		same(t, c.line, fmt.Sprintf("%q", []string{l.Name, l.Mark,
			place, l.Shape, l.Text}), fmt.Sprintf("%q", []string{
			c.name, c.mark, c.place, c.shape, c.text}))
	}
}

// A text comes out as it went in, byte for byte.
func TestString(t *testing.T) {
	for _, c := range []string{"", NL, "fm", work, text("",
		"# mine", "fm     3,4 25x9      ed   ", "  a", "    b",
		"a.md:3:   TODO  x")} {
		same(t, "read and written back", read(t, c).String(), c)
	}
}

// What is wrong is said with its line.
func TestWrong(t *testing.T) {
	for _, c := range []struct{ text, shared, says string }{
		{text("=work"), shared, `line 1: "=work" is no name`},
		{text("fm", "  1"+TAB+"ed"), shared,
			`line 2: "  1\ted" is no name`},
		{text("= _  ed"), shared, `line 1: "= _  ed" is no name`},
		{text("fm", "", "fm  ed"), shared, "line 3: a second fm"},
		{text("fm", "  a", "ed", "  a", "  a"), shared,
			"line 5: a second a"},
		{text("= _", "= work"), shared, "line 2: a second = work"},
		{text("fm"), text("*", "*"), "names: line 2: a second *"},
		{text("fm", "= a | b"), shared, "line 2: a names nothing"},
		{text("= (fm |) / _", "fm"), shared, `line 1: "" is no place`},
		{text("fm", "ed  = fm  ed"), shared,
			"line 2: fm names nothing"},
		{text("fm", "ed", "  = nosuch"), shared,
			"line 3: nosuch names nothing"},
		{text("fm"), text("*  = a", "*  = a"),
			"names: line 2: a second *"},
		{text("a.md"), text("*  = nosuch", "  a  ed"),
			"names: line 1: nosuch names nothing"},
		{text("= a", "fm"), text("a  = _ |"),
			`names: line 1: "" is no place`},
		{text("= a", "fm"), text("a  = a | _"),
			"line 1: a names nothing"},
		{text("a  = _ |", "fm"), shared, ""},
	} {
		d, err := desk.Read(c.text, c.shared)
		if err == nil {
			_, err = d.Lay(100, 40)
		}
		says := ""
		if err != nil {
			says = err.Error()
		}
		same(t, c.text+"with\n"+c.shared, says, c.says)
	}
}

// laid is a desk with a room of this size: that has two letters at either
// side, a row over it, and two under it.
func laid(d *desk.Desk, w, h int) (*desk.Spot, error) {
	return d.Lay(2+w+2, 1+h+2)
}

// poured is where each tab is that a text shows in a room, or the group of one
// that is alone there; and the groups that are away, or what is wrong.
func poured(d *desk.Desk, w, h int) string {
	s, err := laid(d, w, h)
	if err != nil {
		return err.Error()
	}
	var out []string
	for _, k := range s.Shown() {
		at := k.At
		if len(k.In.Shown()) == 1 {
			at = k.In.At
		}
		out = append(out, k.Line.Name+" "+at.String())
	}
	for _, k := range s.Kids {
		if k.Kids != nil && !k.Shows() {
			out = append(out, k.Line.Name+" -")
		}
	}
	return strings.Join(out, "    ")
}

// Parts share a room by what each takes, whole letters, and between two side
// by side one is left.
func TestPour(t *testing.T) {
	for _, c := range []struct {
		w, h                 int
		shape, names, places string
	}{
		{100, 40, "_", "a", "a 2,1 100x40"},
		{100, 40, "_ | _ | _", "a b c",
			"a 2,1 31x40    b 36,1 31x40    c 70,1 32x40"},
		{100, 40, "_ / _ / _", "a b c",
			"a 2,1 100x12    b 2,14 100x13    c 2,28 100x13"},
		{100, 40, "_ | _ / _", "a b c",
			"a 2,1 48x19    b 53,1 49x19    c 2,21 100x20"},
		{100, 40, "_ | (_ / _)", "a b c",
			"a 2,1 48x40    b 53,1 49x19    c 53,21 49x20"},
		{100, 40, "_:25 | _", "a b", "a 2,1 25x40    b 30,1 72x40"},
		{100, 40, "_ | _*2", "a b", "a 2,1 32x40    b 37,1 65x40"},
		{100, 40, "_ | _>60", "a b", "a 2,1 37x40    b 42,1 60x40"},
		{100, 40, "_ | _>30", "a b", "a 2,1 48x40    b 53,1 49x40"},
		{100, 40, "_:25 | _:25", "a b", "a 2,1 48x40    b 53,1 49x40"},
		{100, 40, "_>30 | _ | _>50", "a b c",
			"a 2,1 30x40    b 35,1 14x40    c 52,1 50x40"},
		{20, 40, "_:25 | _", "a b", "a 2,1 16x40    b 21,1 1x40"},
		{100, 10, "_ / _:12", "a b", "a 2,1 100x2    b 2,4 100x7"},
		{9, 40, "_ | _ | _", "a b c",
			"a 2,1 1x40    b 6,1 1x40    c 10,1 1x40"},
		{8, 40, "_ | _ | _", "a b c", "line 1: no room"},
		{100, 4, "_ / _", "a b", "line 1: no room"},
		{100, 1, "_ | _", "a b", "line 1: no room"},
		{100, 4, "_ | (_ / _)", "a b c", "line 1: no room"},

		{100, 40, "b:25 | a", "a b", "a 30,1 72x40    b 2,1 25x40"},
		{100, 40, "side / _:12", "a b c",
			"a 2,1 25x27    b 30,1 72x27    c 2,29 100x12"},
		{100, 40, "(_ / _:7):25 | _", "a b c",
			"a 2,1 25x32    b 2,34 25x7    c 30,1 72x40"},
		{100, 40, "_ | _", "a b c",
			"a 2,1 48x40    b 53,1 49x40    c -"},
		{100, 40, "_ | c", "a b c",
			"a 2,1 48x40    c 53,1 49x40    b -"},
		{100, 40, "a | _", "a b", "a 2,1 48x40    b 53,1 49x40"},
		{100, 40, "a | a", "a b", "line 1: a stands there twice"},
		{100, 40, "side | _", "side b",
			"side 2,1 48x40    b 53,1 49x40"},
		{100, 40, "_ | _", "a", "a 2,1 100x40"},
		{100, 40, "work", "a b", "a 2,1 25x40    b 30,1 72x40"},
		{1, 2, "_", "", ""},

		{100, 40, "_+", "a b c",
			"a 2,1 31x40    b 36,1 31x40    c 70,1 32x40"},
		{9, 40, "_+", "a b c d", "a 2,1 1x40    " +
			"b 6,1 1x40    c 10,1 1x40    d -"},
		{20, 40, "_>30+", "a b", "a 2,1 20x40    b -"},
		{100, 40, "_:20+", "a b c d e", "a 2,1 22x40    " +
			"b 27,1 23x40    c 53,1 23x40    d 79,1 23x40    e -"},
		{100, 8, "_:2 / _+", "a b c d",
			"a 2,1 100x2    b 2,4 100x2    c 2,7 100x2    d -"},
		{246, 40, "_ | _>80+", "a b c",
			"a 2,1 80x40    b 85,1 80x40    c 168,1 80x40"},
		{244, 40, "_ | _>80+", "a b c",
			"a 2,1 120x40    b 125,1 121x40    c -"},
		{100, 40, "_ | _:20+", "a b c",
			"a 2,1 54x40    b 59,1 20x40    c 82,1 20x40"},
		{100, 40, "_ | _+ | _", "a b c d", "a 2,1 22x40    " +
			"b 27,1 23x40    c 53,1 23x40    d 79,1 23x40"},
		{100, 40, "(_+ / b) | _", "a b",
			"a 53,1 49x40    b 2,1 48x40"},
		{100, 40, "_>20+ | _:19+", "a b c d", "a 2,1 24x40    " +
			"b 29,1 24x40    c 56,1 24x40    d 83,1 19x40"},
		{104, 40, "_ | _>33+", "a b c",
			"a 2,1 32x40    b 37,1 33x40    c 73,1 33x40"},
		{100, 40, "_>33+ | _", "a b c",
			"a 2,1 48x40    c 53,1 49x40    b -"},
		{100, 40, "_+ | _ | _", "a", "a 2,1 100x40"},
		{100, 40, "c++ | _", "a c++",
			"a 53,1 49x40    c++ 2,1 48x40"},
		{100, 40, "a+", "a", `line 1: "a+" is no place`},
		{100, 40, "a>30+", "a", `line 1: "a>30+" is no place`},
		{100, 40, "_++", "a", `line 1: "_++" is no place`},
		{100, 40, "_*2+", "a", `line 1: "_*2+" is no place`},
		{100, 40, "_+*2", "a", `line 1: "_+*2" is no place`},
		{100, 40, "(_ | _)+", "a", `line 1: "(_ | _)+" is no place`},
	} {
		d := read(t, text(strings.Fields(c.names)...))
		d.Pour(c.shape)
		same(t, fmt.Sprintf("%dx%d %s of %s", c.w, c.h, c.shape,
			c.names), poured(d, c.w, c.h), c.places)
	}
}

// What a mark, the hand and a group's own shape do to that.
func TestMarks(t *testing.T) {
	for _, c := range []struct{ rule, text, places string }{
		{"the case", work, "fm 2,1 25x40    read 30,1 72x27    " +
			"1 30,29 72x12"},
		{"one that is away keeps its turn",
			text("= _:25 | _:10 | _", "a", "b  -", "c"),
			"a 2,1 25x40    c 30,1 72x40    b -"},
		{"one by hand too, and it lies over the rest",
			text("= _:25 | _:10 | _", "a", "b  40,10 20x20", "c"),
			"a 2,1 25x40    b 40,10 20x20    c 30,1 72x40"},
		{"with no _ the last has the rest",
			text("= a | b", "a", "b  -", "c"),
			"a 2,1 48x40    c 53,1 49x40    b -"},
		{"and else the last _ has it",
			text("= _ | c", "a  -", "b", "c"),
			"b 2,1 48x40    c 53,1 49x40    a -"},
		{"it stands in the room",
			text("a  90,35 20x10", "b  5,5 400x100", "c  0,0 0x1"),
			"a 82,31 20x10    b 2,1 100x40    c 2,1 1x2"},
		{"the first that is full has all of it",
			text("= _ | _", "a", "b  + 9,9 9x9", "c  +"),
			"b 2,1 100x40    a -    c -"},
		{"and is parted as it was",
			text("b", "a  + = a | 1  ed", "  1  ed"),
			"a 2,2 48x39    1 53,2 49x39    b -"},
		{"a group may show some of its names",
			text("= _", "a  = 1 / 2:9", "  1  ed", "  2  ed"),
			"1 2,2 100x29    2 2,32 100x9"},
		{"its _ takes none of its kind",
			text("= _", "a.md  = _ | read | _  a.md", "  1  ed"),
			"1 2,2 48x39    read 53,2 49x39"},
		{"a tab that is away has no place either",
			text("a  = _ | _", "  1  ed", "  2  -  ed", "  3  ed"),
			"1 2,2 48x39    3 53,2 49x39"},
		{"nor does the hand place one",
			text("a  = _ | _", "  1  9,9 9x9  ed", "  2  ed"),
			"1 2,2 48x39    2 53,2 49x39"},
		{"where all are, the first shows",
			text("a", "  1  -  ed", "  2  -  ed"), "1 2,1 100x40"},
		{"a full tab has all of its group", text("= _ | _",
			"a  = _ | _", "  1  ed", "  2  +  ed", "b"),
			"2 2,1 48x40    b 53,1 49x40"},
		{"nor what the group is itself",
			text("a  = _+  ed", "  1  ed"), "1 2,1 100x40"},
		{"which shows where it has no shape of its own",
			text("a  $SHELL", "  1  $SHELL"), "a 2,1 100x40"},
		{"and a tab that is called so goes before it",
			text("a  = a | 1  ed", "  1  ed", "  a  -  ed"),
			"1 2,1 100x40"},
		{"of two one above another the gap has its row first",
			text("a  = _*3 / _", "  1  ed", "  2  ed"),
			"1 2,2 100x28    2 2,31 100x10"},
		{"its kind may have a shape",
			text("a", "  1  $SHELL", "  2  $SHELL"),
			"1 2,2 48x39    2 53,2 49x39"},
		{"a group in a group has all that one on the desk has",
			text("a  = _ | b", "  1  ed", "  b  = _ / _",
				"    1  ed", "    2  ed"), "1 2,2 48x39    " +
				"1 53,3 49x18    2 53,22 49x19"},
	} {
		same(t, c.rule, poured(read(t, c.text), 100, 40), c.places)
	}
}

// A Flat desk pours every group that is not away, one placed by hand or full
// too, and has no margin and no more than a letter between two; and there a
// word puts one by hand away, as any other. A tab that is full is so there
// too.
func TestFlat(t *testing.T) {
	d := read(t, text("= (_ / _) | _", "a  9,9 9x9", "e", "b  +",
		"  1  ed", "  2  +  ed", "c  -", "d"))
	d.Flat = true
	same(t, "flat", poured(d, 96, 37), "a 0,0 49x20    e 0,20 49x20"+
		"    2 50,0 50x40    c -    d -")
	if _, err := d.Do("go", "c", desk.Run{}); err != nil {
		t.Error(err)
	}
	same(t, "c is asked for", d.String(), text("= (_ / _) | _",
		"a  9,9 9x9", "e", "b  -", "  1  ed", "  2  +  ed", "c", "d"))
}

// The hand sizes by the gaps between what shows, and by the line around a
// group that it placed; by none of a group that is away.
func TestEdges(t *testing.T) {
	two := text("  = 1:25 | 2", "  1  cat", "  2  cat")
	for _, c := range []struct{ rule, text, edges string }{
		{"between groups", work, "28,1 1x40, 30,28 72x1"},
		{"between names", "a\n" + two, "28,2 1x39"},
		{"away", text("b", "a  -") + two, ""},
		{"in a group in a group", text("a", "  b", "    = 1 | 2",
			"    1  cat", "    2  cat"), "51,3 1x38"},
		{"none between the places of a +",
			text("= _ | _+", "a", "b", "c"), "34,1 1x40"},
		{"nor by a part where nothing shows",
			text("= a | b | c", "a", "b  -", "c"), "51,1 1x40"},
		{"by hand", text("a  40,10 20x20"),
			"38,10 1x20, 61,10 1x20, 40,30 20x1"},
		{"by hand, in a corner", text("a  80,30 22x11"),
			"78,30 1x11, 103,30 1x11, 80,41 22x1"},
	} {
		s, err := laid(read(t, c.text), 100, 40)
		if err != nil {
			t.Fatal(err)
		}
		var at []string
		for _, g := range append(s.Kids, s) {
			for _, e := range g.Edges {
				if g.Hand || g == s {
					at = append(at, e.At.String())
				}
			}
		}
		same(t, c.rule, strings.Join(at, ", "), c.edges)
	}
}

// An edge that moves gives both sides what they have then: one with a size
// gets it anew, and those that pull do so by what they have, one that does not
// show by its share of that. No side gets less than a letter, or two rows.
func TestSize(t *testing.T) {
	for _, c := range []struct {
		shape, names string
		edge, by     int
		now          string
	}{
		{"_:25 | _", "a b", 0, 5, "_:30 | _"},
		{"_ / _:12", "a b", 0, -3, "_ / _:15"},
		{"_:25 | _:25", "a b", 0, 5, "_:53 | _:44"},
		{"_:25 | _:25 | _:25", "a b c", 0, 5, "_:36 | _:26 | _:32"},
		{"_ | _ | _", "a b c", 0, 5, "_*36 | _*26 | _*32"},
		{"_:25 | _ | _", "a b c", 1, 5, "_:25 | _*39 | _*30"},
		{"_ | _ | _", "a b- c", 0, 5, "_*53 | _*48 | _*44"},
		{"_ | _ | _:9", "a b c-", 0, 5, "_*53 | _*44 | _:9"},
		{"_:25 | _ | _", "a b c-", 0, 5, "_:30 | _ | _"},
		{"_*99 | _*99 | _", "a b c-", 0, 5, "_*53 | _*44 | _*1"},
		{"_:25 | _", "a b", 0, -99, "_:1 | _"},
		{"_:25 | _", "a b", 0, 99, "_:96 | _"},
		{"_ / _", "a b", 0, 99, "_*37 / _*2"},
		{"_ / _", "a b", 0, -99, "_*2 / _*37"},
		{"_:25 | (_ / _:12)", "a b c", 1, -3, "_:25 | (_ / _:15)"},
		{"_ | _ / _", "a b c", 0, 5, "(_ | _)*24 / _*15"},
		{"work", "a b c", 0, 5, "_:30 | (_ / _:12)"},
		{"_ | _>30+", "a b c", 0, 5, "_:36 | _>30+"},
		{"_>30+ | _", "a b c", 0, 5, "_>30+ | _:27"},
		{"_ | _>20+", "a b c d", 0, 99, "_:96 | _>20+"},
		{"_ | _ | _+", "a b c d", 0, 5, "_:27 | _:18 | _+"},
	} {
		was := strings.ReplaceAll(text(strings.Fields(c.names)...),
			"-", "  -")
		d := read(t, was)
		d.Pour(c.shape)
		s, err := laid(d, 100, 40)
		if err != nil {
			t.Fatal(err)
		}
		s.Edges[c.edge].Size(c.by)
		same(t, fmt.Sprintf("edge %d of %s by %d", c.edge, c.shape,
			c.by), d.String(), text("= "+c.now)+was)
	}
}

// A group by hand has three edges, its sides and the lower one, and stays in
// the room.
func TestSides(t *testing.T) {
	for _, c := range []struct {
		edge, by int
		now      string
	}{
		{0, -5, "35,10 25x20"},
		{0, -99, "2,10 58x20"},
		{0, 99, "59,10 1x20"},
		{1, 5, "40,10 25x20"},
		{1, -99, "40,10 1x20"},
		{1, 99, "40,10 62x20"},
		{2, 5, "40,10 20x25"},
		{2, -99, "40,10 20x2"},
		{2, 99, "40,10 20x31"},
	} {
		d := read(t, "a  40,10 20x20")
		s, err := laid(d, 100, 40)
		if err != nil {
			t.Fatal(err)
		}
		s.Kids[0].Edges[c.edge].Size(c.by)
		same(t, fmt.Sprintf("edge %d by %d", c.edge, c.by), d.String(),
			"a  "+c.now)
	}
}

// A tag has the group's own name, those under it and then of its kinds, and at
// the right end the signs; and says which of them show. Where they do not fit,
// the last name goes first. The desk's own has its groups, and at the right
// end its kind, less those that it has a group of.
func TestTag(t *testing.T) {
	for _, c := range []struct {
		w                    int
		text, of, tag, shows string
	}{
		{31, "a.md", "a.md", " a.md  read               –  ×",
			"a.md/read"},
		{31, "a.md  a.md\n  read  cat\n  1  ed", "a.md",
			" a.md  read  1            –  ×", "a.md/read"},
		{31, "1  $SHELL", "1", " 1  again                 –  ×", "1"},
		{31, "shell\n  1  $SHELL\n  2  ed", "shell",
			" shell  1  2  again       –  ×", "shell/1"},
		{31, "fm", "fm", " fm                       –  ×", "fm"},
		{31, "fm\n  ×  cat", "fm", " fm  ×                    –  ×",
			"fm/×"},
		{31, "fm  = fm | ×  fm", "fm",
			" fm                       –  ×", "fm fm/×"},
		{15, "a.md", "a.md", " a.md     –  ×", ""},
		{11, "a.md", "a.md", " a.m  –  ×", ""},
		{8, "a.md", "a.md", "   –  ×", ""},
		{5, "a.md", "a.md", " –", ""},
		{27, "= _ | _\nfm\nb  -\nc", "",
			" fm  b  c                 keys", "fm c"},
	} {
		d := read(t, c.text)
		s, err := laid(d, c.w, 2)
		if err != nil {
			t.Fatal(err)
		}
		tag, shows := "", []string(nil)
		of := s.For(desk.Run{Group: c.of})
		for _, w := range d.Tag(of, of.Line.Name) {
			if w.Text == "" {
				tag += "?"
			}
			tag += strings.Repeat(" ", w.X-len([]rune(tag)))
			tag += w.Text
			if w.Shows() {
				shows = append(shows, w.Run.Path())
			}
			if w.Run.Name != "" && w.Run.Group != c.of {
				t.Errorf("%s is in %q", w.Text, w.Run.Group)
			}
		}
		same(t, fmt.Sprint(c.w, " ", c.of, " of ", c.text),
			tag+NL+strings.Join(shows, " "), c.tag+NL+c.shows)
	}
}

// A kind is what fits a group's text, as rc's ~ has it: of an address the
// path, from the root and without its lines, and of a group of names each.
func TestKinds(t *testing.T) {
	for _, c := range []struct {
		kind, group string
		fits        bool
	}{
		{"*.md", "/a/b.md", true},
		{"*.md", "/a/b.mdx", false},
		{"/a/?.md", "/a/b.md:3,5", true},
		{"/a/b.md", "/a/b.md:/a word/", true},
		{"/a/[a-c].md", "/a/b.md", true},
		{"/a/[~a-c].md", "/a/b.md", false},
		{"/a/[~x].md", "/a/b.md", true},
		{"/a/[b.md", "/a/[b.md", false},
		{"/home", "~/", true},
		{"/*", "b.md", true},
		{"https:*", "b  https://a.b:80/c", true},
		{"cat *", "b  cat b.md", true},
		{"/*", "b  cat b.md", false},
		{"$SHELL", "b\n  1  cat\n  2  $SHELL", true},
	} {
		d, err := desk.Read(c.group, c.kind+"\n  has  ed")
		if err != nil {
			t.Fatal(err)
		}
		s, err := d.Lay(100, 40)
		if err != nil {
			t.Fatal(err)
		}
		tag := d.Tag(s.Kids[0], s.Kids[0].Line.Name)
		if fits := tag[len(tag)-1].Text == "has"; fits != c.fits {
			t.Errorf("%s fits %s: %v", c.group, c.kind, fits)
		}
	}
}

// changed is the lines that are in one text and not in the other: a - before
// each that went, and then a + before each that came.
func changed(was, now string) (out string) {
	a, b := strings.Split(was, NL), strings.Split(now, NL)
	for _, l := range a {
		if !slices.Contains(b, l) {
			out += "- " + l + NL
		}
	}
	for _, l := range b {
		if !slices.Contains(a, l) {
			out += "+ " + l + NL
		}
	}
	return out
}

// Each word changes these lines of what the one before left. The first is from
// no group, and one that is said with a group is asked from there.
func TestDo(t *testing.T) {
	now := work + text("keys.md  keys.md", "  = read")
	for _, c := range []struct{ from, word, name, change string }{
		{"", "away", "shell", text("- shell", "+ shell  -")},
		{"", "away", "shell", text("- shell  -", "+ shell")},
		{"view/edit", "away", "", text(
			"- view    = read", "+ view  -  = read")},
		{"", "full", "view", text(
			"- view  -  = read", "+ view  +  = read")},
		{"", "full", "fm", text(
			"- fm", "- view  +  = read",
			"+ fm  +", "+ view  = read")},
		{"fm", "full", "", text("- fm  +", "+ fm")},
		{"", "show", "keys.md", text("- shell", "+ shell  -")},
		{"", "go", "%1", text("- shell  -", "+ shell")},
		{"", "show", "view/edit", text(
			"- view  = read", "+ view  = edit")},
		{"", "show", "%edit | read:9", text(
			"- view  = edit", "+ view  = edit | read:9")},
		{"", "go", "read", ""},
		{"", "press", "edit", ""},
		{"fm", "press", "view", ""},
		{"", "close", "read", text(
			"- view  = edit | read:9", "-   read  ol read",
			"+ view  = edit | _:9")},
		{"view/edit", "close", "", text(
			"- view  = edit | _:9", "-   edit  ed")},
		{"shell/1", "close", "", text(
			"- shell", "-   1     $SHELL")},
		{"", "press", "keys.md", text("-   = read")},
		{"", "show", "keys.md/read", text(
			"- keys.md  keys.md",
			"+ keys.md  = read  keys.md")},
		{"", "press", "keys.md", text(
			"- keys.md  = read  keys.md", "+ keys.md")},
		{"", "show", "keys.md/read", text(
			"- keys.md", "+ keys.md  = read  keys.md")},
		{"", "press", "keys", text("+ keys  9,9 9x9  cat")},
		{"", "go", "%keys", ""},
		{"", "close", "fm", text("- fm")},
		{"", "go", "fm", text("+ fm")},
	} {
		d := read(t, now)
		_, err := d.Do(c.word, c.name, desk.From(c.from, ""))
		if err != nil {
			t.Fatalf("%s %s: %v", c.word, c.name, err)
		}
		same(t, strings.Join([]string{c.from, c.word, c.name}, " "),
			changed(now, d.String()), c.change)
		now = d.String()
		same(t, c.word+" "+c.name+", read again", poured(d, 100, 40),
			poured(read(t, now), 100, 40))
	}
}

// What a word does to other groups, and to the rest of its own.
func TestOthers(t *testing.T) {
	for _, c := range []struct{ was, from, word, name, change string }{
		{text("= _ | _", "a", "b  +", "c  -"), "", "go", "a",
			text("- b  +", "+ b")},
		{text("= _ | _", "a", "b  +", "c  -"), "", "go", "b", ""},
		{text("a  9,9 9x9", "b", "c"), "", "go", "c",
			text("- b", "+ b  -")},
		{text("a", "b  - 9,9 9x9"), "", "go", "b",
			text("- b  - 9,9 9x9", "+ b  9,9 9x9")},
		{text("a  cat", "  1  ed"), "a/1", "away", "a",
			text("- a  cat", "+ a  -  cat")},
		{text("a  cat", "  1  ed"), "a/1", "close", "1",
			text("-   1  ed")},
		{text("a.md", "  = read"), "", "show", "a.md/– | a.md/×",
			text("-   = read", "+   = – | ×")},
		{text("a  -", "  1  +  ed", "  2  ed", "  3  ed"), "", "show",
			"2 | 3", text("- a  -", "-   1  +  ed", "+ a  = 2 | 3",
				"+   1  ed")},
		{work, "shell/1", "show", "side / _", text("- shell",
			"+ shell  = side / _")},
		{text("a  = 1  a", "  1  ed"), "", "press", "a",
			text("- a  = 1  a", "+ a  a")},
		{work, "view/edit", "close", "", text("- view    = read",
			"-   edit  ed", "-   read  ol read")},
		{work + text("  2  $SHELL"), "shell/1", "close", "",
			text("-   1     $SHELL")},
		{deep, "", "away", "a/1", text("-   1  ed", "+   1  -  ed")},
		{deep, "", "away", "a/b/2", text("-     2  -  ed",
			"+     2  ed")},
		{deep, "a/b/1", "away", "", text("-   b  = 1 | _",
			"+   b  -  = 1 | _")},
		{deep, "a/b/1", "full", "", text("-   b  = 1 | _",
			"+   b  +  = 1 | _")},
		{deep, "", "full", "a/b/2", text("-     2  -  ed",
			"+     2  +  ed")},
		{deep, "a/– %a/b/1", "away", "", text("- a  = _ | b",
			"+ a  -  = _ | b")},
		{deep, "a/⛶ %a/b/1", "full", "", text("- a  = _ | b",
			"+ a  +  = _ | b")},
		{deep, "a/× %a/b/1", "close", "", text("- a  = _ | b",
			"-   1  ed", "-   b  = 1 | _", "-     1  ed",
			"-     2  -  ed")},
		{strings.Replace(deep, "    1  ed", "    1  $SHELL", 1),
			"a/× %a/b/1", "close", "", text("-   b  = 1 | _",
				"-     1  $SHELL", "+   b  = _ | _")},
		{deep, "a/b/2", "go", "2", text("-   b  = 1 | _",
			"-     2  -  ed", "+   b  = 2", "+     2  ed")},
		{deep, "a/1", "show", "%a/b/2 | %a/b/1", text("-   b  = 1 | _",
			"-     2  -  ed", "+   b  = 2 | 1", "+     2  ed")},
		{deep, "", "show", "1 / b:9", text("- a  = _ | b",
			"+ a  = 1 / b:9")},
		{deep, "", "close", "a/b/1", text("-   b  = 1 | _",
			"-     1  ed", "+   b  = _ | _")},
		{deep, "", "close", "a/b", text("- a  = _ | b",
			"-   b  = 1 | _", "-     1  ed", "-     2  -  ed",
			"+ a  = _ | _")},
		{text("fm", "a", "  b", "    1  ed"), "", "close", "a/b/1",
			text("- a", "-   b", "-     1  ed")},
	} {
		d := read(t, c.was)
		fr, card, _ := strings.Cut(c.from, " ")
		_, err := d.Do(c.word, c.name, desk.From(fr, card))
		if err != nil {
			t.Fatal(err)
		}
		same(t, strings.Join([]string{c.from, c.word, c.name,
			"on\n" + c.was}, " "), changed(c.was, d.String()),
			c.change)
	}
}

// loose gives a group the place that it shows at, or takes that from its line,
// which stays where it is. A tab that is loose, or moved, is the last of where
// it goes, and shows there; its name stays where it is free, and a group with
// no tab left goes.
func TestLoose(t *testing.T) {
	over := text("fm", "a  9,9 9x9  ed", "b  -  ed")
	for _, c := range []struct{ was, from, word, name, change string }{
		{work, "", "loose", "shell", text("- shell",
			"+ shell  28,28 72x12")},
		{work, "view/edit", "loose", "", text("- view    = read",
			"+ view  28,0 72x27  = read")},
		{over, "", "loose", "a", text("- a  9,9 9x9  ed", "+ a  ed")},
		{over, "", "loose", "b", "b does not show"},
		{text("fm", "a  - 9,9 9x9  ed"), "", "loose", "a", text(
			"- a  - 9,9 9x9  ed", "+ a  -  ed")},
		{over + text("c  - 8,8 8x8  ed"), "", "loose", "*", text(
			"- a  9,9 9x9  ed", "- c  - 8,8 8x8  ed", "+ a  ed",
			"+ c  -  ed")},
		{text("b  -  ed", "fm"), "", "loose", "*", text("- fm",
			"+ fm  0,0 100x40")},
		{work, "", "loose", "$SHELL*", text("- shell",
			"+ shell  28,28 72x12")},
		{work, "", "loose", "read", text("- view    = read",
			"-   read  ol read", "+ view  = _",
			"+ read  28,0 72x27  ol read")},
		{work, "", "loose", "edit", text("-   edit  ed",
			"+ edit  28,0 72x27  ed")}, // as view, for it is away
		{work, "", "loose", "shell/1", text("- shell",
			"-   1     $SHELL", "+ 1  28,28 72x12  $SHELL")},
		{deep, "", "loose", "a/b", text("- a  = _ | b",
			"-   b  = 1 | _", "-     1  ed", "-     2  -  ed",
			"+ a  = _ | _", "+ b  51,1 49x39  = 1 | _",
			"+   2  -  ed")},
		{text("a", "  b", "    1  ed"), "a/b/1", "loose", "", text(
			"- a", "-   b", "-     1  ed", "+ b  0,0 100x40",
			"+   1  ed")},
		{text("a  = 1 | 2", "  1  ed", "  2  ed", "  3  ed"), "",
			"loose", "3", text("-   3  ed",
				"+ 3  0,0 100x40  ed")},
		{text("a", "  1  +  ed"), "", "loose", "1", text("- a",
			"-   1  +  ed", "+ 1  0,0 100x40  ed")},
		{text("fm", "a  -", "  1  ed"), "", "loose", "1",
			"a does not show"},
		{text("fm", "a", "  b", "    1  ed", "    2  ed"), "", "loose",
			"a/b/2", "b does not show"},
		{text("= _ | _", "fm", "a", "  fm", "  1  ed"), "", "loose",
			"a/fm", text("-   fm", "+ fm.2  51,0 49x40  fm")},
		// one that stands there is not hidden
		{text("a  = 1 | _", "  1  ed", "  2  ed", "b  0,1 50x39  ed"),
			"", "loose", "1", text("- a  = 1 | _", "-   1  ed",
				"+ a  = _ | _", "+ 1  3,2 45x38  ed")},
		{text("fm  0,0 50x40", "b  3,1 50x40  ed", "a  ed"), "",
			"loose", "a", text("- a  ed",
				"+ a  6,2 94x38  ed")},
		{work, "", "move", "1  shell", ""},
		// where no group is called so it is its name
		{work, "", "move", "1  tests", text("-   1     $SHELL",
			"+   tests  $SHELL")},
		{work, "", "move", "read  %notes", text("- view    = read",
			"-   read  ol read", "+ view  = notes",
			"+   notes  ol read")},
		{work, "", "move", "fm  files", text("- fm", "+ files  fm")},
		{text("2  = 2 | 3  ed", "  3  ed"), "", "move", "2  a", text(
			"- 2  = 2 | 3  ed", "+ a  = a | 3  ed")},
		{deep, "", "move", "a/b  c", text("- a  = _ | b",
			"-   b  = 1 | _", "+ a  = _ | c", "+   c  = 1 | _")},
		{work, "", "move", "1  edit", "edit is no group for 1"},
		{deep, "a/1", "move", "a/b/1  2", `"2" is no new name`},
		{work, "", "move", "1  view/a", `"view/a" is no new name`},
		{text("fm", "a", "  b", "    1  ed"), "", "move", "a/b/1  a",
			text("- fm", "-   b", "-     1  ed", "+ fm  -",
				"+   1  ed")},
		{work, "", "move", "1  view", text("- view    = read",
			"- shell", "+ view  = 1")},
		{work, "", "move", "view  shell", text("- view    = read",
			"-   edit  ed", "-   read  ol read",
			"+   view  = read", "+     edit  ed",
			"+     read  ol read")},
		{work, "", "move", "edit  fm", text("- fm", "+ fm  = edit",
			"+   fm")},
		{text("a  cat", "  1  ed", "fm"), "", "move", "fm  a", text(
			"- a  cat", "- fm", "+ a  = fm  cat", "+   fm")},
		{"k.md" + NL + deep, "", "move", "a/1  k.md", text(
			"- k.md", "+ k.md  = 1  k.md")},
		{deep, "", "move", "a/1  a/b", text("-   1  ed",
			"+     3  ed")},
		{deep, "", "move", "a/b/1  a", text("- a  = _ | b",
			"-   b  = 1 | _", "-     1  ed", "+ a  = 2",
			"+   b  = _ | _", "+   2  ed")},
		{deep, "", "move", "a/b  a/b/2", "2 is no group for b"},
	} {
		d := read(t, c.was)
		d.Room = desk.Place{W: 100, H: 40}
		_, err := d.Do(c.word, c.name, desk.From(c.from, ""))
		got := changed(c.was, d.String())
		if err != nil {
			got = err.Error()
		}
		same(t, strings.Join([]string{c.from, c.word, c.name,
			"on\n" + c.was}, " "), got, c.change)
	}
	d := read(t, work)
	_, err := d.Do("loose", "fm", desk.Run{})
	same(t, "with no room", fmt.Sprint(err), "no window shows the desk")
	d.Put("fm", desk.Place{W: 9, H: 9})
	d.Do("loose", "fm", desk.Run{})
	same(t, "back, with none", d.String(), work)
	d.Room = desk.Place{W: 100, H: 40}
	for _, name := range []string{"loose edit", "move edit  view"} {
		word, name, _ := strings.Cut(name, " ")
		if _, err := d.Do(word, name, desk.Run{}); err != nil {
			t.Error(err)
		}
	}
	same(t, "edit, out and in again", d.String(), text("= work", "fm",
		"view  = edit", "  read  ol read", "  edit  ed", "shell",
		"  1     $SHELL"))
}

// What is written of a tab or a group is read as the text is, and what is not
// one is refused. With no path it is a new group, with a terminal.
func TestWrite(t *testing.T) {
	for _, c := range []struct{ path, line, change string }{
		{"view", "view   = edit", text("- view    = read",
			"+ view  = edit")},
		{"view", "view    = read", ""},
		{"shell", " logs  9,9 9x9 ", text("- shell",
			"+ logs  9,9 9x9")},
		{"shell/1", "log  $SHELL", text("-   1     $SHELL",
			"+   log  $SHELL")},
		{"fm", "fm", ""},
		{"fm", "= fm", `"= fm" is no group`},
		{"fm", "fm  = fm", `"fm  = fm" is no group`},
		{"", "work", text("+ work", "+   1  $SHELL")},
		{"", "work  = _+  ed", text("+ work  = _+  ed",
			"+   1  $SHELL")},
		{"", "", `"" is no group`},
		{"", "work  = (",
			`the text would say line 8: "(" is no place`},
	} {
		d := read(t, work)
		at, err := d.Write(c.path, c.line)
		got := changed(work, d.String())
		if err != nil {
			got = err.Error()
		}
		same(t, c.path+" is "+c.line+", at "+at.Path(), got, c.change)
	}
	d := read(t, deep)
	d.Write("a/b", "c  = 2")
	same(t, "a group in one, whose shape has it", d.String(), text(
		"a  = _ | c", "  1  ed", "  c  = 2", "    1  ed",
		"    2  -  ed"))
}

// deep is a group in a group.
var deep = text("a  = _ | b", "  1  ed", "  b  = 1 | _", "    1  ed",
	"    2  -  ed")

// Where the shape has a + one comes in the place of those that fit no more: of
// the ones that have its place the last that never had the eye goes, or else
// the one that had it longest ago. Any other shape is its name alone.
func TestShow(t *testing.T) {
	row := text("a  = 4 | _>30+", "  1  ed", "  2  ed", "  3  -  ed",
		"  4  ed")
	for _, c := range []struct {
		was, eyed, name string
		w               int
		change          string
	}{
		{row, "", "a/3", 100, text("-   2  ed", "-   3  -  ed",
			"+   2  -  ed", "+   3  ed")},
		{row, "a/2", "a/3", 100, text("-   1  ed", "-   3  -  ed",
			"+   1  -  ed", "+   3  ed")},
		{row, "a/2 a/4 a/1", "a/3", 100, text("-   1  ed",
			"-   3  -  ed", "+   1  -  ed", "+   3  ed")},
		{row, "a/1 a/2", "a/3", 60, text("-   1  ed", "-   2  ed",
			"-   3  -  ed", "+   1  -  ed", "+   2  -  ed",
			"+   3  ed")},
		{row, "", "a/3", 130, text("-   3  -  ed", "+   3  ed")},
		{row, "", "a/3", 0, text("-   3  -  ed", "+   3  ed")},
		{row, "", "a/2", 100, ""},
		{text("a  - = _+  ed", "  1  ed"), "", "a", 100,
			text("- a  - = _+  ed", "+ a  ed")},
		{strings.Replace(row, "3  -", "3  +", 1), "", "a/1", 130,
			text("-   3  +  ed", "+   3  ed")},
		{strings.Replace(row, " | _>30+", "", 1), "", "a/3", 100,
			text("- a  = 4", "-   3  -  ed", "+ a  = 3",
				"+   3  ed")},
		{text("a  = _+", "  1  $SHELL"), "", "again", 100,
			text("- a  = _+", "+ a  = again")},
		{text("a", "  b  -  = _>40+", "    1  ed", "    2  ed",
			"    3  -  ed", "c"), "a/b/2", "a/b/3", 100, text(
			"-   b  -  = _>40+", "-     1  ed", "-     3  -  ed",
			"+   b  = _>40+", "+     1  -  ed", "+     3  ed")},
	} {
		d := read(t, c.was)
		if c.w > 0 {
			d.Room = desk.Place{W: c.w, H: 40}
		}
		for _, name := range strings.Fields(c.eyed) {
			d.Eyed = append(d.Eyed, desk.From(name, ""))
		}
		for _, word := range []string{"show", "go"} {
			_, err := d.Do(word, c.name, desk.Run{})
			if err != nil {
				t.Fatal(err)
			}
			same(t, fmt.Sprintf("%s %s at %d, eyed %s, of\n%s",
				word, c.name, c.w, c.eyed, c.was),
				changed(c.was, d.String()), c.change)
		}
	}
}

// Whatever the shape, the marks and the room, on the desk or in a group, what
// shows stands in the room, none over another; and what a word goes to shows,
// to who reads the text after it too.
func TestAny(t *testing.T) {
	marks := []string{"", "  -", "  +"}
	try := func(was, name string, w int) {
		d := read(t, was)
		d.Room = desk.Place{X: 2, Y: 1, W: w, H: 9}
		if name != "" {
			d.Do("go", name, desk.Run{})
		}
		s, err := laid(read(t, d.String()), w, 9)
		if err != nil && strings.HasSuffix(err.Error(), "no room") {
			return
		}
		seen, taken := name == "", map[[2]int]bool{}
		for _, k := range s.Shown() {
			seen = seen || k.Line.Name == name
			for i := range k.At.W * k.At.H {
				x, y := k.At.X+i%k.At.W, k.At.Y+i/k.At.W
				if taken[[2]int{x, y}] || x < 2 || x >= 2+w ||
					y < 1 || y >= 1+9 {
					t.Fatalf("%s %s at %d wide, of\n%s",
						k.Run.Path(), k.At, w, d)
				}
				taken[[2]int{x, y}] = true
			}
		}
		if err != nil || !seen {
			t.Fatalf("%v, %s shows: %v at %d wide, of\n%s\nby\n%s",
				err, name, seen, w, was, d)
		}
	}
	for _, shape := range []string{"_", "_ | _", "_ / _+", "_>9+ | _",
		"_:5 | b", "(_+ / b):9 | _*2", "_ | (_:3+ / _)"} {
		for n := range 54 {
			was := text("= "+shape, "a"+marks[n%3],
				"b"+marks[n/3%3], "c"+marks[n/9%3])
			if n >= 27 {
				was = "g" + NL + "  " + strings.ReplaceAll(was,
					NL, NL+"  ")
			}
			for _, name := range []string{"", "a", "b", "c"} {
				for _, w := range []int{1, 3, 12, 40} {
					try(was, name, w)
				}
			}
		}
	}
}

// One that is shown in the place of another gives it back as it goes, on the
// desk as in a group. One that was put away stays so, and so does the one that
// had the place of one that is away itself.
func TestBack(t *testing.T) {
	was := text("= _ | _", "fm", "1  $SHELL", "2  -  $SHELL",
		"3  -  $SHELL", "a  = _:9999+", "  1  -  ed", "  2  ed",
		"  3  ed", "  b  = _:9999+", "    1  -  ed", "    2  ed",
		"    3  ed", "c  = 2", "  1  ed", "  2  ed", "  3  ed")
	for _, c := range []struct{ rule, words, shows string }{
		{"the first has it", "", "fm 1"},
		{"then the third", "go 3", "fm 3"},
		{"which goes", "go 3, close 3", "fm 1"},
		{"one after another", "go 2, go 3, close 3", "fm 2"},
		{"and all of them", "go 2, go 3, close 3, close 2", "fm 1"},
		{"it came back by a word", "go 2, go 1, close 2", "fm 1"},
		{"it was put away", "away 1, go 2, close 2", "fm a/2"},
		{"and so it was once it had come back",
			"go 2, go 1, away 1, close 2", "fm a/2"},
		{"both are away", "go 2, away 2, close 2", "fm a/2"},
		{"all were put away, and one came back",
			"go 2, away $SHELL*, go 2, close 2", "fm a/2"},
		{"there and back again", "go 2, go 3, go 2, close 2", "fm 3"},
		{"and the one before those", "go 2, go 3, go 2, close 2, " +
			"close 3", "fm 1"},
		{"the last was put away", "go 2, go 3, away 3, go 2, close 2",
			"fm 1"},
		{"by a hand, too", "go 2, go 1, 1 > 1  -, close 2", "fm a/2"},
		{"by a hand it came back full", "go 2, 1  - > 1  +, close 2",
			"1"},
		{"one between went", "go 2, go 3, close 2, close 3", "fm 1"},
		{"a tab that is called so goes", "go 2, close a/2", "fm 2"},
		{"one was put away for such a tab",
			"away 1, go a/2, go 2, close 2", "fm a/2"},
		{"a tab", "go a/3", "fm a/3"},
		{"that goes", "go a/3, close a/3", "fm a/2"},
		{"one in a group in a group", "go a/b/3, close a/b/3",
			"fm a/b/2"},
		{"with the last of its tabs a group goes", "go a/b, " +
			"close a/b/1, close a/b/2, close a/b/3", "fm a/2"},
		{"one that a shape had alone", "go c/3, close c/3", "fm c/2"},
		{"as that is made loose", "go c/3, loose c/3", "fm c/2 4"},
		{"as that is moved", "go c/3, move c/3  fm", "fm/3 c/2"},
		{"one between went", "go c/3, go c/1, close c/3, close c/1",
			"fm c/2"},
		{"there and back in it", "go c/3, go c/1, go c/3, close c/3",
			"fm c/1"},
		{"and the one before those", "go c/3, go c/1, go c/3, " +
			"close c/3, close c/1", "fm c/2"},
		{"said again", "go c/3, go c/3, close c/3", "fm c/2"},
		{"shown again", "go c/3, show c/3, close c/3", "fm c/2"},
		{"the one before was put away",
			"go c/3, away c/3, go c/2, close c/2", "fm c/1"},
		{"it is shown beside that by then",
			"go c/3, show c/2 | c/3, close c/3", "fm c/1 c/2"},
		{"that is away", "go c/3, away c/3, close c/3", "fm c/1"},
	} {
		d := read(t, was)
		for _, w := range strings.Split(c.words, ", ") {
			now := d.String()
			was, is, by := strings.Cut(w, " > ") // a hand
			if by {
				now = strings.Replace(now, NL+was, NL+is, 1)
			}
			next := read(t, now)
			next.Heirs(d) // as a host does
			next.Room = desk.Place{W: 100, H: 40}
			d = next
			if word, name, ok := strings.Cut(w, " "); ok && !by {
				_, err := d.Do(word, name, desk.Run{})
				if err != nil {
					t.Fatal(c.rule, err)
				}
			}
		}
		s, err := d.Lay(100, 40)
		if err != nil {
			t.Fatal(err)
		}
		var shows []string
		for _, k := range s.Shown() {
			shows = append(shows, k.Run.Path())
		}
		same(t, c.rule, strings.Join(shows, " "), c.shows)
	}
}

// away takes a pattern too, of what groups run: it puts all of these away, or
// where all are brings them back, and the one that had the eye last, or else
// the first, has its place.
func TestAwayAll(t *testing.T) {
	now := text("= _ | _", "fm", "1  $SHELL", "a  = 2", "  2  $SHELL -l",
		"b.md", "3  9,9 9x9  $SHELL", "4  -  cat")
	all := text("- 1  $SHELL", "- a  = 2", "- 3  9,9 9x9  $SHELL",
		"+ 1  -  $SHELL", "+ a  -  = 2", "+ 3  - 9,9 9x9  $SHELL")
	for _, c := range []struct{ eyed, change, at string }{
		{"fm", all, "1"},
		{"fm", text("- 1  -  $SHELL", "- a  -  = 2",
			"- 3  - 9,9 9x9  $SHELL", "+ 1  $SHELL", "+ a  = 2",
			"+ 3  9,9 9x9  $SHELL"), "1"},
		{"fm", all, "1"},
		{"a/2", text("- a  -  = 2", "- 3  - 9,9 9x9  $SHELL",
			"+ a  = 2", "+ 3  9,9 9x9  $SHELL"), "a"},
	} {
		d := read(t, now)
		d.Eyed = []desk.Run{desk.From(c.eyed, "")}
		at, err := d.Do("away", "$SHELL*", desk.Run{})
		if err != nil {
			t.Fatal(err)
		}
		same(t, "eyed "+c.eyed+" on\n"+now, changed(now, d.String())+
			at.Path(), c.change+c.at)
		now = d.String()
	}
}

// Two terminals are in one group where they are asked for so, and its shape
// says what the group is itself by its name. Each goes alone, and the group
// with the last.
func TestBeside(t *testing.T) {
	now := text("= _ | _ | _", "1  9,9 9x9  $SHELL", "$SHELL",
		"view  = read", "  edit  ed", "  read  ol read")
	then := func(what string, d *desk.Desk, err error, change string) {
		t.Helper()
		if err != nil {
			change = err.Error() + " and no error"
		}
		same(t, what, changed(now, d.String()), change)
		now = d.String()
		read(t, now)
	}
	for _, c := range []struct{ on, op, change string }{
		{"1", " | ", text("- 1  9,9 9x9  $SHELL",
			"+ 1  9,9 9x9  = 1 | 2  $SHELL", "+   2  $SHELL")},
		{"1/2", " / ", text("- 1  9,9 9x9  = 1 | 2  $SHELL",
			"+ 1  9,9 9x9  = 1 / 2 / 3  $SHELL",
			"+   3  $SHELL")},
		{"$SHELL", " | ", text("- $SHELL",
			"+ $SHELL  = $SHELL | 1  $SHELL", "+   1  $SHELL")},
		{"view/read", " | ", text("- view  = read",
			"+ view  = read | 1")},
	} {
		d := read(t, now)
		_, err := d.Beside(desk.From(c.on, ""), c.op)
		then("beside "+c.on, d, err, c.change)
	}
	for _, c := range []struct{ from, word, name, change string }{
		{"1", "press", "1", ""}, // in sight, and so but the eye moves
		{"1/2", "show", "", text(
			"- 1  9,9 9x9  = 1 / 2 / 3  $SHELL",
			"+ 1  9,9 9x9  = 2  $SHELL")},
		{"", "go", "%1", text("- 1  9,9 9x9  = 2  $SHELL",
			"+ 1  9,9 9x9  $SHELL")},
		{"1", "show", "3 | 1", text("- 1  9,9 9x9  $SHELL",
			"+ 1  9,9 9x9  = 3 | 1  $SHELL")},
		{"1", "show", "", text("- 1  9,9 9x9  = 3 | 1  $SHELL",
			"+ 1  9,9 9x9  $SHELL")},
		{"1", "show", "1 | 2", text("- 1  9,9 9x9  $SHELL",
			"+ 1  9,9 9x9  = 1 | 2  $SHELL")},
		{"1", "close", "", text("- 1  9,9 9x9  = 1 | 2  $SHELL",
			"+ 1  9,9 9x9  = _ | 2")},
		{"1/3", "close", "", text("-   3  $SHELL")},
		{"1/2", "close", "", text("- 1  9,9 9x9  = _ | 2",
			"-   2  $SHELL")},
	} {
		d := read(t, now)
		_, err := d.Do(c.word, c.name, desk.From(c.from, ""))
		then(c.from+" "+c.word+" "+c.name, d, err, c.change)
	}
	_, err := read(t, work).Beside(desk.Run{}, " | ")
	same(t, "beside none", fmt.Sprint(err), "no group there")
}

// What a word cannot do it says.
func TestRefused(t *testing.T) {
	for _, c := range []struct{ word, name, says string }{
		{"away", "", "which name?"},
		{"show", "", "which name?"},
		{"away", "nosuch", "nosuch names nothing"},
		{"away", "echo*", "echo* names nothing"},
		{"close", "$SHELL*", "$SHELL* names nothing"},
		{"close", "again", "again is on no line of the desk"},
		{"show", "nosuch", "no group has nosuch"},
		{"show", "1 | read", "no group has 1 | read"},
		{"show", "1 |", `"" is no place`},
		{"loose", "nosuch", "nosuch names nothing"},
		{"loose", "again", "again is on no line of the desk"},
		{"move", "edit", `"" is no new name`},
		{"move", "nosuch  view", "nosuch names nothing"},
		{"move", "edit  1", "1 is no group for edit"},
		{"move", "view  view", "view is no group for view"},
	} {
		_, err := read(t, work).Do(c.word, c.name, desk.Run{})
		same(t, c.word+" "+c.name, fmt.Sprint(err), c.says)
	}
}

// What is added is a tab that is away, called by the first number that is free
// in its group. That is the innermost with a terminal that it is said in, or
// else the one of the tab that had the eye last, or else the first. Where none
// has one it is a new group.
func TestAdd(t *testing.T) {
	was := text("fm", "a", "  1    $SHELL", "  b", "    1  $SHELL", "c",
		"    2  $SHELL -l", "    d", "      1  cat")
	for _, c := range []struct{ was, from, eyed, text, at, change string }{
		{was, "", "", "", "a/2", text("+   2  -  $SHELL")},
		{was, "", "", " cat a ", "a/2", text("+   2  -  cat a")},
		{was, "a/b/1", "", "", "a/b/2", text("+     2  -  $SHELL")},
		{was, "a/b", "", "", "a/b/2", text("+     2  -  $SHELL")},
		{was, "c/d/1", "a/1", "", "c/1", text("+     1  -  $SHELL")},
		{was, "fm", "fm c/2 a/1", "", "c/1",
			text("+     1  -  $SHELL")},
		{"fm", "fm", "fm", "", "shell/1", text("+ shell  -",
			"+   1  $SHELL")},
		{"", "", "", "cat a", "shell/1", text("+ shell  -",
			"+   1  cat a")},
		{text("1", "  2  $SHELL"), "", "", "", "1/3",
			text("+   3  -  $SHELL")},
		{"shell  cat", "", "", "", "shell.2/1", text("+ shell.2  -",
			"+   1  $SHELL")},
		{was, "", "", "%build cat a", "a/build",
			text("+   build  -  cat a")},
		{was, "", "", "%build", "a/build",
			text("+   build  -  $SHELL")},
		{was, "", "", "%1 cat", "a/1.2", text("+   1.2  -  cat")},
		{"fm", "", "", "%build cat", "shell/build", text("+ shell  -",
			"+   build  cat")},
		{was, "a/1", "", "%sys/", "sys/1", text("+ sys  -",
			"+   1  $SHELL")},
	} {
		d := read(t, c.was)
		for _, name := range strings.Fields(c.eyed) {
			d.Eyed = append(d.Eyed, desk.From(name, ""))
		}
		at := d.Add(c.text, desk.From(c.from, ""))
		same(t, "add "+c.text+" from "+c.from+", eyed "+c.eyed+
			", to\n"+c.was, at.Path()+NL+
			changed(c.was, d.String()), c.at+NL+c.change)
		same(t, "read again", ran(read(t, d.String())), ran(d))
	}
}

// The hand gives a group a place, and makes a new one, called as it is told
// or, where that is taken, by its text; or a terminal.
func TestNew(t *testing.T) {
	at := desk.Place{X: 60, Y: 20, W: 30, H: 10}
	d, now := read(t, work), work
	then := func(what, change string) {
		same(t, what, changed(now, d.String()), change)
		now = d.String()
	}
	if err := d.Put("fm", at); err != nil {
		t.Error(err)
	}
	then("fm put", text("- fm", "+ fm  60,20 30x10"))
	d.New("keys.md:3", "/a/keys.md:3", &at)
	then("a new one", text("+ keys.md:3  60,20 30x10  /a/keys.md:3"))
	d.New("keys.md:3", "/a/keys.md:3", &at)
	then("another of it", text(
		"+ /a/keys.md:3  60,20 30x10  /a/keys.md:3"))
	d.New("", "", &at)
	then("one of nothing", text("+ 1  60,20 30x10  $SHELL"))
	d.New("log", "cat log", nil)
	same(t, "with a place each was the last, with none it is the first",
		d.String(), text("= work", "log  cat log", "fm  60,20 30x10")+
			strings.SplitAfter(work, "fm"+NL)[1]+
			text("keys.md:3  60,20 30x10  /a/keys.md:3",
				"/a/keys.md:3  60,20 30x10  /a/keys.md:3",
				"1  60,20 30x10  $SHELL"))
	d.New("work", "/a/work", &at)
	same(t, "one called as the shape of the desk", changed(now,
		d.String()), text("+ log  cat log",
		"+ /a/work  60,20 30x10  /a/work"))
	same(t, "read put", fmt.Sprint(d.Put("read", at)),
		"read is no group")
	d = read(t, "")
	d.New("fm", "", nil)
	same(t, "the first of all", d.String(), text("fm"))
	d = read(t, text("fm", "a  60,20 30x10"))
	d.Put("a", at)
	d.Put("fm", at)
	same(t, "one put where one stands", d.String(), text(
		"fm  63,21 27x9", "a  60,20 30x10"))
}

// ran is each run of a text, a line each: its path, and what runs, which on a
// group that is an address is of that.
func ran(d *desk.Desk) (out string) {
	for _, r := range d.Runs() {
		out += r.Path() + ": " + r.Text
		if r.Of != "" {
			out += " of " + r.Of
		}
		out += NL
	}
	return out
}

func TestRuns(t *testing.T) {
	d := read(t, text("fm", "/a.md:3", "view", "  edit  ed", "  x  b.c",
		"  b  /b.md", "    1  $SHELL", "    2  cat", "  1  $SHELL"))
	same(t, "what runs", ran(d), text(
		"fm: fm",
		"fm/–: fr away",
		"fm/×: fr close",
		"/a.md:3/read: ol read $card of /a.md:3",
		"/a.md:3/–: fr away of /a.md:3",
		"/a.md:3/×: fr close of /a.md:3",
		"view/edit: ed",
		"view/x: click b.c",
		"view/b/1: $SHELL",
		"view/b/2: cat of /b.md",
		"view/b/read: ol read $card of /b.md",
		"view/b/–: fr away of /b.md",
		"view/b/×: fr close of /b.md",
		"view/1: $SHELL",
		"view/read: ol read $card",
		"view/again: echo !! | p $card",
		"view/–: fr away",
		"view/×: fr close",
		"keys: cat"))
}

// What runs is looked for once for a text, so a program that goes meanwhile is
// one till the text is read again.
func TestOnce(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	name := filepath.Join(bin, "tool")
	os.WriteFile(name, []byte("#!/bin/sh"+NL), 0o755)
	d := read(t, text("fm", "a  tool"))
	was := ran(d)
	os.Remove(name)
	same(t, "read before", ran(d), was)
	if ran(read(t, d.String())) == was {
		t.Error("read again, tool runs still")
	}
}

// A name is a tab of the group that it is said from, or of one around that,
// and so a group on the desk; or else the first tab of those. One deeper has
// its path, and after a % a path goes first. None is the one it is said from.
func TestFind(t *testing.T) {
	d := read(t, work+text("  log", "    1  -  $SHELL", "    2  $SHELL",
		"    3  $SHELL", "keys.md  /keys.md", "log  cat", "a  ed",
		"  a  cat"))
	for _, c := range []struct{ fr, card, name, is string }{
		{"", "", "edit", "view/edit"},
		{"", "", "%1", "shell/1"},
		{"", "", "view/read", "view/read"},
		{"", "", "read", "view/read"},
		{"keys.md", "", "read", "keys.md/read"},
		{"keys.md/read", "/keys.md", "", "keys.md/read"},
		{"view/×", "%edit", "", "view/edit"},
		{"view/gone", "", "", "view"},
		{"fm", "", "", "fm"},
		{"", "", "", "which name?"},
		{"fm", "", "nosuch", "nosuch names nothing"},
		{"", "", "2", "2 names nothing"},
		{"", "", "%shell/log/2", "shell/log/2"},
		{"shell/log/2", "", "1", "shell/log/1"},
		{"shell/log/2", "", "log", "shell/log"},
		{"shell/1", "", "%log", "log"},
		{"fm", "", "log", "log"},
		{"a", "", "a", "a/a"},
		{"fm", "", "a", "a"},
		{"shell/×", "%shell/log/3", "", "shell/log/3"},
		{"shell/log/×", "%shell/log/3", "", "shell/log/3"},
	} {
		n, err := d.Find(c.name, desk.From(c.fr, c.card))
		got := fmt.Sprint(err)
		if err == nil {
			got = n.Run.Path()
		}
		same(t, fmt.Sprintf("%q from %q, %q", c.name, c.fr, c.card),
			got, c.is)
	}
}

// To who reads a name, or types to it, a group that runs nothing itself means
// the name that it shows.
func TestMeans(t *testing.T) {
	d := read(t, work+text("ed  = nosuch", "  4  ed", "2  = 3  $SHELL",
		"  3  $SHELL")+deep)
	for _, c := range []struct{ name, is string }{
		{"view", "view/read"},
		{"2", "2"}, // whatever it shows
		{"edit", "view/edit"},
		{"fm", "fm"},
		{"ed", "ed"}, // it can show nothing
		{"a", "a/1"}, // the first of two
		{"a/b", "a/b/1"},
		{"nosuch", "nosuch names nothing"},
	} {
		r, err := d.Means(c.name, desk.Run{})
		got := r.Path()
		if err != nil {
			got = err.Error()
		}
		same(t, c.name, got, c.is)
	}
}

// The first terminal is what is handed a text where none had the eye.
func TestShell(t *testing.T) {
	for _, c := range []struct{ text, is string }{
		{work, "shell/1"},
		{text("a", "  b  cat x", "  c  $SHELL"), "a/c"},
		{text("fm", "ed"), "no terminal"},
	} {
		r, err := read(t, c.text).Shell()
		got := r.Path()
		if err != nil {
			got = err.Error()
		}
		same(t, "in\n"+c.text, got, c.is)
	}
}

// A desk ends with the first group that is itself a view.
func TestEnds(t *testing.T) {
	view := regexp.MustCompile("^(ed|fm)").MatchString
	for _, c := range []struct{ text, with string }{
		{work, "fm"},
		{text("1  $SHELL", "a  ed x", "fm"), "a"},
		{text("view", "  edit  ed", "fm"), "fm"},
		{text("1  $SHELL"), ""},
	} {
		d, with := read(t, c.text), ""
		for _, r := range d.Runs() {
			if d.Ends(r, view) {
				with += r.Path()
			}
		}
		same(t, "ends\n"+c.text, with, c.with)
	}
}

// A line is for each name whose program a host has, with a mark for how it is
// seen, and what the host says of it besides; by its path where one before it
// is called so, or where it is deeper.
func TestListed(t *testing.T) {
	d := read(t, work+text("  2       $SHELL", "  log", "    3     $SHELL",
		"notes  -  = notes | 1  ed", "  1     $SHELL", "  4  cat"))
	same(t, "what a host has", d.Listed(func(r desk.Run) desk.Seen {
		return map[string]desk.Seen{
			"fm": {Program: "fm", Eye: true, In: true},
			"view/edit": {Program: "ed", Says: "unsaved",
				Before: true},
			"view/read":   {Program: "ol", In: true},
			"shell/2":     {Program: "vi"},
			"shell/log/3": {Program: "tail"},
			"notes":       {Program: "ed"},
			"notes/1":     {Program: "bash", Before: true},
			"notes/4":     {Program: "cat"},
			"shell/1":     {Program: "bash", In: true},
			"keys":        {Program: "cat"},
		}[r.Path()]
	}), strings.Join([]string{
		"%fm: fm fm keys",
		"%edit: ed view before unsaved",
		"%read: ol view shown",
		"%1: bash shell shown",
		"%2: vi shell",
		"%shell/log/3: tail shell/log before",
		"%notes: ed notes before",
		"%notes/1: bash notes before",
		"%4: cat notes",
		"%keys: cat ",
	}, NL))
}

// What a sentence runs in a terminal minds the keys ^\ and ^C itself, and all
// of it ends as the terminal closes, however the sentence is made.
func TestCommand(t *testing.T) {
	bin := t.TempDir()
	file := filepath.Join(bin, "said")
	os.WriteFile(filepath.Join(bin, "waits"), []byte(text("#!/bin/sh",
		"exec 2>/dev/null", "says() { echo $1 $2 >>"+file+"; }",
		"trap 'says $1 ^C' INT", `trap 'says $1 ^\\' QUIT`,
		"trap 'says $1 ends; exit' HUP", "says $1 runs",
		"while :; do sleep .1; done")), 0o755)
	t.Setenv("PATH", bin+":"+path)
	if _, err := exec.LookPath("rc"); err != nil {
		t.Skip("no rc")
	}
	for _, c := range []struct{ text, runs string }{
		{"waits a", "a"},
		{"waits a; waits b", "a"},
		{"{waits a}", "a"},
		{"waits a | waits b", "a b"},
	} {
		os.Remove(file)
		run := desk.Command(c.text)
		is := exec.Command(run[0], run[1:]...)
		pty, err := vt.Start(is, 80, 24)
		if err != nil {
			t.Fatal(err)
		}
		said := func(want string) (got string) {
			for range 100 {
				b, _ := os.ReadFile(file)
				rows := strings.Split(strings.TrimSpace(
					string(b)), NL)
				slices.Sort(rows)
				got = strings.Join(rows, ", ")
				if got == want {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			return got
		}
		var rows []string
		for _, does := range []struct {
			says string
			do   func()
		}{
			{"runs", func() {}},
			{`^\`, func() { pty.WriteString("\x1c") }},
			{"^C", func() { pty.WriteString("\x03") }},
			{"ends", func() { pty.Close() }},
		} {
			does.do()
			for _, name := range strings.Fields(c.runs) {
				rows = append(rows, name+" "+does.says)
			}
			slices.Sort(rows)
			want := strings.Join(rows, ", ")
			same(t, c.text+", "+does.says, said(want), want)
		}
		syscall.Kill(-is.Process.Pid, syscall.SIGKILL)
		is.Wait()
	}
}

// One word is a text as it stands, and more are words, quoted for rc.
func TestQuoted(t *testing.T) {
	for _, c := range []struct {
		words []string
		text  string
	}{
		{[]string{"cat a | wc"}, "cat a | wc"},
		{[]string{"cat", "a.md", "/b:3"}, "cat a.md /b:3"},
		{[]string{"echo", "it's a", ""}, "echo 'it''s a' ''"},
	} {
		same(t, fmt.Sprintf("%q", c.words), desk.Quoted(c.words...),
			c.text)
	}
}

// A program goes on under a name that is new, where that says the same. One
// of a group goes to no name of the desk's kind, which is on no line.
func TestHeirs(t *testing.T) {
	was := text("a", "  1  cat", "  2  cat", "  3  ed", "b", "  1  cat",
		"k  /k.md", "  4  cat", "keys  cat")
	for _, c := range []struct{ rule, was, now, is string }{
		{"the same line", was, was, "a/1 a/2 a/3 b/1 k/4 keys/"},
		{"another text is another program", was,
			strings.Replace(was, "1  cat", "1  cat x", 1),
			"- a/2 a/3 b/1 k/4 keys/"},
		{"and so it is for another address", was,
			strings.Replace(was, "/k", "/m", 1),
			"a/1 a/2 a/3 b/1 - keys/"},
		{"a name changed", was, strings.Replace(was, "3  ", "c  ", 1),
			"a/1 a/2 a/c b/1 k/4 keys/"},
		{"a group called another keeps its names", was,
			text("b", "  1  cat", "c", "  2  cat", "  1  cat"),
			"c/1 c/2 - b/1 - -"},
		{"else it is one in the same group", was,
			text("a", "  2  cat", "b", "  4  cat", "  3  cat"),
			"b/3 a/2 - b/4 - -"},
		{"or else the first", was, text("d", "  e  cat", "  f  cat"),
			"d/e d/f - - - -"},
		{"what goes to another address with its line", was,
			text("a", "  1  cat", "  2  cat", "b", "  1  cat",
				"k  /k.md", "  4  cat", "  3  ed",
				"keys  cat"),
			"a/1 a/2 k/3 b/1 k/4 keys/"},
		{"a name of the desk's kind", "fm", "fm", "/keys"},
		{"gets a line", "fm", text("fm", "keys  cat"), "keys/"},
		{"but after a line that is called so",
			text("b", "  keys  cat"), "keys  cat", "keys/ -"},
	} {
		is := read(t, c.now).Heirs(read(t, c.was))
		var got []string
		for _, r := range read(t, c.was).Runs() {
			if r.Text != "cat" && r.Text != "ed" {
				continue // a sign, or fm
			}
			if n, ok := is[r]; ok {
				got = append(got, n.Group+"/"+n.Name)
			} else {
				got = append(got, "-")
			}
		}
		same(t, c.rule, strings.Join(got, " "), c.is)
	}
	is := read(t, "m  /m.md").Heirs(read(t, "k  /k.md"))
	_, ok := is[desk.Run{Group: "k", Name: "read",
		Text: "ol read $card", Of: "/k.md"}]
	same(t, "a name of a kind, at another address",
		fmt.Sprint(ok), "false")
}

// What was put away for another is so still, by the names that both have now,
// and a group is the one that has the first of its tabs. Where either is gone
// nothing is.
func TestBy(t *testing.T) {
	was := text("a", "  1  cat", "  2  cat", "b  ed")
	for _, c := range []struct{ rule, now, path, by, is string }{
		{"as it was", was, "b", "a", "map[b:a]"},
		{"both are called another", text("c", "  1  cat", "  2  cat",
			"d  ed"), "b", "a", "map[d:c]"},
		{"a tab is in another group", text("a", "  1  cat", "c",
			"  2  cat", "b  ed"), "b", "a", "map[b:a]"},
		{"another tab is called as it was", text("a", "  3  cat",
			"  2  cat", "  1  ed"), "a/2", "a/1",
			"map[a/2:a/3]"},
		{"it came since", was + text("c  ed"), "b", "c", "map[b:c]"},
		{"a is gone", text("b  ed"), "b", "a", "map[]"},
		{"b is", text("a", "  1  cat", "  2  cat"), "b", "a",
			"map[]"},
	} {
		d, before := read(t, c.now), read(t, was)
		before.By[c.path] = c.by
		d.Heirs(before)
		same(t, c.rule, fmt.Sprint(d.By), c.is)
	}
}

// A window that comes alone has the last line, by a name that means nothing
// there yet, no program either, and shows, but not where it is to be away, or
// in the place of the tab with the eye. Its number is its address, and runs
// nothing; and to close it leaves those below.
func TestCome(t *testing.T) {
	was := text("= _ | _", "fm", "web  firefox", "a  -  cat")
	came := func(name string, away bool) func(*desk.Desk) error {
		return func(d *desk.Desk) error {
			d.Come(name, "0x20", away)
			return nil
		}
	}
	for _, c := range []struct {
		rule, eye string
		do        func(*desk.Desk) error
		is        string
	}{
		{"it shows", "fm web", came("zed", false), text("= _ | _",
			"fm", "web  -  firefox", "a  -  cat", "zed  0x20")},
		{"a name", "web", came("a", true), was + text("a.2  -  0x20")},
		{"a program", "web", came("cat", true),
			was + text("cat.2  -  0x20")},
		{"a shape", "web", came("work", true),
			was + text("work.2  -  0x20")},
		{"in the place of the eye", "web fm", came("zed", false),
			was + text("zed  -  0x20")},
		{"where the eye is full", "fm", func(d *desk.Desk) error {
			*d = *read(t, text("= _ | _", "fm  +"))
			d.Eyed = []desk.Run{{Group: "fm"}}
			d.Room = desk.Place{W: 100, H: 40}
			d.Come("zed", "0x20", false)
			return nil
		}, text("= _ | _", "fm  +", "zed  -  0x20")},
		{"one goes that had a place", "", func(d *desk.Desk) error {
			*d = *read(t, text("= _ | _", "fm", "a  -  cat",
				"b  0,0 9x9  cat", "web  cat"))
			d.Eyed = []desk.Run{{Group: "web"}}
			d.Room = desk.Place{W: 100, H: 40}
			d.By = map[string]string{"a": "b"}
			_, err := d.Do("close", "b", desk.Run{})
			return err
		}, text("= _ | _", "fm", "a  -  cat", "web  cat")},
		{"by its number", "web", func(d *desk.Desk) error {
			d.Come("zed", "0x20", true)
			_, err := d.Do("close", "%0x20", desk.Run{})
			return err
		}, was},
		{"with one below", "web", func(d *desk.Desk) error {
			*d = *read(t, text("zed  0x20", "  b  cat"))
			_, err := d.Do("close", "zed", desk.Run{})
			return err
		}, text("zed", "  b  cat")},
	} {
		d := read(t, was)
		d.Eyed = nil
		d.Room = desk.Place{W: 100, H: 40}
		for _, eye := range strings.Fields(c.eye) {
			d.Eyed = append(d.Eyed, desk.Run{Group: eye})
		}
		if err := c.do(d); err != nil {
			t.Error(c.rule, err)
		}
		same(t, c.rule, d.String(), c.is)
	}
	for _, c := range []struct {
		text string
		is   int
	}{{"0x20", 32}, {"20", 0}, {"0xno", 0}, {"firefox 0x20", 0}} {
		same(t, c.text, fmt.Sprint(desk.Window(c.text)),
			fmt.Sprint(c.is))
	}
}

// Edit writes a text that was changed, whole, over the one there, or what
// every desk begins as; and nothing where it is refused, where the text would
// be read as another, or could not be laid. Of many at once none is lost.
func TestEdit(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	desk.Tree = t.TempDir()
	at := filepath.Join(desk.Tree, "cmd/fr")
	os.MkdirAll(at, 0o755)
	os.WriteFile(filepath.Join(at, "desk"), []byte(work), 0o644)
	os.WriteFile(filepath.Join(at, "names"), []byte(shared), 0o644)
	now := func() string {
		b, err := os.ReadFile(state.Path("desk", "none"))
		if err != nil {
			return "none"
		}
		return string(b)
	}
	do := func(word, name string) func(*desk.Desk) error {
		return func(d *desk.Desk) error {
			_, err := d.Do(word, name, desk.Run{})
			return err
		}
	}
	add := func(text string) func(*desk.Desk) error {
		return func(d *desk.Desk) error {
			d.Add(text, desk.Run{})
			return nil
		}
	}
	pour := func(shape string) func(*desk.Desk) error {
		return func(d *desk.Desk) error {
			d.Pour(shape)
			return nil
		}
	}
	more := work + text("  2  -  cat")
	for _, c := range []struct {
		what      string
		do        func(*desk.Desk) error
		says, now string
	}{
		{"what it was", pour("work"), "<nil>", "none"},
		{"a line more", add("cat"), "<nil>", more},
		{"refused", do("go", "nosuch"), "nosuch names nothing", more},
		{"two lines as one", add("cat" + NL + "cat"),
			`"  3  -  cat\ncat" would be read as another`, more},
		{"no name of the desk's", pour("_ | nosuch"),
			"the text would say line 1: nosuch names nothing",
			more},
	} {
		err := desk.Edit("none", c.do)
		same(t, c.what, fmt.Sprint(err), c.says)
		same(t, c.what, now(), c.now)
	}
	var all sync.WaitGroup
	for range 9 {
		all.Add(1)
		go func() {
			desk.Edit("none", add("cat"))
			all.Done()
		}()
	}
	all.Wait()
	same(t, "9 at once", fmt.Sprint(strings.Count(now(), "cat")), "10")
	in, _ := os.Open(filepath.Dir(state.Path("desk", "none")))
	defer in.Close()
	syscall.Flock(int(in.Fd()), syscall.LOCK_EX)
	desk.Patience = 0
	same(t, "another stopped as it wrote",
		fmt.Sprint(desk.Edit("none", add("cat"))),
		"another holds the lock on "+in.Name())
}
