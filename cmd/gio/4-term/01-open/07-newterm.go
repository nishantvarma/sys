// newterm opens a terminal running run, or a shell for none (openterm), as a
// tab of the panel, and place puts it in sight with the eye on it: in the
// place of the tab shown (show), or beside it, as fr tab split and stack ask
// (join). An ended tab kept as the panel's last is dropped for it. The
// terminal's name, which newterm returns, is % and a number no tab of the
// window had before, as a tmux pane's id is: a name an agent holds never comes
// to mean another terminal, and a bare number stays a place, as fr tab 2 reads
// it. A frame with no panel is an error.
func (s *fr) newterm(run []string, place func(string, *pane)) (string,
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
