// tab goes to the place pinned with ', or, when fm is on it or none is
// pinned, to where fm was before it last moved, so that Tab again comes
// back. The pin stays put, however a click or a pick has moved fm since.
func (m *fm) tab() {
	to := m.alt
	if to == "" || same(to, m.place()) {
		to = m.last
	}
	if to != "" {
		m.seek(to)
	}
}
