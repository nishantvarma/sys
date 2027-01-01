// give gives the eye to a program in sight, and tells both that have it and
// had it. It comes first of the programs then, and rings no more; and a tab
// that had the whole screen has its own place again.
func (s *host) give(p *program) {
	if p == s.eye {
		return
	}
	s.eye.eye(false)
	s.eye, s.lent, p.eyed = p, nil, true
	s.whole, p.rings = false, false
	p.eye(true)
	if p.did != nil {
		p.did.seen = true
	}
	if i := slices.Index(s.programs, p); i > 0 {
		s.programs = slices.Delete(s.programs, i, i+1)
		s.programs = slices.Insert(s.programs, 0, p)
	}
}
