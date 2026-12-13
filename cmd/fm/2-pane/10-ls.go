// ls reads the folder again, the cursor staying on its row, or, once that is
// gone, where it was.
func (m *fm) ls() {
	m.stale.Store(false)
	if m.watcher != nil {
		m.watcher.Follow(m.cwd)
	}
	name := m.curName()
	m.files = entries(m.cwd, m.hidden)
	maps.DeleteFunc(m.sel, func(p string, _ bool) bool {
		return !there(p) // gone since
	})
	if i := m.at(name); i >= 0 {
		m.idx = i
	} else {
		m.idx = min(m.idx, len(m.files)-1)
	}
}
