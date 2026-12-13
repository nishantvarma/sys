func (s *studio) focusOn(p *pane) {
	i := slices.Index(s.order, p)
	if i >= 0 && i != s.eye && !p.gone && !s.away(p) {
		s.focus(i)
	}
}
