package view

import (
	"fmt"
	"slices"
	"strings"

	"sys/outline"
	"sys/tty"
)

// An outline is a tree the view lays out as rows that fold, as the page
// folds its nodes (`medium/todo.html:/keys/`). A part shows three ways,
// each its own: folded, its row alone; unfolded, the rows of the parts
// under it, their names, what is said of it folded, its first paragraph,
// its lead, beside it on the cursor's row; and whole, all it holds under
// it, its text too, each leaf set as the render sets it (leaf).
// Every part starts unfolded, none whole, so the rows run down to the
// leaves as names, the outline; → and ← show one part more and less, and
// e, c, o and z all of them, as the page's keys do (fold); and the view
// unfolds the way to the program's cursor should a fold hide it
// (reveal). Each part is drawn by its kind (part), and a kind the view
// does not know as its text (`design/view:/Kinds, never looks/`).

// isOutline is whether the tree drawn last is an outline.
func (v *Term) isOutline() bool {
	return v.last != nil && v.last.Kind == "outline"
}

// lead is what is said of a part, which stands beside it: its first
// part, when that is a paragraph; nil for none.
func lead(n *outline.Node) *outline.Node {
	if len(n.Kids) > 0 && n.Kids[0].Kind == "para" {
		return n.Kids[0]
	}
	return nil
}

// declares is whether a part declares a name, as a type or a func does:
// a run of its text is the name it declares.
func declares(n *outline.Node) bool {
	return slices.ContainsFunc(n.Runs,
		func(r *outline.Node) bool { return r.Kind == "name" })
}

// held is the rows a part holds: the parts under it, but its lead.
func held(n *outline.Node) []*outline.Node {
	if lead(n) != nil {
		return n.Kids[1:]
	}
	return n.Kids
}

// branches is what a part shows unfolded in an outline: what it shows
// whole (holds), but what is said of it, its paragraphs.
func branches(n *outline.Node) []*outline.Node {
	return slices.DeleteFunc(slices.Clone(holds(n)),
		func(k *outline.Node) bool { return k.Kind == "para" })
}

// holds is what a part shows whole: all it holds, but a row's lead, which
// stands beside its name, and a table's lines, which it sets itself.
func holds(n *outline.Node) []*outline.Node {
	switch n.Kind {
	case "row":
		return held(n)
	case "table":
		return nil
	}
	return n.Kids
}

// holding is what part n shows under it while it is unfolded: all it
// holds while it is whole (holds), else its parts (branches).
func (v *Term) holding(n *outline.Node) []*outline.Node {
	if v.whole[n.ID] {
		return holds(n)
	}
	return branches(n)
}

// under is the rows part n shows under it as it stands: none while it is
// folded, else what it shows unfolded (holding).
func (v *Term) under(n *outline.Node) []*outline.Node {
	if v.folded[n.ID] {
		return nil
	}
	return v.holding(n)
}

// sign is what stands before an item's or a step's text, and its colour:
// the number its writer gave it, its run of kind mark, else a dot; or a
// step's box, ticked when it is done, before its number; "" for any other
// kind.
func sign(n *outline.Node) (string, string) {
	num := ""
	if len(n.Runs) > 0 && n.Runs[0].Kind == "mark" {
		num = n.Runs[0].Text
	}
	switch {
	case n.Kind == "item" && num != "":
		return num, tty.Faint
	case n.Kind == "item":
		return "• ", tty.Faint
	case n.Kind != "step":
		return "", ""
	case slices.Contains(n.Tags, "done"):
		return "☑ " + num, tty.Plus
	}
	return "☐ " + num, tty.Faint
}

// told is a part's text as its runs say it: its runs, but its mark, which
// its sign shows (sign); else its text, one run.
func told(n *outline.Node) []*outline.Node {
	switch {
	case len(n.Runs) == 0:
		return []*outline.Node{{Text: n.Text}}
	case n.Runs[0].Kind == "mark":
		return n.Runs[1:]
	}
	return n.Runs
}

// column is how wide the names of the rows among ns stand, the widest's,
// so that what each says lines up beside it.
func column(ns []*outline.Node) int {
	w := 0
	for _, n := range ns {
		if n.Kind == "row" {
			w = max(w, tty.Width(name(n)))
		}
	}
	return w
}

// apart is whether a blank line stands between two rows side by side in
// an outline, prev and n, as a doc sets them apart (gap): rows of two
// kinds, a list's items and steps one; a paragraph, or a code or a table
// set whole, which are blocks; and a part that holds parts, or shows rows
// under it, on both sides; while leaves of a kind stand together, as a
// table's lines do.
func (v *Term) apart(prev, n *outline.Node) bool {
	alone := func(p *outline.Node) bool {
		set := (p.Kind == "code" || p.Kind == "table") && v.inWhole(p)
		block := p.Kind == "para" || set
		return block || len(branches(p)) > 0 || len(v.under(p)) > 0
	}
	return !together(prev.Kind, n.Kind) || alone(prev) || alone(n)
}

// together is whether leaves of kinds a and b stand together, as a
// table's do: of one kind, or a list's items and steps.
func together(a, b string) bool {
	list := func(k string) bool { return k == "item" || k == "step" }
	return a == b || list(a) && list(b)
}

// index notes the part each part is under, in the tree drawn last.
func (v *Term) index() {
	v.up = map[*outline.Node]*outline.Node{}
	var walk func(p *outline.Node)
	walk = func(p *outline.Node) {
		for _, k := range p.Kids {
			v.up[k] = p
			walk(k)
		}
	}
	walk(v.last)
}

// marked is the part the program drew the cursor on, nil for none.
func (v *Term) marked() *outline.Node {
	var find func(ns []*outline.Node) *outline.Node
	find = func(ns []*outline.Node) *outline.Node {
		for _, n := range ns {
			if n.Cur {
				return n
			}
			if c := find(n.Kids); c != nil {
				return c
			}
		}
		return nil
	}
	return find(v.last.Kids)
}

// rowOf is the row a part is drawn on: its own, or, for one that stands
// beside its part (beside), that part's; in an outline, for a paragraph
// at the top that the outline shows not, the row before it, as ed's
// cursor is in the part above it.
func (v *Term) rowOf(n *outline.Node) *outline.Node {
	for p := v.up[n]; p != nil && p != v.last && v.beside(n, p); {
		n, p = p, v.up[p]
	}
	if !v.isOutline() || !v.beside(n, v.last) {
		return n
	}
	top := v.last.Kids
	for i := slices.Index(top, n) - 1; i >= 0; i-- {
		if !v.beside(top[i], v.last) {
			return top[i]
		}
	}
	return n
}

// beside is whether n, under part p, stands on p's row, with none of its
// own: a lead, beside its part's name, and a table's cell, on its line;
// in an outline, too, what its part shows not, what is said of it while
// it is not whole, and a table's lines, which the table sets itself.
func (v *Term) beside(n, p *outline.Node) bool {
	switch {
	case n.Kind == "cell":
		return true
	case !v.isOutline():
		return n == lead(p)
	}
	return !slices.Contains(v.holding(p), n)
}

// reveal unfolds the way to part n, each part it is under.
func (v *Term) reveal(n *outline.Node) {
	for p := v.up[v.rowOf(n)]; p != nil && p != v.last; p = v.up[p] {
		delete(v.folded, p.ID)
	}
}

// depth is how many parts n is under.
func (v *Term) depth(n *outline.Node) int {
	d := 0
	for p := v.up[n]; p != nil && p != v.last; p = v.up[p] {
		d++
	}
	return d
}

// cursor is the row the cursor is on: the one a move went to, till the
// program draws it there (behind), else the row of the part the program
// drew it on; nil for none.
func (v *Term) cursor() *outline.Node {
	if v.cur != "" {
		for _, r := range v.rows() {
			if r.ID == v.cur {
				return r
			}
		}
	}
	if c := v.marked(); c != nil {
		return v.rowOf(c)
	}
	return nil
}

// fold does → or ←, as the page does, or a key that folds them all
// (all): → shows the part at the cursor more (more), and on one that
// shows all it holds goes in, to its first row; ← shows it less (less),
// and on one that shows nothing under it goes to the part it is under
// and shows that less, or, on a top row, to the row before. It is the id
// of the row the cursor goes to; moved is false when it stays.
func (v *Term) fold(name string) (to string, moved bool) {
	if name != tty.KRight && name != tty.KLeft {
		return v.all(name)
	}
	rows := v.rows()
	if len(rows) == 0 {
		return "", false
	}
	i := v.curRow(rows)
	n, up := rows[i], v.up[rows[i]]
	switch {
	case name == tty.KRight:
		if !v.more(n) && len(v.under(n)) > 0 {
			return v.under(n)[0].ID, true
		}
	case v.less(n):
	case up != v.last:
		v.less(up)
		return up.ID, true
	case i > 0:
		return rows[i-1].ID, true
	}
	return "", false
}

// more shows part n more, and is whether it could: folded, it unfolds, to
// its parts; unfolded, it shows whole, when that shows more (hides).
func (v *Term) more(n *outline.Node) bool {
	switch {
	case v.folded[n.ID]:
		delete(v.folded, n.ID)
	case !v.whole[n.ID] && v.hides(n):
		v.whole[n.ID] = true
	default:
		return false
	}
	return true
}

// less shows part n less, and is whether it could: whole, it shows
// unfolded, when that shows less (hides); unfolded, holding parts, it
// folds.
func (v *Term) less(n *outline.Node) bool {
	switch {
	case v.whole[n.ID] && v.hides(n):
		delete(v.whole, n.ID)
	case !v.folded[n.ID] && len(branches(n)) > 0:
		v.folded[n.ID] = true
	default:
		return false
	}
	return true
}

// hides is whether part n, unfolded, hides what it shows whole: a
// paragraph, or a leaf its row cuts short, set whole on more lines than
// one (leaf).
func (v *Term) hides(n *outline.Node) bool {
	w, _ := v.Size()
	for _, k := range holds(n) {
		cut := len(holds(k)) == 0 && len(v.leaf(k, w)) > 1
		if k.Kind == "para" || cut {
			return true
		}
	}
	return false
}

// all does a key of the page's that folds every part
// (`medium/todo.html:/keys/`): e expands all, every part unfolded and
// whole, the outline's own text too; c collapses all, every part holding
// parts folded; o folds to the outline, every part unfolded and none
// whole, as it starts; and z folds the rest, every part but those the
// cursor's row is in, its way, and the parts under it, its own. Should
// the cursor's row be hidden, it goes to the part it is in that shows:
// the id of the row it goes to, moved false when it stays.
func (v *Term) all(name string) (to string, moved bool) {
	c := v.cursor()
	way := map[*outline.Node]bool{}
	for p := c; name == "z" && p != nil; p = v.up[p] {
		way[p] = true
	}
	var walk func(n *outline.Node, own bool)
	walk = func(n *outline.Node, own bool) {
		own = own || name == "z" && n == c
		switch {
		case len(n.Kids) == 0:
			return
		case name == "e":
			delete(v.folded, n.ID)
			v.whole[n.ID] = true
		case name == "o":
			delete(v.folded, n.ID)
			delete(v.whole, n.ID)
		case name == "c" || !way[n] && !own:
			if n != v.last && len(branches(n)) > 0 {
				v.folded[n.ID] = true
			}
			delete(v.whole, n.ID)
		}
		for _, k := range holds(n) {
			walk(k, own)
		}
	}
	walk(v.last, false)
	if c == nil {
		return "", false
	}
	rows, r := v.rows(), v.rowOf(c)
	for r != nil && r != v.last && !slices.Contains(rows, r) {
		r = v.up[r]
	}
	if r == nil || r == v.last || r == c {
		return "", false
	}
	return r.ID, true
}

// branch draws an outline's part n on its row k, on ground bg, from the
// margin: two columns in for each part it is under, then its own caret,
// ▾ while it shows rows under it, ▸ while it shows none of what it holds,
// and the part as its kind draws (part); on the cursor's row, its lead
// too, soft, while it is not shown under it, where it fits before column
// end, so the rows read as names and say more where you are.
func (v *Term) branch(k *ink, n *outline.Node, bg string, on bool, end int) {
	caret := "  "
	switch {
	case len(v.under(n)) > 0:
		caret = "▾ "
	case len(holds(n)) > 0:
		caret = "▸ "
	}
	k.pad(k.w+2*v.depth(n), bg)
	k.add(caret, tty.Accent, bg, false)
	v.part(k, n, bg, on)
	l := lead(n)
	if l != nil && on && n.Kind != "row" &&
		!slices.Contains(v.under(n), l) && end-k.w-2 >= 20 {
		k.add("  "+printable(l.Text), tty.Soft, bg, false)
	}
}

// part draws a part on a row by its kind: a title bold; a row's name in a
// column as wide as its fellows', its lead beside; an item's or a step's
// sign before its text; a code's first line on the panel; a paragraph
// soft, as what is said is; and any other kind in its look (look), a
// section in the accent and bold, as a head is, a declaration's name
// bold, as a man page has it. An address in any is a link (say).
func (v *Term) part(k *ink, n *outline.Node, bg string, on bool) {
	text := name(n)
	switch n.Kind {
	case "title":
		k.add(text, tty.Fore, bg, true)
	case "row":
		k.add(text, tty.Fore, bg, on)
		k.pad(k.w+column(v.up[n].Kids)-tty.Width(text), bg)
		if l := lead(n); l != nil {
			k.add("  "+printable(l.Text), tty.Soft, bg, false)
		}
	case "item", "step":
		s, c := sign(n)
		k.add(s, c, bg, false)
		for _, r := range told(n) {
			say(k, r, tty.Fore, bg, on || r.Kind == "strong")
		}
	case "code":
		more := ""
		if strings.Contains(n.Text, "\n") {
			more = " …"
		}
		k.add(" "+text+more+" ", tty.Fore, tty.Panel, false)
	case "para":
		for _, r := range told(n) {
			say(k, r, tty.Soft, bg, false)
		}
	default:
		l, head := lookOf(n.Kind), n.Kind == "section"
		runs := n.Runs
		if len(runs) == 0 {
			runs = []*outline.Node{{Text: text}}
		}
		for _, r := range runs {
			say(k, r, l.Color, bg, on || head || r.Kind == "name")
		}
		k.add(l.Mark, tty.Faint, bg, false)
	}
}

// say puts run r on a row in fg, or, when it is an address, in the link's
// colour, underlined, pointing where it does, as a doc sets one (words).
func say(k *ink, r *outline.Node, fg, bg string, bold bool) {
	if r.Kind != "addr" {
		k.add(printable(r.Text), fg, bg, bold)
		return
	}
	k.add(printable(r.Text), tty.Link, bg, bold).under()
	k.runs[len(k.runs)-1].To = r.To
}

// name is a part's text as a row shows it: its first line, printable; a
// table's, which has no text of its own, its head's cells, two spaces
// apart.
func name(n *outline.Node) string {
	if n.Kind == "table" && len(n.Kids) > 0 {
		var head []string
		for _, c := range n.Kids[0].Kids {
			head = append(head, c.Text)
		}
		return printable(strings.Join(head, "  "))
	}
	first, _, _ := strings.Cut(n.Text, "\n")
	return printable(first)
}

// inWhole is whether row n is a leaf of a part shown whole, which it
// sets whole (leaf): n holds nothing, and its part, or at the top the
// outline, shows whole.
func (v *Term) inWhole(n *outline.Node) bool {
	p := v.up[n]
	return v.isOutline() && p != nil && v.whole[p.ID] && len(holds(n)) == 0
}

// leaf is a leaf of a part shown whole as its lines, w wide, set as the
// render sets it (`view/doc.go:/func (t *setter) set/`), from where its
// part's rows stand: a paragraph filled, soft, as what is said is; a code
// every line, on the panel; a table in columns; a row's name, and what is
// said of it filled beside it, soft; an item's or a step's sign, and its
// text filled, hung past it; any other kind filled in its look, a head
// bold. Each line's spot is the leaf, a table's line's the line it sets.
// A leaf is set once for a width, and kept till the next draw (Draw).
func (v *Term) leaf(n *outline.Node, w int) []line {
	if v.leaves == nil || v.leavesW != w {
		v.leaves, v.leavesW = map[*outline.Node][]line{}, w
	}
	if ls, ok := v.leaves[n]; ok {
		return ls
	}
	in, t := margin+2*v.depth(n)+2, &setter{w: w}
	switch n.Kind {
	case "para":
		t.fill(n, in, in, nil, tty.Soft, false)
	case "code":
		t.code(n, in)
	case "table":
		t.table(n, in)
	case "row":
		said := lead(n)
		if said == nil {
			said = &outline.Node{ID: n.ID}
		}
		name := []piece{{text: printable(n.Text), fg: tty.Fore}}
		col := column(v.up[n].Kids) + 2
		t.fill(said, in, in+col, name, tty.Soft, false)
	case "item", "step":
		s, c := sign(n)
		t.fill(n, in, in+tty.Width(s), []piece{{text: s, fg: c}},
			tty.Fore, false)
	default:
		head := n.Kind == "title" || n.Kind == "section"
		t.fill(n, in, in, nil, lookOf(n.Kind).Color, head)
	}
	v.leaves[n] = t.out
	return t.out
}

// tally is what an outline's part holds, said at its row's right while it
// is hidden (facts): a code's lines, a table's, a list's steps done, or
// how many rows it holds, named by their kind when they share one.
func tally(n *outline.Node) string {
	switch n.Kind {
	case "code":
		return count(strings.Count(n.Text, "\n")+1, "line")
	case "table":
		return count(len(n.Kids), "line")
	}
	rows := branches(n)
	if len(rows) == 0 {
		return ""
	}
	kind, done := rows[0].Kind, 0
	for _, r := range rows {
		if r.Kind != kind {
			kind = "part"
		}
		if slices.Contains(r.Tags, "done") {
			done++
		}
	}
	if kind == "step" {
		return fmt.Sprintf("%d of %d done", done, len(rows))
	}
	return count(len(rows), kind)
}

// count is n things, said as a number and a word, the word plural but
// for one.
func count(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return fmt.Sprintf("%d %s", n, word)
}
