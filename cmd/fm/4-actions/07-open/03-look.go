// look runs word, r, d, h or i, on the row, at a content hit's line (show).
func look(way, word string) func(*fm) {
	return func(m *fm) { m.show(way, word, m.here()) }
}
