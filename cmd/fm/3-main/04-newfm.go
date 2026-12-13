func newFM(path string, row, follows bool) (*fm, error) {
	cwd, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	// a file is a row, not a place: stand in its folder and land on its
	// name
	name := ""
	if row || !isDir(cwd) {
		cwd, name = filepath.Dir(cwd), filepath.Base(cwd)
	}
	win, on := state.Pane()
	m := &fm{
		cwd:  cwd,
		this: state.Path("cur", win),
		on:   on,
		pos:  map[string]string{},
		sel:  map[string]bool{},
	}
	if name != "" {
		m.pos[cwd] = name
	}
	// cur as it starts is heard already, so a folder given stays given
	if follows {
		m.follows, m.heard = true, state.Read(m.this)
	}
	if state.Slot() != "" {
		m.unsaved = state.Path("unsaved", win)
	}
	m.bind()
	return m, nil
}
