// settle puts the boxes of a rank as near as they can be, all together, to
// where their links are straight, in their order and gap apart: each takes its
// own best place, and those that would overlap share the mean of theirs, a
// line counting for more, so that it stays straight.
func settle(r []*box, gap int, before, after bool) {
	type share struct {
		sum, weight float64
		n           int
	}
	mean := func(s share) float64 { return s.sum / s.weight }
	var shares []share
	room := make([]int, len(r)+1) // what stands before each, gaps too
	for i, b := range r {
		best, weight := b.best(before, after)
		s := share{(best - float64(room[i])) * weight, weight, 1}
		for n := len(shares) - 1; n >= 0 &&
			mean(shares[n]) > mean(s); n-- {
			o := shares[n]
			s = share{s.sum + o.sum, s.weight + o.weight,
				s.n + o.n}
			shares = shares[:n]
		}
		shares = append(shares, s)
		room[i+1] = room[i] + b.size[1] + gap
	}
	i := 0
	for _, s := range shares {
		for end := i + s.n; i < end; i++ {
			r[i].at[1] = int(math.Round(mean(s))) + room[i]
		}
	}
}
