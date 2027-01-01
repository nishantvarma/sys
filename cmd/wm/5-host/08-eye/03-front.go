// front gives a program the eye, and lays its group on top. The pointer, where
// it only crosses into a group, does not raise it.
func (s *host) front(p *program) {
	if p != nil {
		s.raise(p.run)
		s.give(p)
	}
}
