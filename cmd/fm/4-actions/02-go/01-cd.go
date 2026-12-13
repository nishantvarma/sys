func (m *fm) cd(p string) {
	p, _ = filepath.Abs(p)
	if p == m.cwd { // enter on . stays put, selection intact
		return
	}
	if err := os.Chdir(p); err != nil {
		m.flash(err.Error())
		return
	}
	m.pos[m.cwd] = m.curName()
	if _, seen := m.pos[p]; !seen && under(m.cwd, p) {
		// up to a folder not seen yet: land on the way back down
		down, _ := filepath.Rel(p, m.cwd)
		m.pos[p], _, _ = strings.Cut(down, "/")
	}
	m.last, m.cwd = m.cur(), p
	m.ls()
	m.land(m.pos[m.cwd])
	m.title()
	m.sel = map[string]bool{}
	outline.Start(exec.Command("zoxide", "add", m.cwd))
}
