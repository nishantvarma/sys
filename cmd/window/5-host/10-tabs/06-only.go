// only shows tabs ps, all of one slot, and no others of it, as its tab line
// has them. They share its room alike, and one shown anew is sent its size as
// it is drawn (fit). The eye stays if its tab is one of them, else the first
// has it.
func (s *fr) only(ps ...*pane) {
	slot, eyed := ps[0].name, s.order[s.eye]
	was := s.shown(slot)
	now := slices.DeleteFunc(slices.Clone(s.tabs[slot]),
		func(p *pane) bool { return !slices.Contains(ps, p) })
	at := slices.Index(s.order, was[0])
	s.order = slices.Replace(s.order, at, at+len(was), now...)
	for _, p := range now {
		if !slices.Contains(was, p) {
			p.cols, p.high = 0, 0
			p.eye(false)
		}
	}
	if !slices.Contains(now, s.panes[slot]) {
		s.panes[slot].eye(false)
		s.put(ps[0])
	}
	if s.eye = slices.Index(s.order, eyed); s.eye < 0 {
		s.eye = at
		s.focus(slices.Index(s.order, ps[0]))
	}
}
