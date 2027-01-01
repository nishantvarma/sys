// tabs are those in a group, at any depth, that have something to run.
func (s *Spot) tabs() (out []*Spot) {
	for _, k := range s.All() {
		if k.Kids == nil && k.Run.Text != "" {
			out = append(out, k)
		}
	}
	return out
}
