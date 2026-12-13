// show puts a slot's tab p in its place with the eye on it. A hidden panel
// shows again when p is in it.
func (s *studio) show(slot string, p *pane) {
	if slot == s.panel {
		s.hidden = false
	}
	s.showTab(slot, p)
	s.focusOn(p)
}
