// slot is that of the window which fills the tab of a program: one that came
// by itself, or that its program put in the terminal's own; or 0, and then the
// terminal is seen.
func (s *host) slot(p *program) int {
	if o := s.window(p); o != nil {
		return o.Slot
	}
	if p != nil && p.filled {
		return p.slot
	}
	return 0
}
