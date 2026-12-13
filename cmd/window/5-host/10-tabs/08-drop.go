// drop takes a tab that ended out of its slot's tabs. The next tab takes its
// place if it was the one shown, as in tmux
// (`cmd/fr/2-tmux/09-end/01-died.go`); shown beside others, it leaves them its
// room. drop is false for a slot's last tab, which stays, ended.
func (s *fr) drop(p *pane) bool {
	tabs := s.tabs[p.name]
	i := slices.Index(tabs, p)
	if i < 0 || len(tabs) < 2 {
		return false
	}
	tabs = slices.Delete(slices.Clone(tabs), i, i+1)
	s.tabs[p.name] = tabs
	at := s.shown(p.name)
	if j := slices.Index(at, p); j >= 0 {
		at = slices.Delete(at, j, j+1)
		if len(at) == 0 {
			at = append(at, tabs[i%len(tabs)])
		}
		near := at[max(0, j-1)] // the eye p had goes to it
		s.only(append([]*pane{near}, at...)...)
	}
	return true
}
