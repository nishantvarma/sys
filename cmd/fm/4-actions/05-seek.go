// seek puts the cursor on p's row, fm standing in p's folder. The place it
// leaves is kept for Tab.
func (m *fm) seek(p string) {
	m.last = m.place()
	d := filepath.Dir(p)
	if m.cd(d); m.cwd == d {
		m.land(filepath.Base(p))
	}
}
