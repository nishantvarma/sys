// spot is where the tab of a run shows, or nil.
func (s *host) spot(r desk.Run) *desk.Spot {
	for _, at := range s.screen.Shown() {
		if at.Run.Is(r) {
			return at
		}
	}
	return nil
}
