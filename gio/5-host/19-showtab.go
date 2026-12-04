// showTab puts a slot's tab p in its place: the order holds it where the
// tab shown was, the eye going with it when that one had it, and the one
// shown before hears it lost the eye; its size is said again as it is
// drawn (pane). One the slot shows already stays where it is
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
