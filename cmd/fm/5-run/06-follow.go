// follow goes where cur is said, as ed does, where fm was given no path. cur
// is a row, so fm lands on it, standing in the folder that holds it, and a
// file's line rides along for e. cur that already names the row, or names
// nothing that exists, moves nothing, and nor does a list of sys's own,
// marks or these, which are no rows to stand on. What is chosen stays, for
// these may be what is walked (walk), and only a cd of fm's own drops it.
// fm's own word is heard as it says it (say), for it comes back as cur when
// the cursor may have moved on, and would pull the cursor back.
func (m *fm) follow() {
	at := state.Read(m.path("cur"))
	if !m.follows || at == "" || at == m.heard {
		return
	}
	m.heard = at
	p, line := outline.Address(at)
	if state.Same(p, m.cur()) || !exists(p) ||
		under(p, state.Path("", "")) {
		return
	}
	sel := m.sel
	if m.seek(p); m.cur() == p {
		m.hit, m.line = p, line
	}
	m.sel = sel
}
