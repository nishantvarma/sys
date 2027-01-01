// on is the program in sight for a run, or else the last eyed of its group.
func (s *host) on(r desk.Run) (on *program) {
	in := s.screen.For(desk.Run{Group: r.Group})
	for _, p := range s.sight() {
		if p.run.Is(r) {
			return p
		}
		if on == nil && in.Holds(p.run) {
			on = p
		}
	}
	return on
}
