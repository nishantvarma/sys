// launch is !: the row runs, where it is a program, as c has it
// (`sh/c:/their verbs/`), in a terminal that holds its output till Return.
// No click comes here, for a slip must run nothing.
func (m *fm) launch() {
	fi, err := os.Stat(m.cur()) // through a link
	if err != nil || fi.IsDir() || fi.Mode()&0o111 == 0 {
		m.flash("no program: " + m.curName())
		return
	}
	m.spawn(false, "c", "-x", m.cur(), "!")
}
