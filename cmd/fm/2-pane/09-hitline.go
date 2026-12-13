func (m *fm) hitLine(p string) int {
	if m.hit == p {
		return m.line
	}
	return 0
}
