// put puts src here by command do, the cursor on it then, and is whether it
// went. It writes over nothing (free).
func (m *fm) put(src, do, how string) bool {
	dst := m.free(src)
	if dst == "" || !m.ran(do, how, src, dst) {
		return false
	}
	m.ls()
	m.land(filepath.Base(dst))
	return true
}
