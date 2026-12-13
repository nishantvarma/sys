// look runs word, r, d, h or i, on the row, at a content hit's line, and in a
// frame takes the eye to its lens, way: the word alone leaves the eye where it
// was typed (`sh/lens:/the eye/`), and a key goes where it leads.
func (m *fm) look(way, word string) {
	at := m.here()
	if at != "" && m.spawn(false, false, word, at) && m.unsaved != "" {
		start(exec.Command("fr", "tab", way))
	}
}
