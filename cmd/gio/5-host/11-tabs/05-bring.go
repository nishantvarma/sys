// bring puts a slot's tab p in its place, and the eye stays where it is. A
// hidden panel shows again when p is in it.
func (s *fr) bring(slot string, p *pane) {
	if slot == s.panel {
		s.hidden = false
	}
	s.showTab(slot, p)
}
