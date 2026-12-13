// heed takes up what another program chose. An address that is no file's, a
// line that a search found, is no row to show, and stays in the file (keep).
func (m *fm) heed() {
	now, _ := os.ReadFile(m.path("these"))
	if string(now) == m.kept {
		return
	}
	m.kept = string(now)
	m.sel = map[string]bool{}
	for _, p := range addresses(m.kept) {
		m.sel[p] = true
	}
	m.chose = text(m.chosen())
}
