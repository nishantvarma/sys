// mark keeps the row with m (`sh/m`), for marks to offer.
func (m *fm) mark() {
	at := m.here()
	c := exec.Command("m", at)
	c.Dir = m.cwd
	if outline.Start(c) == nil {
		m.flash("marked " + filepath.Base(at))
	}
}
