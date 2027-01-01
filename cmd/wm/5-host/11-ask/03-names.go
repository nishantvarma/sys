// names is what fr names says of the desk (desk.Listed).
func (s *host) names() string {
	return s.desk.Listed(func(r desk.Run) (is desk.Seen) {
		if p := s.program(r); p != nil {
			is = desk.Seen{Program: p.called(), Eye: p == s.eye,
				In: s.seen(p), Before: p.before}
			for _, c := range cues {
				is.Says = cmp.Or(is.Says, c.word(p))
			}
		}
		return is
	})
}
