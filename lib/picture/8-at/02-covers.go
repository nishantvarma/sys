func (m *arrow) covers(x, y int) bool {
	x0, n := m.span()
	return n > 0 && y == int(m.said[1]) && x >= x0 && x < x0+n
}
