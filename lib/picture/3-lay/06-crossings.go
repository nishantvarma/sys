// crossings is how many pairs of links cross.
func (c *chart) crossings() int {
	n, at := 0, c.places()
	for _, r := range c.ranks {
		var ls []*link
		for _, b := range r {
			for _, l := range b.out {
				for _, k := range ls {
					if (at[l.up]-at[k.up])*
						(at[l.low]-at[k.low]) < 0 {
						n++
					}
				}
				ls = append(ls, l)
			}
		}
	}
	return n
}
