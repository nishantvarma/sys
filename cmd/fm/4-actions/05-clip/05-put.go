// put has src here by command do, which where it goes ends, the cursor on it
// then, and is whether it went. It writes over nothing (free).
func (m *fm) put(src string, do ...string) bool {
	dst := m.free(src)
	if dst == "" || !m.ran(do[0], append(do[1:], dst)...) {
		return false
	}
	m.ls()
	m.land(filepath.Base(dst))
	return true
}
