func (m *fm) fzsearch() {
	if pat := m.ask("rg: ", ""); pat != "" {
		m.revealAddr(m.pick("s", pat))
	}
}
