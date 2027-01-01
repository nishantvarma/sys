func (c *chart) stand(b *box) {
	for len(c.ranks) <= b.rank {
		c.ranks = append(c.ranks, nil)
	}
	c.ranks[b.rank] = append(c.ranks[b.rank], b)
}
