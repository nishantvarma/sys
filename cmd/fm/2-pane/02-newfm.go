// newFM is fm on the path given, or with none on cur's row (pointed), which it
// then follows. A file is a row, not a place: fm stands in its folder and
// lands on its name.
func newFM(args []string) (*fm, error) {
	path, row, follows := "", false, len(args) == 0
	if follows {
		path, row = pointed()
	} else {
		path = args[0]
	}
	cwd, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	name := ""
	if row || !isDir(cwd) {
		cwd, name = filepath.Dir(cwd), filepath.Base(cwd)
	}
	win, on := state.Pane()
	m := &fm{
		cwd:     cwd,
		files:   entries(cwd, false),
		pos:     map[string]string{},
		sel:     map[string]bool{},
		win:     win,
		on:      on,
		follows: follows,
	}
	m.land(name)
	// pointed went to cur already, so as it stands it is no news (follow)
	m.heard = state.Read(m.path("cur"))
	if state.Slot() != "" {
		m.unsaved = m.path("unsaved")
	}
	return m, os.Chdir(cwd)
}
