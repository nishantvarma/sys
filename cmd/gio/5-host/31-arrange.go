// arrange has the frame show the panes of order, the eye staying on its pane,
// which order must hold. order must be a slice of its own, for the eye is
// looked up in the slice it replaces.
func (s *studio) arrange(order []*pane) {
	eyed := s.order[s.eye]
	s.order = order
	s.eye = slices.Index(order, eyed)
}
