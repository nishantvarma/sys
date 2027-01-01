// newHost makes the host of a window, in folder dir. It reads the desk once it
// knows its room (take). One that cannot listen says why.
func newHost(dir string) (*host, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	s := &host{screen: &desk.Spot{Line: &desk.Line{}}, eye: nobody(),
		events: make(chan news, 64), dir: dir,
		env: append(state.Outside(), "PWD="+dir)}
	s.desk, _ = desk.Read("", "")
	if err := os.Chdir(dir); err != nil { // a path in a text is from here
		return nil, err
	}
	if err := s.own(); err != nil {
		return nil, err
	}
	if err := s.serve(); err != nil {
		fmt.Fprintln(os.Stderr, "wm:", err)
	}
	return s, nil
}
