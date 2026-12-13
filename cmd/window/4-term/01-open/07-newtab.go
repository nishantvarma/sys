// newTab opens a terminal out of sight in the panel, running run, or a shell
// for none (openterm). The first gap in the panel's numbers is both its name
// and its place: with %1 %2 %7 open, the next is %3, after %2. One that ended
// leaves its number free. A frame with no panel is an error.
func (s *fr) newTab(run []string) (*pane, error) {
	if s.panel == "" {
		return nil, errors.New("the frame has no panel")
	}
	in, at, name := s.tabs[s.panel], 0, "%1"
	for at < len(in) && in[at].tab == name && !in[at].gone {
		at++
		name = "%" + strconv.Itoa(at+1)
	}
	p := &pane{app: newApp(nil), name: s.panel, tab: name}
	if err := s.openterm(p, run); err != nil {
		return nil, fmt.Errorf("a terminal: %w", err)
	}
	s.tabs[s.panel] = slices.Insert(in, at, p)
	return p, nil
}
