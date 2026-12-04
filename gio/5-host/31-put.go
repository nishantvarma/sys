// put makes pane p its slot's place, and p keeps the one it takes it
// from, for Tab to show again (tabs.Turn's last), and ` tab in the panel
// (last), as tmux's @before (`studio/2-term/14-show.go`)
func (s *studio) put(p *pane) {
	old := s.panes[p.name]
	if old == p {
		return
	}
	p.before = old
	s.panes[p.name] = p
}
