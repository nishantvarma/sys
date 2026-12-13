// mark keeps the row with m (`sh/m`), for marks to offer.
func (m *fm) mark() {
	at := m.here()
	if at == "" {
		return
	}
	cmd := exec.Command("m", at)
	cmd.Dir = m.cwd
	if start(cmd) == nil {
		m.flash("marked " + filepath.Base(at))
	}
}
