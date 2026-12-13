// start lays a frame out on dir, its rooms read from frame as fr slots prints
// them (`cmd/fr/3-verbs/06-slots/01-slotsverb.go`), and starts what runs in
// its slots (fill). A window that cannot listen says why, and fr's verbs do
// not reach it.
func start(dir string, frame io.Reader) (*fr, error) {
	s := &fr{panes: map[string]*pane{}, tabs: map[string][]*pane{},
		events: make(chan news, 64), dir: dir,
		env:     append(state.Outside(), "PWD="+dir),
		unsaved: state.Path("unsaved", "none")}
	if err := json.NewDecoder(frame).Decode(&s.frame); err != nil {
		return nil, err
	}
	if err := s.own(); err != nil {
		return nil, err
	}
	for _, sl := range leaves(s.frame) {
		if err := s.fill(sl); err != nil {
			return nil, err
		}
	}
	if err := s.serve(); err != nil {
		fmt.Fprintln(os.Stderr, "window:", err)
	}
	// the panel starts hidden where there are files and text to show;
	// ` t shows it
	s.hidden = s.panel != "" && !s.lone()
	// programs start without the eye, so they say no cur; the face, fm,
	// opens with it, wherever the layout puts it
	s.focus(max(0, slices.Index(s.order, s.face)))
	return s, nil
}
