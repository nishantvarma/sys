// fzmemory opens a line of the log: a place, by its kind, as p does, so
// a file that runs is edited and not run, and fm stays where it is, for
// the address carries its own place.
func (m *fm) fzmemory() {
	if addr := m.pick("m"); addr != "" {
		m.spawn(false, false, "p", addr)
	}
}
