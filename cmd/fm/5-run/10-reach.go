// reach puts the cursor on the row a view's move or click names by id, or on
// that of a folder above, which a part of the head's path names (seek). It is
// false when no row shown has the id, as for one gone since it was drawn: what
// was meant for that row is not done to the cursor's.
func (m *fm) reach(node string) bool {
	if under(m.cwd, node) && isDir(node) {
		m.seek(node)
		return true
	}
	at := slices.IndexFunc(m.files, func(f entry) bool {
		return id(m.cwd, f.name) == node
	})
	if at >= 0 {
		m.idx = at
	}
	return at >= 0
}
