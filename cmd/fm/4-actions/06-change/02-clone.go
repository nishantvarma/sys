// clone mirrors the row under the cursor in ~/Unsynced, at its path from
// the nearest of ~/Data, ~ and /, then goes there. With dirs a folder
// comes with what it holds, else empty.
func (m *fm) clone(dirs bool) {
	src := m.cur()
	if isSymlink(src) {
		m.flash("no clone of a link: " + filepath.Base(src))
		return
	}
	if r, err := filepath.EvalSymlinks(src); err == nil {
		src = r
	}
	root := "/"
	for _, r := range []string{userHome, filepath.Join(userHome, "Data")} {
		if under(src, r) {
			root = r
		}
	}
	rel, _ := filepath.Rel(root, src)
	dst := filepath.Join(userHome, "Unsynced", rel)
	if !there(dst) {
		os.MkdirAll(filepath.Dir(dst), 0o755)
		if isFile(src) || dirs {
			m.ran("cp", "-aT", src, dst)
		} else {
			os.Mkdir(dst, 0o755)
		}
	}
	if isDir(dst) {
		m.cd(dst)
	} else {
		m.cd(filepath.Dir(dst))
	}
}
