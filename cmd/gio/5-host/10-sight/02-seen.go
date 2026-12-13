// seen is whether the frame shows pane p.
func (s *fr) seen(p *pane) bool {
	return !s.away(p) && slices.Contains(s.order, p)
}
