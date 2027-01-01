// Used is some spots as they had the eye, the one that had it last first;
// those that never had it are after them, in their order.
func (d *Desk) Used(of []*Spot) []*Spot {
	ago := func(k *Spot) int {
		if i := slices.IndexFunc(d.Eyed, k.Holds); i >= 0 {
			return i
		}
		return len(d.Eyed)
	}
	of = slices.Clone(of)
	slices.SortStableFunc(of, func(a, b *Spot) int {
		return ago(a) - ago(b)
	})
	return of
}
