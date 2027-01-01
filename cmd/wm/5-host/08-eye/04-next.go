// next gives the eye to the next tab that shows, after the last to the first.
func (s *host) next() {
	var seen []*program
	for _, at := range s.screen.Shown() {
		if p := s.program(at.Run); p != nil {
			seen = append(seen, p)
		}
	}
	if len(seen) > 0 {
		s.front(seen[(slices.Index(seen, s.eye)+1)%len(seen)])
	}
}
