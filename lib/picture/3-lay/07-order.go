// order sorts each rank by the mean place of what its boxes are linked with in
// the rank before, down the chart and then up it, a few times over, and keeps
// the order that crosses fewest links.
func (c *chart) order() {
	kept := func() (rs [][]*box) {
		for _, r := range c.ranks {
			rs = append(rs, slices.Clone(r))
		}
		return rs
	}
	best, least := kept(), c.crossings()
	for i := 0; i < 12 && least > 0; i++ {
		c.sweep(i, func(r []*box, down bool) {
			at, mean := c.places(), map[*box]float64{}
			for _, b := range r {
				sum, n := 0, 0
				for _, o := range b.linked(down) {
					sum, n = sum+at[o], n+1
				}
				mean[b] = float64(at[b])
				if n > 0 {
					mean[b] = float64(sum) / float64(n)
				}
			}
			slices.SortStableFunc(r, func(a, b *box) int {
				return cmp.Compare(mean[a], mean[b])
			})
		})
		if n := c.crossings(); n < least {
			best, least = kept(), n
		}
	}
	c.ranks = best
}
