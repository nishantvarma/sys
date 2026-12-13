// in is right: into a folder, as enter goes, but a file is read, in the
// outline, at a content hit's line. Enter opens it, which runs a script and
// unpacks an archive, and a look does neither.
func (m *fm) in() {
	if c := m.cur(); c == "" || isDir(c) {
		m.enter()
		return
	}
	m.look("render", "r")
}
