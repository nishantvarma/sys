func (m *fm) paste() {
	var failed, kept []string
	made := ""
	for _, src := range m.clip {
		dst := filepath.Join(m.cwd, filepath.Base(src))
		if exists(dst) {
			// a clash asks for a name with none offered, for a
			// default would destroy: the taken name typed again
			// writes over it, and nothing typed leaves src in the
			// clip
			name, ok := m.prompt(filepath.Base(src)+
				" is taken, name: ", "")
			if !ok || name == "" {
				kept = append(kept, src)
				continue
			}
			dst = filepath.Join(m.cwd, name)
		}
		var err error
		switch {
		case m.cutting:
			err = movePath(src, dst)
		case isDir(src):
			err = copyTree(src, dst)
		default:
			err = copyFile(src, dst)
		}
		if err != nil {
			failed = append(failed, filepath.Base(src))
			kept = append(kept, src)
		} else {
			made = filepath.Base(dst)
		}
	}
	if m.cutting {
		m.clip = kept
	}
	if made != "" {
		m.ls()
		m.land(made)
	}
	if len(failed) > 0 {
		m.flash("paste failed: " + strings.Join(failed, " "))
	}
}
