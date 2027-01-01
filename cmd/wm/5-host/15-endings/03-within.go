// within are the windows in a tab or in a group, or for no run on the desk,
// but for a splash, which goes by itself.
func (s *host) within(r desk.Run) (in []*other) {
	n := s.screen.For(r)
	own := s.program(n.Run)
	for _, o := range s.others {
		if !o.By.Splash && (r == desk.Run{} ||
			o.of != nil && n.Run.Is(r) && n.Holds(o.of.run) &&
				(s.window(own) == nil || o.of == own)) {
			in = append(in, o)
		}
	}
	return in
}
