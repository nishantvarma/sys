// focus gives the eye to the first pane from i on whose program runs and that
// is in sight, keeping the last it was on outside the panel (was), and tells
// each program whether it has the eye (eye). Among tabs a slot shows together,
// the one with the eye takes the slot's place (put). A lone pane is its
// program's own window, so no program is told.
func (s *studio) focus(i int) {
	for range s.order {
		if p := s.order[i%len(s.order)]; !p.gone && !s.away(p) {
			break
		}
		i++
	}
	if s.eye < len(s.order) && s.order[s.eye].name != s.panel {
		s.was = s.order[s.eye]
	}
	s.eye = i % len(s.order)
	if p := s.order[s.eye]; len(s.shown(p.name)) > 1 {
		s.put(p)
	}
	if s.lone() {
		return
	}
	for j, p := range s.order {
		p.eye(j == s.eye)
	}
}
