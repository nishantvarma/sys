func (m *fm) rm() {
	// . and .., as rm(1) refuses them
	paths := slices.DeleteFunc(m.targets(), func(p string) bool {
		return p == m.cwd || p == filepath.Dir(m.cwd)
	})
	if len(paths) == 0 {
		return
	}
	var names []string // each from here, for a row may be under a folder
	for _, p := range paths {
		name, _ := filepath.Rel(m.cwd, p)
		names = append(names, name)
	}
	// the question is the status, and the next key its answer
	m.msg = "rm " + strings.Join(names, " ") + "? "
	m.draw()
	m.msg = ""
	if k, ok := m.ui.Key(); !ok || k.Name != "y" {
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
