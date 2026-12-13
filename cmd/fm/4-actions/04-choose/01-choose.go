// choose adds the row to these, or takes it out, and goes on to the next.
func (m *fm) choose() {
	if c := m.cur(); m.sel[c] {
		delete(m.sel, c)
	} else {
		m.sel[c] = true
	}
	m.idx = min(m.idx+1, len(m.files)-1)
}
