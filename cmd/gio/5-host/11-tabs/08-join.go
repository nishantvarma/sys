// join shows a slot's tab p after the one in its place, as tmux joins a pane
// to a window, and the eye stays where it is. They share the room alike. If
// the tab in place ended, p takes its place.
func (s *fr) join(slot string, p *pane) {
	at := s.panes[slot]
	if at.gone || slices.Contains(s.order, p) {
		s.bring(slot, p)
		return
	}
	if slot == s.panel {
		s.hidden = false
	}
	i := slices.Index(s.order, at) + 1
	s.arrange(slices.Insert(slices.Clone(s.order), i, p))
	p.cols, p.high = 0, 0
}
