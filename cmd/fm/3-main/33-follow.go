// follow goes where cur is said, with -f, as ed -f does in a frame's slot.
// cur is a row, so fm lands on it, standing in the folder that holds it,
// and a file's line rides along for e. cur that already names the row, or
// names nothing that exists, moves nothing. fm's own word is heard as it
// says it (say), for it comes back as cur when the cursor may have moved
// on, and would pull the cursor back.
func (m *fm) follow() {
	at := state.Read(m.this)
	if !m.follows || at == "" || at == m.heard {
		return
	}
	m.heard = at
	p, line := outline.Address(at)
	if same(p, m.cur()) || !exists(p) {
		return
	}
	if m.seek(p); m.cur() == p {
		m.hit, m.line = p, line
	}
}
