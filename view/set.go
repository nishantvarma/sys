package view

import (
	"strings"

	"sys/outline"
	"sys/palette"
	"sys/tty"
)

// A part's text is set for the eye as nroff sets a page, where an
// outline shows a leaf whole (leaf): prose filled to the view's width, a
// row's name beside what is said of it, code on the panel, a table in
// columns, an address in the link's colour. A click on its words names
// the word (word), where a click on a row names the row.

// margin is the view's left margin: its lines start there, and set text
// runs to the view's last column but one (right).
const margin = 2

// lit is a line of the leaf at the cursor (lined): its edge the accent's
// ▌, and its ground the bar's, but where it is the panel's, a code's.
func lit(l line) line {
	k := &ink{w: l.ink.w}
	for i, r := range l.ink.runs {
		if r.Ground == "" {
			r.Ground = palette.Bar
		}
		if i == 0 {
			r.Text = "▌"
		}
		k.runs = append(k.runs, r)
	}
	l.ink = k
	return l
}

// setter sets a part's text as lines, w wide: the lines so far.
type setter struct {
	out []line
	w   int
}

// piece is some of a word, in its look: an address and the text around
// it are pieces of one word.
type piece struct {
	text, fg    string
	bold, under bool
	to          string // where a link points
}

// fill sets a part's text, its words filled to the view's width, in fg and
// bold as words says them: the first line from column in, and when it has
// a mark, a row's name or an item's sign, that first, its text then from
// column hang; and the rest of its lines from column hang.
func (t *setter) fill(n *outline.Node, in, hang int, mark []piece, fg string,
	bold bool) {
	right := t.right()
	k := t.start(in)
	for _, p := range mark {
		t.put(k, p)
	}
	if len(mark) > 0 {
		if k.w > hang { // a mark too wide for its column
			k.add(" ", "", "", false)
		}
		k.pad(hang, "")
	}
	fresh, last := true, piece{}
	for _, w := range words(n, fg, bold) {
		wide := 0
		for _, p := range w {
			wide += tty.Width(p.text)
		}
		if !fresh && k.w+1+wide > right {
			t.end(k, n.ID)
			k, fresh = t.start(hang), true
		}
		// a space between two words of an address is the address's
		if !fresh {
			under := last.under && w[0].under
			t.put(k, piece{text: " ", fg: last.fg, under: under})
		}
		for _, p := range w {
			t.put(k, p)
		}
		fresh, last = false, w[len(w)-1]
	}
	t.end(k, n.ID)
}

// right is the column set lines end at: the view's last but one, however
// wide the view, so that a wide view, or a zoomed one, reads its lines
// whole.
func (t *setter) right() int {
	return t.w - 2
}

// put puts a piece on a line, in its look.
func (t *setter) put(k *ink, p piece) {
	k.add(p.text, p.fg, "", p.bold)
	k.runs[len(k.runs)-1].To = p.to
	if p.under {
		k.under()
	}
}

// code sets a code's lines as written, from column in, on the panel, all
// as wide as the widest.
func (t *setter) code(n *outline.Node, in int) {
	ls := strings.Split(n.Text, "\n")
	wide := 0
	for _, l := range ls {
		wide = max(wide, tty.Width(printable(l)))
	}
	for _, l := range ls {
		k := t.start(in)
		k.add(" "+printable(l), palette.Fore, palette.Panel, false)
		k.pad(in+wide+2, palette.Panel)
		t.end(k, n.ID)
	}
}

// table sets a table from column in, in columns, each as wide as its
// widest cell and two spaces from the next, as column -t sets them
// (`rule/layout/padding`): the head bold, a quiet rule under each column.
// Where the view is too narrow, a line's last cell is filled beside the
// rest, hung at its column, as a row's text is, and what is wider still
// is cut at the view's edge. Each line's spot is the table's line it sets.
func (t *setter) table(n *outline.Node, in int) {
	var cols []int // how wide each column stands
	for _, l := range n.Kids {
		for j, c := range l.Kids {
			if j == len(cols) {
				cols = append(cols, 0)
			}
			_, w := phrase(c, false)
			cols[j] = max(cols[j], w)
		}
	}
	for i, l := range n.Kids {
		head, hang, last := i == 0, in, &outline.Node{ID: l.ID}
		var mark []piece // the cells but the last, in their columns
		for j, c := range l.Kids {
			if j == len(l.Kids)-1 {
				last = c
				break
			}
			ps, w := phrase(c, head)
			pad := strings.Repeat(" ", cols[j]+2-w)
			mark = append(append(mark, ps...), piece{text: pad})
			hang += cols[j] + 2
		}
		t.fill(last, in, hang, mark, palette.Fore, head)
		if head {
			t.ruled(cols, in, l.ID)
		}
	}
}

// ruled rules a table's head off: a quiet line under each column, as wide
// as the column, the last no wider than the room it is set in.
func (t *setter) ruled(cols []int, in int, id string) {
	k := t.start(in)
	for j, w := range cols {
		if j > 0 {
			k.add("  ", "", "", false)
		}
		if j == len(cols)-1 {
			w = min(w, t.right()-k.w)
		}
		k.add(strings.Repeat("─", max(0, w)), palette.Quiet, "", false)
	}
	t.end(k, id)
}

// phrase is a cell's words as one run of pieces, a space apart, in their
// looks (words), bold in a head; and how many columns they take.
func phrase(c *outline.Node, bold bool) ([]piece, int) {
	var out []piece
	w := 0
	for i, word := range words(c, palette.Fore, bold) {
		if i > 0 {
			out, w = append(out, piece{text: " "}), w+1
		}
		for _, p := range word {
			out, w = append(out, p), w+tty.Width(p.text)
		}
	}
	return out, w
}

// start is a line from column in, its first column the edge, which the
// part at the cursor lights (lit).
func (t *setter) start(in int) *ink {
	return (&ink{}).add(" ", palette.Accent, "", false).pad(in, "")
}

// end puts a line of part id among the lines, w wide, its spot the part,
// a line set, whose words a click names (word).
func (t *setter) end(k *ink, id string) {
	k.clip(t.w).pad(t.w, "")
	t.out = append(t.out, line{ink: k, spots: []spot{{x: 0, id: id}},
		set: true})
}

// words is a part's text as its words, each its pieces in their looks:
// an address in the link's colour, underlined; what its writer stresses
// bold; the name a part declares bold, and the rest then not, as a man
// page sets a declaration; else the rest in fg, and bold when asked. Its
// runs, but its mark, which its sign shows, else its text (told).
func words(n *outline.Node, fg string, bold bool) [][]piece {
	if declares(n) {
		bold = false
	}
	var out [][]piece
	var cur []piece
	for _, r := range told(n) {
		p := piece{fg: fg, bold: bold}
		switch r.Kind {
		case "addr":
			p.fg, p.under, p.to = palette.Link, true, r.To
		case "name", "strong":
			p.bold = true
		}
		for i, f := range strings.Split(printable(r.Text), " ") {
			if i > 0 && len(cur) > 0 {
				out, cur = append(out, cur), nil
			}
			if f != "" {
				p.text = f
				cur = append(cur, p)
			}
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

// word is the word a cell of a part shows, from column x and row y
// counted from 0, as it was drawn last, for a click to say what it names:
// a link's word where the link points; on a line set, the word there, an
// address whole; "" off a part's line, on the head, whose words are
// places, and on a row off a link, for a click names a row whole (At).
func (v *Term) word(x, y int) string {
	if y < 1 || y >= len(v.drew) || len(v.drew[y].spots) == 0 {
		return ""
	}
	var text []rune
	for _, r := range v.drew[y].ink.runs {
		at := len(text)
		if r.To != "" && x >= at && x < at+len([]rune(r.Text)) {
			return r.To
		}
		text = append(text, []rune(r.Text)...)
	}
	if !v.drew[y].set {
		return ""
	}
	return outline.Word(text, x)
}
