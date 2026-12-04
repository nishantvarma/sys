package outline

import (
	"bufio"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Parts reads a note as its writer marks it, a part each, of a kind a view
// draws it by (`design/view:/Kinds, never looks/`); medium/page/list reads
// most of the same marks for the page (`medium/page/list:/def item/`):
//
//	title    the note's first paragraph, its head
//	section  a line with lines indented under it, which are its parts; in
//	         markdown a line of #s, its parts what follows, to the next
//	         line of as many or fewer
//	para     lines run on, to a blank line
//	row      a name, two spaces or more, and what is said of it, the para
//	         under it; a line hung under that text runs on with it
//	item     a line marked by a bullet, "- ", "* " or "+ ", or a number,
//	         "1. " or "1) ", as markdown has them, its own parts indented
//	         under it; a number is kept, the first of its runs, of kind
//	         mark, which a view draws where a bullet's dot would stand
//	step     an item with a box, "- [ ] ", tagged done when "- [x] "
//	code     the lines between two fences of ```, or of ~~~, as written:
//	         only a fence of its kind closes one
//	table    lines that start with |, as markdown has them, a line of
//	         dashes under the first, its head: its lines, of kind line,
//	         and theirs, its cells, of kind cell (table)
//
// Each part's text but a code's has its runs (runs): what is between
// backticks an address, of kind addr, and what is between pairs of stars
// stressed, of kind strong. A note that starts with a line of --- starts
// with front matter, as markdown's tools write it, to the next such line,
// its keys rows (matter).
//
// A line holds what is indented under it only when a part starts on it:
// a paragraph's later line runs on, and a blank line before an indented
// block parts the block from the line above it; either way the block is
// parts of its own, at that line's level, so a table under a paragraph is
// the paragraph's, not its last line's. An item holds its block across a
// blank line, as markdown's list does. The note's first part, when it is
// a paragraph or a line with lines under it, is its title, what is
// indented under it what is said of it. Tabs count to the next multiple
// of 8. Each part's id is id:n, n the line it starts on, so it is an
// address.
func Parts(r io.Reader, id string) ([]*Node, error) {
	var ls []line
	s := bufio.NewScanner(r)
	s.Buffer(nil, 1<<20)
	for n := 1; s.Scan(); n++ {
		ls = append(ls, lineOf(n, s.Text()))
	}
	front, ls := matter(ls, id)
	ps := append(front, read(ls, id)...)
	if len(ps) > 0 && (ps[0].Kind == "para" || ps[0].Kind == "section" &&
		!strings.HasPrefix(ps[0].Text, "#") && head(first(ls)) == 0) {
		ps[0].Kind = "title"
	}
	return ps, s.Err()
}

// line is a line of a note as Parts reads it: its number, from 1, the
// column its text starts at, and its text, "" when it is blank.
type line struct {
	n, in int
	text  string
}

// lineOf is a note's line n, its text as written, its tabs spaced out
// and its blanks at the right let go.
func lineOf(n int, text string) line {
	t := untab(strings.TrimRight(text, " \r"))
	body := strings.TrimLeft(t, " ")
	return line{n, len(t) - len(body), body}
}

// read is a note's lines as its parts, each paragraph's runs set (spans):
// a whole note's, or a Go doc comment's.
func read(ls []line, id string) []*Node {
	ps := parts(ls, id)
	spans(ps)
	return ps
}

// matter is a note's front matter, as markdown's tools write one, and the
// lines after it: between a first line of --- and the next, a row for each
// key: value, the key its name and the value what is said of it, a line
// indented under it more of the value. None, and the lines whole, unless
// the note starts so, each line between a key's or more of one.
func matter(ls []line, id string) ([]*Node, []line) {
	dashes := func(l line) bool { return l.text == "---" && l.in == 0 }
	if len(ls) == 0 || !dashes(ls[0]) {
		return nil, ls
	}
	end := slices.IndexFunc(ls[1:], dashes) + 1
	if end == 0 {
		return nil, ls
	}
	var rows []*Node
	for _, l := range ls[1:end] {
		key, value, ok := strings.Cut(l.text, ":")
		switch {
		case l.text == "":
		case l.in == 0 && ok:
			said := &Node{ID: At(id, l.n), Kind: "para",
				Text: strings.TrimSpace(value)}
			rows = append(rows, &Node{ID: said.ID, Kind: "row",
				Text: key, Kids: []*Node{said}})
		case l.in > 0 && len(rows) > 0:
			said := rows[len(rows)-1].Kids[0]
			said.Text = strings.TrimSpace(said.Text + " " + l.text)
		default:
			return nil, ls
		}
	}
	spans(rows)
	return rows, ls[end+1:]
}

// marked is what marks an item, its first match: a bullet as markdown has
// one, - * or +, or a number and a dot or a paren, its second, and one
// space, the item's text right after it; and a step, its third, a box
// between, [ ] or [x], and its spaces. A mark two spaces or more before
// its text is no mark but a row's name, as a key table's * is.
var marked = regexp.MustCompile(`^((?:[-*+]|([0-9]+[.)])) (\[[ x]\] +)?)[^ ]`)

// Cut parts a row's text at its first run of two spaces or more: its name
// before, and what is said of it after; said is "" when it is no row. Text
// and Parts both read a row so, and sys/picture a box.
func Cut(text string) (name, said string) {
	i := strings.Index(text, "  ")
	if i <= 0 {
		return "", ""
	}
	return text[:i], strings.TrimLeft(text[i:], " ")
}

// parts is a block of lines, all at one indent or past it, as its parts,
// each paragraph's text as written: its runs are set after (spans).
func parts(ls []line, id string) []*Node {
	var out []*Node
	gap := true  // a blank line before this one, or the block's start
	run := false // out ends with a paragraph, which a line can run on
	for i := 0; i < len(ls); {
		l := ls[i]
		if l.text == "" {
			gap, i = true, i+1
			continue
		}
		end := i + 1
		switch {
		case fence(l.text) != "":
			end = shut(ls, i)
			out = append(out, code(ls[i+1:end], l.in, At(id, l.n)))
			gap, run, i = false, false, end+1
			continue
		case tabled(ls[i:]):
			for end < len(ls) &&
				strings.HasPrefix(ls[end].text, "|") {
				end++
			}
			out = append(out, table(ls[i:end], id))
			gap, run, i = false, false, end
			continue
		case head(l.text) > 0: // to a head as high, past any code
			for end < len(ls) && !(ls[end].in <= l.in &&
				head(ls[end].text) > 0 &&
				head(ls[end].text) <= head(l.text)) {
				if fence(ls[end].text) != "" {
					end = shut(ls, end)
				}
				end++
			}
			end = min(end, len(ls))
			n := &Node{ID: At(id, l.n), Kind: "section",
				Text: strings.TrimLeft(l.text, "# "),
				Kids: parts(ls[i+1:end], id)}
			out = append(out, n)
			gap, run, i = true, false, end
			continue
		}
		for end < len(ls) &&
			(ls[end].text == "" || ls[end].in > l.in) {
			end++
		}
		under := ls[i+1 : end]
		for len(under) > 0 && under[len(under)-1].text == "" {
			under = under[:len(under)-1]
		}
		parted := i+1+len(under) < end // a blank line after the block
		apart := len(under) > 0 && under[0].text == "" &&
			!marked.MatchString(l.text) // an item holds its block
		plain := !marked.MatchString(l.text) && !isRow(l)
		if !gap && run && plain {
			out[len(out)-1].Text += " " + l.text
		} else {
			own := under
			if apart {
				own = nil
			} else {
				under = nil
			}
			n := part(l, own, id)
			out, run = append(out, n), n.Kind == "para"
		}
		// what is under the line, not its own, goes on at its level
		if len(under) > 0 {
			out = append(out, parts(under, id)...)
			parted, run = true, false
		}
		gap, i = parted, end
	}
	return out
}

// part is the part that starts on line l, the lines under it its own: an
// item or a step, a row, a section, or a paragraph's first line.
func part(l line, under []line, id string) *Node {
	at := At(id, l.n)
	if m := marked.FindStringSubmatch(l.text); m != nil {
		text, rest := hung(l.text[len(m[1]):], under, l.in+len(m[1]))
		n := &Node{ID: at, Kind: "item", Text: text,
			Kids: parts(rest, id)}
		if box := m[3]; box != "" {
			n.Kind = "step"
			if box[1] == 'x' {
				n.Tags = []string{"done"}
			}
		}
		if num := m[2]; num != "" {
			n.Text, n.Runs = numbered(num+" ", text)
		}
		return n
	}
	if name, said, col := row(l); said != "" {
		said, rest := hung(said, under, col)
		kids := append([]*Node{{ID: at, Kind: "para", Text: said}},
			parts(rest, id)...)
		return &Node{ID: at, Kind: "row", Text: name, Kids: kids}
	}
	if len(under) > 0 {
		return &Node{ID: at, Kind: "section", Text: l.text,
			Kids: parts(under, id)}
	}
	return &Node{ID: at, Kind: "para", Text: l.text}
}

// row is a line's name and what is said of it (Cut), and the column what
// is said starts at.
func row(l line) (name, said string, col int) {
	name, said = Cut(l.text)
	return name, said, l.in +
		utf8.RuneCountInString(l.text[:len(l.text)-len(said)])
}

// isRow is whether line l is a row, a name and what is said of it.
func isRow(l line) bool {
	_, said, _ := row(l)
	return said != ""
}

// hung is text run on with the lines hung under it, first in under, at
// column col and with no mark of their own, a bullet or a row's name
// (mark), as a wrapped item's are, and as Text hangs them; and the lines
// under it left.
func hung(text string, under []line, col int) (string, []line) {
	for len(under) > 0 && under[0].in == col && under[0].text != "" &&
		mark(under[0].text) == 0 {
		text += " " + under[0].text
		under = under[1:]
	}
	return text, under
}

// fence is the fence a line is, ``` or ~~~, which code stands between;
// "" for a line that is none.
func fence(text string) string {
	for _, f := range []string{"```", "~~~"} {
		if strings.HasPrefix(text, f) {
			return f
		}
	}
	return ""
}

// shut is the line that shuts the fence on line i, the first after it of
// its kind, or len(ls) for none.
func shut(ls []line, i int) int {
	f, j := fence(ls[i].text), i+1
	for j < len(ls) && !strings.HasPrefix(ls[j].text, f) {
		j++
	}
	return j
}

// first is the text of a note's first line that is not blank.
func first(ls []line) string {
	for _, l := range ls {
		if l.text != "" {
			return l.text
		}
	}
	return ""
}

// head is how high a line of markdown's #s heads what follows, from 1 for
// #, and 0 for a line that is none.
func head(text string) int {
	n := len(text) - len(strings.TrimLeft(text, "#"))
	if n == 0 || n > 6 || !strings.HasPrefix(text[n:], " ") {
		return 0
	}
	return n
}

// code is lines between fences as written, kind code, from the fence's
// column, a line of text each.
func code(ls []line, in int, at string) *Node {
	var out []string
	for _, l := range ls {
		pad := ""
		if l.text != "" {
			pad = strings.Repeat(" ", max(0, l.in-in))
		}
		out = append(out, pad+l.text)
	}
	return &Node{ID: at, Kind: "code", Text: strings.Join(out, "\n")}
}

// tabled is whether lines start with a table, as markdown has one: a line
// that starts with |, its head, and under it a line of dashes (dashed).
func tabled(ls []line) bool {
	return len(ls) > 1 && strings.HasPrefix(ls[0].text, "|") &&
		dashed(ls[1].text)
}

// dashed is whether a line is the line of dashes under a table's head: a
// run of dashes between |s for each column, a colon at either end of it
// or none, |---|:--:|, as markdown has it.
func dashed(text string) bool {
	return strings.HasPrefix(text, "|") && strings.Contains(text, "-") &&
		strings.Trim(text, "|-: ") == ""
}

// table is a table's lines, from its head's, as a part of kind table: its
// lines, of kind line, the head first. The line of dashes is let go, and
// with it markdown's alignment, its colons, for that is a look. A line
// holds its cells, of kind cell, each a text as written, its runs set
// after (spans); a line and its cells have the address of the line.
func table(ls []line, id string) *Node {
	t := &Node{ID: At(id, ls[0].n), Kind: "table"}
	for i, l := range ls {
		if i == 1 {
			continue
		}
		at := At(id, l.n)
		n := &Node{ID: at, Kind: "line"}
		for _, c := range cells(l.text) {
			cell := &Node{ID: at, Kind: "cell", Text: c}
			n.Kids = append(n.Kids, cell)
		}
		t.Kids = append(t.Kids, n)
	}
	return t
}

// cells is a table's line cut at each | into its cells, the spaces that
// pad each trimmed: none before its first |, nor after its last when
// nothing follows it, and a | after a backslash, \|, a letter of its cell.
func cells(text string) []string {
	var out []string
	var c strings.Builder
	for i := 0; i < len(text); i++ {
		switch {
		case strings.HasPrefix(text[i:], `\|`):
			c.WriteByte('|')
			i++
		case text[i] == '|':
			out = append(out, strings.TrimSpace(c.String()))
			c.Reset()
		default:
			c.WriteByte(text[i])
		}
	}
	if last := strings.TrimSpace(c.String()); last != "" {
		out = append(out, last)
	}
	return out[1:] // the line starts with |: nothing before it
}

// spans gives each part but a code its runs (runs), unless it has them, as
// a numbered item does (numbered).
func spans(ns []*Node) {
	for _, n := range ns {
		if n.Kind != "code" && n.Runs == nil {
			n.Text, n.Runs = runs(n.Text)
		}
		spans(n.Kids)
	}
}

// numbered is an item's text and runs when its writer numbered it: the
// number kept, its first run, of kind mark, then its text's (runs).
func numbered(mark, text string) (string, []*Node) {
	text, rs := runs(text)
	if rs == nil {
		rs = []*Node{{Text: text}}
	}
	return mark + text, append([]*Node{{Kind: "mark", Text: mark}}, rs...)
}

// runs is a part's text as written, its marks dropped, and its runs, the
// pieces of it that say more than the rest: what is between a pair of
// backticks an address, of kind addr; what is between a pair of ** in the
// rest stressed (stressed); a link in the rest an address too (linked);
// and the text around them runs of no kind. None when no piece
// says more.
func runs(text string) (string, []*Node) {
	cut := strings.Split(text, "`")
	if len(cut) < 3 { // no pair: a backtick is a letter
		cut = []string{text}
	}
	var out []*Node
	for i, c := range cut {
		switch {
		case i%2 == 0 || i == len(cut)-1:
			out = append(out, linked(stressed(c))...)
		case c != "":
			out = append(out, &Node{Kind: "addr", Text: c})
		}
	}
	says := func(r *Node) bool { return r.Kind != "" }
	if !slices.ContainsFunc(out, says) {
		return text, nil
	}
	var b strings.Builder
	for _, r := range out {
		b.WriteString(r.Text)
	}
	return b.String(), out
}

// stressed is text with no address in it as its runs: what is between a
// pair of ** of kind strong, the stars dropped, the rest of no kind, and a
// ** with no pair kept, as a letter. A pair holds its words tight, no space
// just inside its stars and no letter just after; when one does not, as
// code's ** does in f(**a), g(**b), the text stresses nothing.
func stressed(text string) []*Node {
	cut := strings.Split(text, "**")
	var out []*Node
	for i, c := range cut {
		kind := ""
		switch {
		case i%2 == 0:
		case i == len(cut)-1: // after a ** with no pair
			c = "**" + c
		case c == "" || c != strings.TrimSpace(c) || wordy(cut[i+1]):
			return []*Node{{Text: text}}
		default:
			kind = "strong"
		}
		if c != "" {
			out = append(out, &Node{Kind: kind, Text: c})
		}
	}
	return out
}

// link is a link as prose holds one: markdown's [text](to), or a web
// address, the punctuation that ends a sentence or a clause after it the
// sentence's, not the address's.
var link = regexp.MustCompile(`\[([^\]]+)\]\(([^\s()]+)\)|` +
	`https?://[^\s<>()\x60]*[^\s<>()\x60.,;:!?'"]`)

// linked is rs with each link in a run of no kind an address, of kind
// addr, To where it points, for a view to open as p opens one
// (`sh/p:/https/`): markdown's shows its text, a web address itself.
func linked(rs []*Node) []*Node {
	var out []*Node
	for _, r := range rs {
		if r.Kind != "" {
			out = append(out, r)
			continue
		}
		at := 0
		for _, m := range link.FindAllStringSubmatchIndex(r.Text, -1) {
			if m[0] > at {
				out = append(out, &Node{Text: r.Text[at:m[0]]})
			}
			a := r.Text[m[0]:m[1]]
			n := &Node{Kind: "addr", Text: a, To: a}
			if m[2] >= 0 {
				n.Text = r.Text[m[2]:m[3]]
				n.To = r.Text[m[4]:m[5]]
			}
			out = append(out, n)
			at = m[1]
		}
		if at < len(r.Text) {
			out = append(out, &Node{Text: r.Text[at:]})
		}
	}
	return out
}

// wordy is whether text starts with a letter or a digit, as a word does.
func wordy(text string) bool {
	r, _ := utf8.DecodeRuneInString(text)
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
