// thread stands the boxes in their ranks, and makes each arrow its links, with
// a bare box in every rank between. Its word stands next to where it starts.
func (c *chart) thread() {
	for _, b := range c.boxes {
		c.stand(b)
	}
	for _, a := range c.arrows {
		up, low, _ := a.ends()
		word := up.rank + 1
		if a.back {
			word = low.rank - 1
		}
		for at := up; at != low; {
			next := low
			if at.rank+1 < low.rank {
				next = &box{bare: true, rank: at.rank + 1}
				if next.rank == word && a.word != "" {
					next.text = []string{a.word}
				}
				c.stand(next)
			}
			l := &link{up: at, low: next,
				upHead:  at == a.to && !a.plain,
				lowHead: next == a.to && !a.plain}
			at.out, next.in = append(at.out, l), append(next.in, l)
			at = next
		}
	}
}
