// drop forgets a program, and what it said.
func (s *host) drop(p *program) {
	s.programs = slices.DeleteFunc(s.programs,
		func(o *program) bool { return o == p })
}
