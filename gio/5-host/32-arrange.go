// arrange has the frame show the panes of order, as it reads, the eye
// staying on its pane, which order holds; order is a slice of its own,
// for the eye is found in the one it takes the place of
func (s *studio) arrange(order []*pane) {
	eyed := s.order[s.eye]
	s.order = order
	s.eye = slices.Index(order, eyed)
}
