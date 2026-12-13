// reach puts the cursor on the row a view's move or click names by id. A
// folder above, named by a part of the head's path, takes fm up there. It
// is false when no row shown has the id.
func (m *fm) reach(node string) bool {
	if node == m.cwd {
		return true
	}
	if node == "/" || strings.HasPrefix(m.cwd, node+"/") {
		m.cd(node)
		return true
	}
	for i, f := range m.files {
		if id(m.cwd, f.name) == node {
			m.idx = i
			return true
		}
	}
	return false
}
