// file is whether the cursor's row is a file, and says so where it is not.
func (m *fm) file() bool {
	ok := isFile(m.cur())
	if !ok {
		m.flash("no file: " + m.curName())
	}
	return ok
}
