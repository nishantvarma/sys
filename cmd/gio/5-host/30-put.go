// put makes pane p its slot's tab in place, and p remembers the tab it
// replaced, for Tab (tabs.Turn's last) and ` Tab (last), as tmux keeps @before
// (`cmd/studio/2-term/14-show.go`).
func (s *studio) put(p *pane) {
	old := s.panes[p.name]
	if old == p {
		return
	}
	p.before = old
	s.panes[p.name] = p
}
