// newterm opens a terminal as a tab of the panel, running run, a shell
// for none (openterm), and places it, the eye on it and the panel in
// sight: in the place of the one shown (show), or with it, as l split
// and l stack ask (join); a last tab that ended goes for it. Its name,
// which it says, is % and a number no tab of the window had before, as
// a tmux pane's id is: one an agent holds never comes to mean another
// terminal, and a bare number stays a place, as l 2 reads it. A frame
// with no panel, and a terminal that cannot start, are the error
func (s *studio) newterm(run []string, place func(string, *pane)) (string,
	error) {
	if s.panel == "" {
		return "", errors.New("the frame has no panel")
	}
	tabs := s.tabs[s.panel]
	s.named++
	p := &pane{app: newApp(nil), name: s.panel,
		tab: "%" + strconv.Itoa(s.named)}
	if err := s.openterm(p, run); err != nil {
		return "", fmt.Errorf("a terminal: %w", err)
	}
	s.tabs[s.panel] = append(tabs, p)
	place(s.panel, p)
	s.tabs[s.panel] = slices.DeleteFunc(s.tabs[s.panel],
		func(p *pane) bool { return p.gone })
	return p.tab, nil
}
