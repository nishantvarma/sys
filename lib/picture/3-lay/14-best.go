// best is where b's links to the rank before it, or after, or both, are
// straightest, and how much that counts; where it stands, for little, when it
// has none.
func (b *box) best(before, after bool) (at, weight float64) {
	sum, n := 0, 0
	if before {
		for _, l := range b.in {
			sum, n = sum+l.up.at[1]+l.leave-l.arrive, n+1
		}
	}
	if after {
		for _, l := range b.out {
			sum, n = sum+l.low.at[1]+l.arrive-l.leave, n+1
		}
	}
	switch {
	case n == 0:
		return float64(b.at[1]), 0.1
	case b.bare:
		weight = 3
	default:
		weight = 1
	}
	return float64(sum) / float64(n), weight
}
