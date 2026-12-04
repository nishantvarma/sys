// show puts a slot's tab p in its place with the eye on it, as studio
// shows one in tmux, the panel with it when it was hidden
func (s *studio) show(slot string, p *pane) {
	if slot == s.panel {
		s.hidden = false
	}
	s.showTab(slot, p)
	s.focusOn(p)
}
