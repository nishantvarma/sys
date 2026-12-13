// rank puts each box as many ranks down as its longest way there.
func (c *chart) rank() {
	for moved := true; moved; {
		moved = false
		for _, a := range c.arrows {
			up, low, far := a.ends()
			if low.rank < up.rank+far {
				low.rank, moved = up.rank+far, true
			}
		}
	}
}
