// reorder swaps numbers between the row under the cursor and the row d
// places away, -1 up and 1 down, and the cursor goes with its row. It
// stops if either is unnumbered or either new name is taken by another
// entry, even a broken link.
func (m *fm) reorder(d int) {
	j := m.idx + d
	if j < 0 || j >= len(m.files) {
		return
	}
	a, b := m.files[m.idx], m.files[j]
	na, nb := number(a.name), number(b.name)
	switch {
	case na == "":
		m.flash("not numbered: " + a.name)
		return
	case nb == "":
		m.flash("not numbered: " + b.name)
		return
	case na == nb:
		m.flash("the same number: " + a.name + " " + b.name)
		return
	}
	toA := filepath.Join(m.cwd, nb+a.name[len(na):])
	toB := filepath.Join(m.cwd, na+b.name[len(nb):])
	for _, p := range []string{toA, toB} {
		if there(p) && p != a.path && p != b.path {
			m.flash("taken: " + filepath.Base(p))
			return
		}
	}
	if !m.swap(a.path, toA, b.path, toB) {
		return
	}
	delete(m.sel, a.path)
	delete(m.sel, b.path)
	m.ls()
	m.land(filepath.Base(toA))
}
