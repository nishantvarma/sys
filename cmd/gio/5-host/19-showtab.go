// showTab puts a slot's tab p in its place: the order holds it where the tab
// shown was, and the eye goes with it if that tab had it. p's size is sent
// again as it is drawn (pane). A tab the slot shows already stays where it is.
func (s *studio) showTab(slot string, p *pane) {
	if slices.Contains(s.order, p) {
		return
	}
	old := s.panes[slot]
	s.put(p)
	i := slices.Index(s.order, old)
	s.order[i] = p
	p.cols, p.high = 0, 0
	old.eye(false)
	if s.eye == i {
		s.focus(i)
	} else {
		p.eye(false)
	}
}
