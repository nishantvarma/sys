// pin keeps the row for Tab (back), or lets go of the one kept.
func (m *fm) pin() {
	if m.alt != "" {
		m.alt = ""
		return
	}
	m.alt = m.cur()
}
