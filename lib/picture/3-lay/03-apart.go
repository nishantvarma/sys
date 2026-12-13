// apart is the room before kids[i], between it and kids[i-1] beside it,
// boxes or lanes, where messages run between what they hold. Across, it
// is room for the word of each message whose line crosses there, in the
// middle gap of those it crosses when boxes stand between its ends, else
// the usual gap. Down, it is room for a word, else a line.
func (f *Picture) apart(kids []*box, i int, across bool) int {
	g := 1
	if across {
		g = gapW
	}
	at := func(b *box) int {
		return slices.IndexFunc(kids, func(k *box) bool {
			return k.holds(b)
		})
	}
	for _, m := range f.arrows {
		a, b := at(m.from), at(m.to)
		lo, hi := min(a, b), max(a, b)
		switch {
		case lo < 0:
		case across && i == (lo+hi+1)/2 && lo < i && i <= hi:
			g = max(g, runes(m.label)+4)
		case !across && lo == i-1 && hi == i:
			g = max(g, gapH)
		}
	}
	return g
}
