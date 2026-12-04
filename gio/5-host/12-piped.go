// piped is the view at the other end of this program's own pipe: a
// frame of one pane
func piped(r io.Reader, w io.Writer) *studio {
	p := &pane{app: newApp(json.NewEncoder(w)), name: "window"}
	s := &studio{frame: []slot{{Name: "window", Weight: 100}},
		panes: map[string]*pane{"window": p}, order: []*pane{p},
		face: p, events: make(chan news, 64)}
	go func() {
		feed(r, func(m in) { s.events <- news{p: p, m: &m} })
		s.events <- news{p: p, ended: true}
	}()
	return s
}
