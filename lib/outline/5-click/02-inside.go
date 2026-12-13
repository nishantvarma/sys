// Inside is whether rune at, counted from 1, of line i of a text is selected.
// A click there is of the selection, and any other is of its line.
func Inside(text *Node, i, at int) bool {
	for _, run := range text.Kids[i].Runs {
		if at -= len([]rune(run.Text)); at <= 0 {
			return run.Sel
		}
	}
	return false
}
