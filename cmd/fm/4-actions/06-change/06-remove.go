// remove takes the rows chosen, or the cursor's, into gone, as X does
// (`sh/take`), and the foot names what went. It asks first, for a key is
// easily hit, and what gone held before is lost.
func (m *fm) remove() {
	// leave out . and .., as rm(1) refuses them
	paths := slices.DeleteFunc(m.targets(), func(p string) bool {
		return p == m.cwd || p == filepath.Dir(m.cwd)
	})
	if len(paths) == 0 || m.held(paths...) {
		return
	}
	var names []string // from here, for a row may be under a folder
	for _, p := range paths {
		name, _ := filepath.Rel(m.cwd, p)
		names = append(names, name)
	}
	if !outline.Sure(m.ui, "remove "+strings.Join(names, " ")) {
		return
	}
	if m.take(paths...) {
		m.flash("gone: " + strings.Join(names, " "))
	}
	m.sel = map[string]bool{}
}
