// sight is the programs in sight, the one that had the eye last before others.
func (s *host) sight() (in []*program) {
	for _, p := range s.programs {
		if s.seen(p) {
			in = append(in, p)
		}
	}
	return in
}
