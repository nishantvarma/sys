func (m *fm) edit() {
	if m.file() {
		m.spawn(false, "e", m.here())
	}
}
