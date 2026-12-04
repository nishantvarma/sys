// Package view is the outline drawn on a terminal: fm's view, lifted out
// of fm so that a host, studio, draws it too. It lays a folder out itself,
// as its rows, and it moves the cursor among what it shows, telling the
// program only where it landed (`design/view:/Who holds what/`). It draws
// in the palette, as the samples drew it: a head that says where the
// cursor is, names the loudest thing, the cursor's row lit with a blue
// edge. It draws on the whole terminal, or in a region of it that a host
// gives it, and it knows which node each cell shows, for a click to name
// (At).
package view

import (
	"slices"
	"strings"
	"time"

	"sys/outline"
	"sys/palette"
	"sys/tty"
)

// look is how the terminal draws a kind: its colour, from the palette;
// the mark after its name, as / after a folder's; and the colour of what
// is said beside it, its facts. The view says how each kind looks (looks),
// never the program (`design/view:/Kinds, never looks/`).
type look struct {
	Color, Mark, Said string
}

// looks is how the view draws the kinds it knows, from the palette: a
// folder's things each in its colour, with the mark ls -F gives it after
// its name, a broken link's target in its own red; a diff's added lines
// as additions are, its removed lines as removals are, its hunks as links,
// as git colours them, and its header faint, as the words of a lens with
// nothing to show are; and a section in the accent, as a folder is, for it
// holds parts as a folder holds things. What it leaves out is the
// palette's foreground, and facts faint.
var looks = map[string]look{
	"bad":     {Color: palette.Minus, Mark: "@", Said: palette.Gone},
	"link":    {Color: palette.Link, Mark: "@"},
	"dir":     {Color: palette.Accent, Mark: "/"},
	"exec":    {Color: palette.Plus, Mark: "*"},
	"add":     {Color: palette.Plus},
	"del":     {Color: palette.Minus},
	"hunk":    {Color: palette.Link},
	"meta":    {Color: palette.Faint},
	"waits":   {Color: palette.Faint},
	"section": {Color: palette.Accent},
}

// Term is the view: the tree drawn last, the program's word and state,
// and the lines it drew; in a region, the rows and
// columns it is given.
type Term struct {
	t      *tty.Term
	home   string        // the folder the top line says as ~
	last   *outline.Node // the tree drawn last
	cur    string        // the row a move went to, till a Draw reaches it
	moved  []string      // the rows the view's own moves went through
	status string
	state  []string // the program's state, drawn last
	region bool     // in x, y, w, h, not the whole terminal
	x, y   int
	w, h   int
	top    int    // a picture's first line shown
	drew   []line // the lines drawn last, all but the bottom one
	// an outline's parts folded, and shown whole or not, by id, as a key
	// left each; its leaves set whole, and the width they were set for;
	// and each part's, the part it is under
	folded  map[string]bool
	whole   map[string]bool
	leaves  map[*outline.Node][]line
	leavesW int
	up      map[*outline.Node]*outline.Node
	// the last left press, for a second soon after on its cell (mouse)
	press  time.Time
	px, py int
}

// line is a line of the screen: its runs of text, where on it each node
// is drawn, for At, and whether it is a part's text set (setter), whose
// words a click names (word).
type line struct {
	ink   *ink
	spots []spot
	set   bool
}

// text is the line in the terminal's words.
func (l line) text() string { return l.ink.String() }

// spot is where a node starts on a line: it is drawn from column x up to
// the next spot, or to the line's end.
type spot struct {
	x  int
	id string
}

// New is the view on the whole of t, as fm draws itself: home is the
// folder its top line says as ~.
func New(t *tty.Term, home string) *Term {
	return &Term{t: t, home: home}
}

// In puts the view in a region of the terminal: w by h, its top left at
// column x and row y, counted from 0. A host gives each view its own.
func (v *Term) In(x, y, w, h int) {
	v.region, v.x, v.y, v.w, v.h = true, x, y, w, h
}

// Draw shows the tree, the program's word and its state. When the tree is
// another, a picture scrolled down starts at its top again, and an
// outline's parts unfold, each whole; an outline unfolds the way to the
// part the program draws the cursor on, should a fold hide it. A draw
// behind the view's own moves keeps the cursor where they went (behind),
// and the folds made since.
func (v *Term) Draw(n *outline.Node, status string, state []string) {
	if v.last == nil || n.ID != v.last.ID {
		v.top, v.moved = 0, nil
		v.folded, v.whole = map[string]bool{}, map[string]bool{}
	}
	if n != v.last { // drawn again, its leaves stand as they were set
		v.leaves = nil
	}
	v.last, v.status, v.state = n, status, state
	v.index()
	c := v.marked()
	v.behind(c)
	if v.isOutline() && c != nil && v.cur == "" {
		v.reveal(c)
	}
	v.show(status)
}

// behind keeps the view's own moves that a draw is behind. A program down
// a pipe draws each move as it hears it, so a draw on a row the moves
// went through, but not the last, was made before it heard the rest: the
// cursor stays where they went, and the rows up to that one are heard. A
// draw on the last row, or on any other, is the program's: the cursor is
// where it drew it, c's row.
func (v *Term) behind(c *outline.Node) {
	at := ""
	if c != nil {
		at = v.rowOf(c).ID
	}
	if i := slices.Index(v.moved, at); i >= 0 && i < len(v.moved)-1 {
		v.moved = v.moved[i+1:]
		return
	}
	v.cur, v.moved = "", nil
}

// moveTo is a move of the view's own, to row id: the cursor goes there at
// once, before the program hears it, its way kept from the row it left
// (behind).
func (v *Term) moveTo(id string) {
	if c := v.cursor(v.rows()); len(v.moved) == 0 && c != nil {
		v.moved = []string{c.ID}
	}
	v.cur, v.moved = id, append(v.moved, id)
}

// Size is how much the view shows at once: the terminal, or its region.
func (v *Term) Size() (int, int) {
	if v.region {
		return v.w, v.h
	}
	return v.t.Size()
}

// Copy puts text on X's clipboard.
func (v *Term) Copy(text string) error {
	return tty.Put(tty.Clipboard, text)
}

// At is the node a cell of the view shows, column x and row y counted
// from the view's top left at 0, 0, as it was drawn last: a row's, a
// picture's part or message, or, on the top line, the place the view is
// or a folder above it; "" where it shows none. A click names what it
// falls on.
func (v *Term) At(x, y int) string {
	at := ""
	if y < 0 || y >= len(v.drew) {
		return at
	}
	for _, s := range v.drew[y].spots {
		if s.x <= x {
			at = s.id
		}
	}
	return at
}

// show draws the screen, with word on the left of the bottom line, and
// keeps the lines it drew, at most the h-1 that fit above the bottom line.
// On the whole terminal it is a frame of tty's, which writes the rows that
// changed, the cursor hidden; in a region, drawn. A view with no terminal,
// as a test makes, draws nothing.
func (v *Term) show(word string) {
	if v.t == nil {
		return
	}
	if v.region {
		v.t.Write(v.drawn(word))
		v.t.Flush()
		return
	}
	var rows []string
	for _, l := range v.page(word) {
		rows = append(rows, l.text())
	}
	v.t.Frame(rows, "")
}

// page is the screen as its h lines, word on the left of the bottom one,
// the last; it keeps the lines above the bottom, at most h-1, for At.
func (v *Term) page(word string) []line {
	w, h := v.Size()
	lines, bottom := v.screen(word, w, h)
	v.drew = lines[:min(len(lines), max(0, h-1))]
	if h < 1 {
		return nil
	}
	out := append([]line(nil), v.drew...)
	for len(out) < h-1 {
		out = append(out, blank(w))
	}
	return append(out, bottom)
}

// Lines is the screen as Draw left it, for a host that draws it itself,
// one that is no terminal, as gio is. A line a row, h of them for the
// region it is in (In), the bottom line last, each the runs it is drawn
// in. Where a click falls is At's, as on the terminal.
func (v *Term) Lines() [][]Run {
	var out [][]Run
	for _, l := range v.page(v.status) {
		out = append(out, l.ink.runs)
	}
	return out
}

// drawn is what show writes in a region: each row put at its own corner
// and padded to the region's width, so that nothing beside the region is
// touched, the bottom line last; a region with no rows draws nothing.
func (v *Term) drawn(word string) string {
	w, _ := v.Size()
	var b strings.Builder
	for i, l := range v.page(word) {
		b.WriteString(tty.Goto(v.y+i+1, v.x+1) + l.text() + tty.Sgr0)
		b.WriteString(strings.Repeat(" ", max(0, w-l.ink.w)))
	}
	return b.String()
}
