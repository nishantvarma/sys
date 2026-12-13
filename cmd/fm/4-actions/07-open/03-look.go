// look runs word, r, d, h or i, on the row, at a content hit's line, and in a
// frame takes the eye to its lens, way: the word alone leaves the eye where it
// was typed (`sh/lens:/the eye/`), and a key goes where it leads.
func look(way, word string) func(*fm) {
	return func(m *fm) {
		if m.spawn(false, word, m.here()) && m.unsaved != "" {
			outline.Start(exec.Command("fr", "tab", way))
		}
	}
}
