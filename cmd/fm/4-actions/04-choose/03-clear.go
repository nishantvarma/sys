// clear empties these, what a search put there too, and touches no file.
func (m *fm) clear() {
	m.sel = map[string]bool{}
	if m.catch(state.Put(m.path("these"), nil)) {
		m.kept, m.chose = "", ""
	}
}
