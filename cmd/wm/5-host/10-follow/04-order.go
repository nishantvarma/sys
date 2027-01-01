// order is what a group shows as it lies there, the last on top: those that
// the hand placed as they were raised, over those that are poured.
func (s *host) order(in *desk.Spot) []*desk.Spot {
	level := func(k *desk.Spot) int {
		if !k.Hand {
			return -1
		}
		return slices.Index(s.raised, k.Line.Name)
	}
	out := slices.DeleteFunc(slices.Clone(in.Kids),
		func(k *desk.Spot) bool { return !k.Shows() })
	slices.SortStableFunc(out, func(a, b *desk.Spot) int {
		return level(a) - level(b)
	})
	return out
}
