// last is the terminal that had the eye last, or the first to run, or nil; and
// where it is to be seen, none that a window lies over.
func (s *host) last(seen bool) *program {
	for _, p := range s.programs {
		if p.term != nil && p.cons == nil && !p.gone && !p.due &&
			!(seen && s.window(p) != nil) {
			return p
		}
	}
	return nil
}
