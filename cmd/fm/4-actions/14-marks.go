// marks opens one of the marks (`sh/m`): a place, by its kind, as a click
// does, so a file that runs is edited and not run, and fm stays where it is,
// for the address carries its own place.
func (m *fm) marks() {
	if addr := m.pick("r", "marks"); addr != "" {
		m.spawn(false, false, "click", addr)
	}
}
