package view

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"sys/outline"
	"sys/picture"
	"sys/tty"
)

// The look's measures, as the samples drew it: what is said about a thing
// stands from column 46 at the least (factsAt), and takes at most 16 of
// the columns at the right, a name at least 10 beside it; a card is 22
// columns wide, 2 from the next.
const (
	saidAt  = 46
	saidW   = 16
	nameMin = 10
	cardW   = 22
	cardGap = 2
)

// layouts are the view's ways to lay a folder or a note's items out, in
// the order t turns through them: rows, and thumbs, a card a thing.
var layouts = []string{"rows", "thumbs"}

// ink is a line as it is drawn: its runs, each in its look, and how many
// columns they take.
type ink struct {
	runs []Run
	w    int
}

// Run is text in one look, as the view draws it: its colour and its
// ground, each from tty's palette or "" for the view's own, bold or not,
// and underlined or not. A host that is no terminal draws a line's runs
// (Lines).
type Run struct {
	Text, Color, Ground string
	Bold, Under         bool
}

// add puts s at the end of the line, in fg on bg.
func (k *ink) add(s, fg, bg string, bold bool) *ink {
	r := Run{Text: s, Color: fg, Ground: bg, Bold: bold}
	k.runs = append(k.runs, r)
	k.w += tty.Width(s)
	return k
}

// under underlines the run put last: an address, as nroff marks one on a
// terminal.
func (k *ink) under() *ink {
	k.runs[len(k.runs)-1].Under = true
	return k
}

// pad fills the line with blanks on bg up to column to.
func (k *ink) pad(to int, bg string) *ink {
	if k.w < to {
		k.add(strings.Repeat(" ", to-k.w), "", bg, false)
	}
	return k
}

// clip cuts the line to n columns, its last one … when it was longer.
func (k *ink) clip(n int) *ink {
	if k.w <= n {
		return k
	}
	var out []Run
	w := 0
	for _, r := range k.runs {
		var b strings.Builder
		for _, c := range r.Text {
			cw := tty.Width(string(c))
			if w+cw > n-1 {
				if n > 0 {
					b.WriteString(tty.Cut)
					w++
				}
				cut := r
				cut.Text = b.String()
				k.runs, k.w = append(out, cut), w
				return k
			}
			b.WriteRune(c)
			w += cw
		}
		r.Text = b.String()
		out = append(out, r)
	}
	k.runs, k.w = out, w
	return k
}

// String is the line in the terminal's words: each run painted, the
// view's own colour the palette's foreground on its ground.
func (k *ink) String() string {
	var b strings.Builder
	for _, r := range k.runs {
		fg, bg := r.Color, r.Ground
		if fg == "" {
			fg = tty.Fore
		}
		if bg == "" {
			bg = tty.Ground
		}
		if r.Under {
			b.WriteString(tty.Underline(r.Text, fg, bg, r.Bold))
			continue
		}
		b.WriteString(tty.Paint(r.Text, fg, bg, r.Bold))
	}
	return b.String()
}

// screen is the whole screen, w by h: all of it but the bottom line, and
// the bottom line, the status, with word on its left. Above the body, the
// head, and, where there is room, a rule and the switch (see chrome); then
// the body, the folder laid out as the view lays it out.
func (v *Term) screen(word string, w, h int) ([]line, line) {
	bottom := line{ink: v.foot(word, w)}
	if v.last == nil {
		return nil, bottom
	}
	top, foot := v.chrome(h)
	room := max(0, h-top-foot)
	lines := []line{v.head(w)}
	if top > 1 {
		lines = append(lines, rule(w), blank(w))
	}
	if top > 3 {
		lines = append(lines, v.switches(w), blank(w))
	}
	var body []line
	switch {
	case v.isPicture():
		body = v.pictured(w, room)
	case v.isDoc():
		body = v.docked(w, room)
	case v.layout() == "thumbs":
		body = v.cards(w, room)
	default:
		body = v.listed(w, room)
	}
	for len(body) < room {
		body = append(body, blank(w))
	}
	lines = append(lines, body[:room]...)
	if foot > 1 {
		lines = append(lines, blank(w))
	}
	return lines, bottom
}

// chrome is how many lines the view keeps above its body and below it, h
// high: the head, a rule, a blank, the switch and a blank on top, and a
// blank and the status below; a picture or a doc, which have no layouts
// to switch, keep the head, the rule and a blank. A pane too short for
// that keeps the head and the status alone.
func (v *Term) chrome(h int) (top, foot int) {
	switch {
	case h < 12:
		return 1, 1
	case v.scrolls():
		return 3, 2
	}
	return 5, 2
}

// isPicture is whether the tree drawn last is a picture: a note whose kind
// says to draw it as its parts and the messages between them.
func (v *Term) isPicture() bool {
	return v.last != nil && v.last.Kind == "picture"
}

// where is the node the head names: the cursor's, else the folder shown;
// as thumbs, the folder its cards are; a picture's, the note; a doc's,
// the part at its cursor, else the note; and on a row that names no place
// (outline.Placed), a diff's removed line, the thing the tree is of.
func (v *Term) where() *outline.Node {
	if c := v.cursor(); v.isDoc() && c != nil {
		return c
	}
	rows := v.rows()
	if v.scrolls() || len(rows) == 0 || v.layout() == "thumbs" {
		return v.last
	}
	if r := rows[v.curRow(rows)]; outline.Placed(r.ID) {
		return r
	}
	return v.last
}

// head is the top line: where the cursor is (where), its label at most
// half the line, with its keys at the right (headed).
func (v *Term) head(w int) line {
	n := v.where()
	path, at := outline.Address(n.ID)
	label := ""
	if at > 0 {
		label, _, _ = strings.Cut(name(n), "  ")
		k := (&ink{}).add(label, "", "", false).clip(w / 2)
		label = k.runs[0].Text
	}
	return v.headed(path, n.ID, label, w)
}

// headed is a head line: path from home in its parts, the last of them
// bold, or, given a label, the label bold after the file; cut from the
// left when long, for its end names the place; then the keys at the right
// (chips), when they fit. The last names id, what the cursor is on, and
// each part before it its folder, the one above the next, so that a click
// on a part goes up there; … names the folder above the first shown.
func (v *Term) headed(path, id, label string, w int) line {
	parts, last := v.crumbs(path), label
	if label == "" {
		parts, last = parts[:len(parts)-1], parts[len(parts)-1]
		path = filepath.Dir(path)
	}
	k, xs := crumb(parts, last, label != "")
	for cut := 1; k.w > w-1 && cut <= len(parts); cut++ {
		k, xs = crumb(append([]string{"…"}, parts[cut:]...), last,
			label != "")
	}
	spots := make([]spot, len(xs))
	spots[len(xs)-1] = spot{x: xs[len(xs)-1], id: id}
	for i := len(xs) - 2; i >= 0; i-- {
		spots[i] = spot{x: xs[i], id: path}
		path = filepath.Dir(path)
	}
	spots[0].x = 0 // the margin is the first part's
	if keys, at := v.chips(w - 1 - k.w - 2); keys.w > 0 {
		k.pad(w-1-keys.w, "")
		spots = append(spots, spot{x: k.w})
		for _, s := range at {
			s.x += k.w
			spots = append(spots, s)
		}
		k.runs, k.w = append(k.runs, keys.runs...), k.w+keys.w
	}
	return line{k.clip(w).pad(w, ""), spots}
}

// crumb is the head's path: a margin, each part soft with a quiet / after
// it, : after the file when the last is an item's label, then the last,
// bold; and the column each part starts at, the last's last.
func crumb(parts []string, last string, item bool) (*ink, []int) {
	k := (&ink{}).add(" ", "", "", false)
	var xs []int
	for i, p := range parts {
		sep := " / "
		if item && i == len(parts)-1 {
			sep = " : "
		}
		xs = append(xs, k.w)
		k.add(printable(p), tty.Soft, "", false)
		k.add(sep, tty.Quiet, "", false)
	}
	xs = append(xs, k.w)
	return k.add(printable(last), tty.Fore, "", true), xs
}

// crumbs is a path as the head says it, in its parts: from home when it is
// under home, ~ for home itself, else from the root, / before the first.
func (v *Term) crumbs(p string) []string {
	h := v.home
	switch {
	case h != "" && p == h:
		return []string{"~"}
	case h != "" && strings.HasPrefix(p, h+"/"):
		return strings.Split(p[len(h)+1:], "/")
	case p == "/":
		return []string{"/"}
	}
	parts := strings.Split(strings.TrimPrefix(p, "/"), "/")
	if strings.HasPrefix(p, "/") {
		parts[0] = "/" + parts[0]
	}
	return parts
}

// chips is the keys the head shows, at most room columns of them: the
// view's own, t for the layout, while it lays out rows or thumbs. A key
// stands in a chip, and what it does after it; where the chip stands,
// from the chips' first column, is a spot that presses the key.
func (v *Term) chips(room int) (*ink, []spot) {
	k := &ink{}
	if v.last == nil || v.scrolls() {
		return k, nil
	}
	k.add(" t ", tty.Fore, tty.Rule, false)
	k.add(" layout", tty.Soft, "", false)
	if k.w > room {
		return &ink{}, nil
	}
	return k, []spot{{x: 0, key: "t"}, {x: k.w}}
}

// switches is the line over the body: the view's layouts, the one in use
// lit and the other a click's to turn to.
func (v *Term) switches(w int) line {
	k := (&ink{}).add(" ", "", "", false)
	var spots []spot
	for _, name := range layouts {
		on := name == v.layout()
		c, key := tty.Quiet, "t"
		if on {
			c, key = tty.Accent, ""
		}
		spots = append(spots, spot{x: k.w, key: key})
		k.add(name, c, "", on)
		spots = append(spots, spot{x: k.w})
		k.add("  ", "", "", false)
	}
	return line{k.clip(w).pad(w, ""), spots}
}

// layout is the name of the layout in use: rows until t turns it.
func (v *Term) layout() string {
	return layouts[v.lay]
}

// listed is the body as the folder's rows: as many lines of them as fit
// in room, the cursor's row kept in the middle when it can be, and a
// count of the rows that did not fit; an outline's parts with a blank
// line between those that stand apart (apart), and a leaf of a part
// shown whole on the lines it is set on (inWhole), the cursor's lit.
func (v *Term) listed(w, room int) []line {
	rows := v.rows()
	cur, parts := v.curRow(rows), v.isOutline()
	type item struct{ row, h int } // a row and its lines; -1, a blank
	var items []item
	c, ch, total := 0, 1, 0 // the cursor's first line, its lines, all
	last := map[*outline.Node]*outline.Node{}
	for i, r := range rows {
		if p := last[v.up[r]]; parts && p != nil && v.apart(p, r) {
			items, total = append(items, item{-1, 1}), total+1
		}
		last[v.up[r]] = r
		h := 1
		if v.inWhole(r) {
			h = len(v.leaf(r, w))
		}
		if i == cur {
			c, ch = total, h
		}
		items, total = append(items, item{i, h}), total+h
	}
	n := room
	if total > n {
		n--
	}
	n = max(0, n)
	off := max(0, min(c-max(0, n-ch+1)/2, total-n))
	at := v.factsAt(rows, w)
	var lines []line
	shown, y := 0, 0
	for _, it := range items {
		top := y
		if y += it.h; y <= off || top >= off+n {
			continue
		}
		ls := []line{blank(w)}
		if it.row >= 0 {
			ls = v.lined(it.row, rows[it.row], w, at)
			shown++
		}
		from, to := max(0, off-top), min(it.h, off+n-top)
		lines = append(lines, ls[from:to]...)
	}
	if total > n && room > 0 {
		lines = append(lines, more(len(rows)-shown, w))
	}
	return lines
}

// lined is row n as its lines, i its index, w wide: a leaf of a part
// shown whole as it is set (leaf), lit at the cursor as a doc's part is
// (lit); any other row on one line (paint).
func (v *Term) lined(i int, n *outline.Node, w, at int) []line {
	if !v.inWhole(n) {
		return []line{{v.paint(i, n, w, at), []spot{{x: 0, id: n.ID}}}}
	}
	ls := v.leaf(n, w)
	if n != v.cursor() {
		return ls
	}
	out := make([]line, len(ls))
	for j, l := range ls {
		out[j] = lit(l)
	}
	return out
}

// factsAt is the column the facts of a folder's things stand at, w wide:
// past its longest name that has facts, so that no name is cut while the
// view has room for it, and from saidAt at the least, so that facts line
// up; but left enough for them to fit, the names then cut short before
// them; an outline's at its right, leaving its parts room for what is
// said of them. 0 when the view is too narrow for a name and its facts
// both, and shows the names alone.
func (v *Term) factsAt(rows []*outline.Node, w int) int {
	lead := margin
	if v.numbers() {
		lead = 1 + tty.Width(fmt.Sprintf("%2d  ", len(rows)))
	}
	wide, said := 0, 0
	for _, n := range rows {
		if s := v.facts(n); s != "" {
			shown := printable(n.Text) + lookOf(n.Kind).Mark
			wide = max(wide, tty.Width(shown))
			said = max(said, min(tty.Width(s), saidW))
		}
	}
	at := min(max(saidAt, lead+wide+2), w-1-said)
	if v.isOutline() {
		at = w - 1 - said
	}
	if at < lead+nameMin+2 {
		return 0
	}
	return at
}

// paint is row n as line i, w wide: the cursor's edge, then a folder's
// row its number and its name in its kind's look, or an outline's part,
// from the margin, as it branches (branch); and its facts from column at,
// the name cut short before them when it is longer; no facts at 0. The
// cursor's row is lit across, its name bold; numbers are quiet and marks
// faint, so that names are the loudest thing.
func (v *Term) paint(i int, n *outline.Node, w, at int) *ink {
	on := n == v.cursor()
	bg, edge, num := "", " ", tty.Quiet
	switch {
	case on:
		bg, edge, num = tty.Bar, "▌", tty.Soft
	case n.Sel:
		bg = tty.Rule
	}
	l, f, end := lookOf(n.Kind), v.facts(n), w-1
	if f != "" && at > 0 {
		end = at - 2
	}
	k := (&ink{}).add(edge, tty.Accent, bg, false)
	if v.numbers() {
		k.add(fmt.Sprintf("%2d  ", i+1), num, bg, false)
	}
	if v.isOutline() {
		k.pad(margin, bg)
		v.branch(k, n, bg, on, end)
	} else {
		k.add(printable(n.Text), l.Color, bg, on)
		k.add(l.Mark, tty.Faint, bg, false)
	}
	if f != "" && at > 0 {
		k.clip(end).pad(at, bg).add(f, l.Said, bg, false)
	}
	return k.clip(w-1).pad(w, bg)
}

// facts is what the view says of a row at its right, faint: what the
// program says of it, its tags; or of an outline's part what it hides,
// its tally: a folded part's, and a code's, its lines but the first,
// till it is set whole.
func (v *Term) facts(n *outline.Node) string {
	if v.isOutline() {
		if v.folded[n.ID] || n.Kind == "code" && !v.inWhole(n) {
			return tally(n)
		}
		return ""
	}
	return printable(strings.Join(n.Tags, " "))
}

// cards is the body as thumbs: the folder's things as cards, as many
// across as fit (perRow), each its name in its kind's look, bold, and its
// mark, and under it its kind's word and what is said of it; the cursor's
// card lit, with its edge, the others raised. Rows of cards, a blank
// between, keep the cursor's in the middle when they can, and a count
// says how many cards did not fit.
func (v *Term) cards(w, room int) []line {
	rows := v.rows()
	per := perRow(w)
	total := (len(rows) + per - 1) / per
	n := (room + 1) / 3
	if total > n {
		n = room / 3
	}
	n = max(0, n)
	off := max(0, min(v.curRow(rows)/per-n/2, total-n))
	var lines []line
	for s := off; s < min(off+n, total); s++ {
		a, b, spots := v.card(rows, s*per, per, w)
		lines = append(lines, line{a, spots}, line{b, spots}, blank(w))
	}
	if total > n && room > 0 {
		seen := min(len(rows), (off+n)*per) - off*per
		lines = append(lines[:min(len(lines), room-1)],
			more(len(rows)-seen, w))
	}
	return lines
}

// perRow is how many cards stand across w: a margin, then each card and
// the gap after it, the last gap past the edge.
func perRow(w int) int {
	return max(1, (w-1+cardGap)/(cardW+cardGap))
}

// card is a row of cards, the rows from start, per of them, as its two
// lines and where each card stands on them.
func (v *Term) card(rows []*outline.Node, start, per, w int) (*ink, *ink,
	[]spot) {
	a := (&ink{}).add(" ", "", "", false)
	b := (&ink{}).add(" ", "", "", false)
	var spots []spot
	for i := start; i < min(start+per, len(rows)); i++ {
		n := rows[i]
		bg, edge := tty.Panel, " "
		switch {
		case n == v.cursor():
			bg, edge = tty.Bar, "▌"
		case n.Sel:
			bg = tty.Rule
		}
		k := lookOf(n.Kind)
		said := strings.Join(strings.Fields(v.facts(n)), " ")
		word := k.Word
		if word == "" {
			word = n.Kind
		}
		a.add(edge, tty.Accent, bg, false)
		a.add(name(n), k.Color, bg, true)
		a.add(k.Mark, tty.Faint, bg, false)
		b.add(" ", "", bg, false).add(word, tty.Soft, bg, false)
		if said != "" {
			b.add("  "+said, k.Said, bg, false)
		}
		x := 1 + (i-start)*(cardW+cardGap)
		end := min(x+cardW, w)
		for _, l := range []*ink{a, b} {
			l.clip(end).pad(end, bg).pad(min(end+cardGap, w), "")
		}
		spots = append(spots, spot{x: x, id: n.ID},
			spot{x: x + cardW})
	}
	return a.clip(w).pad(w, ""), b.clip(w).pad(w, ""), spots
}

// pictured is the body as a picture, a note whose kind is picture: its
// items laid out as parts and messages (sys/picture) and drawn in runes,
// scrolled (scrolled); a note that makes no picture says why. A cell of
// the picture names what the picture says stands there.
func (v *Term) pictured(w, room int) []line {
	f, err := picture.New(v.last.Kids)
	if err != nil {
		why := drawing(" "+printable(err.Error()), true)
		why.clip(w).pad(w, "")
		return v.scrolled([]line{{ink: why}}, w, room)
	}
	var lines []line
	for y, p := range f.Runes() {
		k := drawing(" "+printable(p), false).clip(w).pad(w, "")
		lines = append(lines, line{k, parts(f, y, w)})
	}
	return v.scrolled(lines, w, room)
}

// scrolled is lines from the one the view has scrolled to, as many as fit
// in room, w wide, the last a count of those below when they do not all
// fit: a picture's or a doc's, which scroll to their last page and no
// further. They are a copy, for a doc keeps its lines (typed), and the
// count, or a line lit, put in its place would stay in them.
func (v *Term) scrolled(lines []line, w, room int) []line {
	v.top = max(0, min(v.top, len(lines)-room))
	vis := append([]line(nil),
		lines[v.top:min(len(lines), v.top+room)]...)
	below := len(lines) - v.top - len(vis)
	if below > 0 && len(vis) > 0 {
		vis, below = vis[:len(vis)-1], below+1
	}
	if below > 0 {
		vis = append(vis, more(below, w))
	}
	return vis
}

// drawing is a line of a picture in its looks: a box's border and a
// message's line faint, a message's head in the accent, words as words;
// a note that made no picture, its why, faint whole.
func drawing(s string, why bool) *ink {
	k := &ink{}
	for _, c := range s {
		fg := tty.Fore
		switch {
		case why, strings.ContainsRune("─│╭╮╰╯┬┴├┤┼┌┐└┘", c):
			fg = tty.Faint
		case strings.ContainsRune("▼▲▶◀", c):
			fg = tty.Accent
		}
		if n := len(k.runs); n > 0 && k.runs[n-1].Color == fg {
			k.runs[n-1].Text += string(c)
			k.w += tty.Width(string(c))
			continue
		}
		k.add(string(c), fg, "", false)
	}
	return k
}

// parts is where the parts of f stand on its line y, drawn from a
// screen's second column, w wide: a spot each time what a cell names
// changes (picture.At).
func parts(f *picture.Picture, y, w int) []spot {
	var spots []spot
	last := ""
	for x := 0; x < w; x++ {
		if id := f.At(x-1, y); id != last {
			spots = append(spots, spot{x: x, id: id})
			last = id
		}
	}
	return spots
}

// more is the line that counts the n that did not fit, quiet.
func more(n, w int) line {
	k := (&ink{}).add(fmt.Sprintf(" +%d", n), tty.Quiet, "", false)
	return line{ink: k.clip(w).pad(w, "")}
}

// blank is an empty line, w wide, on the ground.
func blank(w int) line {
	return line{ink: (&ink{}).pad(w, "")}
}

// rule is a line across, w wide, in the rule's colour.
func rule(w int) line {
	k := (&ink{}).add(strings.Repeat("─", max(0, w)), tty.Rule, "", false)
	return line{ink: k}
}

// lookOf is how the view draws a kind (looks): a colour and a mark, a
// word for a card, and a colour for what is said of it; a kind it says
// nothing of is the foreground's, and what is said of it faint.
func lookOf(kind string) look {
	l := looks[kind]
	if l.Color == "" {
		l.Color = tty.Fore
	}
	if l.Said == "" {
		l.Said = tty.Faint
	}
	return l
}

// printable is s as a terminal shows it and nothing more: a tab as a
// space, and any other control character, which would move the cursor or
// change the colours, as ?. A name or a line of a note is drawn so.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return '?'
		}
		return r
	}, s)
}

// foot is the bottom line, w wide: the program's word on its left, and
// at its right the program's state, faint, then where the cursor is among
// what the view shows, 12/34. Short of room, the word is cut, for the
// state says what holds now.
func (v *Term) foot(word string, w int) *ink {
	right := &ink{}
	if s := printable(strings.Join(v.state, " ")); s != "" {
		right.add(s, tty.Faint, "", false)
	}
	if p := v.pos(); p != "" {
		if right.w > 0 {
			right.add("  ", "", "", false)
		}
		right.add(p, tty.Soft, "", false)
	}
	k := (&ink{}).add(" "+printable(word), tty.Fore, "", false)
	k.clip(max(0, w-right.w-2)).pad(w-right.w-1, "")
	k.runs, k.w = append(k.runs, right.runs...), k.w+right.w
	return k.clip(w).pad(w, "")
}

// pos is where the cursor is among what the view shows, 12/34; nothing
// for a picture or a doc, which scroll, or for no rows.
func (v *Term) pos() string {
	rows := v.rows()
	if v.scrolls() || len(rows) == 0 {
		return ""
	}
	return fmt.Sprintf("%d/%d", v.curRow(rows)+1, len(rows))
}
