// seek puts the cursor on p's row, fm standing in p's folder. A folder that
// has no row there, as / or one whose dot hides it, has its own . row, and fm
// stands in it. The place it leaves is kept for Tab.
func (m *fm) seek(p string) {
	last, d := m.cur(), filepath.Dir(p)
	if m.cd(d); m.cwd == d {
		m.land(filepath.Base(p))
	}
	if m.cur() != p && isDir(p) {
		m.cd(p)
		m.land(".")
	}
	m.last = last
}
