// targets are what a verb acts on: the rows chosen, else the cursor's.
func (m *fm) targets() []string {
	if len(m.sel) > 0 {
		return m.chosen()
	}
	if c := m.cur(); c != "" {
		return []string{c}
	}
	return nil
}
