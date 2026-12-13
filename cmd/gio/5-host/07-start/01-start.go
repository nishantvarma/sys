// start lays a frame out on dir, its slots read from frame as fr slots
// prints them (`cmd/fr/3-verbs/06-slots/01-slotsverb.go`). A slot that runs
// something runs it with -s, told its slot in $FR and the frame's window,
// none, in $FR_WINDOW, which is how fr knows a program is in the
// window's frame (`cmd/fr/3-verbs/02-ask/02-windowed.go`). A shell slot
// runs in a terminal of the window's own (openterm). A window that cannot
// listen says why, and fr's verbs do not reach it.
func start(dir string, frame io.Reader) (*fr, error) {
	out, err := io.ReadAll(frame)
	if err != nil {
		return nil, err
	}
	s := &fr{panes: map[string]*pane{}, tabs: map[string][]*pane{},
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
			strings.HasPrefix(v, "FR") ||
			strings.HasPrefix(v, "PWD=")
	})
	s.dir, s.env = dir, append(env, "PWD="+dir, "FR_WINDOW=none")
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
	// what a program down a pipe follows, which this window wakes it for
	var dirs []string
	for _, kind := range []string{"cur", "these"} {
		d := filepath.Dir(state.Path(kind, "none"))
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
		dirs = append(dirs, d)
	}
	wt, err := watch.New(dirs...)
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
