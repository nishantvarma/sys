// goTo puts tab p in its slot's place (show), with the eye on it.
func (s *fr) goTo(p *pane) {
	s.show(p)
	s.focusOn(p)
}
