// swap renames a to toA and b to toB, through a third name, for each may take
// the other's very name, and is whether it did. A rename that fails puts back
// what moved, and says where a file stays when that fails too.
func (m *fm) swap(a, toA, b, toB string) bool {
	tmp := filepath.Join(m.cwd, ".reorder."+strconv.Itoa(os.Getpid()))
	back := func(from, to string) {
		if os.Rename(from, to) != nil {
			m.flash("reorder failed: " + filepath.Base(to) +
				" is kept as " + filepath.Base(from))
		}
	}
	switch {
	case !m.catch(os.Rename(a, tmp)):
		return false
	case !m.catch(os.Rename(b, toB)):
		back(tmp, a)
		return false
	case !m.catch(os.Rename(tmp, toA)):
		back(toB, b)
		back(tmp, a)
		return false
	}
	return true
}
