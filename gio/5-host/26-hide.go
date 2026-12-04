// hide hides the frame's panel, its room going to the slots above, or
// shows it again, as ` t and studio panel ask: the eye leaves it as it
// hides, and comes to it as it shows, as in tmux
func (s *studio) hide(hidden bool) {
	if s.panel == "" || s.hidden == hidden {
		return
	}
	s.hidden = hidden
	p := s.panes[s.panel]
	switch {
	case !hidden:
		s.focusOn(p)
	case s.order[s.eye] == p:
		s.focus(s.eye + 1)
	}
}
