// state is what fm says of itself on the status line, only where it
// differs from how fm starts.
func (m *fm) state() []string {
	var t []string
	if k := len(m.sel); k > 0 {
		t = append(t, fmt.Sprintf("[%d]", k))
	}
	if c := len(m.clip); c > 0 {
		mode := "cp"
		if m.cutting {
			mode = "cut"
		}
		t = append(t, fmt.Sprintf("%s:%d", mode, c))
	}
	if m.alt != "" {
		t = append(t, "mark:"+filepath.Base(m.alt))
	}
	if m.hidden {
		t = append(t, "dotfiles")
	}
	return t
}
