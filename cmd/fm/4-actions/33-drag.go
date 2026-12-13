// drag chooses the rows from the one pressed to the pointer's, and lets go of
// any other, as a drag in ed selects. The first two, . and .., are none of the
// folder's.
func (m *fm) drag() {
	a, z := m.at(m.from), m.idx
	if a < 0 { // gone since
		a = z
	}
	m.sel = map[string]bool{}
	for i := max(2, min(a, z)); i <= max(a, z); i++ {
		m.sel[m.files[i].path] = true
	}
}
