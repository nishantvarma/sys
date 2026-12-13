// split shows tab p with those its slot shows (only), the eye on it, and says
// whether the panel's terminals stand one above another or side by side.
func (s *fr) split(p *pane, down bool) {
	s.down, s.hidden = down, false
	if at := s.panes[p.name]; !at.gone {
		s.only(append(s.shown(p.name), p)...)
	}
	s.goTo(p)
}
