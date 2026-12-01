package view

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"sys/outline"
	"sys/tty"
)

// spoken is a note, as the lens sends one: its parts read by the note
// reader, under a tree of kind, the cursor on the part at line at.
func spoken(t *testing.T, kind string, at int) *outline.Node {
	t.Helper()
	src := "view: a program and its view\n" +
		"\n" +
		"A program says what to show, as `view/term.go` does.\n" +
		"\n" +
		"Messages\n" +
		"  plain data, a line each\n" +
		"  to the view  draw, ask\n" +
		"Who holds what\n" +
		"  program  the data and the cursor\n" +
		"  between  ideas, by name\n" +
		"Kinds, never looks\n" +
		"  a node says what it is, and never how it looks\n" +
		"\n" +
		"```\n" +
		"type View interface {\n" +
		"    Key() (Key, bool)\n" +
		"}\n" +
		"```\n"
	parts, err := outline.Parts(strings.NewReader(src), "/n")
	if err != nil {
		t.Fatal(err)
	}
	var walk func(ns []*outline.Node)
	walk = func(ns []*outline.Node) {
		for _, n := range ns {
			if n.ID == outline.At("/n", at) && !n.Cur {
				n.Cur = true
				return
			}
			walk(n.Kids)
		}
	}
	walk(parts)
	return &outline.Node{ID: "/n", Kind: kind, Kids: parts}
}

// shown is the lines a view drew last, each its text, its blanks at the
// right let go.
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

// TestOutline: an outline is rows that fold. Every part is unfolded at
// first, so the rows run down to the leaves, each two columns in from the
// part it is under, no guide beside them, and the cursor's the first of
// what it says too; a part says how many rows it holds while folded,
// what it hides, and not while they show; a row's name
// stands in a column with its fellows'; a blank line stands between
// parts of two kinds, and around a part that holds rows; no row is
// numbered; and a paragraph is no row, for it is said of a part, a cursor
// in one at the top on the row before it, while the part is not whole.
// ← folds an unfolded part and → unfolds it again, both the view's; →
// again shows it whole, its first paragraph a row under it, said beside
// it no more; → on a part shown whole steps in, which the program hears;
// ← on a row goes to the part it is under and shows it less, its
// paragraph said beside it again; and as thumbs → goes a card on, as it
// does in a folder.
func TestOutline(t *testing.T) {
	v := New(nil, "")
	v.In(0, 0, 60, 20)
	v.Draw(spoken(t, "outline", 10), "hi", nil)
	got := strings.Join(shown(v)[5:13], "\n")
	want := strings.Join([]string{
		"    view: a program and its view",
		"",
		"  ▾ Messages",
		"      to the view  draw, ask",
		"",
		"  ▾ Who holds what",
		"      program  the data and the cursor",
		"▌     between  ideas, by name",
	}, "\n")
	if got != want {
		t.Errorf("the outline:\n%s\nwant:\n%s", got, want)
	}
	p := New(nil, "")
	p.In(0, 0, 60, 20)
	p.Draw(spoken(t, "outline", 3), "hi", nil)
	if l := shown(p)[5]; l != "▌   view: a program and its view" {
		t.Errorf("a cursor in the paragraph is on %q", l)
	}
	row := func(of string) string { // the body's line with of in it
		for _, l := range shown(v)[1:] {
			if strings.Contains(l, of) {
				return l
			}
		}
		return ""
	}
	if !strings.Contains(shown(v)[0], ": between") {
		t.Errorf("the head names no cursor's row: %q", shown(v)[0])
	}
	for range 4 {
		v.Handle(tty.Key{Name: tty.KUp})
	}
	if l := row("Messages"); !strings.Contains(l, "plain data, a line") {
		t.Errorf("the cursor's row says no lead: %q", l)
	}
	if ev, theirs := v.Handle(tty.Key{Name: tty.KLeft}); theirs {
		t.Errorf("← on an unfolded part is the view's, not %v", ev)
	}
	if !strings.Contains(row("Messages"), "▸") ||
		!strings.HasSuffix(row("Messages"), "1 row") ||
		row("to the view") != "" {
		t.Errorf("← folded nothing:\n%s", strings.Join(shown(v), "\n"))
	}
	if ev, theirs := v.Handle(tty.Key{Name: tty.KRight}); theirs {
		t.Errorf("→ on a folded part is the view's, not %v", ev)
	}
	if !strings.Contains(row("Messages"), "▾") ||
		row("to the view  draw, ask") == "" {
		t.Errorf("→ unfolded nothing:\n%s",
			strings.Join(shown(v), "\n"))
	}
	if ev, theirs := v.Handle(tty.Key{Name: tty.KRight}); theirs {
		t.Errorf("→ on an unfolded part is the view's, not %v", ev)
	}
	said := "      plain data, a line each"
	if strings.Contains(row("Messages"), "plain data") ||
		row("plain data") != said {
		t.Errorf("→ showed no part whole:\n%s",
			strings.Join(shown(v), "\n"))
	}
	ev, _ := v.Handle(tty.Key{Name: tty.KRight})
	if ev.Node != outline.At("/n", 6) {
		t.Errorf("→ on a whole part went to %q, not its first row",
			ev.Node)
	}
	ev, _ = v.Handle(tty.Key{Name: tty.KLeft})
	if ev.Node != outline.At("/n", 5) ||
		!strings.Contains(row("Messages"), "plain data") ||
		row("to the view") == "" {
		t.Errorf("← on a row went to %q, its part still whole:\n%s",
			ev.Node, strings.Join(shown(v), "\n"))
	}
	v.Handle(tty.Key{Rune: 't'})
	if ev, _ := v.Handle(tty.Key{Name: tty.KRight}); ev.Node == "" {
		t.Error("→ as thumbs folded, and went no card on")
	}
}

// TestWhole: a part shown whole sets what it holds as the render sets
// it. A part holding text alone shows ▸, its text folded, and → sets the
// text under it, filled, soft, from its column, every line lit when the
// cursor steps in. The page's keys fold every part, the program hearing
// none: e shows every part whole, the note's own text and every line of
// a code too; c folds every part, the cursor going to the part it was in,
// which the program hears; o folds to the outline, every part's name, as
// it starts; and z folds every part but the cursor's way and its own.
func TestWhole(t *testing.T) {
	v := New(nil, "")
	v.In(0, 0, 36, 30)
	v.Draw(spoken(t, "outline", 11), "hi", nil) // on Kinds, never looks
	body := func() string { return strings.Join(shown(v)[5:], "\n") }
	key := func(k tty.Key) outline.Key {
		ev, _ := v.Handle(k)
		return ev
	}
	if !strings.Contains(body(), "▌ ▸ Kinds, never looks\n") ||
		strings.Contains(body(), "how it looks") {
		t.Errorf("a part holding text shows it, or no ▸:\n%s", body())
	}
	if ev := key(tty.Key{Name: tty.KRight}); ev.Node != "" {
		t.Errorf("→ that shows a part whole moved to %q", ev.Node)
	}
	want := "▌ ▾ Kinds, never looks\n" +
		"      a node says what it is, and\n" +
		"      never how it looks"
	if !strings.Contains(body(), want) {
		t.Errorf("→ set no text whole:\n%s\nwant:\n%s", body(), want)
	}
	ev := key(tty.Key{Name: tty.KRight})
	if ev.Node != outline.At("/n", 12) {
		t.Errorf("→ on a whole part went to %q, not its text", ev.Node)
	}
	want = "▌     a node says what it is, and\n▌     never how it looks"
	soft := false
	for _, l := range v.Lines() {
		for _, r := range l {
			soft = soft || r.Text == "node" &&
				r.Color == tty.Soft && r.Ground == tty.Bar
		}
	}
	if !strings.Contains(body(), want) || !soft {
		t.Errorf("the text at the cursor not lit, soft:\n%s", body())
	}
	if ev := key(tty.Key{Rune: 'e'}); ev.Node != "" {
		t.Errorf("e moved to %q", ev.Node)
	}
	for _, said := range []string{"    A program says what to show,",
		"      plain data, a line each", "        Key() (Key, bool)"} {
		if !strings.Contains(body(), said+"\n") {
			t.Errorf("e showed no %q whole:\n%s", said, body())
		}
	}
	if ev := key(tty.Key{Rune: 'c'}); ev.Node != outline.At("/n", 11) ||
		!strings.Contains(body(), "▸ Messages") ||
		!strings.Contains(body(), "▸ Who holds what") ||
		strings.Contains(body(), "the data and the cursor") {
		t.Errorf("c went to %q, folding not every part:\n%s", ev.Node,
			body())
	}
	if key(tty.Key{Rune: 'o'}); !strings.Contains(body(), "to the view") ||
		!strings.Contains(body(), "▸ Kinds") ||
		strings.Contains(body(), "A program says") {
		t.Errorf("o folded not to the outline:\n%s", body())
	}
	v.Draw(spoken(t, "outline", 10), "hi", nil) // on between
	if key(tty.Key{Rune: 'z'}); !strings.Contains(body(), "▸ Messages") ||
		!strings.Contains(body(), "▌     between") {
		t.Errorf("z folded not the rest:\n%s", body())
	}
}

// TestDoc: a doc is set for the eye: prose filled to the width, and no
// wider than the measure however wide the view; a row's text beside its
// name, bold, filled from its column; an address underlined; the part at
// the cursor marked, its lines on the bar behind an edge; a word a click
// falls on is said whole, an address too; G scrolls to the end; and a
// scroll leaves the doc's lines as they were, one count of those below.
func TestDoc(t *testing.T) {
	v := New(nil, "")
	v.In(0, 0, 36, 36)
	v.Draw(spoken(t, "doc", 10), "hi", nil)
	lines := shown(v)
	body := strings.Join(lines[5:22], "\n")
	for _, want := range []string{
		"  A program says what to show, as\n  view/term.go does.",
		"    program  the data and the\n             cursor",
		"▌   between  ideas, by name",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the doc holds no %q:\n%s", want, body)
		}
	}
	for y, l := range lines {
		if x := strings.Index(l, "view/term.go"); x >= 0 {
			at := len([]rune(l[:x])) + 2
			if w := v.word(at, y); w != "view/term.go" {
				t.Errorf("a click on the address says %q", w)
			}
		}
	}
	if got := v.word(3, 0); got != "" {
		t.Errorf("a click on the head says %q, not its place", got)
	}
	looks := map[string]Run{}
	for _, l := range v.Lines() {
		for _, r := range l {
			looks[r.Text] = r
		}
	}
	if !looks["view/term.go"].Under || !looks["program"].Bold {
		t.Errorf("an address not underlined, a name not bold: %+v %+v",
			looks["view/term.go"], looks["program"])
	}
	v.In(0, 0, 120, 24)
	for _, l := range shown(v)[5:22] {
		if n := len([]rune(l)); n > margin+measure {
			t.Errorf("a line %d wide, past the measure: %q", n, l)
		}
	}
	v.In(0, 0, 36, 12)
	v.Handle(tty.Key{Rune: 'g'})
	top := strings.Join(shown(v), "\n")
	if !strings.Contains(top, "view: a program") {
		t.Errorf("g scrolled not to the top:\n%s", top)
	}
	count := regexp.MustCompile(`^ \+[0-9]+$`) // how many lines below
	for i := 0; i < 4; i++ {
		v.Handle(tty.Key{Name: tty.KDown})
		n := 0 // drawn at each step, as a window draws a frame
		for _, l := range shown(v) {
			if count.MatchString(l) {
				n++
			}
		}
		if n > 1 {
			t.Fatalf("a count among the doc's lines, %d down:\n%s",
				i+1, strings.Join(shown(v), "\n"))
		}
	}
	v.Handle(tty.Key{Rune: 'G'})
	end := strings.Join(shown(v), "\n")
	if strings.Contains(end, "view: a program") ||
		!strings.Contains(end, "Key() (Key, bool)") {
		t.Errorf("G scrolled not to the end:\n%s", end)
	}
}

// TestMarked: a numbered item stands by its number, where a bullet's dot
// would, its later lines hung past it, and a word stressed is bold, its
// stars gone; in the outline its row says the number, and no dot.
func TestMarked(t *testing.T) {
	src := "1. draw, the tree, to the view\n2) **key**, to the program\n"
	parts, err := outline.Parts(strings.NewReader(src), "/n")
	if err != nil {
		t.Fatal(err)
	}
	v := New(nil, "")
	v.In(0, 0, 30, 12)
	v.Draw(&outline.Node{ID: "/n", Kind: "doc", Kids: parts}, "", nil)
	doc := strings.Join(shown(v), "\n")
	want := "  1. draw, the tree, to the\n     view\n" +
		"  2) key, to the program"
	if !strings.Contains(doc, want) {
		t.Errorf("the doc holds no %q:\n%s", want, doc)
	}
	bold := false
	for _, l := range v.Lines() {
		for _, r := range l {
			bold = bold || r.Text == "key" && r.Bold
		}
	}
	if !bold {
		t.Errorf("a stressed word not bold:\n%s", doc)
	}
	v.Draw(&outline.Node{ID: "/n", Kind: "outline", Kids: parts}, "",
		nil)
	rows := strings.Join(shown(v), "\n")
	if !strings.Contains(rows, "  1. draw, the tree") ||
		strings.Contains(rows, "•") {
		t.Errorf("the outline's row says no number:\n%s", rows)
	}
}

// TestDocDeclared: a declaration stands on the panel, its name bold, and
// its doc hangs under it, four columns in, its summary bright and its
// later paragraphs soft.
func TestDocDeclared(t *testing.T) {
	src := "package p\n\n// F says what it does.\n//\n" +
		"// And how, in more words.\nfunc F() {}\n"
	parts, err := outline.Go(strings.NewReader(src), "p.go")
	if err != nil {
		t.Fatal(err)
	}
	v := New(nil, "")
	v.In(0, 0, 60, 20)
	v.Draw(&outline.Node{ID: "p.go", Kind: "doc", Kids: parts}, "", nil)
	looks, at := map[string]Run{}, map[string]int{}
	for y, l := range v.Lines() {
		line := shown(v)[y]
		said := strings.TrimSpace(line)
		for _, r := range l {
			if strings.HasPrefix(said, "func ") || r.Text != "F" {
				looks[r.Text] = r // the name's run, its line's
			}
		}
		at[said] = len(line) - len(strings.TrimLeft(line, " "))
	}
	if n := at["F says what it does."]; n != margin+4 {
		t.Errorf("the doc stands at column %d, not %d", n, margin+4)
	}
	name, later := looks["F"], looks["And"]
	if !name.Bold || name.Ground != tty.Panel || later.Color != tty.Soft {
		t.Errorf("the name %+v, the later paragraph %+v", name, later)
	}
}

// TestFoldBehind: a fold made while the program is behind the view's own
// moves stays when the program's late draw comes, on a part the fold
// hides: the draw is behind, so the cursor and the folds are the view's.
func TestFoldBehind(t *testing.T) {
	v := New(nil, "")
	v.In(0, 0, 60, 18)
	v.Draw(spoken(t, "outline", 9), "hi", nil) // on program
	v.Handle(tty.Key{Name: tty.KDown})         // to between
	v.Handle(tty.Key{Name: tty.KLeft})         // up to its part, folded
	v.Draw(spoken(t, "outline", 10), "hi", nil)
	part := outline.At("/n", 8)
	if c := v.cursor(); !v.folded[part] || c == nil || c.ID != part {
		t.Errorf("a late draw undid the fold: folded %v, cursor %v",
			v.folded, c)
	}
}

// TestDocHead: in a doc the head names the part at the cursor, its label
// cut to half the line, and the part's lines are lit on the bar; an
// address is underlined on the terminal, SGR's 4; and a part that holds
// parts stands apart, a blank line before it, though the part before it
// is of its kind.
func TestDocHead(t *testing.T) {
	v := New(nil, "")
	v.In(0, 0, 36, 36)
	v.Draw(spoken(t, "doc", 10), "hi", nil) // on between
	if h := shown(v)[0]; !strings.Contains(h, ": between") {
		t.Errorf("the head names no part: %q", h)
	}
	lit := false
	for _, l := range v.Lines() {
		for _, r := range l {
			lit = lit || r.Text == "between" && r.Ground == tty.Bar
		}
	}
	if !lit {
		t.Error("the part at the cursor is not lit on the bar")
	}
	under := false
	for _, l := range v.page("hi") {
		under = under || strings.Contains(l.text(), "\x1b[0;4;")
	}
	if !under {
		t.Error("the address is not underlined on the terminal")
	}
	v.Draw(spoken(t, "doc", 3), "hi", nil) // on the long paragraph
	if h := shown(v)[0]; !strings.Contains(h, ": A program") ||
		strings.Contains(h, "what to") {
		t.Errorf("the head's label is not cut to half the line: %q", h)
	}
	parts, err := outline.Parts(strings.NewReader("- a\n- b\n  - c\n"),
		"/n")
	if err != nil {
		t.Fatal(err)
	}
	v.Draw(&outline.Node{ID: "/l", Kind: "doc", Kids: parts}, "", nil)
	lines := shown(v)
	if lines[3] != "  • a" || lines[4] != "" || lines[5] != "  • b" {
		t.Errorf("an item holding items stands not apart:\n%s",
			strings.Join(lines, "\n"))
	}
}

// TestDocSeek: a doc is scrolled to the part at the cursor, drawn from
// the first line of the block above it, so that no paragraph is cut from
// its first line.
func TestDocSeek(t *testing.T) {
	var src strings.Builder
	for i := 1; i <= 8; i++ {
		fmt.Fprintf(&src, "para %d one two three four five six seven"+
			" eight nine ten eleven twelve\n\n", i)
	}
	parts, err := outline.Parts(strings.NewReader(src.String()), "/n")
	if err != nil {
		t.Fatal(err)
	}
	parts[6].Cur = true // para 7
	v := New(nil, "")
	v.In(0, 0, 30, 14)
	v.Draw(&outline.Node{ID: "/n", Kind: "doc", Kids: parts}, "", nil)
	lines := shown(v)
	if lines[3] != "  para 6 one two three four" ||
		lines[7] != "▌ para 7 one two three four" {
		t.Errorf("not scrolled to para 7 from para 6's top:\n%s",
			strings.Join(lines, "\n"))
	}
}
