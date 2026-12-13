// show puts a slot's tab p in its place (bring), with the eye on it.
func (s *fr) show(slot string, p *pane) {
	s.bring(slot, p)
	s.focusOn(p)
}
