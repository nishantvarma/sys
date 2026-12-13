func curLine(n *outline.Node) int {
	for i, ln := range n.Kids {
		for _, r := range ln.Runs {
			if r.Cur {
				return i
			}
		}
	}
	return 0
}
