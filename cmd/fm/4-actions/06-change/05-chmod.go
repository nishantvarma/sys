// chmod makes the row a program, or, where it is one, no program.
func (m *fm) chmod() {
	if !m.file() {
		return
	}
	fi, err := os.Stat(m.cur())
	if !m.catch(err) {
		return
	}
	mode := fi.Mode().Perm()
	if mode&0o111 == 0 {
		mode |= 0o111
	} else {
		mode &^= 0o111
	}
	m.catch(os.Chmod(m.cur(), mode))
}
