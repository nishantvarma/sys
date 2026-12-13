// wipe runs w, which deletes what use leaves behind (`sh/w`), once y says so.
func (m *fm) wipe() {
	if outline.Sure(m.ui, "wipe") {
		m.spawn(false, false, "w")
	}
}
