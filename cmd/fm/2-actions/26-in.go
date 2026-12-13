// in is right: into a folder, as enter goes, but a file is read, in the
// outline, at a content hit's line. Enter opens it, which runs a script and
// unpacks an archive, and a look does neither.
func (m *fm) in() {
	c := m.cur()
	switch n := m.hitLine(c); {
	case c == "" || isDir(c):
		m.enter()
	case n > 0:
		m.spawn(false, false, cmdRead, outline.At(c, n))
	default:
		m.spawn(true, false, cmdRead)
	}
}
