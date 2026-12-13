// told is a part's text as its runs, but its mark, which sign shows.
func told(n *outline.Node) []*outline.Node {
	switch {
	case len(n.Runs) == 0:
		return []*outline.Node{{Text: n.Text}}
	case n.Runs[0].Kind == "mark":
		return n.Runs[1:]
	}
	return n.Runs
}
