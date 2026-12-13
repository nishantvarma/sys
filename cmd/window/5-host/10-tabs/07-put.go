// put makes pane p its slot's tab in place, and p remembers the tab it
// replaced, for Tab (tabs.Turn's last) and ` Tab (last), as tmux keeps @before
// (`cmd/fr/2-tmux/07-show/05-put.go`). One that ended, kept as its slot's
// last (drop), goes.
func (s *fr) put(p *pane) {
	old := s.panes[p.name]
	if old == p {
		return
	}
	p.before = old
	s.panes[p.name] = p
	if old.gone {
		s.tabs[p.name] = slices.DeleteFunc(s.tabs[p.name],
			func(q *pane) bool { return q == old })
	}
}
