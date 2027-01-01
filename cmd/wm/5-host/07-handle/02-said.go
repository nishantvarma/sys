// said shows a program that a click started (press), now that it says
// something or its slot is filled (take), in the place of one that ran for the
// same name before. It has the eye then, unless that is in another group.
func (s *host) said(p *program) {
	if !p.due || !slices.Contains(s.programs, p) {
		return
	}
	was := s.program(p.run)
	p.due = false
	if was != nil {
		s.drop(p)
		s.programs[slices.Index(s.programs, was)] = p
	}
	if s.spot(p.run) != nil { // beside another, say, and so it stays
		s.follow()
	} else if in := s.screen.For(desk.Run{Group: p.run.Group}); in.Holds(
		s.eye.run) {
		s.word("go", "", p.run)
	} else {
		s.word("show", "", p.run)
	}
}
