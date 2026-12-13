// passes is whether l and m turn in one row, and over one column.
func (l *link) passes(m *link) bool {
	a, b := l.ends()
	c, d := m.ends()
	return l.turn == m.turn && min(a, b) <= max(c, d) &&
		min(c, d) <= max(a, b)
}
