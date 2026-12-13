// places are where each box stands in its rank.
func (c *chart) places() map[*box]int {
	at := map[*box]int{}
	for _, r := range c.ranks {
		for i, b := range r {
			at[b] = i
		}
	}
	return at
}
