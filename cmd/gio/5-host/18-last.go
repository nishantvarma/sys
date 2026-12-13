// last shows the panel's tab shown before the one it shows now (put), as
// tmux's last-window does; ` Tab asks it. It does nothing once that tab has
// ended, or with no panel.
func (s *studio) last() {
	p := s.panes[s.panel]
	if p != nil && slices.Contains(s.tabs[s.panel], p.before) {
		s.show(s.panel, p.before)
	}
}
