// Parts reads a note as its writer marks it, a part each, of a kind a view
// draws it by (`doc/design/view.md:/Kinds, never looks/`):
//
//	title    the note's first paragraph, its head
//	section  a line with lines indented under it, which are its parts; in
//	         markdown, a line of #s, whose parts are what follows it, up
//	         to the next line of as many #s or fewer
//	para     lines that run on, up to a blank line
//	row      a name, two spaces or more, and what is said of it, the para
//	         under it; a line hung under that text runs on with it
//	item     a line marked by a bullet, "- ", "* " or "+ ", or a number,
//	         "1. " or "1) ", as markdown has them, with its own parts
//	         indented under it; a number is kept as its first run, of
//	         kind mark, which a view draws where a bullet's dot would stand
//	step     an item with a box, "- [ ] ", tagged done when "- [x] "
//	code     the lines between two fences of ```, or of ~~~, as written:
//	         only a fence of its kind closes one; a flowchart is drawn
//	table    lines that start with |, as markdown has them, with a line of
//	         dashes under the first, its head; its lines are of kind line,
//	         and their cells of kind cell (table)
//
// Each part's text but a code's has its runs (runs): what is between
// backticks is an address, of kind addr, and what is between pairs of
// stars is stressed, of kind strong. A note whose first line is --- starts
// with front matter, up to the next such line, and its keys are rows
// (matter).
//
// A line holds what is indented under it only when a part starts on it. A
// paragraph's later line runs on, and a blank line before an indented
// block parts the block from the line above it; either way the block is
// parts of its own at that line's level, so a table under a paragraph is
// the paragraph's sibling, not its last line's child. An item holds its
// block across a blank line, as markdown's list does. The note's first
// part, when it is a paragraph or a line with lines under it, is its
// title. Tabs count to the next multiple of 8. Each part's id is id:n,
// where n is the line it starts on, so the id is an address.
func Parts(r io.Reader, id string) ([]*outline.Node, error) {
	var ls []line
	s := bufio.NewScanner(r)
	s.Buffer(nil, outline.Big+1)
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
