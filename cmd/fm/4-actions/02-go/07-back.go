// back is Tab: it goes to the place pinned with ' (pin), or, when fm is on it
// or none is pinned, to where fm was before it last moved, so that Tab again
// comes back. The pin stays put, however a click or a pick has moved fm since.
func (m *fm) back() {
	to := m.alt
	if to == "" || state.Same(to, m.cur()) {
		to = m.last
	}
	if to != "" {
		m.seek(to)
	}
}
