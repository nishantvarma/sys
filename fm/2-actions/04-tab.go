// tab goes to the place pinned (') and, on it or with none pinned, to the
// place fm was before it last went somewhere (seek, cd), so that Tab
// again comes back. The pin stays where it was put: a note to launch
// from is one Tab away, wherever a click or a pick took fm since.
func (m *fm) tab() {
	to := m.alt
	if to == "" || same(to, m.place()) {
		to = m.last
	}
	if to != "" {
		m.seek(to)
	}
}
