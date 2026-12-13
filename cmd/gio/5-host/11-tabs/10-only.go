// only leaves the slot of p, a tab in sight, showing just p, the others out of
// sight, still its tabs. It is tmux's break.
func (s *fr) only(p *pane) {
	for _, q := range s.shown(p.name) {
		if q != p {
			s.leave(q)
		}
	}
}
