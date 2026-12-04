// leave takes pane p from among the tabs its slot shows together, the
// rest taking its room, as a pane tmux kills or breaks away leaves its
// window's: the eye, and the slot's place, where p had them, go first
// to the one before it, or with none there the one after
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
