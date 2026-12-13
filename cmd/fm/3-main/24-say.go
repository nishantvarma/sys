// say writes the row to cur, but only while this pane has the eye: a
// background fm, scrolled or woken by a resize, must not take the shell's
// cur. state.Write replaces it whole, so a reader never sees an empty one.
// The log is c's alone: a line per j would leave m useless for going back.
// A cur that already names the row, by any path, is left as it is, for it
// may carry a line.
func (m *fm) say() {
	c := m.cur()
	if !m.on || c == "" || c == m.said {
		return
	}
	if p, _ := outline.Address(state.Read(m.this)); same(p, c) {
		m.said = c
		return
	}
	if state.Write(m.this, c) == nil {
		m.said, m.heard = c, c // its own word, no news to follow
	}
}
