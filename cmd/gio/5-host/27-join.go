// join shows a slot's tab p after the one in its place, with the eye on p, as
// tmux joins a pane to a window. They share the room alike. A tab shown
// already only takes the eye, and if the tab in place ended, p takes its place
// (show).
func (s *studio) join(slot string, p *pane) {
	at := s.panes[slot]
	if !at.gone && !slices.Contains(s.order, p) {
		i := slices.Index(s.order, at) + 1
		s.arrange(slices.Insert(slices.Clone(s.order), i, p))
		p.cols, p.high = 0, 0
	}
	s.show(slot, p)
}
