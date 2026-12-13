// leave takes pane p from among the tabs its slot shows together, and the rest
// take its room. If p had the eye or the slot's place, they go to the tab
// before it, or to the one after when there is none before.
func (s *studio) leave(p *pane) {
	beside := s.shown(p.name)
	i := slices.Index(beside, p)
	near := slices.Delete(beside, i, i+1)[max(0, i-1)]
	if s.order[s.eye] == p {
		s.focus(slices.Index(s.order, near))
	}
	if s.panes[p.name] == p {
		s.put(near)
	}
	s.arrange(slices.DeleteFunc(slices.Clone(s.order),
		func(q *pane) bool { return q == p }))
}
