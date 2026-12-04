// last shows the panel's tab shown before the one it shows (put), as
// tmux's last window does, ` Tab there: back and forth between two
// terminals; nothing once that one has ended, nor in a frame with no panel
func (s *studio) last() {
	p := s.panes[s.panel]
	if p != nil && slices.Contains(s.tabs[s.panel], p.before) {
		s.show(s.panel, p.before)
	}
}
