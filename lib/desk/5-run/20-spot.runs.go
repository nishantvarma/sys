// Runs are those of a desk, or of a group in it, as it is laid.
func (s *Spot) Runs() (out []Run) {
	for _, k := range s.tabs() {
		out = append(out, k.Run)
	}
	return out
}
