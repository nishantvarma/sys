func (m *fm) find() {
	if p := m.pick("f"); p != "" {
		m.reveal(p, 0)
	}
}
