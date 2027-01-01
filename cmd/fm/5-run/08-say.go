// say writes the row to cur, but only while this pane has the eye: a
// background fm, scrolled or woken by a resize, must not take the shell's cur.
// An fm given its folder says nothing, as ed and ol given a thing: it is a
// list of its own, and what follows cur stays where it is. state.Write
// replaces it whole, so a reader never sees an empty one. What cur was is for
// c alone to keep: a row per j would leave - useless. A cur that already names
// the row, by any path, is left as it is, for it may carry a line.
func (m *fm) say() {
	c, cur := m.cur(), m.path("cur")
	if !m.on || !m.follows || c == m.said {
		return
	}
	if p, _ := tree.Address(state.Read(cur)); state.Same(p, c) {
		m.said = c
		return
	}
	if state.Write(cur, c) == nil {
		m.said, m.heard = c, c // its own word, no news to follow
	}
}
