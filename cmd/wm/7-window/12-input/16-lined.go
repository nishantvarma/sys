// lined is what has the line that the eye is on: its tab, or where that has
// none, as a name of the desk's kind, its group.
func (s *host) lined() *desk.Spot {
	on := s.screen.For(s.eye.run)
	if g := on.In; g != nil && g.In != nil &&
		!slices.Contains(g.Line.Kids, on.Line) {
		return g
	}
	return on
}
