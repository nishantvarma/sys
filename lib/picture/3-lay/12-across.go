// across places every box across the chart, settling each rank by the one
// before it, then by the one after, and at the end by both, and starts them
// at 0.
func (c *chart) across() {
	gap := 3
	if c.right {
		gap = 1
	}
	for i := 0; i < 40; i++ {
		both := i >= 30
		c.sweep(i, func(r []*box, down bool) {
			settle(r, gap, down || both, !down || both)
		})
	}
	least := math.MaxInt
	for _, r := range c.ranks {
		least = min(least, r[0].at[1])
	}
	for _, r := range c.ranks {
		for _, b := range r {
			b.at[1] -= least
		}
	}
}
