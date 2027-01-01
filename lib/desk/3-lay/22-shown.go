// Shown are the tabs that a group shows, at any depth. A tab's is itself.
func (s *Spot) Shown() (out []*Spot) {
	if s.Kids == nil {
		return []*Spot{s}
	}
	for _, k := range s.Kids {
		if k.Shows() {
			out = append(out, k.Shown()...)
		}
	}
	return out
}
