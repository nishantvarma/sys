// start lays studio/frame out on dir, once the window owns none's state
// (own): each slot that runs something runs
// it with -s, its view this window, told its slot ($STUDIO), and a shell
// slot a shell in a terminal of the window's own (openterm); each is told
// the frame's window, none, $STUDIO_WINDOW, which is how studio knows a
// program in the window's frame (`studio/5-verbs/17-ask/03-windowed.go`).
// cur is watched for the programs that follow it, and the window's
// socket heard, for what studio asks (serve): a window that cannot
// listen says why, and is one studio's verbs do not reach
func start(dir string) (*studio, error) {
	out, err := exec.Command("studio", "slots").Output()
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
	// outside tmux, so that cur is the window none's and no pane's, in
	// the frame's folder, as $PWD says it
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
	// the frame starts as its files and the text, where there are any:
	// ` t shows the terminals
	s.hidden = s.panel != "" && !s.lone()
	// a program starts without the eye, saying no cur; the face, fm,
	// opens with it, wherever the layout puts it
	s.focus(max(0, slices.Index(s.order, s.face)))
	return s, nil
}
