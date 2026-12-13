// copy is y: the rows go in the clip, for p to put, and their addresses on the
// clipboard.
func (m *fm) copy() {
	m.clip, m.cutting, m.sel = m.targets(), false, map[string]bool{}
	if len(m.clip) > 0 {
		m.catch(m.ui.Copy(strings.Join(m.clip, "\n")))
	}
}
