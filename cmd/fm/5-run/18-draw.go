// draw sends the view the folder and the status unless they are what it
// sent last. A key is news; a wake is news only when it moved the cursor,
// read the folder again, changed a list or where you were, or resized the
// view, and fm's own word to cur, coming back, does none of those.
func (m *fm) draw() {
	w, h := m.ui.Size()
	d := fmt.Sprint(m.keyed, m.reads, m.cwd, m.idx, m.msg, m.state(),
		m.was(), m.kept, w, h)
	if d == m.drew {
		return
	}
	m.drew = d
	m.ui.Draw(m.folder(), m.msg, m.state())
}
