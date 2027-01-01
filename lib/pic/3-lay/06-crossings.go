// crossings is how many pairs of links cross.
func (c *chart) crossings() int {
	n, at := 0, c.places()
	for _, r := range c.ranks {
		ls := links(r)
		for i, l := range ls {
			for _, k := range ls[:i] {
				if (at[l.up]-at[k.up])*
					(at[l.low]-at[k.low]) < 0 {
					n++
				}
			}
		}
	}
	return n
}
