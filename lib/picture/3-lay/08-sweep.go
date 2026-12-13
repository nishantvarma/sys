// sweep hands do each rank, down the chart on an even turn and up it on an odd
// one.
func (c *chart) sweep(turn int, do func(r []*box, down bool)) {
	down := turn%2 == 0
	for i := range c.ranks {
		if !down {
			i = len(c.ranks) - 1 - i
		}
		do(c.ranks[i], down)
	}
}
