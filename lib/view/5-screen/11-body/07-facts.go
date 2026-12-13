// facts is what the view says of a row at its right, faint: a list row's tags,
// or an outline part's tally while it hides what it holds: folded, or a code
// or a table not set whole.
func (v *Term) facts(n *outline.Node) string {
	if v.isOutline() {
		set := n.Kind == "code" || n.Kind == "table"
		if v.isFolded(n) || set && !v.inWhole(n) {
			return tally(n)
		}
		return ""
	}
	return printable(strings.Join(n.Tags, " "))
}
