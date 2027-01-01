// told is a part's text as its runs, but its mark, which sign shows.
func told(n *tree.Node) []*tree.Node {
	switch {
	case len(n.Runs) == 0:
		return []*tree.Node{{Text: n.Text}}
	case n.Runs[0].Kind == "mark":
		return n.Runs[1:]
	}
	return n.Runs
}
