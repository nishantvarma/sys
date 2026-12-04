// seek puts the cursor on the row of path p, fm standing in p's folder.
// The place it leaves is kept for Tab (tab).
func (m *fm) seek(p string) {
	m.last = m.place()
	d := filepath.Dir(p)
	if m.cd(d); m.cwd == d {
		m.land(filepath.Base(p))
	}
}
