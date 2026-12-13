// drop takes a tab that ended out of its slot's tabs. The next tab takes its
// place if it was the one shown, as in tmux (`cmd/studio/2-term/21-died.go`);
// shown beside others, it leaves them its room (leave). drop is false for a
// slot's last tab, which stays, ended.
func (s *studio) drop(p *pane) bool {
	tabs := s.tabs[p.name]
	i := slices.Index(tabs, p)
	if i < 0 || len(tabs) < 2 {
		return false
	}
	tabs = slices.Delete(tabs, i, i+1)
	s.tabs[p.name] = tabs
	switch {
	case !slices.Contains(s.order, p):
	case len(s.shown(p.name)) > 1:
		s.leave(p)
	default:
		s.showTab(p.name, tabs[i%len(tabs)])
	}
	return true
}
