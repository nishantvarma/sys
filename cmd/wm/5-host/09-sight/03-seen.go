// seen is whether a program is in sight.
func (s *host) seen(p *program) bool {
	return s.program(p.run) == p && s.spot(p.run) != nil
}
