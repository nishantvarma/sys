func (m *fm) rm() {
	// leave out . and .., as rm(1) refuses them
	paths := slices.DeleteFunc(m.targets(), func(p string) bool {
		return p == m.cwd || p == filepath.Dir(m.cwd)
	})
	if len(paths) == 0 {
		return
	}
	var names []string // from here, for a row may be under a folder
	for _, p := range paths {
		name, _ := filepath.Rel(m.cwd, p)
		names = append(names, name)
	}
	if !m.sure(strings.Join(names, " ") + " — d again to delete") {
		return
	}
	var failed []string
	for i, p := range paths {
		rm := os.Remove
		if isRealDir(p) {
			rm = os.RemoveAll
		}
		if rm(p) != nil {
			failed = append(failed, names[i])
		}
	}
	if len(failed) > 0 {
		m.flash("rm failed: " + strings.Join(failed, " "))
	}
	m.sel = map[string]bool{}
}
