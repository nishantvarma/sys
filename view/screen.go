package view

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"sys/outline"
	"sys/palette"
	"sys/picture"
	"sys/tty"
)

// The look's measures, as the samples drew it: what is said about a thing
// stands from column 46 at the least (factsAt), and takes at most 16 of
// the columns at the right, a name at least 10 beside it.
const (
	saidAt  = 46
	saidW   = 16
	nameMin = 10
)

// ink is a line as it is drawn: its runs, each in its look, and how many
// columns they take.
type ink struct {
	runs []Run
	w    int
}

// Run is text in one look, as the view draws it: its colour and its
// ground, each from the palette or "" for the view's own, bold or not,
// underlined or not, and where it points when it is a link. A host that
// is no terminal draws a line's runs (Lines).
type Run struct {
	Text, Color, Ground string
	Bold, Under         bool
	To                  string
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

// wrap breaks the line at its blanks into lines n columns wide, as a
// paragraph is filled: each after the first starts as the first does, with
// its edge, then blanks on bg to column hang, and takes the line on there;
// a blank before hang is no place to break, and a word wider than a line
// is broken where the line ends.
func (k *ink) wrap(n, hang int, bg string) []*ink {
	if k.w <= n || len(k.runs) == 0 {
		return []*ink{k}
	}
	var cells []Run // a rune each, in its run's look
	for _, r := range k.runs {
		for _, c := range r.Text {
			one := r
			one.Text = string(c)
			cells = append(cells, one)
		}
	}
	edge := cells[0]
	out, line, i := []*ink{}, &ink{}, 0
	for i < len(cells) {
		j, cut := i, -1
		for x := line.w; j < len(cells); j++ {
			c := tty.Width(cells[j].Text)
			if x+c > n {
				break
			}
			if cells[j].Text == " " && x > hang {
				cut = j
			}
			x += c
		}
		if j < len(cells) && cut > i {
			j = cut
		}
		j = max(j, i+1) // a line takes a rune at the least
		for _, c := range cells[i:j] {
			line.put(c)
		}
		out = append(out, line)
		for i = j; i < len(cells) && cells[i].Text == " "; i++ {
		}
		line = &ink{}
		line.put(edge)
		line.pad(hang, bg)
	}
	return out
}

// put puts r at the end of the line, as one with the run before when it
// is in its look.
func (k *ink) put(r Run) {
	k.w += tty.Width(r.Text)
	if n := len(k.runs); n > 0 {
		if p := &k.runs[n-1]; p.Color == r.Color &&
			p.Ground == r.Ground && p.Bold == r.Bold &&
			p.Under == r.Under && p.To == r.To {
			p.Text += r.Text
			return
		}
	}
	k.runs = append(k.runs, r)
}

// String is the line in the terminal's words: each run painted, the
// view's own colour the palette's foreground on its ground.
func (k *ink) String() string {
	var b strings.Builder
	for _, r := range k.runs {
		fg, bg := r.Color, r.Ground
		if fg == "" {
			fg = palette.Fore
		}
		if bg == "" {
			bg = palette.Ground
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
// head, and, where there is room, a rule (see chrome); then the body.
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
	var body []line
	if v.isPicture() {
		body = v.pictured(w, room)
	} else {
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
// high: the head, a rule and a blank on top, and a blank and the status
// below. A pane too short for that keeps the head and the status alone.
func (v *Term) chrome(h int) (top, foot int) {
	if h < 12 {
		return 1, 1
	}
	return 3, 2
}

// isPicture is whether the tree drawn last is a picture: a note whose kind
// says to draw it as its parts and the messages between them.
func (v *Term) isPicture() bool {
	return v.last != nil && v.last.Kind == "picture"
}

// where is the node the head names: the cursor's, else the folder shown;
// a picture's, the note; and on a row that names no place (outline.Placed),
// a diff's removed line, the thing the tree is of.
func (v *Term) where() *outline.Node {
	rows := v.rows()
	if v.isPicture() || len(rows) == 0 {
		return v.last
	}
	if r := rows[v.curRow(rows)]; outline.Placed(r.ID) {
		return r
	}
	return v.last
}

// head is the top line: where the cursor is (where), its label at most
// half the line (headed).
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
// left when long, for its end names the place. The last names id, what
// the cursor is on, and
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
	return line{ink: k.clip(w).pad(w, ""), spots: spots}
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
		k.add(printable(p), palette.Soft, "", false)
		k.add(sep, palette.Quiet, "", false)
	}
	xs = append(xs, k.w)
	return k.add(printable(last), palette.Fore, "", true), xs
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

// listed is the body as the folder's rows: as many lines of them as fit
// in room, the cursor's row kept in the middle when it can be, and a
// count of the rows that did not fit; an outline's parts with a blank
// line between those that stand apart (apart), and a leaf of a part
// shown whole on the lines it is set on (inWhole), the cursor's lit.
func (v *Term) listed(w, room int) []line {
	rows := v.rows()
	cur, parts, here := v.curRow(rows), v.isOutline(), v.cursor(rows)
	type item struct{ row, h int } // a row and its lines; -1, a blank
	var items []item
	c, ch, total := 0, 1, 0 // the cursor's first line, its lines, all
	last := map[*outline.Node]*outline.Node{}
	at := v.factsAt(rows, w)
	for i, r := range rows {
		if p := last[v.up[r]]; parts && p != nil && v.apart(p, r) {
			items, total = append(items, item{-1, 1}), total+1
		}
		last[v.up[r]] = r
		h := 1
		if parts {
			h = len(v.lined(r, w, at, nil))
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
	var lines []line
	shown, y := 0, 0
	for _, it := range items {
		top := y
		if y += it.h; y <= off || top >= off+n {
			continue
		}
		ls := []line{blank(w)}
		if it.row >= 0 {
			ls = v.lined(rows[it.row], w, at, here)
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

// lined is row n as its lines, w wide: a leaf of a part shown whole as it
// is set (leaf), lit at the cursor, here (lit); any other row as paint
// draws it, an outline's wrapped.
func (v *Term) lined(n *outline.Node, w, at int,
	here *outline.Node) []line {
	if !v.inWhole(n) {
		var out []line
		for _, k := range v.paint(n, w, at, here) {
			out = append(out, line{ink: k,
				spots: []spot{{x: 0, id: n.ID}}})
		}
		return out
	}
	ls := v.leaf(n, w)
	if n != here {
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
	wide, said := 0, 0
	for _, n := range rows {
		if s := v.facts(n); s != "" {
			shown := printable(n.Text) + lookOf(n.Kind).Mark
			wide = max(wide, tty.Width(shown))
			said = max(said, min(tty.Width(s), saidW))
		}
	}
	at := min(max(saidAt, margin+wide+2), w-1-said)
	if v.isOutline() {
		at = w - 1 - said
	}
	if at < margin+nameMin+2 {
		return 0
	}
	return at
}

// paint is row n as its lines, w wide: the cursor's edge, then from the
// margin an outline's part as it branches (branch), or a row's name in its
// kind's look. Then its facts from column at; no facts at 0. A folder's
// name is cut short before them when it is longer, and a code's; any
// other part of an outline wraps, as its text would, its later lines hung
// where its text starts (hang). The cursor's row is lit across, its name
// bold; marks are faint, so that names are the loudest thing.
func (v *Term) paint(n *outline.Node, w, at int,
	here *outline.Node) []*ink {
	on := n == here
	bg, edge := "", " "
	switch {
	case on:
		bg, edge = palette.Bar, v.edge()
	case n.Sel:
		bg = palette.Rule
	}
	l, f, end := lookOf(n.Kind), v.facts(n), w-1
	if f != "" && at > 0 {
		end = at - 2
	}
	k := (&ink{}).add(edge, palette.Accent, bg, false).pad(margin, bg)
	lines := []*ink{k}
	if v.isOutline() {
		v.branch(k, n, bg, on, end)
		if n.Kind != "code" { // code is cut, as set code is
			lines = k.wrap(end, v.hang(n), bg)
		}
	} else {
		k.add(printable(n.Text), l.Color, bg, on)
		k.add(l.Mark, palette.Faint, bg, false)
	}
	if f != "" && at > 0 {
		lines[0].clip(end).pad(at, bg).add(f, l.Said, bg, false)
	}
	for _, k := range lines {
		k.clip(w-1).pad(w, bg)
	}
	return lines
}

// caret is what stands before an outline's part, which may show rows
// under it: ▾ while it shows them, ▸ while it shows none of what it
// opens to, and blanks before one that never opens.
func caret(open, opens bool) string {
	switch {
	case open:
		return "▾ "
	case opens:
		return "▸ "
	}
	return "  "
}

// edge is what stands in the margin of the cursor's row: in an outline
// the accent's ▌, beside its carets; in a list a blank, the lit row
// saying enough.
func (v *Term) edge() string {
	if v.isOutline() {
		return "▌"
	}
	return " "
}

// facts is what the view says of a row at its right, faint: what the
// program says of it, its tags; or of an outline's part what it hides,
// its tally: a folded part's, and a code's or a table's, its lines but
// the first, till it is set whole.
func (v *Term) facts(n *outline.Node) string {
	if v.isOutline() {
		set := n.Kind == "code" || n.Kind == "table"
		if v.folded[n.ID] || set && !v.inWhole(n) {
			return tally(n)
		}
		return ""
	}
	return printable(strings.Join(n.Tags, " "))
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
		lines = append(lines, line{ink: k, spots: parts(f, y, w)})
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
		fg := palette.Fore
		switch {
		case why, strings.ContainsRune("─│╭╮╰╯┬┴├┤┼┌┐└┘", c):
			fg = palette.Faint
		case strings.ContainsRune("▼▲▶◀", c):
			fg = palette.Accent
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
	k := (&ink{}).add(fmt.Sprintf(" +%d", n), palette.Quiet, "", false)
	return line{ink: k.clip(w).pad(w, "")}
}

// blank is an empty line, w wide, on the ground.
func blank(w int) line {
	return line{ink: (&ink{}).pad(w, "")}
}

// rule is a line across, w wide, in the rule's colour.
func rule(w int) line {
	k := (&ink{}).add(strings.Repeat("─", max(0, w)), palette.Rule, "",
		false)
	return line{ink: k}
}

// lookOf is how the view draws a kind (looks): a colour and a mark, and a
// colour for what is said of it; a kind it says
// nothing of is the foreground's, and what is said of it faint.
func lookOf(kind string) look {
	l := looks[kind]
	if l.Color == "" {
		l.Color = palette.Fore
	}
	if l.Said == "" {
		l.Said = palette.Faint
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
		right.add(s, palette.Faint, "", false)
	}
	if p := v.pos(); p != "" {
		if right.w > 0 {
			right.add("  ", "", "", false)
		}
		right.add(p, palette.Soft, "", false)
	}
	k := (&ink{}).add(" "+printable(word), palette.Fore, "", false)
	k.clip(max(0, w-right.w-2)).pad(w-right.w-1, "")
	k.runs, k.w = append(k.runs, right.runs...), k.w+right.w
	return k.clip(w).pad(w, "")
}

// pos is where the cursor is among what the view shows, 12/34; nothing
// for a picture, which scrolls, or for no rows.
func (v *Term) pos() string {
	rows := v.rows()
	if v.isPicture() || len(rows) == 0 {
		return ""
	}
	return fmt.Sprintf("%d/%d", v.curRow(rows)+1, len(rows))
}
