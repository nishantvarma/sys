// in is right: into a folder, as enter goes, but a file is read, in the
// outline, at a content hit's line. Enter opens it, which unpacks an archive,
// and a look does not. It never goes out, though ../ is all that an empty
// folder has.
func (m *fm) in() {
	if m.curName() == ".." {
		m.flash("that is the way out: left")
		return
	}
	if c := m.cur(); isDir(c) {
		m.cd(c)
		return
	}
	look("read", "r")(m)
}
