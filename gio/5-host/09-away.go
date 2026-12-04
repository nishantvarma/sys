// away is whether pane p is out of sight, the panel's, hidden
func (s *studio) away(p *pane) bool {
	return s.hidden && p.name == s.panel
}
