// Selected is the text under the selection in the lines text holds: the
// selected runs, with a selected line break as a newline.
func Selected(text *Node) string {
	var b []rune
	for _, ln := range text.Kids {
		for _, r := range ln.Runs {
			if r.Sel {
				b = append(b, []rune(r.Text)...)
			}
		}
	}
	return string(b)
}
