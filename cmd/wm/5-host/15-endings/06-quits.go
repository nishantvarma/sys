// quits is whether the desk is to end, as its first view has, and well (died).
// To start that again takes it back.
func (s *host) quits() bool {
	return slices.ContainsFunc(s.programs, func(p *program) bool {
		return p.well
	})
}
