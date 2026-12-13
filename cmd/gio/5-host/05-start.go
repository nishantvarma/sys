// start lays a frame out on dir, its slots read from frame as studio slots
// prints them (`cmd/studio/3-verbs/10-slotsverb.go`). A slot that runs
// something runs it with -s, told its slot in $STUDIO and the frame's window,
// none, in $STUDIO_WINDOW, which is how studio knows a program is in the
// window's frame (`cmd/studio/3-verbs/15-ask/02-windowed.go`). A shell slot
// runs in a terminal of the window's own (openterm). A window that cannot
// listen says why, and studio's verbs do not reach it.
func start(dir string, frame io.Reader) (*studio, error) {
	out, err := io.ReadAll(frame)
	if err != nil {
		return nil, err
	}
	s := &studio{panes: map[string]*pane{}, tabs: map[string][]*pane{},
		events: make(chan news, 64), named: 1}
	if err := json.Unmarshal(out, &s.frame); err != nil {
		return nil, err
	}
	if err := s.own(); err != nil {
		return nil, err
	}
	// programs run outside tmux: their cur is the window none's, in the
	// frame's folder, which $PWD names
	env := slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "TMUX") ||
			strings.HasPrefix(v, "STUDIO") ||
			strings.HasPrefix(v, "PWD=")
	})
	s.dir, s.env = dir, append(env, "PWD="+dir, "STUDIO_WINDOW=none")
	s.unsaved = state.Path("unsaved", "none")
	for _, sl := range leaves(s.frame) {
		if sl.Panel {
			s.panel = sl.Name
		}
		tabs := sl.Tabs
		if len(tabs) == 0 {
			tabs = []slot{{Name: sl.Name, Run: sl.Run}}
		}
		for i, tb := range tabs {
			p := &pane{app: newApp(nil), name: sl.Name,
				tab: tb.Name}
			s.tabs[sl.Name] = append(s.tabs[sl.Name], p)
			if i == 0 {
				s.panes[sl.Name] = p
				s.order = append(s.order, p)
			}
			if i == 0 && sl.Face {
				s.face = p
			}
			if tb.Run == "" {
				err = s.openterm(p, nil)
			} else {
				err = s.launch(p, tb.Run)
			}
			if err != nil {
				return nil, err
			}
		}
	}
	cur := filepath.Dir(state.Path("cur", "none"))
	if err := os.MkdirAll(cur, 0o755); err != nil {
		return nil, err
	}
	wt, err := watch.New(cur)
	if err != nil {
		return nil, err
	}
	go func() {
		for range wt.On {
			s.events <- news{}
		}
	}()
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
