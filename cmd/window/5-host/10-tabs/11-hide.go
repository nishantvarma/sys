// hide hides the frame's panel, its room going to the slots above, or shows it
// again, as ` t and fr panel ask. The eye leaves the panel as it hides,
// back to the pane it came from (was), as tmux gives it, and comes to it as it
// shows.
func (s *fr) hide(hidden bool) {
	if s.panel == "" || s.hidden == hidden {
		return
	}
	s.hidden = hidden
	p := s.panes[s.panel]
	switch {
	case !hidden:
		s.focusOn(p)
	case s.order[s.eye] == p:
		i := slices.Index(s.order, s.was)
		if i < 0 {
			i = s.eye + 1
		}
		s.focus(i)
	}
}
