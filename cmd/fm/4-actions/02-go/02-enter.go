func (m *fm) enter() {
	if c := m.cur(); isDir(c) {
		m.cd(c)
		return
	}
	m.open()
}
