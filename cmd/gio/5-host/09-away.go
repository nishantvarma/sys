func (s *studio) away(p *pane) bool {
	return s.hidden && p.name == s.panel
}
