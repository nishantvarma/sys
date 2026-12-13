// cursor is the line the cursor is on, and its rune column there: the runes
// before the run that holds it.
func cursor(n *outline.Node) (line, col int) {
	for i, ln := range n.Kids {
		col := 0
		for _, r := range ln.Runs {
			if r.Cur {
				return i, col
			}
			col += utf8.RuneCountInString(r.Text)
		}
	}
	return 0, 0
}
