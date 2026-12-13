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
		if _, err := os.Lstat(p); err == nil && p != a.path &&
			p != b.path {
			m.flash("taken: " + filepath.Base(p))
			return
		}
	}
	// rename through a third name, for each takes the other's very name;
	// a rename that fails puts back what moved, and says where a file
	// stays when that fails too
	tmp := filepath.Join(m.cwd, ".reorder."+strconv.Itoa(os.Getpid()))
	back := func(from, to string) {
		if os.Rename(from, to) != nil {
			m.flash("reorder failed: " + filepath.Base(to) +
				" is kept as " + filepath.Base(from))
		}
	}
	switch {
	case !m.catch(os.Rename(a.path, tmp)):
		return
	case !m.catch(os.Rename(b.path, toB)):
		back(tmp, a.path)
		return
	case !m.catch(os.Rename(tmp, toA)):
		back(toB, b.path)
		back(tmp, a.path)
		return
	}
	delete(m.sel, a.path)
	delete(m.sel, b.path)
	m.ls()
	m.land(filepath.Base(toA))
}
