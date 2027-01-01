// order sorts each rank (sort), down the chart and then up it, a few times
// over, and keeps the order that crosses fewest links.
func (c *chart) order() {
	kept := func() (rs [][]*box) {
		for _, r := range c.ranks {
			rs = append(rs, slices.Clone(r))
		}
		return rs
	}
	best, least := kept(), c.crossings()
	for i := 0; i < 12 && least > 0; i++ {
		c.sweep(i, c.sort)
		if n := c.crossings(); n < least {
			best, least = kept(), n
		}
	}
	c.ranks = best
}
