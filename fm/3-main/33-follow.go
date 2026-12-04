// follow goes where cur is said, with -f, as ed -f does in a frame's slot:
// cur is a row, so fm lands on it, a folder too, standing in the folder
// that holds it (seek), as fm with no argument opens on cur (here), and
// a file's line rides along for e (hitLine). cur naming the row already,
// by any path, moves nothing, and neither does cur that names nothing
// there is.
// fm's own word is heard as it says it (say): it comes back as cur when
// the cursor may have gone on, and would take it back.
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
