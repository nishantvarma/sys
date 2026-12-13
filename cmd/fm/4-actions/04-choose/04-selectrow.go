// selectRow is c: the row is this, though this named it already, by a line of
// it, or fm has not said it.
func (m *fm) selectRow() {
	at := m.here()
	if !m.catch(state.Write(m.path("cur"), at)) {
		return
	}
	m.said, m.heard = m.cur(), at
	m.flash("this: " + filepath.Base(at))
}
