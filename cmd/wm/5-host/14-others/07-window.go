// window is the one that came by itself and fills the tab of a program, or
// nil.
func (s *host) window(p *program) *other {
	for _, o := range s.others {
		if o.of == p && p != nil && !o.over {
			return o
		}
	}
	return nil
}
