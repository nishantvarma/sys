// focus gives the eye to the first pane from i on that can take it, one
// with a program, in sight, and tells each program whether it has it
// (eye); among tabs its slot shows together, the slot's place is its
// own (put). A lone pane is its program's own, eye and all
func (s *studio) focus(i int) {
	for range s.order {
		if p := s.order[i%len(s.order)]; !p.gone && !s.away(p) {
			break
		}
		i++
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
